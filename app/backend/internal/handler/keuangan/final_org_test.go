package keuanganhttp

import (
	"context"
	"strings"
	"testing"
)

func TestFinalOrgPlanValidation(t *testing.T) {
	f, _, _ := newFinalFake(t)
	d, e := f.directory(context.Background(), false)
	if e != nil {
		t.Fatal(e)
	}
	id := strings.Repeat("a", 32)
	c := finalOrgRequest{Action: "node", RequestID: id, Level: "district", ParentID: "P-HKBP", NodeID: "D2"}
	n, new, e := orgNodePlan(c, d)
	if e != nil || new || n.ID != "D2" {
		t.Fatal(n, e)
	}
	c.NodeID = "D1"
	if _, _, e = orgNodePlan(c, d); e != errOrgConflict {
		t.Fatal("managed", e)
	}
	c.NodeID = ""
	c.Name = " d1 "
	if _, _, e = orgNodePlan(c, d); e != errOrgInvalid {
		t.Fatal("bad name", e)
	}
	c.Name = "d1"
	if _, _, e = orgNodePlan(c, d); e != errOrgConflict {
		t.Fatal("duplicate", e)
	}
	c.Name = "Distrik Baru"
	n, new, e = orgNodePlan(c, d)
	if e != nil || !new || n.ID != "D-N-"+id {
		t.Fatal(n, e)
	}
	c.Level = "resort"
	c.ParentID = "D2"
	if _, _, e = orgNodePlan(c, d); e != errOrgInvalid {
		t.Fatal("unmanaged parent", e)
	}
	c.ParentID = "D1"
	n, new, e = orgNodePlan(c, d)
	if e != nil || !new || n.ID != "R-N-"+id {
		t.Fatal(n, e)
	}
	if orgSlug("HKBP Balige / Test") != "hkbp-balige-test" || orgSlug("!!") != "huria" {
		t.Fatal("slug")
	}
	if orgDigest(c) != orgDigest(c) {
		t.Fatal("unstable digest")
	}
	old := orgDigest(c)
	c.Name = "Other"
	if old == orgDigest(c) {
		t.Fatal("payload not pinned")
	}
}
func TestFinalOrgScopeAndStrictInput(t *testing.T) {
	f, _, _, h, a, _, p := newHuriaFixture(t)
	id := strings.Repeat("a", 32)
	for _, act := range []string{"node", "enroll", "state", "reset"} {
		huriaCheck(t, h, "POST", finalOrgBase+"/"+act, "{}", a, 403)
		huriaCheck(t, h, "POST", finalOrgBase+"/"+act, "{}", "", 401)
		huriaCheck(t, h, "POST", finalOrgBase+"/"+act, "{}", p, 400)
	}
	huriaCheck(t, h, "GET", finalOrgBase+"/account?huriaId=H3", "", p, 404)
	huriaCheck(t, h, "POST", finalOrgBase+"/enroll", `{"requestId":"`+id+`","parentId":"R1","name":"Test","opening":null}`, p, 400)
	huriaCheck(t, h, "POST", finalOrgBase+"/enroll", `{"requestId":"`+id+`","parentId":"R1","name":"Test","opening":0,"role":"PUSAT_HKBP"}`, p, 400)
	huriaCheck(t, h, "POST", "/api/auth/password", `{"oldPassword":"FixturePass!","newPassword":"FixturePass!"}`, a, 400)
	if f.financeCommits != 0 {
		t.Fatal("bad command wrote")
	}
}
func TestFinalSessionEpochAndTemporaryPasswordGate(t *testing.T) {
	f, _, _, h, a, _, _ := newHuriaFixture(t)
	email := "a@test.invalid"
	c := f.accounts[email]
	c.AuthVersion++
	c.MustChange = true
	f.accounts[email] = c
	huriaCheck(t, h, "GET", "/api/auth/me", "", a, 401)
	temp := finalLoginFixture(t, h, email, "FixturePass!")
	raw := huriaCheck(t, h, "GET", "/api/auth/me", "", temp, 200)
	if !strings.Contains(raw, `"mustChangePassword":true`) {
		t.Fatal("no rotate flag")
	}
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", temp, 403)
	huriaCheck(t, h, "POST", "/api/auth/logout", "", temp, 200)
	c.MustChange = false
	c.AuthVersion++
	f.accounts[email] = c
	fresh := finalLoginFixture(t, h, email, "FixturePass!")
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", fresh, 200)
}
