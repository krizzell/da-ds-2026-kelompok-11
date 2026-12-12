package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestSnapshotOwnerAndFixture(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	owners := []Owner{}
	for _, id := range []string{"H-1657", "H-520"} {
		f, _ := k.NewFinalFinance(id, "2023-01-01", 300000)
		f, e := BuildDemo(f, now.Add(-time.Hour))
		if e != nil {
			t.Fatal(e)
		}
		orig := map[string]k.Report{}
		for _, r := range f.Reports {
			orig[r.Week+"/"+r.Kind] = r
		}
		// Accept one month only in this synthetic test fixture. Never in importer.
		rv, e := f.ReviewCentralMonth("2026-11", now)
		if e != nil || !rv.CanApprove {
			t.Fatalf("review %v %v", rv.Status, e)
		}
		changed, e := f.ApproveCentralMonth("2026-11", f.Version, rv.ReviewToken, "fixture-pusat", now)
		if e != nil || !changed {
			t.Fatal(e)
		}
		f.Version++
		if e = f.SetAnnualTarget(2026, 100000000, f.Version, "fixture-pusat", "Fixture", now); e != nil {
			t.Fatal(e)
		}
		f.Version++
		o, e := BuildOwner(f, orig, true, now)
		if e != nil {
			t.Fatal(e)
		}
		if o.RecognizedCentral <= 0 || len(o.Targets) != 1 || len(o.Reviews) != 48 || o.Provenance[DemoStart(id)+"/"+k.Income] != "DEMO_SYNTHETIC" {
			t.Fatal("snapshot")
		}
		owners = append(owners, o)
	}
	if path := os.Getenv("HKBP_S4_TEST_FIXTURE"); path != "" {
		b, e := json.MarshalIndent(owners, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
}
