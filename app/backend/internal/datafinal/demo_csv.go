package datafinal

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	k "HKBP/internal/domain/keuangan"
)

const DemoCSVLimit = 2 << 20

// DemoFile names the public synthetic scenario, not historical source data.
func DemoFile(id string) string {
	switch id {
	case "H-520":
		return "simaremarejae_demo_2023_2026.csv"
	case "H-1657":
		return "balige_demo_2026.csv"
	default:
		return ""
	}
}

// DemoCSV is the canonical leaf-report projection of the very same Finance
// that the importer commits. Timestamps of import are intentionally excluded;
// no administrative approval or generated historical submission date is implied.
func DemoCSV(f k.Finance) ([]byte, error) {
	return scenarioCSV(f, DemoStart(f.ID), func(_ k.Report, _ k.Row) string { return "DEMO_SYNTHETIC" })
}
func scenarioCSV(f k.Finance, start string, origin func(k.Report, k.Row) string) ([]byte, error) {
	if DemoFile(f.ID) == "" || !f.IsFinal() || f.Version != 2 {
		return nil, errors.New("aggregate bukan kandidat demo v2")
	}
	name := "HKBP Balige"
	if f.ID == "H-520" {
		name = "HKBP Simaremare Jae"
	}
	reports := append([]k.Report(nil), f.Reports...)
	sort.Slice(reports, func(i, j int) bool {
		if reports[i].Week != reports[j].Week {
			return reports[i].Week < reports[j].Week
		}
		return reports[i].Kind < reports[j].Kind
	})
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if e := w.Write([]string{"record_id", "huria_id", "huria", "tahun", "bulan", "minggu_awal", "minggu_akhir", "jenis", "kategori_id", "induk_id", "kategori", "kelompok", "checked", "fasilitas", "nominal_rp", "huria_rp", "pusat_rp", "sumber_data", "aturan_alokasi", "versi_import"}); e != nil {
		return nil, e
	}
	seen := map[string]bool{}
	for _, r := range reports {
		day, e := k.Date(r.Week)
		if e != nil || day.Weekday() != time.Sunday || r.Week < start || r.Week > DemoCutoff || !k.ValidKind(r.Kind) {
			return nil, errors.New("periode atau jenis demo tidak valid")
		}
		rows := append([]k.Row(nil), r.Rows...)
		sort.Slice(rows, func(i, j int) bool { return rows[i].CategoryID < rows[j].CategoryID })
		for _, v := range rows {
			key := f.ID + "/" + r.Week + "/" + r.Kind + "/" + v.CategoryID
			if seen[key] || v.CategoryID == "" || v.Amount < 0 || v.Local < 0 || v.Central < 0 {
				return nil, errors.New("rincian demo tidak valid/ganda")
			}
			seen[key] = true
			rule := "PENGELUARAN"
			if r.Kind == k.Income {
				rule = "45/55"
				if v.Facility {
					rule = "100/0"
				}
				if v.Amount != v.Local+v.Central {
					return nil, errors.New("alokasi demo tidak rekonsiliasi")
				}
			}
			if e = w.Write([]string{key, f.ID, name, r.Week[:4], r.Week[:7], k.Day(day.AddDate(0, 0, -6)), r.Week, r.Kind, v.CategoryID, v.ParentID, v.Name, v.Group, strconv.FormatBool(v.Checked), strconv.FormatBool(v.Facility), strconv.FormatInt(v.Amount, 10), strconv.FormatInt(v.Local, 10), strconv.FormatInt(v.Central, 10), origin(r, v), rule, "2"}); e != nil {
				return nil, e
			}
		}
	}
	w.Flush()
	if e := w.Error(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}

// Compare cell values, not platform-specific CSV newline/BOM representation.
// Order, every row/field, explicit zero, identifiers and provenance must match.
func VerifyDemoCSV(f k.Finance, actual []byte) error {
	want, e := DemoCSV(f)
	if e != nil {
		return e
	}
	return compareScenarioCSV(actual, want, DemoCSVLimit)
}
func compareScenarioCSV(actual, want []byte, limit int) error {
	if len(actual) == 0 || len(actual) > limit {
		return errors.New("ukuran CSV demo tidak valid")
	}
	parse := func(b []byte) ([][]string, error) {
		return csv.NewReader(strings.NewReader(strings.TrimPrefix(string(b), "\ufeff"))).ReadAll()
	}
	a, e := parse(actual)
	if e != nil {
		return errors.New("format CSV demo tidak valid")
	}
	b, e := parse(want)
	if e != nil {
		return e
	}
	if !reflect.DeepEqual(a, b) {
		return errors.New("CSV demo berbeda dari aggregate; jangan import atau overwrite")
	}
	return nil
}

func VerifyDemoFile(dir string, f k.Finance) error {
	name := DemoFile(f.ID)
	if name == "" {
		return errors.New("owner demo tidak valid")
	}
	p := filepath.Join(dir, name)
	info, e := os.Stat(p)
	if e != nil || !info.Mode().IsRegular() || info.Size() > DemoCSVLimit {
		return fmt.Errorf("CSV demo tidak tersedia/valid: %s", name)
	}
	raw, e := os.ReadFile(p)
	if e != nil {
		return e
	}
	if e = VerifyDemoCSV(f, raw); e != nil {
		return fmt.Errorf("%s: %w", name, e)
	}
	return nil
}
