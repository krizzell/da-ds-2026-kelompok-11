package keuangan

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func readFixture(t *testing.T, start string) Finance {
	t.Helper()
	f, e := NewFinalFinance("H-READ", start, 300000)
	mustOK(t, e)
	return f
}
func readQuery(from, to, mode, kind, basis string, ids ...string) FinalDatasetRequest {
	return FinalDatasetRequest{From: from, To: to, Mode: mode, Kind: kind, Basis: basis, CategoryIDs: ids}
}
func mustDataset(t *testing.T, f Finance, q FinalDatasetRequest, now time.Time) FinalDataset {
	t.Helper()
	v, e := f.DatasetFinal(q, now)
	mustOK(t, e)
	return v
}
func expectMoney(t *testing.T, p *int64, want int64) {
	t.Helper()
	if p == nil || *p != want {
		t.Fatalf("want %d, got %v", want, p)
	}
}
func TestFinalReadMissingZeroAndWIB(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	now := at("2026-11-16")
	mustOK(t, f.SaveReport("2026-11-01", Income, nil, at("2026-11-02")))
	q := readQuery("2026-11-01", "2026-11-16", "week", Income, "gross")
	v := mustDataset(t, f, q, now)
	if len(v.Periods) != 3 || v.Periods[0].Coverage.Reported != 1 || v.Periods[1].Coverage.Reported != 0 || v.Periods[1].Selected.Value != nil || v.Total.Complete || len(v.Observations) == 0 {
		t.Fatal(v.Periods)
	}
	expectMoney(t, v.Periods[0].Selected.Value, 0)
	expectMoney(t, v.Total.Value, 0)
	if !v.Periods[0].Selected.Complete || v.Periods[1].Selected.ExpectedCells == 0 {
		t.Fatal("wrong zero/missing coverage")
	}
	// 23:59 WIB Sunday is not yet a reportable week.
	now = time.Date(2026, 11, 15, 16, 59, 0, 0, time.UTC)
	q.To = "2026-11-15"
	v = mustDataset(t, f, q, now)
	if v.Periods[2].Coverage.Expected != 0 || v.Periods[2].Coverage.Scheduled != 1 || v.Periods[2].Selected.Value != nil {
		t.Fatal(v.Periods)
	}
	now = now.Add(time.Minute)
	v = mustDataset(t, f, q, now)
	if v.Periods[2].Coverage.Expected != 1 {
		t.Fatal(v.Periods)
	}
}
func TestFinalReadHierarchySelectionAndReconciliation(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	mustOK(t, f.SaveReport("2026-11-01", Income, []Input{{"I-1A", 10000000, true}, {"I-1B", 2000000, true}, {"I-TAHUN", 1000000, true}, {"F-SEWA-GEDUNG", 3000000, true}}, at("2026-11-02")))
	mustOK(t, f.SaveReport("2026-11-08", Income, nil, at("2026-11-09")))
	now := at("2026-11-10")
	before := Clone(f)
	for _, tc := range []struct {
		basis                   string
		total, parent, facility int64
	}{{"gross", 16000000, 12000000, 3000000}, {"local", 8850000, 5400000, 3000000}, {"central", 7150000, 6600000, 0}} {
		for _, mode := range []string{"week", "month", "year"} {
			t.Run(tc.basis+"-"+mode, func(t *testing.T) {
				v := mustDataset(t, f, readQuery("2026-11-01", "2026-11-10", mode, Income, tc.basis), now)
				expectMoney(t, v.Total.Value, tc.total)
				var seriesSum, rowSum, periodSum int64
				for _, s := range v.Series {
					var n int64
					for _, p := range s.Points {
						if p.Value != nil {
							n += *p.Value
						}
					}
					seriesSum += n
					if s.Category.ID == "I-IBADAH" && n != tc.parent {
						t.Fatal(s)
					}
					if s.Category.ID == FacilityRootID && n != tc.facility {
						t.Fatal(s)
					}
				}
				for _, r := range v.Observations {
					rowSum += r.Value
				}
				for _, p := range v.Periods {
					if p.Selected.Value != nil {
						periodSum += *p.Selected.Value
					}
				}
				if seriesSum != tc.total || rowSum != tc.total || periodSum != tc.total || !v.Total.Complete {
					t.Fatal("not reconciled", seriesSum, rowSum, periodSum, v.Total)
				}
				overlap := mustDataset(t, f, readQuery("2026-11-01", "2026-11-10", mode, Income, tc.basis, "I-1A", "I-IBADAH"), now)
				expectMoney(t, overlap.Total.Value, tc.parent)
				if !reflect.DeepEqual(overlap.SelectedIDs, []string{"I-IBADAH"}) {
					t.Fatal(overlap.SelectedIDs)
				}
			})
		}
	}
	q := readQuery("2026-11-01", "2026-11-10", "month", Income, "gross")
	q.CategoryIDs = []string{}
	empty := mustDataset(t, f, q, now)
	if len(empty.Series) != 0 || len(empty.Observations) != 0 || empty.Total.Value != nil || empty.Periods[0].Coverage.Reported != 2 {
		t.Fatal("empty selection")
	}
	if !reflect.DeepEqual(before, Clone(f)) {
		t.Fatal("read mutated input")
	}
}
func TestFinalReadHistoricalSnapshotsAndFacilityOff(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	before := mustDataset(t, f, readQuery("2026-11-01", "2026-11-01", "week", Income, "gross"), at("2026-11-02"))
	for _, c := range before.Categories {
		if c.Facility {
			t.Fatal("never enabled facility exposed")
		}
	}
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	mustOK(t, f.SaveReport("2026-11-01", Income, []Input{{"I-TAHUN", 1000000, true}, {"F-SEWA-GEDUNG", 2000000, true}}, at("2026-11-02")))
	mustOK(t, f.AddHierarchicalCategory("I-TAHUN-CHILD", "Rincian Tahunan", Income, "I-TAHUN", "2026-11-08"))
	mustOK(t, f.RenameCategory("I-TAHUN", "Persembahan Tahunan Baru"))
	mustOK(t, f.SetFacility(false, at("2026-11-08")))
	mustOK(t, f.SaveReport("2026-11-08", Income, []Input{{"I-TAHUN-CHILD", 3000000, true}}, at("2026-11-09")))
	now := at("2026-11-10")
	v := mustDataset(t, f, readQuery("2026-11-01", "2026-11-10", "month", Income, "gross", "I-TAHUN", "FACILITY"), now)
	expectMoney(t, v.Total.Value, 6000000)
	if !v.Total.Complete {
		t.Fatal(v.Total)
	}
	foundOld, foundNew, foundFacility := false, false, false
	for _, r := range v.Observations {
		if r.CategoryID == "I-TAHUN" && r.Name == "Pelean Tahunan" && r.Value == 1000000 {
			foundOld = true
		}
		if r.CategoryID == "I-TAHUN-CHILD" && r.ParentName == "Persembahan Tahunan Baru" && r.Value == 3000000 {
			foundNew = true
		}
		if r.CategoryID == "F-SEWA-GEDUNG" && r.Week == "2026-11-01" && r.Value == 2000000 {
			foundFacility = true
		}
	}
	if !foundOld || !foundNew || !foundFacility {
		t.Fatal("historical row lost")
	}
	v = mustDataset(t, f, readQuery("2026-11-08", "2026-11-10", "month", Income, "local"), now)
	for _, c := range v.Categories {
		if c.Facility {
			t.Fatal("irrelevant facility filter")
		}
	}
}
func TestFinalReadCategoryIntroducedAfterReportDoesNotInventZero(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	mustOK(t, f.SaveReport("2026-11-01", Income, nil, at("2026-11-02")))
	mustOK(t, f.AddHierarchicalCategory("I-NEW", "Pelean Baru", Income, "", "2026-11-01"))
	v := mustDataset(t, f, readQuery("2026-11-01", "2026-11-01", "week", Income, "gross", "I-NEW"), at("2026-11-03"))
	if v.Periods[0].Coverage.Reported != 1 || v.Total.Value != nil || v.Total.ExpectedCells != 1 || v.Total.ObservedCells != 0 {
		t.Fatal(v.Total)
	}
}
func TestFinalDashboardComparableFullAndPartial(t *testing.T) {
	f := readFixture(t, "2026-10-04")
	for _, w := range Weeks("2026-10") {
		mustOK(t, f.SaveReport(w.ID, Income, []Input{{"I-1A", 1000000, true}}, at("2026-12-01")))
		mustOK(t, f.SaveReport(w.ID, Expense, []Input{{"E-LISTRIK", 100000, true}}, at("2026-12-01")))
	}
	for _, w := range Weeks("2026-11") {
		mustOK(t, f.SaveReport(w.ID, Income, []Input{{"I-1A", 2000000, true}}, at("2026-12-01")))
		mustOK(t, f.SaveReport(w.ID, Expense, []Input{{"E-LISTRIK", 200000, true}}, at("2026-12-01")))
	}
	d, e := f.DashboardFinal("2026-11", at("2026-12-11"))
	mustOK(t, e)
	if d.Comparison != "FULL_MONTH" || len(d.KPI) != 5 || d.Month.Income.Expected != 5 || d.Previous.Income.Expected != 4 {
		t.Fatal(d)
	}
	expectMoney(t, d.KPI[1].Current, 10000000)
	expectMoney(t, d.KPI[1].Previous, 4000000)
	if *d.KPI[1].Percent != 150 || d.KPI[0].Status != "COMPARABLE" {
		t.Fatal(d.KPI)
	}
	mustOK(t, f.SaveReport("2026-12-06", Income, []Input{{"I-1A", 3000000, true}}, at("2026-12-07")))
	d, e = f.DashboardFinal("2026-12", at("2026-12-11"))
	mustOK(t, e)
	if d.Comparison != "SAME_ELAPSED_WEEKS" || d.Month.Income.Expected != 1 || d.Month.Income.Scheduled != 4 || d.Previous.Income.Expected != 1 || d.KPI[1].Percent == nil || *d.KPI[1].Percent != 50 || d.KPI[0].Percent != nil || d.KPI[4].Percent != nil {
		t.Fatal(d)
	}
	// Future weeks remain scheduled, but no invented amount.
	if d.Month.Weeks[1].Elapsed || d.Month.Weeks[1].Gross != nil {
		t.Fatal(d.Month.Weeks)
	}
}
func TestFinalDashboardZeroBaseIncompleteAndBudget(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	mustOK(t, f.SaveReport("2026-11-01", Income, nil, at("2026-11-02")))
	mustOK(t, f.SaveReport("2026-11-01", Expense, nil, at("2026-11-02")))
	mustOK(t, f.SaveReport("2026-12-06", Income, []Input{{"I-1A", 1000000, true}}, at("2026-12-07")))
	mustOK(t, f.SaveReport("2026-12-06", Expense, []Input{{"E-LISTRIK", 100000, true}}, at("2026-12-07")))
	mustOK(t, f.SavePlan("2026-12", Expense, []Input{{"E-LISTRIK", 200000, true}}, at("2026-12-07")))
	d, e := f.DashboardFinal("2026-12", at("2026-12-11"))
	mustOK(t, e)
	if d.KPI[1].Status != "ZERO_BASE" || d.KPI[1].Percent != nil || d.KPI[1].Difference == nil || d.KPI[4].Status != "ZERO_BASE" || d.Month.RemainingReserve != 100000 || d.Balance.Cash != 650000 || d.Balance.Reserved != 100000 {
		t.Fatal(d)
	}
	expectMoney(t, d.Month.Budget, 200000)
	raw, _ := json.Marshal(d)
	for _, key := range []string{`"targets"`, `"approvals"`, `"target"`, `"risk"`, `"facility"`} {
		if strings.Contains(string(raw), key) {
			t.Fatal("private or irrelevant field", key)
		}
	}
	d, e = f.DashboardFinal("2026-11", at("2026-12-11"))
	mustOK(t, e)
	if d.Comparison != "UNAVAILABLE" || d.KPI[1].Percent != nil || d.Month.Income.Reported != 1 {
		t.Fatal(d)
	}
}
func TestFinalReadDateAndSelectionLimits(t *testing.T) {
	f := readFixture(t, "2023-01-01")
	now := at("2026-12-11")
	for _, q := range []FinalDatasetRequest{
		readQuery("2023-01-01", "2026-12-12", "month", Income, "gross"), readQuery("2023-01-01", "2026-12-11", "bad", Income, "gross"), readQuery("2023-01-01", "2026-12-11", "month", Expense, "local"), readQuery("2023-01-01", "2026-12-11", "month", Income, "gross", "I-1A", "I-1A"), readQuery("2023-01-01", "2026-12-11", "month", Income, "gross", "FACILITY"), readQuery("2023-01-01", "2026-12-11", "month", Income, "gross", "foreign"), readQuery("2023-01-01", "2023-01-01", "month", Income, "gross", "E-LISTRIK"), readQuery("2023-1-01", "2023-01-01", "month", Income, "gross"),
	} {
		_, e := f.DatasetFinal(q, now)
		mustFail(t, e)
	}
	v := mustDataset(t, f, readQuery("2026-12-07", "2026-12-11", "week", Income, "gross"), now)
	if len(v.Periods) != 0 || v.Total.Value != nil {
		t.Fatal(v)
	}
	for i := 0; i < 280; i++ {
		mustOK(t, f.AddHierarchicalCategory(fmt.Sprintf("I-READ-%03d", i), fmt.Sprintf("Pelean Uji %03d", i), Income, "", f.Start))
	}
	_, e := f.DatasetFinal(readQuery("2023-01-01", "2028-12-31", "month", Income, "gross"), at("2029-01-01"))
	mustFail(t, e)
	_, e = f.DatasetFinal(readQuery("2023-01-01", "2028-12-31", "week", Income, "gross"), at("2029-01-01"))
	mustFail(t, e)
	_, e = f.DashboardFinal("2027-01", now)
	mustFail(t, e)
}
