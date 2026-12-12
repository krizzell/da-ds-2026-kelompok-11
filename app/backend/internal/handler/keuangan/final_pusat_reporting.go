package keuanganhttp

// S1B-3A: managed-only monthly reporting. Never serialize a Finance, Head,
// raw audit or local report. Domain CentralMonthReview is a central-only
// projection; its internal report digest has json:"-".
import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const finalPusatReportingBase = "/api/keuangan/pusat/reporting"
const finalReportingPageMax = 50

type finalReportingHuria struct {
	ID           string `json:"huriaId"`
	Name         string `json:"huriaName"`
	ResortID     string `json:"resortId"`
	ResortName   string `json:"resortName"`
	DistrictID   string `json:"districtId"`
	DistrictName string `json:"districtName"`
}

type finalReportingMonth struct {
	Month            string `json:"month"`
	Status           string `json:"status"`
	Expected         int    `json:"expected"`
	Reported         int    `json:"reported"`
	CalendarComplete bool   `json:"calendarComplete"`
	ReportedCentral  *int64 `json:"reportedCentral"`
	AcceptedCentral  *int64 `json:"acceptedCentral"`
	CanApprove       bool   `json:"canApprove"`
	CanReopen        bool   `json:"canReopen"`
	Version          int64  `json:"version"`
	Sequence         int64  `json:"sequence"`
	AcceptedAt       string `json:"acceptedAt,omitempty"`
	ReopenedAt       string `json:"reopenedAt,omitempty"`
}

func reportingMonth(r keuangan.CentralMonthReview) finalReportingMonth {
	return finalReportingMonth{Month: r.Month, Status: r.Status, Expected: r.Expected, Reported: r.Reported,
		CalendarComplete: r.CalendarComplete, ReportedCentral: r.ReportedCentral, AcceptedCentral: r.AcceptedCentral,
		CanApprove: r.CanApprove, CanReopen: r.Status == keuangan.CentralAccepted, Version: r.Version,
		Sequence: r.Sequence, AcceptedAt: r.AcceptedAt, ReopenedAt: r.ReopenedAt}
}

type finalReportingDecision struct {
	State        string `json:"state"`
	Sequence     int64  `json:"sequence"`
	AcceptedAt   string `json:"acceptedAt"`
	AcceptedBy   string `json:"acceptedBy"`
	ReopenedAt   string `json:"reopenedAt,omitempty"`
	ReopenedBy   string `json:"reopenedBy,omitempty"`
	ReopenReason string `json:"reopenReason,omitempty"`
}

type finalReportingDetail struct {
	Huria     finalReportingHuria         `json:"huria"`
	Today     string                      `json:"today"`
	Review    keuangan.CentralMonthReview `json:"review"`
	CanReopen bool                        `json:"canReopen"`
	Changed   bool                        `json:"changed"`
	Decision  *finalReportingDecision     `json:"decision"`
}

func reportingDetail(f keuangan.Finance, node finalReportingHuria, month string, now time.Time, changed bool) (finalReportingDetail, error) {
	r, e := f.ReviewCentralMonth(month, now)
	out := finalReportingDetail{Huria: node, Today: keuangan.Day(now), Review: r, CanReopen: r.Status == keuangan.CentralAccepted, Changed: changed}
	if e != nil {
		return out, e
	}
	for _, a := range f.Approvals {
		if a.Month == month {
			out.Decision = &finalReportingDecision{State: a.State, Sequence: a.Sequence, AcceptedAt: a.AcceptedAt, AcceptedBy: a.AcceptedBy, ReopenedAt: a.ReopenedAt, ReopenedBy: a.ReopenedBy, ReopenReason: a.ReopenReason}
		}
	}
	return out, nil
}

func (s FinalServer) registerPusatReporting(m *http.ServeMux) {
	m.HandleFunc("GET "+finalPusatReportingBase, s.auth(finalRolePusat, s.getPusatReporting))
	m.HandleFunc("GET "+finalPusatReportingBase+"/months", s.auth(finalRolePusat, s.getPusatReportingMonths))
	m.HandleFunc("GET "+finalPusatReportingBase+"/review", s.auth(finalRolePusat, s.getPusatReportingReview))
	m.HandleFunc("POST "+finalPusatReportingBase+"/approve", s.auth(finalRolePusat, s.pusatReportingCommand(false)))
	m.HandleFunc("POST "+finalPusatReportingBase+"/reopen", s.auth(finalRolePusat, s.pusatReportingCommand(true)))
}

// Always validate the managed directory before choosing an owner. No fallback
// to an arbitrary head or the full master. Future onboarding must publish a
// valid managed chain before it is visible here.
func (s FinalServer) reportingDirectory(w http.ResponseWriter, r *http.Request) ([]finalReportingHuria, bool) {
	d, e := s.data.directory(r.Context(), true)
	if e != nil || d.Scope != "managed" || finalValidateDirectory(d, true) != nil {
		finalError(w, 503, "Wilayah terkelola belum tersedia")
		return nil, false
	}
	ds, rs := map[string]finalDirectoryNode{}, map[string]finalDirectoryNode{}
	for _, n := range d.Districts {
		ds[n.ID] = n
	}
	for _, n := range d.Resorts {
		rs[n.ID] = n
	}
	out := make([]finalReportingHuria, 0, len(d.Huria))
	for _, h := range d.Huria {
		resort := rs[h.Parent]
		district := ds[resort.Parent]
		if !finalHuriaID(h.ID) {
			finalError(w, 503, "Identitas wilayah tidak valid")
			return nil, false
		}
		out = append(out, finalReportingHuria{h.ID, h.Name, resort.ID, resort.Name, district.ID, district.Name})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, true
}
func (s FinalServer) reportingFinance(w http.ResponseWriter, r *http.Request, id string) (keuangan.Finance, bool) {
	f, e := s.data.finance(r.Context(), id)
	if e != nil || f.ID != id || !f.IsFinal() || f.Version < 1 || f.Version > keuangan.MaxAnnualMoney {
		finalError(w, 503, "Data pelaporan belum tersedia")
		return keuangan.Finance{}, false
	}
	return f, true
}
func (s FinalServer) managedReportingFinance(w http.ResponseWriter, r *http.Request, id string) (finalReportingHuria, keuangan.Finance, bool) {
	nodes, ok := s.reportingDirectory(w, r)
	if !ok {
		return finalReportingHuria{}, keuangan.Finance{}, false
	}
	for _, n := range nodes {
		if n.ID == id {
			f, ok := s.reportingFinance(w, r, id)
			return n, f, ok
		}
	}
	finalError(w, 404, "Huria tidak tersedia dalam cakupan terkelola")
	return finalReportingHuria{}, keuangan.Finance{}, false
}
func reportingQuery(r *http.Request, required, optional []string) (url.Values, bool) {
	q, e := url.ParseQuery(r.URL.RawQuery)
	if e != nil {
		return nil, false
	}
	allowed := map[string]bool{}
	for _, k := range required {
		allowed[k] = true
		if len(q[k]) != 1 || q.Get(k) == "" {
			return nil, false
		}
	}
	for _, k := range optional {
		allowed[k] = true
	}
	for k, v := range q {
		if !allowed[k] || len(v) != 1 || v[0] == "" {
			return nil, false
		}
	}
	return q, true
}
func reportingValidMonth(m string, now time.Time) bool {
	t, e := time.ParseInLocation("2006-01", m, keuangan.WIB)
	return e == nil && t.Year() > 0 && t.Format("2006-01") == m && m <= keuangan.Day(now)[:7]
}

// Pagination only: no cross-Huria monetary total is returned here.
// Each row carries its own aggregate version; no cross-Huria transactional
// snapshot is claimed. Further analytics are a separate S1B-3B concern.
type finalReportingListRow struct {
	Huria  finalReportingHuria `json:"huria"`
	Report finalReportingMonth `json:"report"`
}
type finalReportingList struct {
	Month            string                  `json:"month"`
	Today            string                  `json:"today"`
	TotalManaged     int                     `json:"totalManaged"`
	NextAfterHuriaID string                  `json:"nextAfterHuriaId,omitempty"`
	Rows             []finalReportingListRow `json:"rows"`
}

func (s FinalServer) getPusatReporting(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q, ok := reportingQuery(r, []string{"month"}, []string{"afterHuriaId", "limit"})
	now := s.now()
	if !ok || !reportingValidMonth(q.Get("month"), now) {
		finalError(w, 400, "Filter pelaporan tidak valid")
		return
	}
	limit := finalReportingPageMax
	if raw := q.Get("limit"); raw != "" {
		var e error
		limit, e = strconv.Atoi(raw)
		if e != nil || strconv.Itoa(limit) != raw || limit < 1 || limit > finalReportingPageMax {
			finalError(w, 400, "Limit pelaporan tidak valid")
			return
		}
	}
	after := q.Get("afterHuriaId")
	if after != "" && !finalHuriaID(after) {
		finalError(w, 400, "Cursor pelaporan tidak valid")
		return
	}
	nodes, ok := s.reportingDirectory(w, r)
	if !ok {
		return
	}
	out := finalReportingList{Month: q.Get("month"), Today: keuangan.Day(now), TotalManaged: len(nodes), Rows: []finalReportingListRow{}}
	for _, n := range nodes {
		if n.ID <= after {
			continue
		}
		if len(out.Rows) == limit {
			out.NextAfterHuriaID = out.Rows[len(out.Rows)-1].Huria.ID
			break
		}
		f, ok := s.reportingFinance(w, r, n.ID)
		if !ok {
			return
		}
		v, e := f.ReviewCentralMonth(out.Month, now)
		if e != nil {
			finalError(w, 503, "Data pelaporan belum dapat diverifikasi")
			return
		}
		out.Rows = append(out.Rows, finalReportingListRow{n, reportingMonth(v)})
	}
	finalJSON(w, 200, out)
}
func (s FinalServer) getPusatReportingMonths(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q, ok := reportingQuery(r, []string{"huriaId", "year"}, nil)
	now := s.now()
	y, e := strconv.Atoi(q.Get("year"))
	if !ok || !finalHuriaID(q.Get("huriaId")) || len(q.Get("year")) != 4 || e != nil || y < 1 || y > now.In(keuangan.WIB).Year() || q.Get("year") != strconv.Itoa(y) {
		finalError(w, 400, "Filter histori bulan tidak valid")
		return
	}
	node, f, ok := s.managedReportingFinance(w, r, q.Get("huriaId"))
	if !ok {
		return
	}
	out := struct {
		Huria   finalReportingHuria   `json:"huria"`
		Year    int                   `json:"year"`
		Today   string                `json:"today"`
		Version int64                 `json:"version"`
		Months  []finalReportingMonth `json:"months"`
	}{node, y, keuangan.Day(now), f.Version, []finalReportingMonth{}}
	for m := 1; m <= 12; m++ {
		month := time.Date(y, time.Month(m), 1, 0, 0, 0, 0, keuangan.WIB).Format("2006-01")
		if month > out.Today[:7] {
			break
		}
		v, e := f.ReviewCentralMonth(month, now)
		if e != nil {
			finalError(w, 503, "Histori pelaporan belum dapat diverifikasi")
			return
		}
		out.Months = append(out.Months, reportingMonth(v))
	}
	finalJSON(w, 200, out)
}
func (s FinalServer) getPusatReportingReview(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q, ok := reportingQuery(r, []string{"huriaId", "month"}, nil)
	now := s.now()
	if !ok || !finalHuriaID(q.Get("huriaId")) || !reportingValidMonth(q.Get("month"), now) {
		finalError(w, 400, "Filter review tidak valid")
		return
	}
	node, f, ok := s.managedReportingFinance(w, r, q.Get("huriaId"))
	if !ok {
		return
	}
	out, e := reportingDetail(f, node, q.Get("month"), now, false)
	if e != nil {
		finalError(w, 503, "Review pelaporan belum dapat diverifikasi")
		return
	}
	finalJSON(w, 200, out)
}

type finalReportingCommand struct {
	HuriaID     string `json:"huriaId"`
	Month       string `json:"month"`
	Version     int64  `json:"version"`
	ReviewToken string `json:"reviewToken"`
	Reason      string `json:"reason"`
}

func decodeReportingCommand(w http.ResponseWriter, r *http.Request, reopen bool, now time.Time) (finalReportingCommand, error) {
	var c finalReportingCommand
	bad := errors.New("Input keputusan pelaporan tidak valid")
	if r.URL.RawQuery != "" {
		return c, bad
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	if e != nil {
		return c, bad
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if finalHuriaJSONValue(d, 0) != nil {
		return c, bad
	}
	if _, e = d.Token(); e != io.EOF {
		return c, bad
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 4 {
		return c, bad
	}
	decisionField := "reviewToken"
	if reopen {
		decisionField = "reason"
	}
	for _, k := range []string{"huriaId", "month", "version", decisionField} {
		v, ok := fields[k]
		if !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return c, bad
		}
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || !finalHuriaID(c.HuriaID) || !reportingValidMonth(c.Month, now) || c.Version < 1 || c.Version > keuangan.MaxAnnualMoney {
		return c, bad
	}
	if reopen {
		c.Reason = strings.TrimSpace(c.Reason)
		if c.Reason == "" || len(c.Reason) > 500 {
			return c, bad
		}
	} else {
		if len(c.ReviewToken) != 64 || strings.ToLower(c.ReviewToken) != c.ReviewToken {
			return c, bad
		}
		if _, e = hex.DecodeString(c.ReviewToken); e != nil {
			return c, bad
		}
	}
	return c, nil
}
func (s FinalServer) pusatReportingCommand(reopen bool) func(http.ResponseWriter, *http.Request, FinalIdentity, string) {
	return func(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
		now := s.now()
		c, e := decodeReportingCommand(w, r, reopen, now)
		if e != nil {
			finalError(w, 400, e.Error())
			return
		}
		if u.Role != finalRolePusat || len(u.Email) > 200 {
			finalError(w, 403, "Akses ditolak")
			return
		}
		node, before, ok := s.managedReportingFinance(w, r, c.HuriaID)
		if !ok {
			return
		}
		// Fail closed on corruption before returning domain validation messages.
		review, e := before.ReviewCentralMonth(c.Month, now)
		if e != nil {
			finalError(w, 503, "Review pelaporan belum dapat diverifikasi")
			return
		}
		next := keuangan.Clone(before)
		changed := true
		action := store.FinalActionApprove
		if reopen {
			action = store.FinalActionReopen
			if c.Version != before.Version || review.Status != keuangan.CentralAccepted {
				finalError(w, 409, "Data berubah atau bulan belum diterima; muat ulang")
				return
			}
			e = next.ReopenCentralMonth(c.Month, c.Version, u.Email, c.Reason, now)
		} else {
			if review.Status != keuangan.CentralAccepted && (!review.CanApprove || c.Version != before.Version || c.ReviewToken != review.ReviewToken) {
				finalError(w, 409, "Bulan belum siap atau review berubah; periksa ulang")
				return
			}
			changed, e = next.ApproveCentralMonth(c.Month, c.Version, c.ReviewToken, u.Email, now)
		}
		if errors.Is(e, keuangan.ErrCentralConflict) {
			finalError(w, 409, "Review berubah; muat dan periksa ulang")
			return
		}
		if e != nil {
			finalError(w, 409, "Keputusan tidak dapat diterapkan; periksa ulang")
			return
		}
		if changed {
			if before.Version >= keuangan.MaxAnnualMoney {
				finalError(w, 409, "Batas versi tercapai")
				return
			}
			next.Version++
			if store.ValidateFinalFinance(next, now) != nil {
				finalError(w, 503, "Keputusan belum dapat diverifikasi")
				return
			}
		}
		out, e := reportingDetail(next, node, c.Month, now, changed)
		if e != nil {
			finalError(w, 503, "Keputusan belum dapat diverifikasi")
			return
		}
		if changed {
			audit := keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: u.Email, Action: action, Reason: c.Reason, Before: c.Month}
			e = s.data.commitFinance(r.Context(), before, next, audit)
			if errors.Is(e, store.ErrConflict) || errors.Is(e, keuangan.ErrCentralConflict) {
				finalError(w, 409, "Data sudah berubah; muat dan periksa ulang")
				return
			}
			if e != nil {
				finalError(w, 503, "Penyimpanan belum terkonfirmasi; muat ulang sebelum mencoba lagi")
				return
			}
		}
		finalJSON(w, 200, out)
	}
}
