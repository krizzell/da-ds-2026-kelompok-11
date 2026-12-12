package keuangan

import (
	"fmt"
	"testing"
)

func TestBatchCategoryAndReport(t *testing.T) {
	f := Finance{Start: "2026-12-06", Opening: 1000000, Version: 1}
	if e := f.AddCategory("a", "Pelean 1A", Income, f.Start); e != nil {
		t.Fatal(e)
	}
	next := Clone(f)
	n := 0
	id := func() (string, error) { n++; return fmt.Sprint("new", n), nil }
	now := at("2026-12-10")
	cmd := Change{Mode: "create", Week: f.Start, Kind: Income, NewCategories: []NewCategory{{ID: "tmp", Name: "Pelean Natal"}}, Rows: []Input{{"tmp", 1000000, true}}}
	if e := ApplyChange(&next, cmd, "report", now, id); e != nil {
		t.Fatal(e)
	}
	if len(f.Categories) != 1 || len(f.Reports) != 0 || len(next.Categories) != 2 || next.Balance().Cash != 1450000 {
		t.Fatal("clone or allocation failed")
	}
	r, _ := next.Report(f.Start, Income)
	if len(r.Rows) != 2 || r.Rows[0].Amount != 0 || r.Rows[1].Amount != 1000000 {
		t.Fatal(r)
	}
	if e := ApplyChange(&next, cmd, "report", now, id); e == nil {
		t.Fatal("duplicate create")
	}
	if e := ApplyChange(&next, Change{Kind: Income, Week: f.Start, Mode: "update", Rows: []Input{{"new1", 2000000, true}}}, "report", now, id); e != nil || len(next.Reports) != 1 || next.Balance().Cash != 1900000 {
		t.Fatal(e, next.Balance())
	}
}
func TestSeriesAndCustomExport(t *testing.T) {
	f := Finance{Start: "2026-12-06", Opening: 1000000}
	_ = f.AddCategory("a", "Pelean 1A", Income, f.Start)
	_ = f.AddCategory("b", "Pelean II", Income, f.Start)
	now := at("2026-12-10")
	if e := f.SaveReport(f.Start, Income, []Input{{"a", 1000000, true}}, now); e != nil {
		t.Fatal(e)
	}
	s, e := f.Series(SeriesRequest{From: "2026-12", To: "2026-12", Mode: "week", Kind: Income, Basis: "local", CategoryIDs: []string{"a"}}, now)
	if e != nil || len(s) != 1 || *s[0].Points[0].Value != 450000 || s[0].Points[1].Value != nil {
		t.Fatal(s, e)
	}
	q := ExportSelection{From: "2026-12", To: "2026-12", CategoryIDs: []string{"a"}, Tables: []string{"mingguan"}, Columns: map[string][]string{"mingguan": {"Kategori", "Huria 45%"}}}
	sh, e := f.CustomExport(q, now)
	if e != nil || len(sh) != 2 || len(sh[1].Rows) != 2 || sh[1].Rows[1][1] != "450000" {
		t.Fatal(sh, e)
	}
	if _, e := XLSXFile(sh); e != nil {
		t.Fatal(e)
	}
	q.Columns["mingguan"] = []string{"BAD"}
	if _, e := f.CustomExport(q, now); e == nil {
		t.Fatal("invalid export accepted")
	}
}
func TestTargetEstimateAndReminder(t *testing.T) {
	f := Finance{Start: "2026-12-06", Opening: 1000000}
	_ = f.AddCategory("a", "Pelean 1A", Income, f.Start)
	_ = f.AddCategory("b", "Biaya listrik", Expense, f.Start)
	now := at("2026-12-22")
	if e := f.SavePlan("2026-12", Income, []Input{{"a", 2000000, true}}, at("2026-12-01")); e != nil {
		t.Fatal(e)
	}
	for _, w := range Weeks("2026-12")[:3] {
		if e := f.SaveReport(w.ID, Income, []Input{{"a", 1000000, true}}, now); e != nil {
			t.Fatal(e)
		}
	}
	est := f.TargetEstimates("2026-12", now)
	if len(est) != 1 || !est[0].Risk || est[0].EstimatedFinal != 1800000 {
		t.Fatal(est)
	}
	if len(f.Reminders(now)) != 3 {
		t.Fatal(f.Reminders(now))
	}
	if e := f.CancelReport("2026-12-13", Income, "uji"); e != nil {
		t.Fatal(e)
	}
	if len(f.TargetEstimates("2026-12", now)) != 0 {
		t.Fatal("forecast on incomplete data")
	}
}
