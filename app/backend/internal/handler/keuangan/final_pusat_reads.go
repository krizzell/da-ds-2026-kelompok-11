package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const finalPusatBase = "/api/keuangan/pusat"

// Shared exact-body parser for the new read and command endpoints.
func finalExactBody(w http.ResponseWriter, r *http.Request, out any, required, optional []string, max int64) error {
	bad := errors.New("Input tidak valid")
	if r.URL.RawQuery != "" {
		return bad
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, max))
	if e != nil {
		return bad
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if finalHuriaJSONValue(d, 0) != nil {
		return bad
	}
	if _, e = d.Token(); e != io.EOF {
		return bad
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return bad
	}
	allowed := map[string]bool{}
	for _, k := range required {
		allowed[k] = true
		if _, ok := fields[k]; !ok {
			return bad
		}
	}
	for _, k := range optional {
		allowed[k] = true
	}
	for k, v := range fields {
		if !allowed[k] || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return bad
		}
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return bad
	}
	return nil
}
func finalIDSelection(ids []string) bool {
	if len(ids) > 300 {
		return false
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if !finalHuriaID(id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}
func validCentralScope(q keuangan.CentralQuery) bool {
	return finalIDSelection(q.DistrictIDs) && finalIDSelection(q.ResortIDs) && finalIDSelection(q.HuriaIDs)
}
func inSelection(ids []string, id string) bool {
	if ids == nil {
		return true
	}
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}
func (s FinalServer) centralSources(w http.ResponseWriter, r *http.Request, q keuangan.CentralQuery) ([]keuangan.CentralSource, bool) {
	nodes, ok := s.reportingDirectory(w, r)
	if !ok {
		return nil, false
	}
	// Validate filter IDs against managed directory, including managed parents
	// without children; intersection semantics, nil=all and []=none.
	d, e := s.data.directory(r.Context(), true)
	if e != nil || finalValidateDirectory(d, true) != nil {
		finalError(w, 503, "Wilayah tidak tersedia")
		return nil, false
	}
	for i, ids := range [][]string{q.DistrictIDs, q.ResortIDs, q.HuriaIDs} {
		all := [][]finalDirectoryNode{d.Districts, d.Resorts, d.Huria}[i]
		m := map[string]bool{}
		for _, n := range all {
			m[n.ID] = true
		}
		for _, id := range ids {
			if !m[id] {
				finalError(w, 400, "Filter wilayah di luar cakupan terkelola")
				return nil, false
			}
		}
	}
	selected := []finalReportingHuria{}
	for _, n := range nodes {
		if inSelection(q.DistrictIDs, n.DistrictID) && inSelection(q.ResortIDs, n.ResortID) && inSelection(q.HuriaIDs, n.ID) {
			selected = append(selected, n)
		}
	}
	if len(selected) > keuangan.CentralReadMaxOwners {
		finalError(w, 400, "Persempit cakupan maksimal 50 Huria")
		return nil, false
	}
	out := []keuangan.CentralSource{}
	for _, n := range selected {
		f, ok := s.reportingFinance(w, r, n.ID)
		if !ok {
			return nil, false
		}
		out = append(out, keuangan.CentralSource{Owner: keuangan.CentralOwner{ID: n.ID, Name: n.Name, ResortID: n.ResortID, ResortName: n.ResortName, DistrictID: n.DistrictID, DistrictName: n.DistrictName}, Finance: f})
	}
	return out, true
}
func (s FinalServer) registerPusatReads(m *http.ServeMux) {
	m.HandleFunc("POST "+finalPusatBase+"/dataset", s.auth(finalRolePusat, s.pusatDataset("")))
	m.HandleFunc("POST "+finalPusatBase+"/export/csv", s.auth(finalRolePusat, s.pusatDataset("csv")))
	m.HandleFunc("POST "+finalPusatBase+"/export/xlsx", s.auth(finalRolePusat, s.pusatDataset("xlsx")))
	m.HandleFunc("POST "+finalPusatBase+"/dashboard", s.auth(finalRolePusat, s.pusatDashboard))
	m.HandleFunc("POST "+finalPusatBase+"/target/list", s.auth(finalRolePusat, s.pusatTargetList))
	m.HandleFunc("GET "+finalPusatBase+"/target", s.auth(finalRolePusat, s.pusatTargetRead))
	m.HandleFunc("POST "+finalPusatBase+"/target/set", s.auth(finalRolePusat, s.pusatTargetSet))
}
func (s FinalServer) pusatDataset(format string) func(http.ResponseWriter, *http.Request, FinalIdentity, string) {
	return func(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
		now := s.now()
		var q keuangan.CentralQuery
		if finalExactBody(w, r, &q, []string{"from", "to", "mode"}, []string{"status", "districtIds", "resortIds", "huriaIds", "categoryMode", "categoryKeys"}, 32<<10) != nil || !validCentralScope(q) || q.Validate(now) != nil {
			finalError(w, 400, "Filter Pusat tidak valid")
			return
		}
		src, ok := s.centralSources(w, r, q)
		if !ok {
			return
		}
		d, e := keuangan.BuildCentralDataset(src, q, now)
		if e != nil {
			finalError(w, 400, "Dataset tidak dapat dibentuk; periksa cakupan, periode dan kategori")
			return
		}
		if format == "" {
			finalJSON(w, 200, d)
			return
		}
		tokens := r.Header.Values("X-HKBP-Snapshot-Token")
		if len(tokens) > 1 {
			finalError(w, 400, "Token snapshot tidak valid")
			return
		}
		if len(tokens) == 1 {
			if len(tokens[0]) != 64 || strings.ToLower(tokens[0]) != tokens[0] {
				finalError(w, 400, "Token snapshot tidak valid")
				return
			}
			if _, e = hex.DecodeString(tokens[0]); e != nil {
				finalError(w, 400, "Token snapshot tidak valid")
				return
			}
			if tokens[0] != d.SnapshotToken {
				finalError(w, 409, "Snapshot berubah; muat ulang tabel")
				return
			}
		}
		var data []byte
		ct := "text/csv; charset=utf-8"
		if format == "xlsx" {
			ct = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
			data, e = keuangan.CentralDatasetXLSX(d)
		} else {
			data, e = keuangan.CentralDatasetCSV(d)
		}
		if e != nil || r.Context().Err() != nil {
			finalError(w, 503, "Ekspor belum tersedia")
			return
		}
		w.Header().Set("Content-Type", ct)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "HKBP_PUSAT_" + q.Status + "_" + q.Mode + "_" + q.From + "_" + q.To + "." + format}))
		w.Header().Set("X-HKBP-Snapshot-Token", d.SnapshotToken)
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(200)
		_, _ = w.Write(data)
	}
}

type finalDashboardQuery struct {
	Period      string   `json:"period"`
	EndYear     int      `json:"endYear"`
	DistrictIDs []string `json:"districtIds"`
	ResortIDs   []string `json:"resortIds"`
	HuriaIDs    []string `json:"huriaIds"`
}

func (s FinalServer) pusatDashboard(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	var in finalDashboardQuery
	now := s.now()
	if finalExactBody(w, r, &in, []string{"period", "endYear"}, []string{"districtIds", "resortIds", "huriaIds"}, 32<<10) != nil || in.EndYear < 1903 || in.EndYear > keuangan.CycleEndYear(now)+1 {
		finalError(w, 400, "Filter Dashboard tidak valid")
		return
	}
	layout := "2006-01"
	mode := "month"
	if len(in.Period) == 4 {
		layout = "2006"
		mode = "year"
	}
	a, e := time.ParseInLocation(layout, in.Period, keuangan.WIB)
	if e != nil || a.Format(layout) != in.Period || a.Year() < 1903 || keuangan.Day(a) > keuangan.Day(now) {
		finalError(w, 400, "Periode Dashboard tidak valid")
		return
	}
	b := a.AddDate(0, 1, -1)
	if mode == "year" {
		b = a.AddDate(1, 0, -1)
	}
	end := keuangan.Day(b)
	if end > keuangan.Day(now) {
		end = keuangan.Day(now)
	}
	q := keuangan.CentralQuery{From: keuangan.Day(a), To: end, Mode: mode, DistrictIDs: in.DistrictIDs, ResortIDs: in.ResortIDs, HuriaIDs: in.HuriaIDs}
	if !validCentralScope(q) {
		finalError(w, 400, "Filter wilayah tidak valid")
		return
	}
	src, ok := s.centralSources(w, r, q)
	if !ok {
		return
	}
	v, e := keuangan.BuildCentralDashboard(src, q, in.EndYear, now)
	if e != nil {
		finalError(w, 400, "Dashboard tidak dapat dibentuk; persempit cakupan")
		return
	}
	finalJSON(w, 200, v)
}

type finalTargetView struct {
	Huria          finalReportingHuria           `json:"huria"`
	Version        int64                         `json:"version"`
	Today          string                        `json:"today"`
	Recommendation keuangan.TargetRecommendation `json:"recommendation"`
	Progress       keuangan.AnnualTargetProgress `json:"progress"`
	Changed        bool                          `json:"changed"`
}

func targetView(n finalReportingHuria, f keuangan.Finance, y int, now time.Time, changed bool) (finalTargetView, error) {
	o := finalTargetView{Huria: n, Version: f.Version, Today: keuangan.Day(now), Changed: changed}
	var e error
	o.Recommendation, e = f.RecommendAnnualTarget(y, now)
	if e != nil {
		return o, e
	}
	o.Progress, e = f.TargetProgress(y, now)
	return o, e
}
func (s FinalServer) pusatTargetRead(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q, ok := reportingQuery(r, []string{"huriaId", "endYear"}, nil)
	now := s.now()
	y, e := strconv.Atoi(q.Get("endYear"))
	if !ok || e != nil || strconv.Itoa(y) != q.Get("endYear") || y < 1903 || y > keuangan.CycleEndYear(now)+1 || !finalHuriaID(q.Get("huriaId")) {
		finalError(w, 400, "Siklus target tidak valid")
		return
	}
	n, f, ok := s.managedReportingFinance(w, r, q.Get("huriaId"))
	if !ok {
		return
	}
	v, e := targetView(n, f, y, now, false)
	if e != nil {
		finalError(w, 503, "Target belum dapat diverifikasi")
		return
	}
	finalJSON(w, 200, v)
}
func (s FinalServer) pusatTargetSet(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	var c struct {
		HuriaID string `json:"huriaId"`
		EndYear int    `json:"endYear"`
		Version int64  `json:"version"`
		Amount  int64  `json:"amount"`
		Reason  string `json:"reason"`
	}
	now := s.now()
	if finalExactBody(w, r, &c, []string{"huriaId", "endYear", "version", "amount", "reason"}, nil, 16<<10) != nil || !finalHuriaID(c.HuriaID) || c.EndYear < 1903 || c.EndYear > keuangan.CycleEndYear(now)+1 || c.Version < 1 || c.Version > keuangan.MaxAnnualMoney || c.Amount < 0 || c.Amount > keuangan.MaxAnnualMoney || len(c.Reason) > 500 || len(u.Email) > 200 {
		finalError(w, 400, "Input target tidak valid")
		return
	}
	c.Reason = strings.TrimSpace(c.Reason)
	n, before, ok := s.managedReportingFinance(w, r, c.HuriaID)
	if !ok {
		return
	}
	if before.Version != c.Version || before.Version >= keuangan.MaxAnnualMoney {
		finalError(w, 409, "Versi berubah; muat ulang rekomendasi")
		return
	}
	next := keuangan.Clone(before)
	if e := next.SetAnnualTarget(c.EndYear, c.Amount, c.Version, u.Email, c.Reason, now); e != nil {
		finalError(w, 400, "Target tidak valid; alasan manual/revisi wajib dan siklus harus aktif")
		return
	}
	next.Version++
	if store.ValidateFinalFinance(next, now) != nil {
		finalError(w, 503, "Target belum dapat diverifikasi")
		return
	}
	v, e := targetView(n, next, c.EndYear, now, true)
	if e != nil {
		finalError(w, 503, "Target belum dapat diverifikasi")
		return
	}
	e = s.data.commitFinance(r.Context(), before, next, keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: u.Email, Action: store.FinalActionTarget, Reason: c.Reason, Before: strconv.Itoa(c.EndYear)})
	if errors.Is(e, store.ErrConflict) || errors.Is(e, keuangan.ErrCentralConflict) {
		finalError(w, 409, "Data berubah; muat ulang rekomendasi")
		return
	}
	if e != nil {
		finalError(w, 503, "Penyimpanan belum terkonfirmasi; muat ulang sebelum mengulang")
		return
	}
	finalJSON(w, 200, v)
}

// Scoped target listing feeds the Pusat target table and per-Huria charts.
func (s FinalServer) pusatTargetList(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	var q struct {
		EndYear     int      `json:"endYear"`
		DistrictIDs []string `json:"districtIds"`
		ResortIDs   []string `json:"resortIds"`
		HuriaIDs    []string `json:"huriaIds"`
	}
	now := s.now()
	if finalExactBody(w, r, &q, []string{"endYear"}, []string{"districtIds", "resortIds", "huriaIds"}, 32<<10) != nil || q.EndYear < 1903 || q.EndYear > keuangan.CycleEndYear(now)+1 {
		finalError(w, 400, "Siklus target tidak valid")
		return
	}
	scope := keuangan.CentralQuery{DistrictIDs: q.DistrictIDs, ResortIDs: q.ResortIDs, HuriaIDs: q.HuriaIDs}
	if !validCentralScope(scope) {
		finalError(w, 400, "Filter wilayah tidak valid")
		return
	}
	src, ok := s.centralSources(w, r, scope)
	if !ok {
		return
	}
	rows := []finalTargetView{}
	for _, x := range src {
		o := x.Owner
		n := finalReportingHuria{ID: o.ID, Name: o.Name, DistrictID: o.DistrictID, DistrictName: o.DistrictName, ResortID: o.ResortID, ResortName: o.ResortName}
		v, e := targetView(n, x.Finance, q.EndYear, now, false)
		if e != nil {
			finalError(w, 503, "Target belum dapat diverifikasi")
			return
		}
		rows = append(rows, v)
	}
	total, e := keuangan.CentralTargetSummary(src, q.EndYear, now)
	if e != nil {
		finalError(w, 503, "Ringkasan target belum dapat diverifikasi")
		return
	}
	finalJSON(w, 200, struct {
		Today   string                       `json:"today"`
		Summary keuangan.CentralTargetTotals `json:"summary"`
		Rows    []finalTargetView            `json:"rows"`
	}{keuangan.Day(now), total, rows})
}
