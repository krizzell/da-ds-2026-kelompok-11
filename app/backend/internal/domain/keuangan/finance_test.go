package keuangan

import (
	"testing"
	"time"
)

func at(s string) time.Time {
	d, e := Date(s)
	if e != nil {
		panic(e)
	}
	return d.Add(12 * time.Hour)
}
func TestCalendar(t *testing.T) {
	ws := Weeks("2026-12")
	if len(ws) != 4 || ws[0].Start != "2026-11-30" || ws[0].Deadline != "2026-12-09" || Weeks("2027-01")[0].Start != "2026-12-28" {
		t.Fatal(ws)
	}
	if Status(ws[0], Report{}, false, at("2026-12-10")) != "TERLAMBAT_BELUM_LAPOR" {
		t.Fatal("deadline")
	}
}
func TestReserveAndEdit(t *testing.T) {
	f := Finance{ID: "a", Opening: 1000000, Start: "2026-12-06"}
	if e := f.AddCategory("x", "Biaya listrik", Expense, f.Start); e != nil {
		t.Fatal(e)
	}
	if e := f.AddCategory("y", "Fotocopy", Expense, f.Start); e != nil {
		t.Fatal(e)
	}
	if e := f.SavePlan("2026-12", Expense, []Input{{"x", 500000, true}}, at("2026-12-07")); e != nil {
		t.Fatal(e)
	}
	if f.Balance() != (Balance{1000000, 500000, 500000}) {
		t.Fatal(f.Balance())
	}
	if e := f.SaveReport(f.Start, Expense, []Input{{"x", 300000, true}}, at("2026-12-08")); e != nil {
		t.Fatal(e)
	}
	if f.Balance() != (Balance{700000, 200000, 500000}) {
		t.Fatal(f.Balance())
	}
	old, _ := f.Report(f.Start, Expense)
	if len(old.Rows) != 2 || old.Rows[1].Amount != 0 {
		t.Fatal(old)
	}
	if e := f.SaveReport(f.Start, Expense, []Input{{"x", 400000, true}}, at("2026-12-10")); e != nil {
		t.Fatal(e)
	}
	r, _ := f.Report(f.Start, Expense)
	if len(f.Reports) != 1 || r.FirstSaved != old.FirstSaved || f.Balance().Cash != 600000 {
		t.Fatal(r)
	}
	if e := f.SavePlan("2026-12", Expense, []Input{{"x", 500000, true}, {"y", 600000, true}}, at("2026-12-10")); e == nil {
		t.Fatal("overreserve")
	}
	if f.Balance().Available != 500000 {
		t.Fatal(f.Balance())
	}
}
func TestAllocation(t *testing.T) {
	rows := []Row{{CategoryID: "a", Amount: 1}, {CategoryID: "b", Amount: 1}, {CategoryID: "c", Amount: 3}}
	Allocate(rows)
	var central, local int64
	for _, r := range rows {
		central += r.Central
		local += r.Local
		if r.Central+r.Local != r.Amount {
			t.Fatal(r)
		}
	}
	if central != 3 || local != 2 {
		t.Fatal(rows)
	}
}
func TestNoHistoryZeros(t *testing.T) {
	f := Finance{Start: "2026-12-06", Opening: 0}
	f.AddCategory("a", "Pelean 1A", Income, f.Start)
	f.AddCategory("b", "Pelean II", Income, "2026-12-13")
	if e := f.SaveReport(f.Start, Income, []Input{{"a", 100, true}}, at("2026-12-07")); e != nil {
		t.Fatal(e)
	}
	if len(f.Reports[0].Rows) != 1 {
		t.Fatal(f.Reports)
	}
	if _, ok := f.Report("2026-12-13", Income); ok {
		t.Fatal("fabricated")
	}
}
func TestBadInput(t *testing.T) {
	f := Finance{Start: "2026-12-06"}
	f.AddCategory("a", "Pelean 1A", Income, f.Start)
	for _, in := range [][]Input{{{"a", -1, true}}, {{"a", 100, false}}, {{"b", 1, true}}, {{"a", 1, true}, {"a", 1, true}}} {
		if f.SaveReport(f.Start, Income, in, at("2026-12-07")) == nil {
			t.Fatal(in)
		}
	}
}
