package keuangan

import "testing"

func TestCancelAndSummary(t *testing.T) {
	f := Finance{Start: "2026-12-06", Opening: 1000000}
	_ = f.AddCategory("a", "Pelean 1A", Income, f.Start)
	_ = f.AddCategory("b", "Biaya listrik", Expense, f.Start)
	now := at("2026-12-10")
	if e := f.SaveReport(f.Start, Income, []Input{{"a", 2000000, true}}, now); e != nil {
		t.Fatal(e)
	}
	if e := f.SavePlan("2026-12", Expense, []Input{{"b", 500000, true}}, now); e != nil {
		t.Fatal(e)
	}
	if e := f.SaveReport(f.Start, Expense, []Input{{"b", 300000, true}}, now); e != nil {
		t.Fatal(e)
	}
	m, e := f.MonthSummary("2026-12", now)
	if e != nil || *m.Gross != 2000000 || m.Cash != 1600000 || m.Weeks[1].Gross != nil {
		t.Fatal(m, e)
	}
	if e = f.CancelReport(f.Start, Expense, "koreksi"); e != nil || f.Balance().Cash != 1900000 || f.Balance().Reserved != 500000 {
		t.Fatal(f.Balance(), e)
	}
	if e = f.CancelPlan("2026-12", Expense, "batal"); e != nil || f.Balance().Reserved != 0 {
		t.Fatal(e)
	}
	if e = f.CancelReport(f.Start, Income, ""); e == nil {
		t.Fatal("alasan wajib")
	}
	if e = f.CancelReport(f.Start, Income, "batal"); e != nil || f.Balance().Cash != 1000000 {
		t.Fatal(e)
	}
}
