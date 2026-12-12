package keuangan

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func finalFixture(t *testing.T) Finance {
	t.Helper()
	f, e := NewFinalFinance("TEST-HURIA", "2026-11-01", 10000000)
	if e != nil {
		t.Fatal(e)
	}
	return f
}
func mustOK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func mustFail(t *testing.T, e error) {
	t.Helper()
	if e == nil {
		t.Fatal("expected rejection")
	}
}
func findRow(t *testing.T, f Finance, week, kind, id string) Row {
	t.Helper()
	r, ok := f.Report(week, kind)
	if !ok {
		t.Fatal("missing report")
	}
	for _, v := range r.Rows {
		if v.CategoryID == id {
			return v
		}
	}
	t.Fatalf("missing row %s", id)
	return Row{}
}
func hasRow(f Finance, week, kind, id string) bool {
	r, _ := f.Report(week, kind)
	for _, v := range r.Rows {
		if v.CategoryID == id {
			return true
		}
	}
	return false
}
func TestFinalDefaultsAndIsolation(t *testing.T) {
	f := finalFixture(t)
	g := finalFixture(t)
	if !f.IsFinal() || len(f.Categories) != 17 || f.FacilityActive(f.Start) || len(f.Reports) != 0 || len(f.Plans) != 0 {
		t.Fatal("bad defaults")
	}
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	if g.FacilityActive(g.Start) || !f.FacilityActive(f.Start) {
		t.Fatal("not per-Huria")
	}
	mustFail(t, f.AddHierarchicalCategory("x", "Sewa Gedung", Income, "", f.Start))
	mustFail(t, f.AddHierarchicalCategory("x", "Dana titipan", Income, "", f.Start))
	mustFail(t, f.AddHierarchicalCategory("bad.id", "X", Income, "", f.Start))
	mustFail(t, f.AddHierarchicalCategory("x", "Pelean\nA", Income, "", f.Start))
	mustFail(t, f.AddHierarchicalCategory("x", "Anak", Income, "I-1A", f.Start))
	mustFail(t, f.AddHierarchicalCategory("x", "Anak", Expense, "I-IBADAH", f.Start))
	mustFail(t, f.AddHierarchicalCategory("x", "Anak", Income, FacilityRootID, f.Start))
	mustFail(t, f.AddHierarchicalCategory("x", "  pelean   1A  ", Income, "I-IBADAH", f.Start))
	mustFail(t, g.AddFacilitySubcategory("F-NEW", "Sewa Sound", g.Start, at("2026-11-01")))
	if _, e := NewFinalFinance("x", "2026-11-02", 0); e == nil {
		t.Fatal("non Sunday start")
	}
}
func TestFinalHierarchicalRowsAndFacilityOff(t *testing.T) {
	f := finalFixture(t)
	now := at("2026-11-02")
	mustFail(t, f.SaveReport(f.Start, Income, []Input{{"I-IBADAH", 100, true}}, now))
	mustFail(t, f.SaveReport(f.Start, Income, []Input{{"F-SEWA-GEDUNG", 100, true}}, now))
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-1A", 1000000, true}, {"I-TAHUN", 2000000, true}}, now))
	if hasRow(f, f.Start, Income, "I-IBADAH") || hasRow(f, f.Start, Income, "F-SEWA-GEDUNG") {
		t.Fatal("nonleaf/facility leaked into input")
	}
	r := findRow(t, f, f.Start, Income, "I-1A")
	if r.ParentID != "I-IBADAH" || r.ParentName != "Pelean Ibadah Umum" || r.Local != 450000 || r.Central != 550000 {
		t.Fatal(r)
	}
	if findRow(t, f, f.Start, Income, "I-1B").Amount != 0 {
		t.Fatal("unchecked not zero")
	}
	if f.Balance().Cash != 11350000 {
		t.Fatal(f.Balance())
	}
}
func TestFinalMixedAllocationAndCash(t *testing.T) {
	f := finalFixture(t)
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-1A", 10000000, true}, {"F-SEWA-GEDUNG", 2000000, true}}, at("2026-11-02")))
	r := findRow(t, f, f.Start, Income, "F-SEWA-GEDUNG")
	if r.Local != 2000000 || r.Central != 0 || !r.Facility {
		t.Fatal(r)
	}
	mustOK(t, f.SaveReport(f.Start, Expense, []Input{{"E-LISTRIK", 3000000, true}}, at("2026-11-02")))
	if f.Balance().Cash != 13500000 {
		t.Fatal(f.Balance())
	}
	m, e := f.MonthSummary("2026-11", at("2026-11-10"))
	mustOK(t, e)
	if *m.Gross != 12000000 || *m.Central != 5500000 || *m.Local != 6500000 || *m.Expense != 3000000 {
		t.Fatal(m)
	}
}
func TestFinalFacilityHistory(t *testing.T) {
	f := finalFixture(t)
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	mustOK(t, f.AddFacilitySubcategory("F-NEW", "Sewa Sound", f.Start, at("2026-11-01")))
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"F-NEW", 1000000, true}}, at("2026-11-02")))
	snapshot := Clone(f)
	mustOK(t, f.SetFacility(false, at("2026-11-03")))
	if !f.FacilityActive(f.Start) || f.FacilityActive("2026-11-08") || !snapshot.FacilityActive("2026-11-08") || f.Balance().Cash != 11000000 {
		t.Fatal("history changed")
	}
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"F-NEW", 1200000, true}}, at("2026-11-10")))
	if f.Balance().Cash != 11200000 {
		t.Fatal(f.Balance())
	}
	mustFail(t, f.SaveReport("2026-11-08", Income, []Input{{"F-NEW", 1, true}}, at("2026-11-10")))
	mustOK(t, f.SetFacility(true, at("2026-11-17")))
	if f.FacilityActive("2026-11-08") || !f.FacilityActive("2026-11-22") {
		t.Fatal("lost disabled interval")
	}
	mustOK(t, f.SetFacility(false, at("2026-11-17")))
	mustOK(t, f.SetFacility(true, at("2026-11-17")))
	if !f.FacilityActive("2026-11-22") || len(f.FacilityPeriods) != 2 {
		t.Fatal(f.FacilityPeriods)
	}
}
func TestFinalDirectLeafTransition(t *testing.T) {
	f := finalFixture(t)
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-TAHUN", 1000000, true}}, at("2026-11-02")))
	mustFail(t, f.AddHierarchicalCategory("I-TAHUN-A", "Tahunan A", Income, "I-TAHUN", f.Start))
	mustOK(t, f.AddHierarchicalCategory("I-TAHUN-A", "Tahunan A", Income, "I-TAHUN", "2026-11-08"))
	mustFail(t, f.SaveReport("2026-11-08", Income, []Input{{"I-TAHUN", 100, true}}, at("2026-11-09")))
	mustOK(t, f.SaveReport("2026-11-08", Income, []Input{{"I-TAHUN-A", 200, true}}, at("2026-11-09")))
	mustOK(t, f.RenameCategory("I-TAHUN", "Pelean Tahunan Baru"))
	mustOK(t, f.RenameCategory("I-TAHUN-A", "Tahunan B"))
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-TAHUN", 1500000, true}}, at("2026-11-10")))
	if findRow(t, f, f.Start, Income, "I-TAHUN").Name != "Pelean Tahunan" {
		t.Fatal("direct snapshot lost")
	}
	mustOK(t, f.SaveReport("2026-11-08", Income, []Input{{"I-TAHUN-A", 300, true}}, at("2026-11-10")))
	r := findRow(t, f, "2026-11-08", Income, "I-TAHUN-A")
	if r.Name != "Tahunan A" || r.ParentName != "Pelean Tahunan" {
		t.Fatal(r)
	}
}
func TestFinalExpenseBudgetAndClosing(t *testing.T) {
	f := finalFixture(t)
	now := at("2026-11-02")
	mustFail(t, f.SavePlan("2026-11", Income, []Input{{"I-1A", 100000, true}}, now))
	mustFail(t, f.SavePlan("2026-11", Expense, []Input{{"E-RUTIN", 100000, true}}, now))
	mustOK(t, f.SavePlan("2026-11", Expense, []Input{{"E-BANGUN", 5000000, true}}, now))
	mustOK(t, f.SaveReport(f.Start, Expense, []Input{{"E-BANGUN", 2000000, true}}, now))
	if f.Balance() != (Balance{8000000, 3000000, 5000000}) {
		t.Fatal(f.Balance())
	}
	mustFail(t, f.SaveReport(f.Start, Expense, []Input{{"E-BANGUN", 11000000, true}}, now))
	mustFail(t, f.AddHierarchicalCategory("E-BANGUN-A", "Material", Expense, "E-BANGUN", "2026-11-08"))
	if len(f.TargetEstimates("2026-11", at("2026-11-28"))) != 0 {
		t.Fatal("local income target exposed")
	}
	mustFail(t, f.Close("2026-11", at("2026-12-01")))
	for _, w := range Weeks("2026-11") {
		mustOK(t, f.SaveReport(w.ID, Income, nil, at("2026-12-01")))
		if w.ID != f.Start {
			mustOK(t, f.SaveReport(w.ID, Expense, nil, at("2026-12-01")))
		}
	}
	mustOK(t, f.Close("2026-11", at("2026-12-01")))
	if f.Balance() != (Balance{8000000, 0, 8000000}) {
		t.Fatal(f.Balance())
	}
	mustFail(t, f.SaveReport(f.Start, Income, nil, at("2026-12-02")))
	mustOK(t, f.Reopen("2026-11"))
	if f.Balance().Reserved != 3000000 {
		t.Fatal(f.Balance())
	}
}
func TestFinalReactivationHistory(t *testing.T) {
	f := finalFixture(t)
	mustFail(t, f.DisableCategory("I-IBADAH", at("2026-11-02")))
	mustOK(t, f.DisableCategory("I-1A", at("2026-11-02")))    // effective 15 Nov
	mustOK(t, f.ReactivateCategory("I-1A", at("2026-11-23"))) // 29 Nov
	c, _ := f.Category("I-1A")
	if !c.Active("2026-11-08") || c.Active("2026-11-15") || c.Active("2026-11-22") || !c.Active("2026-11-29") {
		t.Fatal(c)
	}
	mustOK(t, f.SaveReport("2026-11-15", Income, nil, at("2026-11-30")))
	if hasRow(f, "2026-11-15", Income, "I-1A") {
		t.Fatal("invented historical row")
	}
}
func TestFinalBatchAtomicity(t *testing.T) {
	f := finalFixture(t)
	before := Clone(f)
	n := 0
	id := func() (string, error) { n++; return fmt.Sprintf("NEW-%d", n), nil }
	cmd := Change{Week: f.Start, Kind: Income, Mode: "create", NewCategories: []NewCategory{{ID: "tmp", Name: "Pelean Baru", ParentID: "I-IBADAH"}}, Rows: []Input{{"tmp", -1, true}}}
	mustFail(t, ApplyChange(&f, cmd, "report", at("2026-11-02"), id))
	if !reflect.DeepEqual(before, f) {
		t.Fatal("partial mutation")
	}
	cmd.Rows[0].Amount = 100
	mustOK(t, ApplyChange(&f, cmd, "report", at("2026-11-02"), id))
	r := findRow(t, f, f.Start, Income, "NEW-2")
	if r.ParentID != "I-IBADAH" || r.Amount != 100 {
		t.Fatal(r)
	}
	mustFail(t, ApplyChange(&f, cmd, "report", at("2026-11-02"), id))
	raw, e := json.Marshal(f)
	mustOK(t, e)
	if strings.Contains(string(raw), "ruleset") || strings.Contains(string(raw), "facilityPeriods") {
		t.Fatal("internal fields leaked")
	}
}
func TestFinalLargestRemainderProperty(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for n := 0; n < 1000; n++ {
		var ordinary, total, central, local int64
		rows := []Row{}
		for i := 0; i < 1+rng.Intn(50); i++ {
			a := rng.Int63n(MaxMoney + 1)
			facility := rng.Intn(3) == 0
			rows = append(rows, Row{CategoryID: fmt.Sprint(i), Amount: a, Facility: facility})
			total += a
			if !facility {
				ordinary += a
			}
		}
		Allocate(rows)
		for _, r := range rows {
			if r.Local+r.Central != r.Amount || r.Central < 0 || r.Local < 0 || (r.Facility && r.Central != 0) {
				t.Fatal(r)
			}
			central += r.Central
			local += r.Local
		}
		if central != (ordinary*55+50)/100 || central+local != total {
			t.Fatal("reconciliation")
		}
	}
}
