package keuangan

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"io"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type exportXMLCell struct {
	Ref     string  `xml:"r,attr"`
	Type    string  `xml:"t,attr"`
	Value   string  `xml:"v"`
	Text    string  `xml:"is>t"`
	Formula *string `xml:"f"`
}
type exportXMLSheet struct {
	Rows []struct {
		Cells []exportXMLCell `xml:"c"`
	} `xml:"sheetData>row"`
}

func exportParts(t *testing.T, payload []byte) map[string][]byte {
	t.Helper()
	z, e := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	mustOK(t, e)
	out := map[string][]byte{}
	for _, f := range z.File {
		r, e := f.Open()
		mustOK(t, e)
		raw, e := io.ReadAll(r)
		mustOK(t, e)
		mustOK(t, r.Close())
		// Parse every XML part, including relationships, and ensure it is well-formed.
		dec := xml.NewDecoder(bytes.NewReader(raw))
		for {
			_, e := dec.Token()
			if e == io.EOF {
				break
			}
			mustOK(t, e)
		}
		out[f.Name] = raw
	}
	return out
}
func exportSheetXML(t *testing.T, parts map[string][]byte, n string) exportXMLSheet {
	t.Helper()
	var s exportXMLSheet
	mustOK(t, xml.Unmarshal(parts["xl/worksheets/sheet"+n+".xml"], &s))
	return s
}
func exportReadCSV(t *testing.T, b []byte) [][]string {
	t.Helper()
	if !bytes.HasPrefix(b, []byte("\xef\xbb\xbf")) {
		t.Fatal("missing BOM")
	}
	r, e := csv.NewReader(bytes.NewReader(b[3:])).ReadAll()
	mustOK(t, e)
	return r
}
func cellValue(c exportXMLCell) string {
	if c.Type == "inlineStr" {
		return c.Text
	}
	return c.Value
}

func TestFinalExportReconcilesDatasetAndNulls(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	mustOK(t, f.SaveReport("2026-11-01", Income, []Input{{"I-1A", 10000001, true}, {"F-SEWA-GEDUNG", 2000000, true}}, at("2026-11-02")))
	mustOK(t, f.SaveReport("2026-11-08", Income, nil, at("2026-11-09")))
	mustOK(t, f.SaveReport("2026-11-01", Expense, []Input{{"E-LISTRIK", 1000000, true}}, at("2026-11-02")))
	before := Clone(f)
	for _, tc := range []struct {
		kind, basis string
		ids         []string
	}{{Income, "gross", []string{"I-IBADAH", "I-1A", FacilityRootID}}, {Income, "local", nil}, {Income, "central", nil}, {Expense, "gross", nil}} {
		t.Run(tc.kind+"-"+tc.basis, func(t *testing.T) {
			d := mustDataset(t, f, FinalDatasetRequest{From: "2026-11-01", To: "2026-11-22", Mode: "week", Kind: tc.kind, Basis: tc.basis, CategoryIDs: tc.ids}, at("2026-11-23"))
			raw, e := FinalDatasetCSV(f.ID, 17, d)
			mustOK(t, e)
			rows := exportReadCSV(t, raw)
			x, e := FinalDatasetXLSX(f.ID, 17, "2026-11-23", d)
			mustOK(t, e)
			parts := exportParts(t, x)
			if len(parts) != 9 {
				t.Fatal("package parts", len(parts))
			}
			table := exportSheetXML(t, parts, "3")
			periods := exportSheetXML(t, parts, "2")
			obs := exportSheetXML(t, parts, "4")
			summary := exportSheetXML(t, parts, "1")
			if len(rows) != 1+len(d.Periods)*len(d.Series) || len(table.Rows) != len(rows) || len(obs.Rows) != len(d.Observations)+1 || len(periods.Rows) != len(d.Periods)+1 {
				t.Fatal("grain mismatch")
			}
			var sum, periodSum, obsSum int64
			zeros, missing := 0, 0
			k := 1
			for _, s := range d.Series {
				for _, p := range s.Points {
					row := rows[k]
					cells := table.Rows[k].Cells
					if row[0] != f.ID || row[1] != "17" || row[7] != p.Period || row[8] != s.Category.ID || row[14] != strconv.Itoa(p.ExpectedCells) || row[15] != strconv.Itoa(p.ObservedCells) || row[13] != cellValue(cells[13]) {
						t.Fatal("row mismatch", row)
					}
					if p.Value == nil {
						missing++
						if row[13] != "" || cells[13].Value != "" {
							t.Fatal("missing became zero")
						}
					} else {
						sum += *p.Value
						if *p.Value == 0 {
							zeros++
						}
						if row[13] != num(*p.Value) || cells[13].Type != "n" {
							t.Fatal("number mismatch")
						}
					}
					k++
				}
			}
			for i, p := range d.Periods {
				if p.Selected.Value != nil {
					periodSum += *p.Selected.Value
					if cellValue(periods.Rows[i+1].Cells[1]) != num(*p.Selected.Value) {
						t.Fatal("period")
					}
				} else if cellValue(periods.Rows[i+1].Cells[1]) != "" {
					t.Fatal("period null")
				}
			}
			for i, o := range d.Observations {
				obsSum += o.Value
				if cellValue(obs.Rows[i+1].Cells[10]) != num(o.Value) {
					t.Fatal("observation")
				}
			}
			if d.Total.Value == nil || sum != *d.Total.Value || periodSum != sum || obsSum != sum || missing == 0 || zeros == 0 {
				t.Fatal("totals or coverage", sum, periodSum, obsSum, missing, zeros)
			}
			found := false
			for _, r := range summary.Rows {
				if cellValue(r.Cells[0]) == "Total nominal (Rp)" {
					found = true
					if cellValue(r.Cells[1]) != num(sum) {
						t.Fatal("summary")
					}
				}
			}
			if !found {
				t.Fatal("missing total")
			}
			for name, raw := range parts {
				if strings.Contains(string(raw), "<f>") || strings.Contains(name, "externalLink") || strings.Contains(name, "vbaProject") {
					t.Fatal("unsafe formula/external content")
				}
			}
		})
	}
	if !reflect.DeepEqual(before, f) {
		t.Fatal("export changed finance")
	}
}
func TestFinalExportTextAndExactPrecision(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	mustOK(t, f.AddHierarchicalCategory("TEST-FORMULA", "=1+1", Income, "", "2026-11-01"))
	mustOK(t, f.SaveReport("2026-11-01", Income, []Input{{"TEST-FORMULA", 123, true}}, at("2026-11-02")))
	d := mustDataset(t, f, readQuery("2026-11-01", "2026-11-02", "week", Income, "gross", "TEST-FORMULA"), at("2026-11-02"))
	// Synthetic precision-only fixture, beyond Excel's 15 decimal digits.
	// No actual report is altered or created by this test adjustment.
	exact := int64(9007199254740991)
	d.Series[0].Points[0].Value = &exact
	d.Periods[0].Selected.Value = &exact
	d.Observations[0].Value = exact
	d.Total.Value = &exact
	d.Series[0].Category.Name = "=1+1"
	d.Series[0].Category.Group = "_x0041_ & <tag>"
	raw, e := FinalDatasetCSV("00123", exact, d)
	mustOK(t, e)
	rows := exportReadCSV(t, raw)
	if rows[1][9] != "'=1+1" || rows[1][13] != num(exact) || rows[1][0] != "00123" {
		t.Fatal(rows)
	}
	b, e := FinalDatasetXLSX("00123", exact, "2026-11-02", d)
	mustOK(t, e)
	parts := exportParts(t, b)
	cells := exportSheetXML(t, parts, "3").Rows[1].Cells
	if cells[0].Type != "inlineStr" || cellValue(cells[0]) != "00123" || cells[1].Type != "inlineStr" || cellValue(cells[1]) != num(exact) || cells[9].Type != "inlineStr" || cellValue(cells[9]) != "=1+1" || cells[9].Formula != nil || cells[13].Type != "inlineStr" || cellValue(cells[13]) != num(exact) || cells[10].Text != "_x005F_x0041_ & <tag>" {
		t.Fatal(cells)
	}
	for _, s := range []string{"=1+1", "+2", "-2", "@test", "\t=1", "\r1", "\ufeff=2", "\u200b=1", "\uff1d1", " a"} {
		if finalCSVText(s) != "'"+s {
			t.Fatal("unsafe text", s)
		}
	}
	for _, s := range []string{"", "Pelean 1A", "H-1", "123", "a,b\"c"} {
		if finalCSVText(s) != s {
			t.Fatal("changed safe text", s)
		}
	}
}
func TestFinalExportEmptySelectionAndMissing(t *testing.T) {
	f := readFixture(t, "2026-11-01")
	q := readQuery("2026-11-01", "2026-11-30", "month", Income, "gross")
	q.CategoryIDs = []string{}
	d := mustDataset(t, f, q, at("2026-12-01"))
	raw, e := FinalDatasetCSV(f.ID, f.Version, d)
	mustOK(t, e)
	if len(exportReadCSV(t, raw)) != 1 {
		t.Fatal("clear selection exported all")
	}
	b, e := FinalDatasetXLSX(f.ID, f.Version, "2026-12-01", d)
	mustOK(t, e)
	parts := exportParts(t, b)
	if len(exportSheetXML(t, parts, "3").Rows) != 1 || len(exportSheetXML(t, parts, "4").Rows) != 1 || cellValue(exportSheetXML(t, parts, "2").Rows[1].Cells[1]) != "" {
		t.Fatal("clear selection fabricated rows")
	}
	q.CategoryIDs = nil
	d = mustDataset(t, f, q, at("2026-12-01"))
	raw, e = FinalDatasetCSV(f.ID, 1, d)
	mustOK(t, e)
	for _, r := range exportReadCSV(t, raw)[1:] {
		if r[13] != "" || r[15] != "0" {
			t.Fatal("fabricated zero", r)
		}
	}
}
