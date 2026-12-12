package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"testing"
)

func TestMonthlyEnvelopesAndWeeklyVariation(t *testing.T) {
	for _, owner := range []string{"H-520", "H-1657"} {
		income, expense := map[int64]bool{}, map[int64]bool{}
		var a, b int64
		for _, week := range k.Weeks("2026-11") {
			day, _ := k.Date(week.ID)
			i, e := scenarioUnits(owner, day, nil)
			income[i], expense[e] = true, true
			a += i
			b += e
		}
		if len(income) != 5 || len(expense) != 5 || a != b {
			t.Fatalf("%s: profil November tidak konsisten", owner)
		}
		if owner == "H-1657" && a != 8400000 {
			t.Fatal("total berubah")
		}
	}
}
