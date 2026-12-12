package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestModelSourceAndCSV(t *testing.T) {
	dir := os.Getenv("HKBP_MODEL_TEST_DIR")
	if dir == "" {
		t.Skip("private model fixture not supplied")
	}
	p, e := ReadModelPlan(filepath.Join(dir, "model_plan.json"))
	if e != nil {
		t.Fatal(e)
	}
	seed, e := k.NewFinalFinance("H-1657", "2023-01-01", 300000)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, k.WIB)
	f, e := BuildModel(seed, p, now)
	if e != nil {
		t.Fatal(e)
	}
	if len(f.Reports) != 410 || f.Version != 2 || f.FacilityActive("2026-12-13") || !f.FacilityActive("2023-01-01") || len(f.Approvals)+len(f.Targets) != 0 {
		t.Fatal("scope")
	}
	for _, w := range p.Weeks {
		r, ok := f.Report(w.Week, k.Income)
		if !ok {
			t.Fatal("source week missing")
		}
		for _, row := range r.Rows {
			if row.Amount != w.Amounts[row.CategoryID] || row.Local+row.Central != row.Amount || row.Facility && row.Central != 0 {
				t.Fatal("source/alloc mismatch", w.Week, row.CategoryID)
			}
		}
	}
	if e = VerifyModelCSV(f, p, filepath.Join(dir, ModelFile)); e != nil {
		t.Fatal(e)
	}
	a := k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: DemoActor, Action: ModelAction, Before: ModelBefore, Reason: ModelReason}
	if !SameModel(f, a, p) {
		t.Fatal("readback")
	}
	if _, e = BuildModel(f, p, now); e == nil {
		t.Fatal("overwrite allowed")
	}
	p.Weeks[0].Amounts["I-1A"]++
	if _, e = BuildModel(seed, p, now); e == nil {
		t.Fatal("bad source accepted")
	}
}
