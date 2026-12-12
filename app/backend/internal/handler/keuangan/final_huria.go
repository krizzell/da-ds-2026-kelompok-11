package keuanganhttp

// S1B-2A: owner-scoped commands on the existing PG-003 aggregate. No client
// can choose an owner, actor, allocation, approval, target or revision ID.
import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
)

const finalHuriaBase = "/api/keuangan/huria"
const finalHuriaMaxBody = 256 << 10

// Keep this projection explicit. Do not serialize Finance, Head, revision
// refs, Pusat target/basis, approval digest, or audit documents.
type finalHuriaFinance struct {
	ID              string               `json:"id"`
	Version         int64                `json:"version"`
	Opening         int64                `json:"opening"`
	Start           string               `json:"start"`
	Categories      []keuangan.Category  `json:"categories"`
	Reports         []keuangan.Report    `json:"reports"`
	Plans           []keuangan.Plan      `json:"plans"`
	Closed          []string             `json:"closed"`
	FacilityPeriods []keuangan.WeekRange `json:"facilityPeriods"`
}
type finalHuriaResponse struct {
	Finance        finalHuriaFinance `json:"finance"`
	Balance        keuangan.Balance  `json:"balance"`
	Today          string            `json:"today"`
	CurrentWeek    string            `json:"currentWeek"`
	FacilityActive bool              `json:"facilityActive"`
	Ruleset        string            `json:"ruleset"`
	Preview        bool              `json:"preview"`
	Changed        bool              `json:"changed"`
}

func finalHuriaView(f keuangan.Finance, now time.Time, preview, changed bool) finalHuriaResponse {
	c := keuangan.Clone(f)
	sort.Slice(c.Categories, func(i, j int) bool { return c.Categories[i].ID < c.Categories[j].ID })
	sort.Slice(c.Reports, func(i, j int) bool { a, b := c.Reports[i], c.Reports[j]; return a.Week+"/"+a.Kind < b.Week+"/"+b.Kind })
	sort.Slice(c.Plans, func(i, j int) bool { a, b := c.Plans[i], c.Plans[j]; return a.Month+"/"+a.Kind < b.Month+"/"+b.Kind })
	sort.Strings(c.Closed)
	return finalHuriaResponse{
		Finance: finalHuriaFinance{ID: c.ID, Version: c.Version, Opening: c.Opening, Start: c.Start,
			Categories: c.Categories, Reports: c.Reports, Plans: c.Plans, Closed: c.Closed,
			FacilityPeriods: append([]keuangan.WeekRange{}, c.FacilityPeriods...)},
		Balance: c.Balance(), Today: keuangan.Day(now), CurrentWeek: keuangan.Sunday(now),
		FacilityActive: c.FacilityActive(keuangan.Sunday(now)), Ruleset: keuangan.FinalRuleset, Preview: preview, Changed: changed,
	}
}

// Register a positive allow-list: no catch-all action dispatch and no legacy
// fallback. A Pusat token cannot read or mutate the Huria namespace.
func (s FinalServer) registerHuriaCommands(m *http.ServeMux) {
	m.HandleFunc("GET "+finalHuriaBase+"/finance", s.auth(finalRoleHuria, s.getHuriaFinance))
	m.HandleFunc("GET "+finalHuriaBase+"/acceptance", s.auth(finalRoleHuria, s.getHuriaAcceptance))
	for _, action := range []string{"category", "facility-toggle", "facility-category", "reactivate", "rename", "disable", "preview-report", "report", "preview-plan", "plan", "cancel-report", "cancel-plan", "close", "reopen"} {
		m.HandleFunc("POST "+finalHuriaBase+"/commands/"+action, s.auth(finalRoleHuria, s.huriaCommand(action)))
	}
}
func (s FinalServer) ownHuriaFinance(w http.ResponseWriter, r *http.Request, u FinalIdentity) (keuangan.Finance, bool) {
	if u.Role != finalRoleHuria || u.HuriaID == "" {
		finalError(w, 403, "Akses ditolak")
		return keuangan.Finance{}, false
	}
	f, e := s.data.finance(r.Context(), u.HuriaID)
	if e != nil || f.ID != u.HuriaID || !f.IsFinal() || f.Version < 1 || f.Version > keuangan.MaxAnnualMoney {
		finalError(w, 503, "Data keuangan Huria belum tersedia")
		return keuangan.Finance{}, false
	}
	return f, true
}
func (s FinalServer) getHuriaFinance(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	if r.URL.RawQuery != "" {
		finalError(w, 400, "Parameter keuangan tidak didukung")
		return
	}
	f, ok := s.ownHuriaFinance(w, r, u)
	if !ok {
		return
	}
	finalJSON(w, 200, finalHuriaView(f, s.now(), false, false))
}
func (s FinalServer) getHuriaAcceptance(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	// URL.Query silently drops malformed query parts: parse strictly instead.
	q, e := url.ParseQuery(r.URL.RawQuery)
	if e != nil || len(q) != 1 || len(q["month"]) != 1 {
		finalError(w, 400, "Bulan pelaporan wajib diisi")
		return
	}
	month := q.Get("month")
	now := s.now()
	if len(month) != 7 || len(keuangan.Weeks(month)) == 0 || month > keuangan.Day(now)[:7] {
		finalError(w, 400, "Bulan pelaporan tidak valid")
		return
	}
	f, ok := s.ownHuriaFinance(w, r, u)
	if !ok {
		return
	}
	status, e := f.HuriaAcceptance(month, now)
	if e != nil {
		finalError(w, 503, "Status pelaporan belum tersedia")
		return
	}
	finalJSON(w, 200, struct {
		Version    int64                          `json:"version"`
		Acceptance keuangan.HuriaAcceptanceStatus `json:"acceptance"`
	}{f.Version, status})
}

// Strict JSON shape with mandatory version and explicit amount/checked per
// input row. Unknown fields, duplicate keys, null required values and trailing
// JSON are rejected. The client may use [] to record an explicit zero report;
// omitted/null rows are never treated as zero. Limits follow repository caps.
type finalHuriaInput struct {
	ID      string `json:"id"`
	Amount  *int64 `json:"amount"`
	Checked *bool  `json:"checked"`
}
type finalHuriaCommand struct {
	Version       int64                  `json:"version"`
	Week          string                 `json:"week"`
	Month         string                 `json:"month"`
	Kind          string                 `json:"kind"`
	Mode          string                 `json:"mode"`
	Name          string                 `json:"name"`
	ID            string                 `json:"id"`
	ParentID      string                 `json:"parentId"`
	Enabled       *bool                  `json:"enabled"`
	Rows          []finalHuriaInput      `json:"rows"`
	NewCategories []keuangan.NewCategory `json:"newCategories"`
	Reason        string                 `json:"reason"`
}

func finalHuriaKeys(action string) (required, optional []string) {
	switch action {
	case "category":
		return []string{"name", "kind"}, []string{"parentId", "week"}
	case "facility-category":
		return []string{"name"}, []string{"week"}
	case "facility-toggle":
		return []string{"enabled"}, []string{"week"}
	case "reactivate", "disable":
		return []string{"id"}, nil
	case "rename":
		return []string{"id", "name"}, nil
	case "preview-report", "report":
		return []string{"week", "kind", "mode", "rows"}, []string{"newCategories"}
	case "preview-plan", "plan":
		return []string{"month", "kind", "mode", "rows"}, nil
	case "cancel-report":
		return []string{"week", "kind", "reason"}, nil
	case "cancel-plan":
		return []string{"month", "kind", "reason"}, nil
	case "close":
		return []string{"month"}, nil
	case "reopen":
		return []string{"month", "reason"}, nil
	default:
		return nil, nil
	}
}

// Inspect the token stream without converting JSON numbers to float64.
func finalHuriaJSONValue(d *json.Decoder, depth int) error {
	if depth > 16 {
		return errors.New("JSON terlalu dalam")
	}
	tok, e := d.Token()
	if e != nil {
		return e
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			key, e := d.Token()
			if e != nil {
				return e
			}
			k, ok := key.(string)
			k = strings.ToLower(k)
			if !ok || seen[k] {
				return errors.New("Field JSON ganda")
			}
			seen[k] = true
			if e = finalHuriaJSONValue(d, depth+1); e != nil {
				return e
			}
		}
	case '[':
		for d.More() {
			if e = finalHuriaJSONValue(d, depth+1); e != nil {
				return e
			}
		}
	default:
		return errors.New("JSON tidak valid")
	}
	_, e = d.Token()
	return e
}
func decodeHuriaChange(w http.ResponseWriter, r *http.Request, action string) (keuangan.Change, error) {
	bad := errors.New("Input perintah Huria tidak valid")
	if r.URL.RawQuery != "" {
		return keuangan.Change{}, bad
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, finalHuriaMaxBody))
	if e != nil {
		return keuangan.Change{}, bad
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if finalHuriaJSONValue(d, 0) != nil {
		return keuangan.Change{}, bad
	}
	if _, e = d.Token(); e != io.EOF {
		return keuangan.Change{}, bad
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return keuangan.Change{}, bad
	}
	required, optional := finalHuriaKeys(action)
	if len(required) == 0 {
		return keuangan.Change{}, bad
	}
	allowed := map[string]bool{"version": true, "reason": true}
	for _, key := range append(required, optional...) {
		allowed[key] = true
	}
	for key, v := range fields {
		if !allowed[key] || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return keuangan.Change{}, bad
		}
	}
	for _, key := range append(required, "version") {
		if _, ok := fields[key]; !ok {
			return keuangan.Change{}, bad
		}
	}
	var in finalHuriaCommand
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || in.Version < 1 || in.Version > keuangan.MaxAnnualMoney || len(in.Rows) > 300 || len(in.NewCategories) > 20 || len(in.Reason) > 500 {
		return keuangan.Change{}, bad
	}
	if _, ok := fields["kind"]; ok && !keuangan.ValidKind(in.Kind) {
		return keuangan.Change{}, bad
	}
	if _, ok := fields["mode"]; ok && in.Mode != "create" && in.Mode != "update" {
		return keuangan.Change{}, bad
	}
	for _, k := range required {
		switch k {
		case "week":
			if !finalHuriaWeek(in.Week) {
				return keuangan.Change{}, bad
			}
		case "month":
			if len(in.Month) != 7 || len(keuangan.Weeks(in.Month)) == 0 {
				return keuangan.Change{}, bad
			}
		case "id":
			if !finalHuriaID(in.ID) {
				return keuangan.Change{}, bad
			}
		case "name":
			if !keuangan.ValidCategoryName(strings.TrimSpace(in.Name)) {
				return keuangan.Change{}, bad
			}
		case "reason":
			if strings.TrimSpace(in.Reason) == "" {
				return keuangan.Change{}, bad
			}
		}
	}
	if in.ParentID != "" && !finalHuriaID(in.ParentID) {
		return keuangan.Change{}, bad
	}
	if in.Week != "" {
		if !finalHuriaWeek(in.Week) {
			return keuangan.Change{}, bad
		}
	}
	c := keuangan.Change{Version: in.Version, Week: in.Week, Month: in.Month, Kind: in.Kind, Mode: in.Mode, Name: in.Name, ID: in.ID, ParentID: in.ParentID, Enabled: in.Enabled, Reason: strings.TrimSpace(in.Reason), NewCategories: in.NewCategories}
	for _, n := range in.NewCategories {
		if !finalHuriaID(n.ID) || !keuangan.ValidCategoryName(strings.TrimSpace(n.Name)) || (n.ParentID != "" && !finalHuriaID(n.ParentID)) {
			return keuangan.Change{}, bad
		}
	}
	for _, row := range in.Rows {
		if !finalHuriaID(row.ID) || row.Amount == nil || row.Checked == nil || *row.Amount < 0 || *row.Amount > keuangan.MaxMoney || (!*row.Checked && *row.Amount != 0) {
			return keuangan.Change{}, bad
		}
		c.Rows = append(c.Rows, keuangan.Input{ID: row.ID, Amount: *row.Amount, Checked: *row.Checked})
	}
	return c, nil
}
func finalHuriaWeek(week string) bool {
	t, e := keuangan.Date(week)
	return e == nil && keuangan.Day(t) == week && t.Weekday() == time.Sunday
}
func finalHuriaID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}
func newHuriaCategoryID() (string, error) {
	token, e := finalToken()
	if e != nil {
		return "", e
	}
	return "C-" + token[:32], nil
}
func (s FinalServer) huriaCommand(action string) func(http.ResponseWriter, *http.Request, FinalIdentity, string) {
	return func(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
		c, e := decodeHuriaChange(w, r, action)
		if e != nil {
			finalError(w, 400, e.Error())
			return
		}
		before, ok := s.ownHuriaFinance(w, r, u)
		if !ok {
			return
		}
		if c.Version != before.Version {
			finalError(w, 409, "Data sudah berubah; muat ulang sebelum menyimpan")
			return
		}
		if before.Version >= keuangan.MaxAnnualMoney || len(u.Email) > 200 {
			finalError(w, 409, "Batas versi atau identitas audit tercapai")
			return
		}
		now := s.now()
		next := keuangan.Clone(before)
		// Avoid exposing raw random generator errors; only known domain errors
		// (not storage or driver errors) are returned to the owner.
		randomFailed := false
		e = keuangan.ApplyChange(&next, c, action, now, func() (string, error) {
			id, e := newHuriaCategoryID()
			if e != nil {
				randomFailed = true
			}
			return id, e
		})
		if randomFailed {
			finalError(w, 500, "Gagal membuat ID kategori")
			return
		}
		if errors.Is(e, keuangan.ErrIncomeApproved) {
			finalError(w, 409, e.Error())
			return
		}
		if e != nil {
			finalError(w, 400, e.Error())
			return
		}
		// Validate the same state limits as storage before returning a preview.
		if e = store.ValidateFinalFinance(next, now); e != nil {
			finalError(w, 400, e.Error())
			return
		}
		preview := strings.HasPrefix(action, "preview-")
		changed := !reflect.DeepEqual(keuangan.Clone(before), keuangan.Clone(next))
		if preview || !changed {
			finalJSON(w, 200, finalHuriaView(next, now, preview, changed))
			return
		}
		next.Version++
		audit := keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: u.Email, Action: action, Reason: c.Reason,
			Before: strings.TrimSpace(strings.Join([]string{c.Kind, c.Week, c.Month, c.ID}, " "))}
		e = s.data.commitFinance(r.Context(), before, next, audit)
		if errors.Is(e, store.ErrConflict) {
			finalError(w, 409, "Data sudah berubah; muat ulang sebelum menyimpan")
			return
		}
		if e != nil {
			finalError(w, 503, "Penyimpanan belum terkonfirmasi; muat ulang sebelum mencoba lagi")
			return
		}
		finalJSON(w, 200, finalHuriaView(next, now, false, true))
	}
}
