package keuanganhttp

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"HKBP/internal/domain/keuangan"
)

type huriaDashboardResult struct {
	ID        string                  `json:"id"`
	Version   int64                   `json:"version"`
	Today     string                  `json:"today"`
	Dashboard keuangan.FinalDashboard `json:"dashboard"`
}
type huriaDatasetResult struct {
	ID      string                `json:"id"`
	Version int64                 `json:"version"`
	Today   string                `json:"today"`
	Dataset keuangan.FinalDataset `json:"dataset"`
}

func huriaReadDashboard(t *testing.T, h http.Handler, token, month string) huriaDashboardResult {
	t.Helper()
	raw := huriaCheck(t, h, "GET", finalHuriaBase+"/dashboard?month="+month, "", token, 200)
	var v huriaDashboardResult
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.ID == "" || len(v.Dashboard.KPI) != 5 {
		t.Fatal("bad dashboard", e)
	}
	checkReadPrivate(t, raw)
	return v
}
func huriaReadDataset(t *testing.T, h http.Handler, token, body string) huriaDatasetResult {
	t.Helper()
	raw := huriaCheck(t, h, "POST", finalHuriaBase+"/dataset", body, token, 200)
	var v huriaDatasetResult
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.ID == "" {
		t.Fatal("bad dataset", e)
	}
	checkReadPrivate(t, raw)
	return v
}
func checkReadPrivate(t *testing.T, raw string) {
	t.Helper()
	for _, key := range []string{"approvals", "targets", "audit", "reportRefs", "basisSnapshot", "passwordHash", "reviewToken", "acceptedBy", "target", "risk"} {
		if strings.Contains(raw, `"`+key+`"`) {
			t.Fatal("private field", key)
		}
	}
}
func readBody(t *testing.T, q keuangan.FinalDatasetRequest, all bool) string {
	t.Helper()
	var raw []byte
	var e error
	if all {
		raw, e = json.Marshal(map[string]any{"from": q.From, "to": q.To, "mode": q.Mode, "kind": q.Kind, "basis": q.Basis})
	} else {
		raw, e = json.Marshal(q)
	}
	if e != nil {
		t.Fatal(e)
	}
	return string(raw)
}
func TestFinalHuriaReadOwnership(t *testing.T) {
	f, _, _, h, a, b, p := newHuriaFixture(t)
	body := `{"from":"2023-01-01","to":"2023-01-31","mode":"month","kind":"PEMASUKAN","basis":"gross"}`
	for _, tc := range []struct{ method, path, body string }{{"GET", "/dashboard?month=2023-01", ""}, {"POST", "/dataset", body}} {
		huriaCheck(t, h, tc.method, finalHuriaBase+tc.path, tc.body, "", 401)
		huriaCheck(t, h, tc.method, finalHuriaBase+tc.path, tc.body, p, 403)
	}
	if f.financeReads != 0 {
		t.Fatal("unauthorized storage read")
	}
	da, db := huriaReadDashboard(t, h, a, "2023-01"), huriaReadDashboard(t, h, b, "2023-01")
	if da.ID != "H1" || db.ID != "H2" || da.Dashboard.Balance.Cash != 300000 || db.Dashboard.Balance.Cash != 700000 || da.Dashboard.Month.Gross != nil || db.Dashboard.Month.Gross != nil {
		t.Fatal("wrong owner or fake value")
	}
	for _, tok := range []string{a, b} {
		v := huriaReadDataset(t, h, tok, body)
		if v.Dataset.Total.Value != nil || len(v.Dataset.Observations) != 0 || v.Version != 1 {
			t.Fatal(v)
		}
		for _, c := range v.Dataset.Categories {
			if c.Facility {
				t.Fatal("inactive facility exposed")
			}
		}
	}
	if f.financeCommits != 0 {
		t.Fatal("read committed")
	}
}
func TestFinalHuriaReadStrictFilters(t *testing.T) {
	_, _, _, h, a, _, _ := newHuriaFixture(t)
	for _, q := range []string{"", "?month=2023-01&month=2023-02", "?month=2023-01&huriaId=H2", "?month=2023-1", "?month=2027-01", "?month=%ZZ"} {
		huriaCheck(t, h, "GET", finalHuriaBase+"/dashboard"+q, "", a, 400)
	}
	valid := `{"from":"2023-01-01","to":"2023-01-31","mode":"month","kind":"PEMASUKAN","basis":"gross"}`
	for _, body := range []string{"{}", "null", valid + ` {}`, strings.TrimSuffix(valid, "}") + `,"huriaId":"H2"}`, strings.TrimSuffix(valid, "}") + `,"Basis":"local"}`, strings.TrimSuffix(valid, "}") + `,"categoryIds":null}`, strings.TrimSuffix(valid, "}") + `,"categoryIds":[null]}`, strings.TrimSuffix(valid, "}") + `,"categoryIds":["FACILITY"]}`, strings.TrimSuffix(valid, "}") + `,"categoryIds":["I-1A","I-1A"]}`, strings.Replace(valid, `"gross"`, `null`, 1), strings.Replace(valid, `"gross"`, `"foo"`, 1), strings.Replace(valid, `"2023-01-31"`, `"2027-01-31"`, 1)} {
		huriaCheck(t, h, "POST", finalHuriaBase+"/dataset", body, a, 400)
	}
	huriaCheck(t, h, "POST", finalHuriaBase+"/dataset?huriaId=H2", valid, a, 400)
	huriaCheck(t, h, "POST", finalHuriaBase+"/dataset", strings.Repeat(" ", 33<<10)+valid, a, 400)
	v := huriaReadDataset(t, h, a, strings.TrimSuffix(valid, "}")+`,"categoryIds":[]}`)
	if len(v.Dataset.SelectedIDs) != 0 || len(v.Dataset.Series) != 0 || v.Dataset.Total.Value != nil {
		t.Fatal(v)
	}
}
func TestFinalHuriaReadReconcileAndNoWrites(t *testing.T) {
	f, _, _, h, a, b, _ := newHuriaFixture(t)
	v := huriaOK(t, h, a, "report", 1, huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 10000000, Checked: true})))
	v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport("2023-01-08", keuangan.Income, "create", huriaRows()))
	before := huriaRead(t, h, a)
	commits := f.financeCommits
	d := huriaReadDashboard(t, h, a, "2023-01")
	if d.Version != v.Finance.Version || d.Dashboard.Month.Gross == nil || *d.Dashboard.Month.Gross != 10000000 || d.Dashboard.Month.Income.Reported != 2 || d.Dashboard.Month.Income.Expected != 5 || d.Dashboard.Month.Weeks[2].Gross != nil || d.Dashboard.Month.Weeks[1].Gross == nil || *d.Dashboard.Month.Weeks[1].Gross != 0 {
		t.Fatal(d)
	}
	for _, basis := range []string{"gross", "local", "central"} {
		q := keuangan.FinalDatasetRequest{From: "2023-01-01", To: "2023-01-31", Mode: "month", Kind: keuangan.Income, Basis: basis, CategoryIDs: []string{"I-IBADAH", "I-1A"}}
		v := huriaReadDataset(t, h, a, readBody(t, q, false))
		want := map[string]int64{"gross": 10000000, "local": 4500000, "central": 5500000}[basis]
		if v.Dataset.Total.Value == nil || *v.Dataset.Total.Value != want || len(v.Dataset.SelectedIDs) != 1 || v.Dataset.Total.Complete || v.Dataset.Periods[0].Coverage.Reported != 2 {
			t.Fatal(v)
		}
	}
	db := huriaReadDashboard(t, h, b, "2023-01")
	if db.Dashboard.Month.Gross != nil || db.Version != 1 {
		t.Fatal("other Huria contaminated")
	}
	if f.financeCommits != commits || !reflect.DeepEqual(before, huriaRead(t, h, a)) {
		t.Fatal("read wrote state")
	}
}
