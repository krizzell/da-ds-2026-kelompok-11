package keuanganhttp

import (
	"errors"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
)

func (s FinalServer) registerHuriaHistoryExports(m *http.ServeMux) {
	m.HandleFunc("GET "+finalHuriaBase+"/history", s.auth(finalRoleHuria, s.getHuriaHistory))
	m.HandleFunc("GET "+finalHuriaBase+"/history/version", s.auth(finalRoleHuria, s.getHuriaHistoryVersion))
	m.HandleFunc("POST "+finalHuriaBase+"/export/csv", s.auth(finalRoleHuria, s.huriaExport("csv")))
	m.HandleFunc("POST "+finalHuriaBase+"/export/xlsx", s.auth(finalRoleHuria, s.huriaExport("xlsx")))
}
func finalPositiveInt(s string) (int64, bool) {
	n, e := strconv.ParseInt(s, 10, 64)
	return n, e == nil && n > 0 && n <= keuangan.MaxAnnualMoney && strconv.FormatInt(n, 10) == s
}
func finalExpectedVersion(r *http.Request) (int64, bool) {
	vals := r.Header.Values("X-HKBP-Expected-Version")
	if len(vals) == 0 {
		return 0, true
	}
	if len(vals) != 1 {
		return 0, false
	}
	return finalPositiveInt(vals[0])
}
func finalReadError(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, store.ErrConflict):
		finalError(w, 409, "Versi data sudah berubah; muat ulang")
	case errors.Is(e, store.ErrHistoryRange):
		finalError(w, 400, "Versi atau halaman di luar jendela histori")
	default:
		finalError(w, 503, "Histori keuangan belum tersedia")
	}
}
func finalHistoryQuery(raw string, keys ...string) (url.Values, bool) {
	q, e := url.ParseQuery(raw)
	if e != nil {
		return nil, false
	}
	for k, vs := range q {
		allowed := false
		for _, a := range keys {
			if a == k {
				allowed = true
				break
			}
		}
		if !allowed || len(vs) != 1 || vs[0] == "" {
			return nil, false
		}
	}
	return q, true
}

type finalHuriaHistoryEvent struct {
	Version   int64  `json:"version"`
	Action    string `json:"action"`
	At        string `json:"at,omitempty"`
	Source    string `json:"source,omitempty"`
	Reference string `json:"reference,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

func finalHistoryMonth(v string) bool {
	t, e := time.Parse("2006-01", v)
	return e == nil && t.Format("2006-01") == v
}
func finalLocalReference(v string) string {
	parts := strings.Fields(v)
	if len(parts) > 4 {
		return ""
	}
	for _, p := range parts {
		if p == keuangan.Income || p == keuangan.Expense || finalHuriaWeek(p) || finalHistoryMonth(p) || finalHuriaID(p) {
			continue
		}
		return ""
	}
	return strings.Join(parts, " ")
}

// Explicit allow-list. Central target events reveal no actor, reason, date,
// basis or target. Approval/reopen show only the reporting status transition,
// never internal decisions/refs. Local reasons belong to the session account.
func finalHistoryEvent(v store.FinalHistoryEvent, email string) finalHuriaHistoryEvent {
	o := finalHuriaHistoryEvent{Version: v.Version, Action: "PERUBAHAN_INTERNAL"}
	c := v.Change
	at := ""
	if t, e := time.Parse(time.RFC3339Nano, c.At); e == nil {
		at = t.UTC().Format(time.RFC3339Nano)
	}
	switch c.Action {
	case store.FinalActionApprove, store.FinalActionReopen:
		o.Action = "PENERIMAAN_DITERIMA"
		if c.Action == store.FinalActionReopen {
			o.Action = "PENERIMAAN_DIBUKA_KEMBALI"
		}
		o.Source = "PUSAT_HKBP"
		o.At = at
		if finalHistoryMonth(c.Before) {
			o.Reference = c.Before
		}
	case "s4-demo-import":
		o.Action = "IMPORT_DEMO_S4"
		o.Source = "SISTEM_DEMO"
		o.At = at
	case "category", "rename", "disable", "reactivate", "facility-toggle", "facility-category", "report", "cancel-report", "plan", "cancel-plan", "close", "reopen":
		o.Action = c.Action
		o.At = at
		o.Source = "SISTEM"
		if c.Actor == email {
			o.Reference = finalLocalReference(c.Before)
			o.Source = "HURIA"
			o.Reason = c.Reason
		}
	}
	return o
}
func (s FinalServer) getHuriaHistory(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	q, ok := finalHistoryQuery(r.URL.RawQuery, "limit", "beforeVersion")
	expected, evOK := finalExpectedVersion(r)
	if !ok || !evOK {
		finalError(w, 400, "Parameter histori tidak valid")
		return
	}
	limit := 50
	before := int64(0)
	if q.Has("limit") {
		n, ok := finalPositiveInt(q.Get("limit"))
		if !ok || n > store.FinalHistoryPageSize {
			finalError(w, 400, "Limit histori harus 1-100")
			return
		}
		limit = int(n)
	}
	if q.Has("beforeVersion") {
		n, ok := finalPositiveInt(q.Get("beforeVersion"))
		if !ok {
			finalError(w, 400, "Cursor versi tidak valid")
			return
		}
		before = n
	}
	p, e := s.data.historyPage(r.Context(), u.HuriaID, expected, before, limit)
	if e != nil {
		finalReadError(w, e)
		return
	}
	if p.Version < 1 || p.Version > keuangan.MaxAnnualMoney || p.OldestVersion < 1 || p.OldestVersion > p.Version {
		finalReadError(w, errors.New("bad page"))
		return
	}
	events := make([]finalHuriaHistoryEvent, 0, len(p.Events))
	for _, v := range p.Events {
		events = append(events, finalHistoryEvent(v, u.Email))
	}
	finalJSON(w, 200, struct {
		ID                   string                   `json:"id"`
		Version              int64                    `json:"version"`
		OldestVersion        int64                    `json:"oldestVersion"`
		OlderHistoryRetained bool                     `json:"olderHistoryRetained"`
		NextBeforeVersion    *int64                   `json:"nextBeforeVersion"`
		Events               []finalHuriaHistoryEvent `json:"events"`
	}{u.HuriaID, p.Version, p.OldestVersion, p.OldestVersion > 1, p.NextBeforeVersion, events})
}
func (s FinalServer) getHuriaHistoryVersion(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	q, ok := finalHistoryQuery(r.URL.RawQuery, "version")
	if !ok || !q.Has("version") {
		finalError(w, 400, "Versi histori wajib diisi")
		return
	}
	version, vOK := finalPositiveInt(q.Get("version"))
	expected, evOK := finalExpectedVersion(r)
	if !vOK || !evOK {
		finalError(w, 400, "Versi histori tidak valid")
		return
	}
	f, current, e := s.data.historyVersion(r.Context(), u.HuriaID, expected, version)
	if e != nil {
		finalReadError(w, e)
		return
	}
	if f.ID != u.HuriaID || !f.IsFinal() || f.Version != version || current < version || current > keuangan.MaxAnnualMoney {
		finalReadError(w, errors.New("bad snapshot"))
		return
	}
	// Reuse the explicit local projection, not the mutable command response.
	// Cash is recorded as of the version (not a historical bank balance).
	view := finalHuriaView(f, s.now(), false, false)
	finalJSON(w, 200, struct {
		ID              string            `json:"id"`
		Version         int64             `json:"version"`
		SnapshotVersion int64             `json:"snapshotVersion"`
		ReadOnly        bool              `json:"readOnly"`
		Finance         finalHuriaFinance `json:"finance"`
		Balance         keuangan.Balance  `json:"balance"`
	}{f.ID, current, f.Version, true, view.Finance, view.Balance})
}
func (s FinalServer) huriaExport(format string) func(http.ResponseWriter, *http.Request, FinalIdentity, string) {
	return func(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
		q, e := decodeFinalDataset(w, r)
		if e != nil {
			finalError(w, 400, e.Error())
			return
		}
		expected, ok := finalExpectedVersion(r)
		if !ok {
			finalError(w, 400, "Versi ekspor tidak valid")
			return
		}
		f, ok := s.ownHuriaFinance(w, r, u)
		if !ok {
			return
		}
		if expected != 0 && expected != f.Version {
			finalError(w, 409, "Versi data sudah berubah; muat ulang")
			return
		}
		now := s.now()
		d, e := f.DatasetFinal(q, now)
		if e != nil {
			finalError(w, 400, e.Error())
			return
		}
		var payload []byte
		contentType := "text/csv; charset=utf-8"
		if format == "xlsx" {
			contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
			payload, e = keuangan.FinalDatasetXLSX(f.ID, f.Version, keuangan.Day(now), d)
		} else {
			payload, e = keuangan.FinalDatasetCSV(f.ID, f.Version, d)
		}
		if e != nil || r.Context().Err() != nil {
			finalError(w, 503, "Ekspor belum tersedia")
			return
		}
		// Filename uses only a validated identifier and dates, never names or
		// arbitrary user input. No file is written to server storage.
		id := f.ID
		if !finalHuriaID(id) {
			id = "HURIA"
		}
		filename := "HKBP_" + id + "_" + q.Mode + "_" + q.From + "_" + q.To + "_v" + strconv.FormatInt(f.Version, 10) + "." + format
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
		w.Header().Set("X-HKBP-Finance-Version", strconv.FormatInt(f.Version, 10))
		w.Header().Set("X-HKBP-Dataset-Day", keuangan.Day(now))
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		w.WriteHeader(200)
		_, _ = w.Write(payload)
	}
}
