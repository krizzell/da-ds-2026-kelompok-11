package datafinal

import (
	"bytes"
	"encoding/csv"
	"path/filepath"
	"testing"
	"time"

	k "HKBP/internal/domain/keuangan"
)

func demoForCSV(t *testing.T, id string, now time.Time) k.Finance {
	t.Helper()
	f, e := k.NewFinalFinance(id, "2023-01-01", 300000)
	if e != nil {
		t.Fatal(e)
	}
	f, e = BuildDemo(f, now)
	if e != nil {
		t.Fatal(e)
	}
	return f
}
func TestBundledDemoCSV(t *testing.T) {
	for _, tc := range []struct {
		id   string
		rows int
	}{{"H-520", 2050}, {"H-1657", 480}} {
		t.Run(tc.id, func(t *testing.T) {
			f := demoForCSV(t, tc.id, time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
			if e := VerifyDemoFile(filepath.Join("..", "..", "..", "..", "data", "synthetic"), f); e != nil {
				t.Fatal(e)
			}
			raw, e := DemoCSV(f)
			if e != nil {
				t.Fatal(e)
			}
			records, e := csv.NewReader(bytes.NewReader(raw)).ReadAll()
			if e != nil || len(records) != tc.rows+1 {
				t.Fatal("row count", e, len(records))
			}
			later := demoForCSV(t, tc.id, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
			if e = VerifyDemoCSV(later, raw); e != nil {
				t.Fatal("actual import timestamp changed projection", e)
			}
			windows := append([]byte{0xef, 0xbb, 0xbf}, bytes.ReplaceAll(raw, []byte("\n"), []byte("\r\n"))...)
			if e = VerifyDemoCSV(f, windows); e != nil {
				t.Fatal("BOM or Windows newline", e)
			}
			for _, bad := range [][]byte{nil, raw[:len(raw)-10], bytes.Replace(raw, []byte("DEMO_SYNTHETIC"), []byte("REAL"), 1), bytes.Replace(raw, []byte(",45/55,"), []byte(",100/0,"), 1)} {
				if VerifyDemoCSV(f, bad) == nil {
					t.Fatal("invalid CSV accepted")
				}
			}
			// The actual committed report values must match, not just counts/totals.
			f.Reports[0].Rows[0].Amount++
			if VerifyDemoCSV(f, raw) == nil {
				t.Fatal("changed amount accepted")
			}
		})
	}
}
