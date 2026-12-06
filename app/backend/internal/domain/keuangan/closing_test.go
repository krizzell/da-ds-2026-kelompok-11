package keuangan

import "testing"

func TestCloseReopen(t *testing.T) {
	f := Finance{ID: "a", Opening: 1000000, Start: "2026-12-06"}
	if e := f.AddCategory("i", "Pelean 1A", Income, f.Start); e != nil {
		t.Fatal(e)
	}
	if e := f.AddCategory("e", "Biaya listrik", Expense, f.Start); e != nil {
		t.Fatal(e)
	}
	if e := f.SavePlan("2026-12", Expense, []Input{{"e", 500000, true}}, at("2026-12-01")); e != nil {
		t.Fatal(e)
	}
	if e := f.Close("2026-12", at("2027-01-07")); e == nil {
		t.Fatal("closed incomplete")
	}
	for _, w := range Weeks("2026-12") {
		for _, k := range []string{Income, Expense} {
			if e := f.SaveReport(w.ID, k, nil, at("2027-01-07")); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e := f.Close("2026-12", at("2027-01-07")); e != nil {
		t.Fatal(e)
	}
	if f.Balance().Reserved != 0 || f.Balance().Cash != 1000000 {
		t.Fatal(f.Balance())
	}
	if e := f.SaveReport(f.Start, Expense, []Input{{"e", 1, true}}, at("2027-01-07")); e == nil {
		t.Fatal("closed month edit")
	}
	if e := f.Reopen("2026-12"); e != nil {
		t.Fatal(e)
	}
	if f.Balance().Reserved != 500000 {
		t.Fatal(f.Balance())
	}
}
