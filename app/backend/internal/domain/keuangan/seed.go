package keuangan

import (
	"fmt"
	"math/rand"
	"time"
)

// Simulation only: two church accounts, different categories, full historic months,
// most recent month deliberately incomplete, and some late submissions.
func SeedFinance(id string, asOf time.Time) (Finance, error) {
	f := Finance{ID: id, Version: 1, Opening: 12000000, Start: "2024-01-07", Categories: []Category{}, Reports: []Report{}, Plans: []Plan{}, Closed: []string{}, Audit: []Audit{}}
	namesIn := []string{"Pelean 1A", "Pelean II", "Pelean SM", "Hamuliateon", "Pelean Taon", "Pelean PHD Ina Senen", "Pelean Partangiangan"}
	namesOut := []string{"Biaya listrik", "Fotocopy", "ATK", "Partangiangan Bona Taon", "Biaya minum Parhalado", "Biaya PDAM", "Biaya sosial", "Biaya Natal"}
	seed := int64(1657)
	if id == "H-520" {
		seed = 520
		f.Opening = 8000000
		namesIn = []string{"Kolekte Minggu", "Iuran Tahunan", "Hamuliateon", "Pelean PHD Ina"}
		namesOut = []string{"Token PLN", "Biaya Natal", "Biaya PDAM", "Kegiatan Ina", "Biaya sosial"}
	}
	rng := rand.New(rand.NewSource(seed))
	for i, n := range namesIn {
		if e := f.AddCategory(fmt.Sprintf("I%02d", i+1), n, Income, f.Start); e != nil {
			return f, e
		}
	}
	for i, n := range namesOut {
		if e := f.AddCategory(fmt.Sprintf("E%02d", i+1), n, Expense, f.Start); e != nil {
			return f, e
		}
	}
	// New categories appear later; previous reports never get synthetic zeros for these.
	if Sunday(asOf) >= "2025-07-06" {
		if e := f.AddCategory("I90", "Pelean Natal", Income, "2025-07-06"); e != nil {
			return f, e
		}
		if e := f.AddCategory("E90", "Pemeliharaan inventaris", Expense, "2025-07-06"); e != nil {
			return f, e
		}
	}
	start, _ := Date("2024-01-01")
	current := Day(asOf)[:7]
	prevMonth := asOf.In(WIB).AddDate(0, -1, 0).Format("2006-01")
	// Use first day to avoid AddDate month overflow.
	firstCurrent, _ := time.ParseInLocation("2006-01", current, WIB)
	prevMonth = firstCurrent.AddDate(0, -1, 0).Format("2006-01")
	for m := start; m.Format("2006-01") <= current; m = m.AddDate(0, 1, 0) {
		month := m.Format("2006-01")
		ws := Weeks(month)
		if len(ws) == 0 {
			continue
		}
		planTime := m.Add(10 * time.Hour)
		if planTime.After(asOf) {
			planTime = asOf
		}
		ip, ep := []Input{}, []Input{}
		for _, c := range f.Categories {
			if !c.Active(ws[len(ws)-1].ID) {
				continue
			}
			if c.Kind == Income {
				ip = append(ip, Input{c.ID, int64(350000 + rng.Intn(600000)), true})
			} else {
				a := int64(180000 + rng.Intn(220000))
				if c.ID == "E03" || (c.Name == "Biaya Natal" && m.Month() != time.December) {
					a = 0
				}
				ep = append(ep, Input{c.ID, a, a > 0})
			}
		}
		if e := f.SavePlan(month, Income, ip, planTime); e != nil {
			return f, e
		}
		if e := f.SavePlan(month, Expense, ep, planTime); e != nil {
			return f, e
		}
		for wi, w := range ws {
			if w.ID < f.Start {
				continue
			}
			end, _ := Date(w.ID)
			saved := end.AddDate(0, 0, 2).Add(10 * time.Hour)
			if wi == 1 && m.Month()%4 == 0 {
				saved = end.AddDate(0, 0, 4).Add(10 * time.Hour)
			}
			if saved.After(asOf) {
				continue
			}
			ir, er := []Input{}, []Input{}
			for _, c := range f.Categories {
				if !c.Active(w.ID) {
					continue
				}
				if c.Kind == Income {
					a := int64(100000 + rng.Intn(350000))
					if rng.Intn(5) == 0 || (c.Name == "Pelean Natal" && m.Month() != time.December) || ((c.Name == "Pelean Taon" || c.Name == "Iuran Tahunan") && wi != 0) {
						a = 0
					}
					ir = append(ir, Input{c.ID, a, a > 0})
				} else {
					a := int64(18000 + rng.Intn(65000))
					if rng.Intn(4) == 0 || (c.Name == "Biaya Natal" && m.Month() != time.December) || (c.Name == "Partangiangan Bona Taon" && m.Month() != time.January) || (c.ID == "E03" && m.Month()%3 != 0) {
						a = 0
					}
					er = append(er, Input{c.ID, a, a > 0})
				}
			}
			if e := f.SaveReport(w.ID, Income, ir, saved); e != nil {
				return f, e
			}
			if month == prevMonth && wi == len(ws)-1 && id == "H-520" {
				continue
			}
			if e := f.SaveReport(w.ID, Expense, er, saved); e != nil {
				return f, e
			}
		}
		if month < prevMonth {
			if e := f.Close(month, m.AddDate(0, 1, 7)); e != nil {
				return f, e
			}
		}
	}
	return f, nil
}
