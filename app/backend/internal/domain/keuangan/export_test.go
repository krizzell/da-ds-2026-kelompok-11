package keuangan

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func TestExports(t *testing.T) {
	f, e := SeedFinance("H-1657", at("2026-12-06"))
	if e != nil {
		t.Fatal(e)
	}
	sheets := ExportSheets(f, "2026-11")
	if len(sheets) != 5 {
		t.Fatal("sheet count")
	}
	raw, e := XLSXFile(sheets)
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		t.Fatal(e)
	}
	if len(z.File) != 9 {
		t.Fatal(len(z.File))
	}
	for _, p := range z.File {
		r, e := p.Open()
		if e != nil {
			t.Fatal(e)
		}
		d := xml.NewDecoder(r)
		for {
			_, e = d.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(p.Name, e)
			}
		}
		r.Close()
	}
	b, e := CSVFile(sheets)
	if e != nil {
		t.Fatal(e)
	}
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff")))
	rows, e := r.ReadAll()
	if e != nil || len(rows) < 10 || len(rows[0]) != 17 {
		t.Fatal(e, len(rows))
	}
	if csvSafe("=SUM(A1)") != "'=SUM(A1)" {
		t.Fatal("CSV injection")
	}
}
