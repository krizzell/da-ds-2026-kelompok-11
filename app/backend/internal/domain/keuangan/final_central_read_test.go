package keuangan

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
)

func centralSrc(f Finance) CentralSource {
	return CentralSource{Owner: CentralOwner{ID: f.ID, Name: f.ID, DistrictID: "D", DistrictName: "Distrik", ResortID: "R", ResortName: "Ressort"}, Finance: f}
}
func TestFinalCentralDatasetAcceptedPendingAndReopen(t *testing.T) {
	a, e := NewFinalFinance("H-A", "2026-11-01", 0)
	mustOK(t, e)
	b, e := NewFinalFinance("H-B", "2026-11-01", 0)
	mustOK(t, e)
	now := at("2026-12-11")
	mustOK(t, a.SetFacility(true, at("2026-11-01")))
	for i, w := range Weeks("2026-11") {
		d, _ := Date(w.ID)
		rows := []Input{{"I-1A", 2000000, true}}
		if i == 0 {
			rows = append(rows, Input{"F-SEWA-GEDUNG", 3000000, true})
		}
		mustOK(t, a.SaveReport(w.ID, Income, rows, d.AddDate(0, 0, 1)))
		a.Version++
	}
	approveFixture(t, &a, "2026-11", now)
	mustOK(t, b.SaveReport("2026-11-01", Income, []Input{{"I-1A", 1000000, true}}, at("2026-11-02")))
	b.Version++
	q := CentralQuery{From: "2026-11-01", To: "2026-11-30", Mode: "month"}
	src := []CentralSource{centralSrc(a), centralSrc(b)}
	before := Clone(a)
	accepted, e := BuildCentralDataset(src, q, now)
	mustOK(t, e)
	if accepted.Request.Status != "accepted" || *accepted.Total.Value != 5500000 || accepted.Total.Coverage.Reported != 6 || accepted.Total.Coverage.Accepted != 5 || accepted.Total.Coverage.Pending != 1 || accepted.Total.Coverage.Expected != 10 || accepted.Total.Complete {
		t.Fatal("accepted coverage", accepted.Total)
	}
	q.Status = "pending"
	pending, e := BuildCentralDataset(src, q, now)
	mustOK(t, e)
	if *pending.Total.Value != 550000 || pending.ByHuria[0].Value != nil {
		t.Fatal("pending mixed", pending.Total, pending.ByHuria)
	}
	q.Status = "reported"
	reported, e := BuildCentralDataset(src, q, now)
	mustOK(t, e)
	if *reported.Total.Value != 6050000 {
		t.Fatal("reported", reported.Total)
	}
	for _, o := range reported.Observations {
		if strings.HasPrefix(o.CategoryID, "F-") || o.CategoryID == FacilityRootID {
			t.Fatal("private observation")
		}
	}
	for _, c := range reported.Categories {
		if strings.Contains(strings.ToLower(c.Name), "sewa") || strings.Contains(strings.ToLower(c.Name), "fasilitas") {
			t.Fatal("private metadata")
		}
	}
	if !reflect.DeepEqual(before, a) {
		t.Fatal("read mutation")
	}
	mustOK(t, a.ReopenCentralMonth("2026-11", a.Version, "PUSAT-TEST", "Koreksi", now))
	a.Version++
	q.Status = "accepted"
	reopened, e := BuildCentralDataset([]CentralSource{centralSrc(a), centralSrc(b)}, q, now)
	mustOK(t, e)
	if reopened.Total.Value != nil || reopened.Total.Coverage.Accepted != 0 || reopened.SnapshotToken == accepted.SnapshotToken {
		t.Fatal("revoked receipts remained")
	}
}
func TestFinalCentralCategoryComparisonAndDedup(t *testing.T) {
	a, e := NewFinalFinance("H-A", "2026-11-01", 0)
	mustOK(t, e)
	b, e := NewFinalFinance("H-B", "2026-11-01", 0)
	mustOK(t, e)
	now := at("2026-12-11")
	mustOK(t, a.AddHierarchicalCategory("A-ONLY", "Nama hanya A", Income, "", "2026-11-01"))
	mustOK(t, b.AddHierarchicalCategory("B-ONLY", "Nama hanya A", Income, "", "2026-11-01"))
	mustOK(t, a.SaveReport("2026-11-01", Income, []Input{{"I-1A", 1000000, true}, {"A-ONLY", 2000000, true}}, at("2026-11-02")))
	a.Version++
	q := CentralQuery{From: "2026-11-01", To: "2026-11-30", Mode: "week", Status: "reported"}
	d, e := BuildCentralDataset([]CentralSource{centralSrc(a), centralSrc(b)}, q, now)
	mustOK(t, e)
	keys := map[string]CentralCategory{}
	for _, c := range d.Categories {
		keys[c.Key] = c
	}
	if keys["owner:H-A:A-ONLY"].Comparable || keys["owner:H-B:B-ONLY"].Comparable || !keys["group:Persembahan ibadah"].Comparable {
		t.Fatal("comparison mapping", keys)
	}
	q.CategoryKeys = []string{"owner:H-A:A-ONLY"}
	_, e = BuildCentralDataset([]CentralSource{centralSrc(a), centralSrc(b)}, q, now)
	mustFail(t, e)
	q.CategoryMode = "detail"
	q.CategoryKeys = []string{"id:I-IBADAH", "id:I-1A"}
	d, e = BuildCentralDataset([]CentralSource{centralSrc(a)}, q, now)
	mustOK(t, e)
	if len(d.SelectedKeys) != 1 || d.SelectedKeys[0] != "id:I-IBADAH" || *d.Total.Value != 550000 {
		t.Fatal("parent double count", d.Total, d.SelectedKeys)
	}
	q.CategoryKeys = []string{}
	d, e = BuildCentralDataset([]CentralSource{centralSrc(a)}, q, now)
	mustOK(t, e)
	if d.Total.Value != nil || len(d.Rows) != 0 || len(d.Observations) != 0 {
		t.Fatal("empty means all")
	}
}
func TestFinalCentralExplicitZeroAndCalendar(t *testing.T) {
	f, e := NewFinalFinance("H-A", "2026-11-01", 0)
	mustOK(t, e)
	now := at("2026-12-11")
	fillCentralMonth(t, &f, "2026-11", 0)
	approveFixture(t, &f, "2026-11", now)
	d, e := BuildCentralDataset([]CentralSource{centralSrc(f)}, CentralQuery{From: "2026-11-01", To: "2026-12-11", Mode: "month"}, now)
	mustOK(t, e)
	if len(d.Periods) != 2 || d.Periods[0].Value == nil || *d.Periods[0].Value != 0 || d.Periods[1].Value != nil || d.Periods[0].Coverage.Accepted != 5 || d.Periods[1].Coverage.Expected != 1 {
		t.Fatal(d.Periods)
	}
}
func TestFinalCentralDashboardAndTargetCoverage(t *testing.T) {
	f, e := NewFinalFinance("H-A", "2026-10-04", 0)
	mustOK(t, e)
	now := at("2026-12-11")
	fillCentralMonth(t, &f, "2026-10", 1000000)
	approveFixture(t, &f, "2026-10", now)
	fillCentralMonth(t, &f, "2026-11", 2000000)
	approveFixture(t, &f, "2026-11", now)
	mustOK(t, f.SetAnnualTarget(2027, 123456, f.Version, "PUSAT-TEST", "Manual", now))
	f.Version++
	d, e := BuildCentralDashboard([]CentralSource{centralSrc(f)}, CentralQuery{From: "2026-11-01", To: "2026-11-30", Mode: "month"}, 2027, now)
	mustOK(t, e)
	if d.TotalKPI.Status != "COMPARABLE" || *d.TotalKPI.Current != 5500000 || *d.TotalKPI.Previous != 2200000 || d.Target.Target == nil || *d.Target.Target != 123456 || d.Target.Actual != nil || d.AverageDenominator != 1 || len(d.Annual) == 0 {
		t.Fatal("dashboard", d.TotalKPI, d.Target)
	}
	d, e = BuildCentralDashboard([]CentralSource{centralSrc(f)}, CentralQuery{From: "2026-12-01", To: "2026-12-11", Mode: "month"}, 2027, now)
	mustOK(t, e)
	if d.CalendarComparison != "MATCHED_ELAPSED_SUNDAYS" || d.TotalKPI.Percent != nil || d.TotalKPI.Current != nil || d.PreviousAccepted == nil || d.PreviousAccepted.Coverage.Expected != 1 {
		t.Fatal("partial compare", d.TotalKPI, d.PreviousAccepted)
	}
}
func TestFinalCentralExportReconciles(t *testing.T) {
	f, e := NewFinalFinance("H-A", "2026-11-01", 0)
	mustOK(t, e)
	now := at("2026-12-11")
	fillCentralMonth(t, &f, "2026-11", 2000000)
	approveFixture(t, &f, "2026-11", now)
	src := centralSrc(f)
	src.Owner.Name = "=1+1"
	q := CentralQuery{From: "2026-11-01", To: "2026-12-11", Mode: "month"}
	d, e := BuildCentralDataset([]CentralSource{src}, q, now)
	mustOK(t, e)
	csvData, e := CentralDatasetCSV(d)
	mustOK(t, e)
	rows, e := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(csvData, []byte{0xef, 0xbb, 0xbf}))).ReadAll()
	mustOK(t, e)
	if len(rows) != len(d.Rows)+1 || rows[1][5] != "'=1+1" {
		t.Fatal("csv safe/row count", len(rows))
	}
	for i, r := range d.Rows {
		if r.Value == nil && rows[i+1][11] != "" {
			t.Fatal("missing csv")
		}
	}
	xlsx, e := CentralDatasetXLSX(d)
	mustOK(t, e)
	z, e := zip.NewReader(bytes.NewReader(xlsx), int64(len(xlsx)))
	mustOK(t, e)
	sheets := 0
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "xl/worksheets/sheet") {
			sheets++
			r, e := f.Open()
			mustOK(t, e)
			raw, e := io.ReadAll(r)
			r.Close()
			mustOK(t, e)
			if bytes.Contains(raw, []byte("<f>")) {
				t.Fatal("formula")
			}
		}
	}
	if sheets != 4 {
		t.Fatal("sheets", sheets)
	}
	raw, _ := json.Marshal(d)
	if strings.Contains(string(raw), `"facility"`) || strings.Contains(string(raw), `"gross"`) {
		t.Fatal("private field")
	}
}
