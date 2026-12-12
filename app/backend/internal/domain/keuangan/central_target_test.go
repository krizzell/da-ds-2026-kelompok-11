package keuangan

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"
)

// Synthetic test fixture only. Each month distributes integer multiples of
// Rp100 across its calendar weeks so each central total is exactly predictable.
func fillAnnualCycle(t *testing.T, f *Finance, endYear int, grossPerMonth int64) {
	t.Helper()
	months, e := cycleMonths(endYear)
	mustOK(t, e)
	for _, m := range months {
		ws := Weeks(m)
		for i, w := range ws {
			if w.ID < f.Start {
				continue
			}
			amount := int64(0)
			if i == 0 {
				amount = grossPerMonth
			}
			d, e := Date(w.ID)
			mustOK(t, e)
			mustOK(t, f.SaveReport(w.ID, Income, []Input{{"I-1A", amount, true}}, d.AddDate(0, 0, 1).Add(12*time.Hour)))
			f.Version++
		}
		d, e := time.ParseInLocation("2006-01", m, WIB)
		mustOK(t, e)
		approveFixture(t, f, m, d.AddDate(0, 1, 1).Add(12*time.Hour))
	}
}
func targetFixture(t *testing.T, a, b int64) Finance {
	t.Helper()
	f, e := NewFinalFinance("TARGET-HURIA", Weeks("2023-12")[0].ID, 0)
	mustOK(t, e)
	fillAnnualCycle(t, &f, 2024, a)
	fillAnnualCycle(t, &f, 2025, b)
	return f
}
func TestAnnualTargetGrowthAndBasisSnapshot(t *testing.T) {
	f := targetFixture(t, 10000000, 12000000)
	now := at("2025-12-03")
	r, e := f.RecommendAnnualTarget(2026, now)
	mustOK(t, e)
	if r.Method != GrowthMethod || !r.A.Complete || !r.B.Complete || r.A.From != "2023-12-01" || r.A.Until != "2024-11-30" || *r.A.Total != 66000000 || *r.B.Total != 79200000 || *r.Delta != 13200000 || math.Abs(*r.GrowthPercent-20) > 1e-8 || *r.Suggested != 95040000 {
		t.Fatal(r)
	}
	mustFail(t, f.SetAnnualTarget(2026, 96000000, f.Version, "PUSAT-TEST", "", now))
	mustOK(t, f.SetAnnualTarget(2026, 96000000, f.Version, "PUSAT-TEST", "Kebijakan", now))
	f.Version++
	p, e := f.TargetProgress(2026, now)
	mustOK(t, e)
	if p.Actual.Total != nil || p.AchievementPercent != nil || p.Gap != nil || p.Target.Amount != 96000000 || *p.Target.Basis.Suggested != 95040000 {
		t.Fatal(p)
	}
	// Changing one historic acceptance changes the live basis, not the saved decision.
	mustOK(t, f.ReopenCentralMonth("2025-11", f.Version, "PUSAT-TEST", "Koreksi", now))
	f.Version++
	r, e = f.RecommendAnnualTarget(2026, now)
	mustOK(t, e)
	if r.Suggested != nil || r.B.Complete || r.B.AcceptedMonths != 11 {
		t.Fatal(r)
	}
	p, e = f.TargetProgress(2026, now)
	mustOK(t, e)
	if p.Target.Amount != 96000000 || *p.Target.Basis.Suggested != 95040000 || p.Target.Basis.B.AcceptedMonths != 12 {
		t.Fatal(p)
	}
	// Target projection/clone must not alias the stored basis.
	*p.Target.Basis.A.Months[0].Accepted = 9
	*p.Target.Basis.Suggested = 1
	clone := Clone(f)
	*clone.Targets[0].Basis.B.Total = 2
	if *f.Targets[0].Basis.A.Months[0].Accepted != 5500000 || *f.Targets[0].Basis.Suggested != 95040000 || *f.Targets[0].Basis.B.Total != 79200000 {
		t.Fatal("target basis aliased")
	}
}
func TestAnnualTargetDeclineZeroAndExactRounding(t *testing.T) {
	now := at("2025-12-03")
	for _, tc := range []struct {
		name     string
		a, b     int64
		expected *int64
		warning  bool
	}{
		{"decline", 10000000, 9000000, ptr(53460000), true},
		{"zero-base", 0, 10000000, nil, false},
		{"zero-latest", 10000000, 0, ptr(0), true},
		{"extreme", 10000000, 25000000, ptr(412500000), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := targetFixture(t, tc.a, tc.b)
			r, e := f.RecommendAnnualTarget(2026, now)
			mustOK(t, e)
			if !reflect.DeepEqual(r.Suggested, tc.expected) || (tc.warning && r.Warning == "") {
				t.Fatal(r)
			}
			if tc.a == 0 && r.GrowthPercent != nil {
				t.Fatal("zero denominator")
			}
		})
	}
	for _, v := range []struct{ a, b, want int64 }{{100000000, 120000000, 144000000}, {100, 90, 81}, {2, 1, 1}, {3, 1, 0}, {MaxAnnualMoney, MaxAnnualMoney, MaxAnnualMoney}} {
		n, e := growthSuggested(v.a, v.b)
		mustOK(t, e)
		if n != v.want {
			t.Fatal(v, n)
		}
	}
	_, e := growthSuggested(1, MaxAnnualMoney)
	mustFail(t, e)
}
func TestAnnualTargetProgressManualAndScope(t *testing.T) {
	f := finalFixture(t)
	now := at("2026-12-03")
	if CycleEndYear(at("2026-11-30")) != 2026 || CycleEndYear(at("2026-12-01")) != 2027 {
		t.Fatal("cycle boundary")
	}
	r, e := f.RecommendAnnualTarget(2027, now)
	mustOK(t, e)
	if r.Suggested != nil {
		t.Fatal(r)
	}
	mustFail(t, f.SetAnnualTarget(2027, -1, f.Version, "PUSAT-TEST", "manual", now))
	mustFail(t, f.SetAnnualTarget(2027, 1, f.Version, "", "manual", now))
	mustFail(t, f.SetAnnualTarget(2027, 100, f.Version, "PUSAT-TEST", "", now))
	mustFail(t, f.SetAnnualTarget(2025, 100, f.Version, "PUSAT-TEST", "manual", now))
	mustFail(t, f.SetAnnualTarget(2029, 100, f.Version, "PUSAT-TEST", "manual", now))
	if e = f.SetAnnualTarget(2027, 100, f.Version+1, "PUSAT-TEST", "manual", now); !errors.Is(e, ErrCentralConflict) {
		t.Fatal(e)
	}
	mustOK(t, f.SetAnnualTarget(2027, 2000000, f.Version, "PUSAT-TEST", "Manual", now))
	f.Version++
	p, e := f.TargetProgress(2027, now)
	mustOK(t, e)
	if p.Target == nil || p.Gap != nil || p.AchievementPercent != nil {
		t.Fatal(p)
	}
	fillCentralMonth(t, &f, "2026-12", 1000000)
	now = at("2027-01-02")
	approveFixture(t, &f, "2026-12", now)
	p, e = f.TargetProgress(2027, now)
	mustOK(t, e)
	if p.Actual.Complete || p.Actual.AcceptedMonths != 1 || *p.Actual.Total != 2200000 || *p.Gap != -200000 || math.Abs(*p.AchievementPercent-110) > 1e-8 {
		t.Fatal(p)
	}
	mustOK(t, f.SetAnnualTarget(2027, 0, f.Version, "PUSAT-TEST", "Revisi", now))
	f.Version++
	p, e = f.TargetProgress(2027, now)
	mustOK(t, e)
	if p.Target.Sequence != 2 || len(f.Targets) != 1 || p.AchievementPercent != nil || *p.Gap != -2200000 {
		t.Fatal(p)
	}
}

func TestAnnualTargetUseRecommendationAndDuplicateGuard(t *testing.T) {
	f := targetFixture(t, 10000000, 12000000)
	now := at("2025-12-03")
	r, e := f.RecommendAnnualTarget(2026, now)
	mustOK(t, e)
	mustOK(t, f.SetAnnualTarget(2026, *r.Suggested, f.Version, "PUSAT-TEST", "", now))
	f.Version++
	p, e := f.TargetProgress(2026, now)
	mustOK(t, e)
	if p.Target.Amount != *r.Suggested || p.Target.Sequence != 1 {
		t.Fatal(p)
	}
	f.Targets = append(f.Targets, f.Targets[0])
	_, e = f.TargetProgress(2026, now)
	mustFail(t, e)
}
