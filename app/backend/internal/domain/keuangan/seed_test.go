package keuangan

import "testing"

func TestSeed(t *testing.T) {
	for _, id := range []string{"H-1657", "H-520"} {
		f, e := SeedFinance(id, at("2026-12-06"))
		if e != nil {
			t.Fatal(e)
		}
		if e = f.ValidateCash(); e != nil {
			t.Fatal(e)
		}
		if len(f.Reports) < 280 || len(f.Plans) != 72 {
			t.Fatalf("%s reports=%d plans=%d", id, len(f.Reports), len(f.Plans))
		}
		if _, ok := f.Plan("2026-12", Income); !ok {
			t.Fatal("target bulan berjalan tidak tersedia")
		}
		for _, r := range f.Reports {
			if r.Week >= "2026-12-06" {
				t.Fatal("laporan periode belum berakhir")
			}
		}
		t.Logf("%s reports=%d plans=%d closed=%d cash=%d reserved=%d", id, len(f.Reports), len(f.Plans), len(f.Closed), f.Balance().Cash, f.Balance().Reserved)
	}
}
