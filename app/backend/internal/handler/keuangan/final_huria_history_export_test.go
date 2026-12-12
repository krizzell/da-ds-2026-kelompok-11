package keuanganhttp

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
)

func (f *finalFakeAPI) historyPage(_ context.Context, hid string, expected, before int64, limit int) (store.FinalHistoryPage, error) {
	f.financeMu.Lock()
	defer f.financeMu.Unlock()
	if f.historyError != nil {
		return store.FinalHistoryPage{}, f.historyError
	}
	current, ok := f.finances[hid]
	if !ok {
		return store.FinalHistoryPage{}, errFinalNotFound
	}
	if expected != 0 && expected != current.Version {
		return store.FinalHistoryPage{}, store.ErrConflict
	}
	oldest := int64(1)
	if current.Version > store.FinalHistoryWindow+1 {
		oldest = current.Version - store.FinalHistoryWindow
	}
	if before == 0 {
		before = current.Version + 1
	}
	if before < oldest+1 || before > current.Version+1 || limit < 1 || limit > 100 {
		return store.FinalHistoryPage{}, store.ErrHistoryRange
	}
	p := store.FinalHistoryPage{Version: current.Version, OldestVersion: oldest, Events: []store.FinalHistoryEvent{}}
	for i := len(f.events[hid]) - 1; i >= 0; i-- {
		event := f.events[hid][i]
		if event.Version >= before || event.Version <= oldest {
			continue
		}
		if len(p.Events) == limit {
			next := p.Events[len(p.Events)-1].Version
			p.NextBeforeVersion = &next
			break
		}
		p.Events = append(p.Events, event)
	}
	return p, nil
}
func (f *finalFakeAPI) historyVersion(_ context.Context, hid string, expected, version int64) (keuangan.Finance, int64, error) {
	f.financeMu.Lock()
	defer f.financeMu.Unlock()
	if f.historyError != nil {
		return keuangan.Finance{}, 0, f.historyError
	}
	current, ok := f.finances[hid]
	if !ok {
		return keuangan.Finance{}, 0, errFinalNotFound
	}
	if expected != 0 && expected != current.Version {
		return keuangan.Finance{}, 0, store.ErrConflict
	}
	if version == current.Version {
		return keuangan.Clone(current), current.Version, nil
	}
	old, ok := f.historic[hid][version]
	if !ok {
		return keuangan.Finance{}, 0, store.ErrHistoryRange
	}
	return keuangan.Clone(old), current.Version, nil
}
func finalVersionRequest(h http.Handler, method, path, body, token, version string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Content-Type", "application/json")
	if version != "" {
		r.Header.Set("X-HKBP-Expected-Version", version)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func checkVersionResponse(t *testing.T, h http.Handler, method, path, body, token, version string, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := finalVersionRequest(h, method, path, body, token, version)
	if w.Code != status {
		t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}

type finalHistoryResult struct {
	ID                string                   `json:"id"`
	Version           int64                    `json:"version"`
	OldestVersion     int64                    `json:"oldestVersion"`
	NextBeforeVersion *int64                   `json:"nextBeforeVersion"`
	Events            []finalHuriaHistoryEvent `json:"events"`
}
type finalHistorySnapshotResult struct {
	ID              string            `json:"id"`
	Version         int64             `json:"version"`
	SnapshotVersion int64             `json:"snapshotVersion"`
	ReadOnly        bool              `json:"readOnly"`
	Finance         finalHuriaFinance `json:"finance"`
	Balance         keuangan.Balance  `json:"balance"`
}

func readHistoryFixture(t *testing.T, h http.Handler, token, path, expected string) finalHistoryResult {
	t.Helper()
	w := checkVersionResponse(t, h, "GET", finalHuriaBase+path, "", token, expected, 200)
	var v finalHistoryResult
	if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	checkReadPrivate(t, w.Body.String())
	return v
}
func readSnapshotFixture(t *testing.T, h http.Handler, token, path, expected string) finalHistorySnapshotResult {
	t.Helper()
	w := checkVersionResponse(t, h, "GET", finalHuriaBase+path, "", token, expected, 200)
	var v finalHistorySnapshotResult
	if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	checkReadPrivate(t, w.Body.String())
	return v
}
func TestFinalHuriaHistoryOwnerAndVersions(t *testing.T) {
	f, _, _, h, a, b, p := newHuriaFixture(t)
	initial := readHistoryFixture(t, h, a, "/history", "")
	if initial.ID != "H1" || initial.Version != 1 || initial.OldestVersion != 1 || len(initial.Events) != 0 || initial.NextBeforeVersion != nil {
		t.Fatal(initial)
	}
	v := huriaOK(t, h, a, "report", 1, huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 10000000, Checked: true})))
	v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows(keuangan.Input{ID: "I-1A", Amount: 20000000, Checked: true})))
	before := huriaRead(t, h, a)
	commits := f.financeCommits
	pg := readHistoryFixture(t, h, a, "/history?limit=1", "3")
	if pg.Version != 3 || len(pg.Events) != 1 || pg.Events[0].Version != 3 || pg.Events[0].Action != "report" || pg.Events[0].Source != "HURIA" || pg.NextBeforeVersion == nil || *pg.NextBeforeVersion != 3 {
		t.Fatal(pg)
	}
	pg = readHistoryFixture(t, h, a, "/history?limit=1&beforeVersion=3", "3")
	if len(pg.Events) != 1 || pg.Events[0].Version != 2 || pg.NextBeforeVersion != nil {
		t.Fatal(pg)
	}
	old := readSnapshotFixture(t, h, a, "/history/version?version=2", "3")
	if old.ID != "H1" || old.Version != 3 || old.SnapshotVersion != 2 || !old.ReadOnly || old.Balance.Cash != 4800000 || len(old.Finance.Reports) != 1 {
		t.Fatal(old)
	}
	other := readHistoryFixture(t, h, b, "/history", "")
	if other.ID != "H2" || other.Version != 1 || len(other.Events) != 0 {
		t.Fatal(other)
	}
	initialOther := readSnapshotFixture(t, h, b, "/history/version?version=1", "")
	if initialOther.ID != "H2" || initialOther.Balance.Cash != 700000 || len(initialOther.Finance.Reports) != 0 {
		t.Fatal(initialOther)
	}
	for _, path := range []string{"/history", "/history/version?version=1"} {
		checkVersionResponse(t, h, "GET", finalHuriaBase+path, "", p, "", 403)
		checkVersionResponse(t, h, "GET", finalHuriaBase+path, "", "", "", 401)
	}
	for _, path := range []string{"/history?limit=101", "/history?limit=0", "/history?limit=01", "/history?beforeVersion=999", "/history?huriaId=H2", "/history?limit=2&limit=3", "/history?limit=%ZZ", "/history/version", "/history/version?version=4", "/history/version?version=1&huriaId=H2", "/history/version?version=-1"} {
		checkVersionResponse(t, h, "GET", finalHuriaBase+path, "", a, "", 400)
	}
	checkVersionResponse(t, h, "GET", finalHuriaBase+"/history", "", a, "2", 409)
	checkVersionResponse(t, h, "GET", finalHuriaBase+"/history/version?version=1", "", a, "2", 409)
	checkVersionResponse(t, h, "GET", finalHuriaBase+"/history/version?version=2", "", b, "", 400)
	f.historyError = errors.New("SECRET-DRIVER-DETAIL")
	w := checkVersionResponse(t, h, "GET", finalHuriaBase+"/history", "", a, "", 503)
	if strings.Contains(w.Body.String(), "SECRET") {
		t.Fatal("driver leak")
	}
	f.historyError = nil
	if !reflect.DeepEqual(before, huriaRead(t, h, a)) || f.financeCommits != commits {
		t.Fatal("history wrote state")
	}
}
func TestFinalHuriaHistoryProjection(t *testing.T) {
	a := keuangan.Audit{At: "2026-12-11T01:00:00Z", Actor: "private-center@test.invalid", Action: store.FinalActionApprove, Before: "2023-01", Reason: "PRIVATE-REASON"}
	for _, action := range []string{store.FinalActionApprove, store.FinalActionReopen, store.FinalActionTarget, "unknown-internal"} {
		a.Action = action
		v := finalHistoryEvent(store.FinalHistoryEvent{Version: 7, Change: a}, "a@test.invalid")
		raw, _ := json.Marshal(v)
		if strings.Contains(string(raw), "private-center") || strings.Contains(string(raw), "PRIVATE-REASON") || strings.Contains(string(raw), "central-") {
			t.Fatal(string(raw))
		}
		if action == store.FinalActionTarget || action == "unknown-internal" {
			if v.Action != "PERUBAHAN_INTERNAL" || v.At != "" || v.Reference != "" || v.Source != "" {
				t.Fatal(v)
			}
		} else if v.Source != "PUSAT_HKBP" || v.Reference != "2023-01" || v.At == "" {
			t.Fatal(v)
		}
	}
	a.Action = "cancel-report"
	a.Actor = "a@test.invalid"
	a.Reason = "koreksi"
	a.Before = "PEMASUKAN 2023-01-01"
	v := finalHistoryEvent(store.FinalHistoryEvent{Version: 8, Change: a}, a.Actor)
	if v.Source != "HURIA" || v.Reason != "koreksi" || v.Reference != a.Before {
		t.Fatal(v)
	}
}
func checkExportCSV(t *testing.T, w *httptest.ResponseRecorder, d huriaDatasetResult) {
	t.Helper()
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/csv") || !strings.Contains(w.Header().Get("Content-Disposition"), ".csv") || w.Header().Get("X-HKBP-Finance-Version") != strconv.FormatInt(d.Version, 10) || w.Header().Get("X-HKBP-Dataset-Day") != d.Today || w.Header().Get("Content-Length") != strconv.Itoa(w.Body.Len()) {
		t.Fatal(w.Header())
	}
	rows, e := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(w.Body.Bytes(), []byte("\xef\xbb\xbf")))).ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	if len(rows) != 1+len(d.Dataset.Series)*len(d.Dataset.Periods) {
		t.Fatal("row count", len(rows))
	}
	i := 1
	for _, s := range d.Dataset.Series {
		for _, p := range s.Points {
			want := ""
			if p.Value != nil {
				want = strconv.FormatInt(*p.Value, 10)
			}
			r := rows[i]
			if r[0] != d.ID || r[1] != strconv.FormatInt(d.Version, 10) || r[7] != p.Period || r[8] != s.Category.ID || r[13] != want || r[14] != strconv.Itoa(p.ExpectedCells) || r[15] != strconv.Itoa(p.ObservedCells) {
				t.Fatal("CSV mismatch", r, p)
			}
			i++
		}
	}
}

type httpExportCell struct {
	Value   string  `xml:"v"`
	Text    string  `xml:"is>t"`
	Formula *string `xml:"f"`
}

func checkExportXLSX(t *testing.T, w *httptest.ResponseRecorder, d huriaDatasetResult) {
	t.Helper()
	if w.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" || !strings.Contains(w.Header().Get("Content-Disposition"), ".xlsx") || w.Header().Get("X-HKBP-Finance-Version") != strconv.FormatInt(d.Version, 10) || w.Header().Get("X-HKBP-Dataset-Day") != d.Today {
		t.Fatal(w.Header())
	}
	z, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, file := range z.File {
		if file.Name != "xl/worksheets/sheet3.xml" {
			continue
		}
		found = true
		r, e := file.Open()
		if e != nil {
			t.Fatal(e)
		}
		raw, e := io.ReadAll(r)
		r.Close()
		if e != nil {
			t.Fatal(e)
		}
		var sh struct {
			Rows []struct {
				Cells []httpExportCell `xml:"c"`
			} `xml:"sheetData>row"`
		}
		if e = xml.Unmarshal(raw, &sh); e != nil {
			t.Fatal(e)
		}
		if len(sh.Rows) != 1+len(d.Dataset.Series)*len(d.Dataset.Periods) {
			t.Fatal("xlsx rows")
		}
		i := 1
		for _, s := range d.Dataset.Series {
			for _, p := range s.Points {
				cells := sh.Rows[i].Cells
				want := ""
				if p.Value != nil {
					want = strconv.FormatInt(*p.Value, 10)
				}
				if len(cells) != 20 || cells[0].Text != d.ID || cells[7].Text != p.Period || cells[8].Text != s.Category.ID || cells[13].Value+cells[13].Text != want || cells[13].Formula != nil {
					t.Fatal("xlsx mismatch")
				}
				i++
			}
		}
	}
	if !found {
		t.Fatal("missing data table")
	}
}
func TestFinalHuriaExportReconciliationAndPermissions(t *testing.T) {
	f, _, _, h, a, b, p := newHuriaFixture(t)
	_ = huriaOK(t, h, a, "report", 1, huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 10000000, Checked: true})))
	before := huriaRead(t, h, a)
	commits := f.financeCommits
	q := keuangan.FinalDatasetRequest{From: "2023-01-01", To: "2023-01-31", Mode: "week", Kind: keuangan.Income, Basis: "gross", CategoryIDs: []string{"I-IBADAH", "I-1A"}}
	body := readBody(t, q, false)
	data := huriaReadDataset(t, h, a, body)
	for _, format := range []string{"csv", "xlsx"} {
		path := finalHuriaBase + "/export/" + format
		checkVersionResponse(t, h, "POST", path, body, "", "", 401)
		checkVersionResponse(t, h, "POST", path, body, p, "", 403)
		checkVersionResponse(t, h, "POST", path+"?huriaId=H2", body, a, "", 400)
		checkVersionResponse(t, h, "POST", path, body, a, "1", 409)
		checkVersionResponse(t, h, "POST", path, body, a, "+2", 400)
		checkVersionResponse(t, h, "POST", path, strings.TrimSuffix(body, "}")+`,"owner":"H2"}`, a, "", 400)
		for _, tc := range []struct {
			token, body string
			v           huriaDatasetResult
		}{{a, body, data}, {b, body, huriaReadDataset(t, h, b, body)}, {a, strings.TrimSuffix(readBody(t, q, true), "}") + `,"categoryIds":[]}`, huriaReadDataset(t, h, a, strings.TrimSuffix(readBody(t, q, true), "}")+`,"categoryIds":[]}`)}} {
			w := checkVersionResponse(t, h, "POST", path, tc.body, tc.token, strconv.FormatInt(tc.v.Version, 10), 200)
			if format == "csv" {
				checkExportCSV(t, w, tc.v)
			} else {
				checkExportXLSX(t, w, tc.v)
			}
		}
	}
	if !reflect.DeepEqual(before, huriaRead(t, h, a)) || f.financeCommits != commits {
		t.Fatal("export committed")
	}
}
func TestFinalHuriaExportCORSAndDuplicateVersion(t *testing.T) {
	_, _, _, h, a, _, _ := newHuriaFixture(t)
	r := httptest.NewRequest("OPTIONS", finalHuriaBase+"/export/csv", nil)
	r.Header.Set("Origin", "http://localhost:5174")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 204 || !strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "X-HKBP-Expected-Version") || !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), "Content-Disposition") {
		t.Fatal(w.Header())
	}
	r = httptest.NewRequest("GET", finalHuriaBase+"/history", nil)
	r.Header.Set("Authorization", "Bearer "+a)
	r.Header.Add("X-HKBP-Expected-Version", "1")
	r.Header.Add("X-HKBP-Expected-Version", "1")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
