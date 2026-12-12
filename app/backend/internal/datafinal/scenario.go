package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"time"
)

// Relative P10/P25/P40/P60/P75 of 126 audited Balige weekly totals,
// expressed as percentages of their median. No source amounts are exported.
// Use a different deterministic permutation for each month, owner and flow.
// Allocate the old monthly envelope in integer Rp200 units, so the simulated
// category splits and 45/55 allocation remain exact. Never alter source income.
func scenarioUnits(owner string, day time.Time, source map[string]ModelWeek) (int64, int64) {
	profile := [...]int64{82, 89, 97, 104, 113}
	first := day.AddDate(0, 0, -7*((day.Day()-1)/7))
	offset, scale := 0, int64(100)
	if owner == "H-1657" {
		offset, scale = 2, 160
	}
	anchor := time.Date(2023, 1, 1, 0, 0, 0, 0, k.WIB)
	if owner == "H-1657" && day.Year() == 2026 {
		anchor = time.Date(2026, 1, 4, 0, 0, 0, 0, k.WIB)
	}
	allocate := func(expense bool) int64 {
		var total, before, weight, denom int64
		for w := first; w.Month() == day.Month() && k.Day(w) <= DemoCutoff; w = w.AddDate(0, 0, 7) {
			if _, present := source[k.Day(w)]; present && !expense {
				continue
			}
			i := int(w.Sub(anchor).Hours() / 168)
			legacy := 80 + (w.Year()-2023)*7 + i%13 - 6 + (i*37+11)%19
			total += int64(legacy) * scale / 2
			ordinal := (w.Day() - 1) / 7
			seed := offset + int(w.Month()) + w.Year()
			idx := seed + ordinal*2
			if expense {
				idx = seed + 3 + ordinal*3
			}
			v := profile[idx%len(profile)]
			if w.Before(day) {
				before += v
			}
			if w.Equal(day) {
				weight = v
			}
			denom += v
		}
		if weight == 0 {
			return 0
		}
		return 200 * (total*(before+weight)/denom - total*before/denom)
	}
	return allocate(false), allocate(true)
}
