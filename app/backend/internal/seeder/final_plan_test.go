package seeder

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"HKBP/internal/domain/keuangan"
)

// Artificial hierarchy only for unit tests, not the real master or app data.
func seedFixture(t *testing.T) []byte {
	t.Helper()
	m := finalMaster{Source: "TEST ONLY"}
	for i := 1; i <= 34; i++ {
		id := fmt.Sprintf("D-%02d", i)
		name := fmt.Sprintf("District %d", i)
		if i == 4 {
			name = "Distrik IV Toba"
		}
		if i == 11 {
			name = "Distrik XI Toba Hasundutan"
		}
		m.Districts = append(m.Districts, FinalNode{ID: id, Name: name, Parent: "P-HKBP"})
	}
	m.Resorts = append(m.Resorts, FinalNode{ID: "D-11-R001", Name: "Resort HKBP Balige", Parent: "D-11"}, FinalNode{ID: "D-04-R003", Name: "Resort HKBP Laguboti", Parent: "D-04"})
	for i := 2; i < 858; i++ {
		m.Resorts = append(m.Resorts, FinalNode{ID: fmt.Sprintf("TEST-R-%d", i), Name: fmt.Sprintf("Resort %d", i), Parent: m.Districts[i%34].ID})
	}
	for i := 1; i <= 3869; i++ {
		n := FinalNode{ID: fmt.Sprintf("H-%d", i), Name: fmt.Sprintf("Huria %d", i), Parent: m.Resorts[i%858].ID, SourceNo: fmt.Sprint(i), SourceRow: fmt.Sprint(i + 2)}
		if i == 1657 {
			n.Name = "Huria HKBP Balige"
			n.Parent = "D-11-R001"
		}
		if i == 520 {
			n.Name = "Huria HKBP Simaremare Jae"
			n.Parent = "D-04-R003"
		}
		if i == 2528 || i == 2529 {
			n.Name = "Duplicate test"
			n.Parent = m.Resorts[2].ID
			n.Duplicate = true
		}
		m.Huria = append(m.Huria, n)
	}
	raw, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	return raw
}
func TestFinalSeedPlan(t *testing.T) {
	raw := seedFixture(t)
	p, e := BuildFinalSeedPlan(raw, FinalOpenings{100000, 200000})
	if e != nil {
		t.Fatal(e)
	}
	if len(p.Accounts) != 3 || len(p.Finances) != 2 || len(p.MasterSHA) != 64 {
		t.Fatal("invalid plan")
	}
	for _, ls := range [][]FinalNode{p.Districts, p.Resorts, p.Huria} {
		n := 0
		for _, x := range ls {
			if x.Managed {
				n++
			}
		}
		if n != 2 {
			t.Fatal("managed subset", n)
		}
	}
	for i, f := range p.Finances {
		if len(f.Categories) != 17 || !f.IsFinal() || f.Version != 1 || len(f.Reports) != 0 || f.FacilityActive(FinalStart) || f.ID != p.Accounts[i].HuriaID {
			t.Fatal("initial aggregate")
		}
	}
	if p.Finances[0].Opening != 100000 || p.Finances[1].Opening != 200000 || p.Accounts[2].Role != "PUSAT_HKBP" || p.Accounts[2].HuriaID != "" {
		t.Fatal("openings/roles")
	}
	var m finalMaster
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	m.Huria[0], m.Huria[1] = m.Huria[1], m.Huria[0]
	pretty, _ := json.MarshalIndent(m, "", "  ")
	q, e := BuildFinalSeedPlan(pretty, p.Openings)
	if e != nil || q.MasterSHA != p.MasterSHA || !reflect.DeepEqual(q, p) {
		t.Fatal("canonical plan differs", e)
	}
}
func TestFinalSeedRejectBadMaster(t *testing.T) {
	raw := seedFixture(t)
	cases := []struct {
		name   string
		mutate func(*finalMaster)
	}{
		{"count", func(m *finalMaster) { m.Huria = m.Huria[:3868] }},
		{"duplicate-id", func(m *finalMaster) { m.Huria[0].ID = m.Huria[1].ID }},
		{"parent-type", func(m *finalMaster) { m.Huria[0].Parent = m.Districts[0].ID }},
		{"source-row", func(m *finalMaster) { m.Huria[0].SourceRow = m.Huria[1].SourceRow }},
		{"initial-identity", func(m *finalMaster) { m.Huria[519].Name = "Wrong" }},
		{"initial-path", func(m *finalMaster) { m.Huria[1656].Parent = "D-04-R003" }},
		{"managed-input", func(m *finalMaster) { m.Districts[0].Managed = true }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var m finalMaster
			_ = json.Unmarshal(raw, &m)
			c.mutate(&m)
			r, _ := json.Marshal(m)
			if _, e := BuildFinalSeedPlan(r, FinalOpenings{}); e == nil {
				t.Fatal("accepted invalid master")
			}
		})
	}
	if _, e := BuildFinalSeedPlan(append(raw, []byte("{}")...), FinalOpenings{}); e == nil {
		t.Fatal("trailing JSON")
	}
	for _, o := range []FinalOpenings{{-1, 0}, {0, keuangan.MaxMoney + 1}} {
		if _, e := BuildFinalSeedPlan(raw, o); e == nil {
			t.Fatal("invalid opening")
		}
	}
}
func TestFinalSeedPreserveSourceNames(t *testing.T) {
	var m finalMaster
	if e := json.Unmarshal(seedFixture(t), &m); e != nil {
		t.Fatal(e)
	}
	m.Districts[0].Name += " "
	raw, _ := json.Marshal(m)
	p, e := BuildFinalSeedPlan(raw, FinalOpenings{})
	if e != nil {
		t.Fatal(e)
	}
	if p.Districts[0].Name != m.Districts[0].Name {
		t.Fatal("source name changed")
	}
}
func TestFinalSeedPasswordPolicy(t *testing.T) {
	for _, p := range []string{"", strings.Repeat("x", 9), strings.Repeat("x", 73), "test only 123", "test\u00e9123456"} {
		if ValidateFinalPassword(p) == nil {
			t.Fatal("accepted invalid password")
		}
	}
	if e := ValidateFinalPassword(strings.Repeat("x", 10)); e != nil {
		t.Fatal(e)
	}
}
func TestFinalSeedLocalMaster(t *testing.T) {
	path := os.Getenv("HKBP_FINAL_TEST_MASTER")
	if path == "" {
		t.Skip("optional explicit master path")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	p, e := BuildFinalSeedPlan(raw, FinalOpenings{})
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, h := range p.Huria {
		if h.Duplicate {
			n++
		}
	}
	if n != 2 || p.MasterSHA != FinalVerifiedMasterSHA {
		t.Fatal("duplicate flags or source fingerprint differs")
	}
	t.Logf("canonical SHA256 %s, counts %d/%d/%d, duplicate flags %d", p.MasterSHA, len(p.Districts), len(p.Resorts), len(p.Huria), n)
}
