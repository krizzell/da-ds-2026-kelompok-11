package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"testing"
	"time"
)

func TestDemoScopeAndReconciliation(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		id    string
		weeks int
	}{{"H-520", 205}, {"H-1657", 48}} {
		t.Run(tc.id, func(t *testing.T) {
			f, _ := k.NewFinalFinance(tc.id, "2023-01-01", 300000)
			next, e := BuildDemo(f, now)
			if e != nil {
				t.Fatal(e)
			}
			if len(next.Reports) != tc.weeks*2 || len(f.Reports) != 0 || next.Version != 2 || next.Opening != 300000 || len(next.Approvals) != 0 {
				t.Fatalf("unexpected scope: %d", len(next.Reports))
			}
			for _, r := range next.Reports {
				if r.Week < DemoStart(tc.id) || r.Week > DemoCutoff || r.FirstSaved != now.Format(time.RFC3339Nano) {
					t.Fatal("date")
				}
				var gross, local, central int64
				for _, row := range r.Rows {
					if row.Facility || !row.Checked {
						t.Fatal("unexpected missing input")
					}
					gross += row.Amount
					local += row.Local
					central += row.Central
				}
				if r.Kind == k.Income && (gross != local+central || central != (gross*55+50)/100) {
					t.Fatal("allocation")
				}
			}
			if e = next.ValidateCash(); e != nil {
				t.Fatal(e)
			}
			a := k.Audit{At: now.Format(time.RFC3339Nano), Actor: DemoActor, Action: DemoAction, Reason: DemoReason, Before: "S4-DEMO-V1"}
			if !SameDemo(next, a) {
				t.Fatal("retry mismatch")
			}
			next.Reports[0].Rows[0].Amount++
			if SameDemo(next, a) {
				t.Fatal("edited snapshot accepted")
			}
			if _, e = BuildDemo(next, now); e == nil {
				t.Fatal("overwrite")
			}
		})
	}
}
func TestDemoGuards(t *testing.T) {
	now := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	f, _ := k.NewFinalFinance("H-1657", "2023-01-01", 0)
	if _, e := BuildDemo(f, now); e == nil {
		t.Fatal("opening guard")
	}
	f.Opening = 300000
	f.Categories[0].Name = "changed"
	if _, e := BuildDemo(f, now); e == nil {
		t.Fatal("category guard")
	}
	f, _ = k.NewFinalFinance("H-520", "2023-01-01", 300000)
	if _, e := BuildDemo(f, time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)); e == nil {
		t.Fatal("future cutoff")
	}
}
func TestOrigin(t *testing.T) {
	r := k.Report{Week: "2026-01-04", Kind: k.Income}
	m := map[string]k.Report{r.Week + "/" + r.Kind: r}
	if Origin(r, m, true) != "DEMO_SYNTHETIC" {
		t.Fatal("original")
	}
	r.Updated = "later"
	if Origin(r, m, true) != "DEMO_EDITED" || Origin(r, m, false) != "UNKNOWN_ORIGIN" || Origin(r, nil, true) != "MANUAL_UNVERIFIED" {
		t.Fatal("origin")
	}
}
