package keuanganstore

import (
	d "HKBP/internal/datafinal"
	k "HKBP/internal/domain/keuangan"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFinalS4BulkPublishAndRetry(t *testing.T) {
	ctx := context.Background()
	s, m := engineFixture(t, "2023-01-01")
	now := fixedDate("2026-12-11")
	for _, id := range []string{"H-1657", "H-520"} {
		f, e := k.NewFinalFinance(id, "2023-01-01", 300000)
		check(t, e)
		check(t, s.Create(ctx, f))
		before, e := s.Read(ctx, id)
		check(t, e)
		next, e := d.BuildDemo(before, now)
		check(t, e)
		check(t, d.VerifyDemoFile(filepath.Join("..", "..", "..", "..", "..", "data", "synthetic"), next))
		a := k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: d.DemoActor, Action: d.DemoAction, Before: "S4-DEMO-V1", Reason: d.DemoReason}
		// Failed CAS must leave published version 1 unchanged. Retrying the same
		// deterministic plan publishes exactly one head, not a sum of staged rows.
		m.failPublish = true
		if e = s.Commit(ctx, before, next, a); e == nil {
			t.Fatal("expected CAS failure")
		}
		m.failPublish = false
		still, e := s.Read(ctx, id)
		check(t, e)
		if still.Version != 1 || len(still.Reports) != 0 {
			t.Fatal("partial publication")
		}
		check(t, s.Commit(ctx, still, next, a))
		got, e := s.Read(ctx, id)
		check(t, e)
		check(t, d.VerifyDemoFile(filepath.Join("..", "..", "..", "..", "..", "data", "synthetic"), got))
		if !d.SameDemo(got, a) {
			t.Fatal("roundtrip demo")
		}
		if e = s.Commit(ctx, before, next, a); e == nil {
			t.Fatal("duplicate CAS")
		}
		hist, e := s.History(ctx, id, 5)
		check(t, e)
		if len(hist) != 1 || hist[0].Change.Action != d.DemoAction {
			t.Fatal("published audit")
		}
		initial, e := s.ReadVersion(ctx, id, 1)
		check(t, e)
		if len(initial.Reports) != 0 || initial.Opening != 300000 {
			t.Fatal("old head lost")
		}
	}
}

func TestFinalModelPublishAndReadback(t *testing.T) {
	dir := os.Getenv("HKBP_MODEL_TEST_DIR")
	if dir == "" {
		t.Skip("private model fixture not supplied")
	}
	p, e := d.ReadModelPlan(filepath.Join(dir, "model_plan.json"))
	check(t, e)
	ctx := context.Background()
	s, m := engineFixture(t, "2023-01-01")
	now := fixedDate("2026-12-11")
	seed, e := k.NewFinalFinance("H-1657", "2023-01-01", 300000)
	check(t, e)
	check(t, s.Create(ctx, seed))
	before, e := s.Read(ctx, seed.ID)
	check(t, e)
	next, e := d.BuildModel(before, p, now)
	check(t, e)
	check(t, d.VerifyModelCSV(next, p, filepath.Join(dir, d.ModelFile)))
	a := k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: d.DemoActor, Action: d.ModelAction, Before: d.ModelBefore, Reason: d.ModelReason}
	m.failPublish = true
	if e = s.Commit(ctx, before, next, a); e == nil {
		t.Fatal("expected CAS failure")
	}
	m.failPublish = false
	still, e := s.Read(ctx, seed.ID)
	check(t, e)
	if still.Version != 1 || len(still.Reports) != 0 {
		t.Fatal("partial publication")
	}
	check(t, s.Commit(ctx, still, next, a))
	got, e := s.Read(ctx, seed.ID)
	check(t, e)
	if !d.SameModel(got, a, p) {
		t.Fatal("model readback")
	}
	check(t, d.VerifyModelCSV(got, p, filepath.Join(dir, d.ModelFile)))
	if e = s.Commit(ctx, before, next, a); e == nil {
		t.Fatal("duplicate CAS")
	}
}
