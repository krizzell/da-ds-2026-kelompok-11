// Package datafinal is the offline S4 data path. Demo values are generated,
// never represented as reconciled warta or an administrative Pusat decision.
package datafinal

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"time"

	k "HKBP/internal/domain/keuangan"
)

const DemoAction = "s4-demo-import"
const DemoActor = "S4-DATA-ENGINEERING"
const DemoReason = "S4-DEMO-V1: synthetic scenario only; no real warta, bank receipt or central approval"
const DemoCutoff = "2026-11-29"
const DemoConfirm = "S4-DEMO-NOT-REAL"

func DemoStart(id string) string {
	switch id {
	case "H-520":
		return "2023-01-01"
	case "H-1657":
		return "2026-01-04"
	}
	return ""
}

func sameCategories(a, b []k.Category) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]k.Category{}
	for _, c := range a {
		if _, ok := m[c.ID]; ok {
			return false
		}
		m[c.ID] = c
	}
	for _, c := range b {
		if !reflect.DeepEqual(m[c.ID], c) {
			return false
		}
	}
	return true
}

// BuildDemo requires the original empty aggregate, never overwrites a real or
// partially edited history. All report dates and amounts are deterministic;
// FirstSaved is the actual import time, not a reconstructed submission date.
func BuildDemo(before k.Finance, now time.Time) (k.Finance, error) {
	start := DemoStart(before.ID)
	if start == "" || !before.IsFinal() || before.Version != 1 || before.Start != "2023-01-01" || before.Opening != 300000 || len(before.Reports)+len(before.Plans)+len(before.Closed)+len(before.Approvals)+len(before.Targets)+len(before.FacilityPeriods) != 0 {
		return k.Finance{}, errors.New("Demo hanya untuk dua aggregate awal yang masih kosong dan opening Rp300.000")
	}
	seed, e := k.NewFinalFinance(before.ID, before.Start, before.Opening)
	if e != nil || !sameCategories(before.Categories, seed.Categories) {
		return k.Finance{}, errors.New("Master kategori awal telah berubah")
	}
	if k.Day(now) <= DemoCutoff {
		return k.Finance{}, errors.New("Cutoff demo belum berakhir")
	}
	f := k.Clone(before)
	day, _ := k.Date(start)
	end, _ := k.Date(DemoCutoff)
	for ; !day.After(end); day = day.AddDate(0, 0, 7) {
		unit, spending := scenarioUnits(f.ID, day, nil)
		annual := int64(0)
		if day.Month() == time.November || day.Month() == time.December {
			annual = unit * 2
		}
		income := []k.Input{{ID: "I-1A", Amount: unit * 3, Checked: true}, {ID: "I-1B", Amount: unit * 2, Checked: true}, {ID: "I-II", Amount: unit, Checked: true}, {ID: "I-SM-GEREJA", Amount: unit / 5, Checked: true}, {ID: "I-TAHUN", Amount: annual, Checked: true}, {ID: "I-HAMULIATEON", Amount: unit / 2, Checked: true}}
		expense := []k.Input{{ID: "E-LISTRIK", Amount: spending / 4, Checked: true}, {ID: "E-AIR", Amount: spending / 8, Checked: true}, {ID: "E-BANGUN", Amount: spending / 2, Checked: true}, {ID: "E-KEGIATAN", Amount: spending, Checked: true}}
		week := k.Day(day)
		if e = f.SaveReport(week, k.Income, income, now); e != nil {
			return k.Finance{}, fmt.Errorf("income %s: %w", week, e)
		}
		if e = f.SaveReport(week, k.Expense, expense, now); e != nil {
			return k.Finance{}, fmt.Errorf("expense %s: %w", week, e)
		}
	}
	f.Version = before.Version + 1
	return f, nil
}

// SameDemo verifies an already published import against deterministic content
// and its real import timestamp. It never treats arbitrary version 2 as ours.
func SameDemo(f k.Finance, audit k.Audit) bool {
	if f.Version != 2 || audit.Action != DemoAction || audit.Actor != DemoActor || audit.Reason != DemoReason || audit.Before != "S4-DEMO-V1" {
		return false
	}
	now, e := time.Parse(time.RFC3339Nano, audit.At)
	if e != nil {
		return false
	}
	seed, e := k.NewFinalFinance(f.ID, f.Start, f.Opening)
	if e != nil {
		return false
	}
	want, e := BuildDemo(seed, now)
	if e != nil {
		return false
	}
	sortReports := func(rs []k.Report) []k.Report {
		out := append([]k.Report{}, rs...)
		sort.Slice(out, func(i, j int) bool {
			if out[i].Week != out[j].Week {
				return out[i].Week < out[j].Week
			}
			return out[i].Kind < out[j].Kind
		})
		return out
	}
	return sameCategories(f.Categories, want.Categories) && reflect.DeepEqual(sortReports(f.Reports), sortReports(want.Reports)) && len(f.Plans)+len(f.Closed)+len(f.Approvals)+len(f.Targets)+len(f.FacilityPeriods) == 0
}

// Origin never calls a demo period verified real data, even after edits.
// The original import must be proven from the published version 2 snapshot.
func Origin(r k.Report, original map[string]k.Report, known bool) string {
	if !known {
		return "UNKNOWN_ORIGIN"
	}
	if old, ok := original[r.Week+"/"+r.Kind]; ok {
		if reflect.DeepEqual(old, r) {
			return "DEMO_SYNTHETIC"
		}
		return "DEMO_EDITED"
	}
	return "MANUAL_UNVERIFIED"
}
