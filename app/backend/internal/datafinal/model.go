package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"sort"
	"time"
)

// Fixed scenario contract derived from the exact two audited workbooks. Source
// gross values are retained in the private plan, never embedded in source code.
const ModelPlanSHA = "7fdfc51000f038f5aba6a216050e9f2861cb638d9d690bb88de299bed815b2bd"
const ModelAction = "s4-model-import"
const ModelBefore = "PG003-MODEL-1:" + ModelPlanSHA
const ModelReason = "PG003-MODEL-1: source gross projection and synthetic supplements; no verified historical allocation or central approval"
const ModelConfirm = "PG003-MODEL-SCENARIO"
const ModelFile = "balige_model_2023_2026.csv"

type ModelWeek struct {
	Week       string           `json:"week"`
	Amounts    map[string]int64 `json:"amounts"`
	SourceRows []struct {
		RecordID   string `json:"recordId"`
		CategoryID string `json:"categoryId"`
		Gross      int64  `json:"gross"`
	} `json:"sourceRows"`
}
type ModelPlan struct {
	Schema       string            `json:"schema"`
	SourceHashes map[string]string `json:"sourceHashes"`
	Weeks        []ModelWeek       `json:"weeks"`
	Excluded     []struct {
		Week   string `json:"week"`
		Rows   int    `json:"rows"`
		Reason string `json:"reason"`
	} `json:"excluded"`
}

func ReadModelPlan(path string) (ModelPlan, error) {
	var p ModelPlan
	raw, e := os.ReadFile(path)
	if e != nil {
		return p, e
	}
	if len(raw) > 2<<20 {
		return p, errors.New("Plan terlalu besar")
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != ModelPlanSHA {
		return p, errors.New("Checksum plan model tidak cocok; gunakan hasil audit workbook asli")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&p); e != nil {
		return p, e
	}
	return p, validateModelPlan(p)
}
func validateModelPlan(p ModelPlan) error {
	if p.Schema != "HKBP-PG003-MODEL-1" || len(p.Weeks) != 126 || len(p.Excluded) != 4 {
		return errors.New("Cakupan plan model tidak cocok")
	}
	weeks := map[string]bool{}
	ids := map[string]bool{}
	n := 0
	for _, w := range p.Weeks {
		day, e := k.Date(w.Week)
		if e != nil || day.Weekday() != time.Sunday || w.Week < "2023-01-01" || w.Week > "2025-08-31" || weeks[w.Week] {
			return errors.New("Minggu model tidak valid")
		}
		weeks[w.Week] = true
		totals := map[string]int64{}
		for _, r := range w.SourceRows {
			if r.RecordID == "" || ids[r.RecordID] || r.Gross <= 0 || r.Gross%20 != 0 || r.Gross > k.MaxMoney {
				return errors.New("Baris sumber model tidak valid")
			}
			ids[r.RecordID] = true
			totals[r.CategoryID] += r.Gross
			n++
		}
		if !reflect.DeepEqual(totals, w.Amounts) {
			return errors.New("Bruto sumber tidak rekonsiliasi")
		}
	}
	m := 0
	for _, w := range p.Excluded {
		if weeks[w.Week] || w.Reason != "CONFLICT_OR_DATE_REVIEW" || w.Rows <= 0 {
			return errors.New("Eksklusi model tidak valid")
		}
		weeks[w.Week] = true
		m += w.Rows
	}
	if n != 1847 || m != 108 {
		return errors.New("Jumlah sumber model tidak cocok")
	}
	return nil
}
func modelPristine(f k.Finance) bool {
	seed, e := k.NewFinalFinance(f.ID, f.Start, f.Opening)
	return e == nil && f.ID == "H-1657" && f.IsFinal() && f.Version == 1 && f.Start == "2023-01-01" && f.Opening == 300000 && sameCategories(f.Categories, seed.Categories) && len(f.Reports)+len(f.Plans)+len(f.Closed)+len(f.Approvals)+len(f.Targets)+len(f.FacilityPeriods) == 0
}

// BuildModel is an explicit modeled dataset, not a reconstruction of actual
// historical receipts. Missing/source-conflict weeks and all expense rows are
// synthetic. Source-week missing leaves are unchecked scenario zeros. All
// timestamps refer to the actual import, not a purported past recording date.
func BuildModel(before k.Finance, p ModelPlan, now time.Time) (k.Finance, error) {
	if !modelPristine(before) || k.Day(now) <= DemoCutoff {
		return k.Finance{}, errors.New("Model hanya untuk aggregate Balige awal kosong setelah cutoff")
	}
	if e := validateModelPlan(p); e != nil {
		return k.Finance{}, e
	}
	f := k.Clone(before)
	cats := []struct{ id, name, parent string }{
		{"I-KASUAL", "Pelean Kasual", ""}, {"I-ZENDING", "Sumbangan Zending dan Diakonia", ""}, {"I-PARTUMPOLON", "Pelean Partumpolon / Pamasumasuon", ""}, {"I-SERMON", "Pelean Sermon / PHD", ""}, {"I-PARTANGIANGAN", "Pelean Partangiangan", ""}, {"I-PERPULUHAN", "Perpuluhan", ""}, {"I-BULANAN", "Pelean Bulanan", ""}, {"I-SUMBANGAN", "Sumbangan dana khusus", ""}, {"I-HARI-BESAR", "Pelean hari besar", "I-IBADAH"}, {"I-PENJUALAN", "Penjualan", ""}, {"I-PEMBANGUNAN", "Dana pembangunan", ""}, {"I-ULAON", "Pelean Ulaon Nabadia", "I-IBADAH"}, {"I-KEGIATAN", "Penerimaan kegiatan", ""}, {"I-LAIN-IBADAH", "Pelean ibadah lainnya", "I-IBADAH"}, {"I-LAINNYA", "Persembahan lainnya", ""}}
	for _, c := range cats {
		if e := f.AddHierarchicalCategory(c.id, c.name, k.Income, c.parent, f.Start); e != nil {
			return k.Finance{}, e
		}
	}
	// Facility interval is part of the scenario. Turned OFF for periods after the
	// last available source month; actual historical ON/OFF status is unknown.
	f.FacilityPeriods = []k.WeekRange{{From: f.Start}}
	source := map[string]ModelWeek{}
	for _, w := range p.Weeks {
		source[w.Week] = w
	}
	day, _ := k.Date(f.Start)
	end, _ := k.Date(DemoCutoff)
	for ; !day.After(end); day = day.AddDate(0, 0, 7) {
		week := k.Day(day)
		if week == "2025-09-07" {
			f.FacilityPeriods[0].Until = week
		}
		w, has := source[week]
		amounts := w.Amounts
		unit, spending := scenarioUnits(f.ID, day, source)
		if !has {
			annual := int64(0)
			if day.Month() == time.November || day.Month() == time.December {
				annual = unit * 2
			}
			amounts = map[string]int64{"I-1A": unit * 3, "I-1B": unit * 2, "I-II": unit, "I-SM-GEREJA": unit / 5, "I-TAHUN": annual, "I-HAMULIATEON": unit / 2}
		}
		keys := []string{}
		for id := range amounts {
			keys = append(keys, id)
		}
		sort.Strings(keys)
		inputs := []k.Input{}
		var gross int64
		for _, id := range keys {
			inputs = append(inputs, k.Input{ID: id, Amount: amounts[id], Checked: true})
			gross += amounts[id]
		}
		if e := f.SaveReport(week, k.Income, inputs, now); e != nil {
			return k.Finance{}, fmt.Errorf("income %s: %w", week, e)
		}
		saved, _ := f.Report(week, k.Income)
		var actual, local int64
		for _, r := range saved.Rows {
			actual += r.Amount
			local += r.Local
		}
		if actual != gross {
			return k.Finance{}, errors.New("Bruto model tidak cocok sumber")
		}
		// Expenses use a separate weekly profile, capped at 70% of local receipts.
		values := []int64{spending / 4, spending / 8, spending / 2, spending}
		var sum int64
		for _, v := range values {
			sum += v
		}
		cap := local * 7 / 10
		if sum > cap {
			for j, v := range values {
				values[j] = v * cap / sum
			}
		}
		expenses := []k.Input{}
		for j, id := range []string{"E-LISTRIK", "E-AIR", "E-BANGUN", "E-KEGIATAN"} {
			expenses = append(expenses, k.Input{ID: id, Amount: values[j], Checked: true})
		}
		if e := f.SaveReport(week, k.Expense, expenses, now); e != nil {
			return k.Finance{}, fmt.Errorf("expense %s: %w", week, e)
		}
	}
	f.Version = 2
	return f, nil
}
func ModelCSV(f k.Finance, p ModelPlan) ([]byte, error) {
	if f.ID != "H-1657" {
		return nil, errors.New("Owner model tidak valid")
	}
	source := map[string]map[string]int64{}
	for _, w := range p.Weeks {
		source[w.Week] = w.Amounts
	}
	return scenarioCSV(f, "2023-01-01", func(r k.Report, row k.Row) string {
		if r.Kind == k.Income && source[r.Week][row.CategoryID] > 0 {
			return "MODEL_SOURCE_PG003"
		}
		return "MODEL_SYNTHETIC"
	})
}
func VerifyModelCSV(f k.Finance, p ModelPlan, path string) error {
	raw, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	want, e := ModelCSV(f, p)
	if e != nil {
		return e
	}
	return compareScenarioCSV(raw, want, 8<<20)
}
func SameModel(f k.Finance, a k.Audit, p ModelPlan) bool {
	if f.Version != 2 || a.Action != ModelAction || a.Actor != DemoActor || a.Before != ModelBefore || a.Reason != ModelReason {
		return false
	}
	at, e := time.Parse(time.RFC3339Nano, a.At)
	if e != nil {
		return false
	}
	seed, e := k.NewFinalFinance(f.ID, f.Start, f.Opening)
	if e != nil {
		return false
	}
	want, e := BuildModel(seed, p, at)
	if e != nil {
		return false
	}
	sortReports := func(rs []k.Report) []k.Report {
		v := append([]k.Report{}, rs...)
		sort.Slice(v, func(i, j int) bool {
			if v[i].Week != v[j].Week {
				return v[i].Week < v[j].Week
			}
			return v[i].Kind < v[j].Kind
		})
		return v
	}
	return sameCategories(f.Categories, want.Categories) && reflect.DeepEqual(sortReports(f.Reports), sortReports(want.Reports)) && reflect.DeepEqual(f.FacilityPeriods, want.FacilityPeriods) && len(f.Plans)+len(f.Closed)+len(f.Approvals)+len(f.Targets) == 0
}
