package main

import (
	d "HKBP/internal/datafinal"
	k "HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"context"
	"fmt"
	"time"
)

const scenarioActor = "PG003-DEMO"
const scenarioReason = "Simulasi akademik PG-003 untuk dua Huria terkelola"

// Each change uses the same domain and immutable head CAS as normal operations.
// A resumed run accepts only its own events following the pinned data import.
func demonstrate(ctx context.Context, s store.FinalStore, now time.Time) error {
	for _, id := range []string{"H-1657", "H-520"} {
		current, err := s.Read(ctx, id)
		if err != nil {
			return err
		}
		_, known, origin, err := originalScenario(ctx, s, current)
		want := d.DemoAction
		if id == "H-1657" {
			want = d.ModelAction
		}
		if err != nil || !known || origin != want || current.Version < 2 {
			return fmt.Errorf("%s belum berisi skenario impor terverifikasi", id)
		}
		events, err := s.History(ctx, id, int(current.Version-1))
		if err != nil {
			return err
		}
		for _, event := range events {
			if event.Version > 2 && event.Change.Actor != scenarioActor {
				return fmt.Errorf("%s sudah dikelola pengguna; hentikan pengisian demo", id)
			}
		}
		commit := func(next k.Finance, action, ref string) error {
			next.Version = current.Version + 1
			audit := k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: scenarioActor, Action: action, Before: ref, Reason: scenarioReason}
			if err := s.Commit(ctx, current, next, audit); err != nil {
				return err
			}
			current = next
			return nil
		}
		// November Balige stays pending to exercise both reporting states.
		for month := time.Date(2023, 12, 1, 0, 0, 0, 0, k.WIB); month.Before(time.Date(2026, 12, 1, 0, 0, 0, 0, k.WIB)); month = month.AddDate(0, 1, 0) {
			m := month.Format("2006-01")
			if m == "2026-11" && id == "H-1657" {
				continue
			}
			r, err := current.ReviewCentralMonth(m, now)
			if err != nil {
				return err
			}
			if r.Status == k.CentralAccepted {
				continue
			}
			if !r.CanApprove {
				return fmt.Errorf("%s %s belum siap divalidasi", id, m)
			}
			next := k.Clone(current)
			_, err = next.ApproveCentralMonth(m, current.Version, r.ReviewToken, scenarioActor, now)
			if err != nil {
				return err
			}
			if err = commit(next, store.FinalActionApprove, m); err != nil {
				return err
			}
		}
		for _, month := range []string{"2026-10", "2026-11"} {
			if _, exists := current.Plan(month, k.Expense); !exists {
				var input []k.Input
				for _, r := range current.Reports {
					if r.Kind == k.Expense && r.Week[:7] == month {
						for _, line := range r.Rows {
							if line.Amount > 0 {
								input = []k.Input{{ID: line.CategoryID, Checked: true, Amount: line.Amount * 5}}
								break
							}
						}
						if len(input) > 0 {
							break
						}
					}
				}
				next := k.Clone(current)
				if len(input) == 0 {
					return fmt.Errorf("Tidak ada pos anggaran skenario %s", month)
				}
				if err := next.SavePlan(month, k.Expense, input, now); err != nil {
					return err
				}
				if err := commit(next, "plan", month); err != nil {
					return err
				}
			}
		}
		if !current.IsClosed("2026-10") {
			next := k.Clone(current)
			if err := next.Close("2026-10", now); err != nil {
				return err
			}
			if err := commit(next, "close", "2026-10"); err != nil {
				return err
			}
		}
		for _, year := range []int{2026, 2027} {
			progress, err := current.TargetProgress(year, now)
			if err != nil {
				return err
			}
			if progress.Target != nil {
				continue
			}
			recommendation, err := current.RecommendAnnualTarget(year, now)
			if err != nil {
				return err
			}
			amount := int64(100000000)
			if recommendation.Suggested != nil {
				amount = *recommendation.Suggested
			}
			next := k.Clone(current)
			if err := next.SetAnnualTarget(year, amount, current.Version, scenarioActor, scenarioReason, now); err != nil {
				return err
			}
			if err := commit(next, store.FinalActionTarget, fmt.Sprint(year)); err != nil {
				return err
			}
		}
		fmt.Printf("%s skenario terverifikasi, versi %d\n", id, current.Version)
	}
	return nil
}
