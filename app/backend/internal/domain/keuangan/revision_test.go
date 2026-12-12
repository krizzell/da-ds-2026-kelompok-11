package keuangan

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

func TestRevisionPreservesHistoricCategory(t *testing.T) {
	f := Finance{Start: "2026-12-06", Opening: 1000000}
	if err := f.AddCategory("a", "Pelean 1A", Income, f.Start); err != nil {
		t.Fatal(err)
	}
	if err := f.AddCategory("a", "Pelean lain", Income, f.Start); err == nil {
		t.Fatal("duplicate ID")
	}
	if err := f.AddCategory("b", "Pelean\x01", Income, f.Start); err == nil {
		t.Fatal("control character")
	}
	if err := f.SaveReport(f.Start, Income, []Input{{"a", 100000, true}}, at("2026-12-07")); err != nil {
		t.Fatal(err)
	}
	f.Categories[0].Name = "Pelean Minggu"
	f.Categories[0].Group = "Nama baru"
	if err := f.SaveReport(f.Start, Income, []Input{{"a", 200000, true}}, at("2026-12-10")); err != nil {
		t.Fatal(err)
	}
	r, _ := f.Report(f.Start, Income)
	if r.Rows[0].Name != "Pelean 1A" || r.Rows[0].Group != "Persembahan ibadah" || len(f.Reports) != 1 {
		t.Fatal(r)
	}
	if f.Balance().Cash != 1090000 {
		t.Fatal(f.Balance())
	}
}
func TestRevisionAnnualExport(t *testing.T) {
	f, e := SeedFinance("H-1657", at("2026-12-06"))
	if e != nil {
		t.Fatal(e)
	}
	sheets, e := ExportPeriod(f, "2026", at("2026-12-06"))
	if e != nil || len(sheets) != 60 {
		t.Fatal(len(sheets), e)
	}
	b, e := CSVFile(sheets)
	if e != nil {
		t.Fatal(e)
	}
	rows, e := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff"))).ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	months := map[string]bool{}
	for _, r := range rows[1:] {
		if r[0] == "Ringkasan" {
			months[r[1]] = true
		}
	}
	if len(months) != 12 {
		t.Fatal(months)
	}
	x, e := XLSXFile(sheets)
	if e != nil || !bytes.HasPrefix(x, []byte("PK")) {
		t.Fatal(e)
	}
	if _, e = ExportPeriod(f, "2027", at("2026-12-06")); e == nil {
		t.Fatal("future year")
	}
}
