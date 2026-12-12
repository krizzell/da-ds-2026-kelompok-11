package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pusatDatasetFixture(t *testing.T, h http.Handler, p string, body string) keuangan.CentralDataset {
	t.Helper()
	raw := huriaCheck(t, h, "POST", finalPusatBase+"/dataset", body, p, 200)
	pusatNoPrivate(t, raw)
	var d keuangan.CentralDataset
	if e := json.Unmarshal([]byte(raw), &d); e != nil || len(d.SnapshotToken) != 64 {
		t.Fatal("dataset shape", e)
	}
	return d
}
func TestFinalPusatReadRoutesAndScope(t *testing.T) {
	f, _, _, h, a, _, p := newHuriaFixture(t)
	q := `{"from":"2023-01-01","to":"2023-01-31","mode":"month"}`
	for _, path := range []string{"/dataset", "/export/csv", "/export/xlsx", "/dashboard", "/target/list", "/target/set"} {
		huriaCheck(t, h, "POST", finalPusatBase+path, q, "", 401)
		huriaCheck(t, h, "POST", finalPusatBase+path, q, a, 403)
	}
	for _, body := range []string{`{"from":"2023-01-01","to":"2023-01-31","mode":"month","basis":"gross"}`, `{"from":"2023-01-01","to":"2023-01-31","mode":"month","huriaIds":["H3"]}`, `{"from":"2023-01-01","to":"2023-01-31","mode":"month","districtIds":["D2"]}`, `{"from":"2023-01-01","to":"2023-01-31","mode":"month","huriaIds":null}`, `{"from":"2023-01-01","to":"2023-01-31","mode":"month","mode":"week"}`} {
		huriaCheck(t, h, "POST", finalPusatBase+"/dataset", body, p, 400)
	}
	if f.financeReads != 0 {
		t.Fatal("bad request touched finance")
	}
	d := pusatDatasetFixture(t, h, p, q)
	if len(d.Owners) != 2 || d.Total.Value != nil || d.Request.Status != "accepted" {
		t.Fatal("default", d.Total)
	}
	d = pusatDatasetFixture(t, h, p, strings.TrimSuffix(q, "}")+`,"huriaIds":[]}`)
	if len(d.Owners) != 0 || len(d.Rows) != 0 {
		t.Fatal("clear scope")
	}
	d = pusatDatasetFixture(t, h, p, strings.TrimSuffix(q, "}")+`,"huriaIds":["H1"],"categoryMode":"detail","categoryKeys":["id:I-IBADAH","id:I-1A"]}`)
	if len(d.Owners) != 1 || len(d.SelectedKeys) != 1 {
		t.Fatal("scope/dedup")
	}
	raw := huriaCheck(t, h, "POST", finalPusatBase+"/dashboard", `{"period":"2023-01","endYear":2027}`, p, 200)
	pusatNoPrivate(t, raw)
	var db keuangan.CentralDashboard
	if e := json.Unmarshal([]byte(raw), &db); e != nil || db.Accepted.Total.Value != nil || db.Target.Target != nil || db.TotalKPI.Percent != nil {
		t.Fatal("dashboard", e)
	}
	if f.financeCommits != 0 {
		t.Fatal("read wrote")
	}
}
func TestFinalPusatExportsAndSnapshotToken(t *testing.T) {
	f, _, _, h, a, _, p := newHuriaFixture(t)
	v := huriaRead(t, h, a)
	for _, w := range keuangan.Weeks("2023-01") {
		v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport(w.ID, keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 2000000, Checked: true})))
	}
	review := pusatDetail(t, h, p, "H1", "2023-01")
	pusatCmd(t, h, p, "approve", review, "", 200)
	q := `{"from":"2023-01-01","to":"2023-01-31","mode":"month","huriaIds":["H1"]}`
	d := pusatDatasetFixture(t, h, p, q)
	if *d.Total.Value != 5500000 {
		t.Fatal(d.Total)
	}
	commits := f.financeCommits
	for _, fmt := range []string{"csv", "xlsx"} {
		req := httptest.NewRequest("POST", finalPusatBase+"/export/"+fmt, strings.NewReader(q))
		req.Header.Set("Authorization", "Bearer "+p)
		req.Header.Set("X-HKBP-Snapshot-Token", d.SnapshotToken)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 || w.Header().Get("X-HKBP-Snapshot-Token") != d.SnapshotToken {
			t.Fatal("export", w.Code, w.Body.String())
		}
		if fmt == "xlsx" {
			if _, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len())); e != nil {
				t.Fatal(e)
			}
		} else if !strings.Contains(w.Body.String(), "nominal_pusat_rp") {
			t.Fatal("csv header")
		}
		req = httptest.NewRequest("POST", finalPusatBase+"/export/"+fmt, strings.NewReader(q))
		req.Header.Set("Authorization", "Bearer "+p)
		req.Header.Set("X-HKBP-Snapshot-Token", strings.Repeat("0", 64))
		w = httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 409 {
			t.Fatal("stale token", w.Code)
		}
	}
	if f.financeCommits != commits {
		t.Fatal("export mutation")
	}
}
func TestFinalPusatTargetAPI(t *testing.T) {
	f, _, _, h, a, b, p := newHuriaFixture(t)
	path := finalPusatBase + "/target?huriaId=H1&endYear=2027"
	huriaCheck(t, h, "GET", path, "", a, 403)
	huriaCheck(t, h, "GET", finalPusatBase+"/target?huriaId=H3&endYear=2027", "", p, 404)
	raw := huriaCheck(t, h, "GET", path, "", p, 200)
	var v finalTargetView
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.Recommendation.Suggested != nil || v.Progress.Target != nil {
		t.Fatal("target read", e)
	}
	body := `{"huriaId":"H1","endYear":2027,"version":1,"amount":10000000,"reason":""}`
	huriaCheck(t, h, "POST", finalPusatBase+"/target/set", body, p, 400)
	body = strings.Replace(body, `"reason":""`, `"reason":"Manual awal"`, 1)
	raw = huriaCheck(t, h, "POST", finalPusatBase+"/target/set", body, p, 200)
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.Version != 2 || v.Progress.Target.Amount != 10000000 || v.Progress.Actual.Total != nil || f.changes[0].Action != store.FinalActionTarget {
		t.Fatal("set", e)
	}
	huriaCheck(t, h, "POST", finalPusatBase+"/target/set", body, p, 409)
	listRaw := huriaCheck(t, h, "POST", finalPusatBase+"/target/list", `{"endYear":2027}`, p, 200)
	var list struct {
		Summary keuangan.CentralTargetTotals
		Rows    []finalTargetView
	}
	if e := json.Unmarshal([]byte(listRaw), &list); e != nil || len(list.Rows) != 2 || list.Summary.Target == nil || *list.Summary.Target != 10000000 {
		t.Fatal("target list", e)
	}
	if huriaRead(t, h, b).Finance.Version != 1 {
		t.Fatal("other owner changed")
	}
	local := huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", a, 200)
	if strings.Contains(local, `"targets"`) || strings.Contains(local, `"basis"`) {
		t.Fatal("target leaked")
	}
}
