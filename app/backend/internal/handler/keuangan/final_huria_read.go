package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
)

// Only owner-scoped read models. POST dataset is a query, never a mutation.
func (s FinalServer) registerHuriaReads(m *http.ServeMux) {
	m.HandleFunc("GET "+finalHuriaBase+"/dashboard", s.auth(finalRoleHuria, s.getHuriaDashboard))
	m.HandleFunc("POST "+finalHuriaBase+"/dataset", s.auth(finalRoleHuria, s.getHuriaDataset))
}
func (s FinalServer) getHuriaDashboard(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	q, e := url.ParseQuery(r.URL.RawQuery)
	if e != nil || len(q) != 1 || len(q["month"]) != 1 || len(q.Get("month")) != 7 {
		finalError(w, 400, "Bulan dashboard wajib diisi (YYYY-MM)")
		return
	}
	f, ok := s.ownHuriaFinance(w, r, u)
	if !ok {
		return
	}
	now := s.now()
	v, e := f.DashboardFinal(q.Get("month"), now)
	if e != nil {
		finalError(w, 400, e.Error())
		return
	}
	finalJSON(w, 200, struct {
		ID        string                  `json:"id"`
		Version   int64                   `json:"version"`
		Today     string                  `json:"today"`
		Dashboard keuangan.FinalDashboard `json:"dashboard"`
	}{f.ID, f.Version, keuangan.Day(now), v})
}

// Keep the dataset request exact: required date filters, no owner, nulls,
// duplicate keys or hidden parameters. Omitted categoryIds=all, []=none.
func decodeFinalDataset(w http.ResponseWriter, r *http.Request) (keuangan.FinalDatasetRequest, error) {
	var q keuangan.FinalDatasetRequest
	bad := errors.New("Filter dataset tidak valid")
	if r.URL.RawQuery != "" {
		return q, bad
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 32<<10))
	if e != nil {
		return q, bad
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if finalHuriaJSONValue(d, 0) != nil {
		return q, bad
	}
	if _, e = d.Token(); e != io.EOF {
		return q, bad
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return q, bad
	}
	for _, key := range []string{"from", "to", "mode", "kind", "basis"} {
		if _, ok := fields[key]; !ok {
			return q, bad
		}
	}
	for k, v := range fields {
		switch k {
		case "from", "to", "mode", "kind", "basis", "categoryIds":
		default:
			return q, bad
		}
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return q, bad
		}
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || len(q.CategoryIDs) > 300 {
		return q, bad
	}
	for _, id := range q.CategoryIDs {
		if !finalHuriaID(id) {
			return q, bad
		}
	}
	return q, nil
}
func (s FinalServer) getHuriaDataset(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	q, e := decodeFinalDataset(w, r)
	if e != nil {
		finalError(w, 400, e.Error())
		return
	}
	f, ok := s.ownHuriaFinance(w, r, u)
	if !ok {
		return
	}
	now := s.now()
	v, e := f.DatasetFinal(q, now)
	if e != nil {
		finalError(w, 400, e.Error())
		return
	}
	finalJSON(w, 200, struct {
		ID      string                `json:"id"`
		Version int64                 `json:"version"`
		Today   string                `json:"today"`
		Dataset keuangan.FinalDataset `json:"dataset"`
	}{f.ID, f.Version, keuangan.Day(now), v})
}
