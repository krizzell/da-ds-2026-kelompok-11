package keuangan

import "testing"

func TestFacilityEffectiveLastWeekAndCorrection(t *testing.T) {
	f := finalFixture(t)
	now := at("2026-12-12")
	mustOK(t, f.SaveReport("2026-12-06", Income, []Input{{ID: "I-1A", Amount: 100000, Checked: true}}, now))
	mustOK(t, f.SetFacility(true, now))
	mustOK(t, f.ActivateFacilityFrom("2026-12-06", now))
	mustOK(t, f.AddFacilitySubcategory("F-NEW", "Sewa Sound", "2026-12-06", now))
	if f.FacilityActive("2026-11-29") || !f.FacilityActive("2026-12-06") {
		t.Fatal("interval")
	}
	before := f.Balance().Cash
	mustOK(t, f.SaveReport("2026-12-06", Income, []Input{{ID: "I-1A", Amount: 100000, Checked: true}, {ID: "F-NEW", Amount: 85000, Checked: true}}, now))
	r, _ := f.Report("2026-12-06", Income)
	var central int64
	for _, x := range r.Rows {
		central += x.Central
	}
	if central != 55000 || f.Balance().Cash-before != 85000 {
		t.Fatalf("central %d cash %d", central, f.Balance().Cash-before)
	}
}
func TestFacilityEffectiveGuard(t *testing.T) {
	f := finalFixture(t)
	now := at("2026-12-12")
	f.Closed = []string{"2026-11"}
	for _, w := range []string{"2026-11-29", "2026-12-20", "2026-12-05", "2026-10-25"} {
		mustFail(t, f.ActivateFacilityFrom(w, now))
	}
	if len(f.FacilityPeriods) != 0 {
		t.Fatal("mutated")
	}
}
