package keuanganhttp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

// Called only inside TestFinalHuriaMongoIntegration's isolated namespace.
func testFinalPusatAnalyticsMongo(t *testing.T, ctx context.Context, db *mongo.Database, h http.Handler, a, b, p string) {
	repo := store.FinalStore{DB: db}
	before := huriaRead(t, h, a)
	other := huriaRead(t, h, b)
	body := `{"from":"2023-01-01","to":"2023-01-31","mode":"month","huriaIds":["` + seeder.BaligeID + `","` + seeder.SimaremareID + `"]}`
	d := pusatDatasetFixture(t, h, p, body)
	if d.Total.Value == nil || *d.Total.Value != 6600000 || len(d.Owners) != 2 || d.Total.Coverage.Accepted != 5 || d.Total.Coverage.Expected != 10 {
		t.Fatal("accepted dataset reconciliation", d.Total)
	}
	pending := pusatDatasetFixture(t, h, p, strings.TrimSuffix(body, "}")+`,"status":"pending"}`)
	if pending.Total.Value != nil {
		t.Fatal("pending duplicates accepted")
	}
	for _, ext := range []string{"csv", "xlsx"} {
		r := httptest.NewRequest("POST", finalPusatBase+"/export/"+ext, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+p)
		r.Header.Set("X-HKBP-Snapshot-Token", d.SnapshotToken)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("X-HKBP-Snapshot-Token") != d.SnapshotToken {
			t.Fatal("export status", w.Code)
		}
	}
	y := keuangan.CycleEndYear(time.Now())
	path := fmt.Sprintf("%s/target?huriaId=%s&endYear=%d", finalPusatBase, seeder.BaligeID, y)
	var v finalTargetView
	raw := huriaCheck(t, h, "GET", path, "", p, 200)
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.Recommendation.Suggested != nil || v.Progress.Target != nil {
		t.Fatal("initial recommendation", e)
	}
	set := fmt.Sprintf(`{"huriaId":%q,"endYear":%d,"version":%d,"amount":10000000,"reason":"Target manual integrasi"}`, seeder.BaligeID, y, v.Version)
	huriaCheck(t, h, "POST", finalPusatBase+"/target/set", set, a, 403)
	raw = huriaCheck(t, h, "POST", finalPusatBase+"/target/set", set, p, 200)
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.Progress.Target == nil || v.Progress.Target.Amount != 10000000 || !v.Changed {
		t.Fatal("target", e)
	}
	huriaCheck(t, h, "POST", finalPusatBase+"/target/set", set, p, 409)
	f, e := repo.Read(ctx, seeder.BaligeID)
	if e != nil || len(f.Targets) != 1 || f.Targets[0].Amount != 10000000 || f.Version != before.Finance.Version+1 {
		t.Fatal("persisted target", e)
	}
	out := huriaRead(t, h, a)
	if out.Balance != before.Balance || !reflect.DeepEqual(out.Finance.Reports, before.Finance.Reports) || !reflect.DeepEqual(other, huriaRead(t, h, b)) {
		t.Fatal("target mutated local money")
	}
	raw = huriaCheck(t, h, "POST", finalPusatBase+"/target/list", fmt.Sprintf(`{"endYear":%d,"huriaIds":[%q,%q]}`, y, seeder.BaligeID, seeder.SimaremareID), p, 200)
	var list struct {
		Summary keuangan.CentralTargetTotals
		Rows    []finalTargetView
	}
	if e = json.Unmarshal([]byte(raw), &list); e != nil || len(list.Rows) != 2 || list.Summary.OwnersWithTarget != 1 || list.Summary.Target == nil || *list.Summary.Target != 10000000 {
		t.Fatal("target scope", e)
	}
}
func liveOrgPost(t *testing.T, h http.Handler, p, act string, c map[string]any, status int) finalOrgResult {
	t.Helper()
	raw, e := json.Marshal(c)
	if e != nil {
		t.Fatal(e)
	}
	w := finalRequest(h, "POST", finalOrgBase+"/"+act, string(raw), p)
	if w.Code != status {
		t.Fatalf("org %s got %d expected %d", act, w.Code, status)
	}
	var out finalOrgResult
	if status == 200 {
		if e = json.Unmarshal(w.Body.Bytes(), &out); e != nil || bytes.Contains(w.Body.Bytes(), []byte(`"passwordHash"`)) {
			t.Fatal("org result", e)
		}
	}
	return out
}
func liveOrgAccount(t *testing.T, h http.Handler, p, id string) finalOrgAccount {
	t.Helper()
	raw := huriaCheck(t, h, "GET", finalOrgBase+"/account?huriaId="+id, "", p, 200)
	if strings.Contains(raw, `"passwordHash"`) {
		t.Fatal("hash leaked")
	}
	var a finalOrgAccount
	if e := json.Unmarshal([]byte(raw), &a); e != nil || a.HuriaID != id {
		t.Fatal("account", e)
	}
	return a
}
func testFinalOrgMongo(t *testing.T, ctx context.Context, db *mongo.Database, api FinalServer, h http.Handler, a, p string) {
	m := api.data.(mongoFinalAPI)
	if !finalAPIDBAllowed(db) || db.Name() == store.FinalDatabase {
		t.Fatal("refuse non-test org writes")
	}
	req := func(n int) string { return fmt.Sprintf("%032x", n) }
	dc := map[string]any{"requestId": req(101), "level": "district", "parentId": "P-HKBP", "name": "Distrik Fixture Integrasi"}
	d := liveOrgPost(t, h, p, "node", dc, 200)
	if d.Node == nil || !d.Changed || !d.Node.Managed {
		t.Fatal("district")
	}
	again := liveOrgPost(t, h, p, "node", dc, 200)
	if again.Changed || again.Node.ID != d.Node.ID {
		t.Fatal("node idempotency")
	}
	dc["name"] = "Different"
	liveOrgPost(t, h, p, "node", dc, 409)
	r := liveOrgPost(t, h, p, "node", map[string]any{"requestId": req(102), "level": "resort", "parentId": d.Node.ID, "name": "Ressort Fixture Integrasi"}, 200)
	if r.Node == nil || r.Node.Parent != d.Node.ID {
		t.Fatal("resort")
	}
	hc := map[string]any{"requestId": req(103), "parentId": r.Node.ID, "name": "Huria Fixture Integrasi", "opening": 321000}
	res := liveOrgPost(t, h, p, "enroll", hc, 200)
	if res.Account == nil || res.Node == nil || len(res.TemporaryPassword) != 64 || !res.Account.MustChangePassword || !res.Changed {
		t.Fatal("enrollment result")
	}
	retry := liveOrgPost(t, h, p, "enroll", hc, 200)
	if retry.Changed || retry.TemporaryPassword != "" || retry.Account.Email != res.Account.Email {
		t.Fatal("enroll retry")
	}
	email, id, temp := res.Account.Email, res.Account.HuriaID, res.TemporaryPassword
	res.TemporaryPassword = ""
	tok := finalLoginFixture(t, h, email, temp)
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", tok, 403)
	newPass := "Fixture-Changed-2026!"
	raw, _ := json.Marshal(map[string]string{"oldPassword": temp, "newPassword": newPass})
	huriaCheck(t, h, "POST", "/api/auth/password", string(raw), tok, 200)
	huriaCheck(t, h, "GET", "/api/auth/me", "", tok, 401)
	tok = finalLoginFixture(t, h, email, newPass)
	fin := huriaRead(t, h, tok)
	if fin.Finance.ID != id || fin.Finance.Version != 1 || fin.Balance.Cash != 321000 || fin.FacilityActive || len(fin.Finance.Reports) != 0 {
		t.Fatal("enrollment state")
	}
	acct := liveOrgAccount(t, h, p, id)
	if acct.MustChangePassword || !acct.Enabled || acct.Version != 2 {
		t.Fatal("rotation state")
	}
	liveOrgPost(t, h, p, "state", map[string]any{"requestId": req(104), "huriaId": id, "version": acct.Version, "enabled": false, "reason": "Uji disable"}, 200)
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", tok, 401)
	acct = liveOrgAccount(t, h, p, id)
	if acct.Enabled {
		t.Fatal("disabled")
	}
	bad, _ := json.Marshal(map[string]string{"email": email, "password": newPass})
	huriaCheck(t, h, "POST", "/api/auth/login", string(bad), "", 401)
	en := liveOrgPost(t, h, p, "state", map[string]any{"requestId": req(105), "huriaId": id, "version": acct.Version, "enabled": true, "reason": "Uji enable"}, 200)
	if !en.Account.Enabled {
		t.Fatal("enable")
	}
	tok = finalLoginFixture(t, h, email, newPass)
	rr := liveOrgPost(t, h, p, "reset", map[string]any{"requestId": req(106), "huriaId": id, "version": en.Account.Version, "reason": "Uji reset"}, 200)
	if len(rr.TemporaryPassword) != 64 || !rr.Account.MustChangePassword {
		t.Fatal("reset")
	}
	huriaCheck(t, h, "GET", "/api/auth/me", "", tok, 401)
	huriaCheck(t, h, "POST", "/api/auth/login", string(bad), "", 401)
	tok = finalLoginFixture(t, h, email, rr.TemporaryPassword)
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", tok, 403)
	huriaCheck(t, h, "POST", "/api/auth/logout", "", tok, 200)
	// Resume an authorized interrupted intent after staging a head but before
	// creating the account/publishing the managed flag. No password plaintext
	// is ever written into metadata or audit.
	now := time.Now()
	op := finalOrgRequest{Action: "enroll", RequestID: req(107), ParentID: r.Node.ID, Name: "Huria Recovery Fixture", Opening: new(int64)}
	directory, e := m.directory(ctx, false)
	if e != nil {
		t.Fatal(e)
	}
	node, isNew, e := orgNodePlan(op, directory)
	if e != nil {
		t.Fatal(e)
	}
	hash, e := bcrypt.GenerateFromPassword([]byte("Fixture-Recovery-Only!"), bcrypt.DefaultCost)
	if e != nil {
		t.Fatal(e)
	}
	plan := finalOrgPlan{Request: op, Digest: orgDigest(op), Actor: "pusat@hkbp.test", At: now.UTC().Format(time.RFC3339Nano), Node: node, NewNode: isNew, Email: "fixture-recovery@hkbp.test", Start: keuangan.Sunday(now), PasswordHash: string(hash)}
	claim, e := m.col("metadata").UpdateOne(ctx, bson.M{"_id": seeder.FinalSeedID, "orgPending": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"orgPending": plan, "contract": finalOrgContract}})
	if e != nil || claim.MatchedCount != 1 {
		t.Fatal("fixture claim", e)
	}
	if e = m.ensureOrgNode(ctx, plan); e != nil {
		t.Fatal(e)
	}
	f, e := keuangan.NewFinalFinance(node.ID, plan.Start, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = (store.FinalStore{DB: db}).Create(ctx, f); e != nil {
		t.Fatal(e)
	}
	huriaCheck(t, h, "GET", "/api/health", "", "", 503)
	if e = api.Ready(ctx); e != nil {
		t.Fatal("recover startup", e)
	}
	if pending, e := m.pendingOrg(ctx); e != nil || pending != nil {
		t.Fatal("intent not cleared", e)
	}
	recovered := liveOrgAccount(t, h, p, node.ID)
	if !recovered.Enabled || !recovered.MustChangePassword {
		t.Fatal("recovered account")
	}
	var audit bson.M
	if e = m.col(orgEventsCollection).FindOne(ctx, bson.M{"_id": op.RequestID}).Decode(&audit); e != nil || audit["passwordHash"] != nil || audit["temporaryPassword"] != nil {
		t.Fatal("audit credential leakage", e)
	}
	// Existing canonical master can be activated rather than duplicated.
	full, e := m.directory(ctx, false)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range full.Districts {
		if !x.Managed {
			v := liveOrgPost(t, h, p, "node", map[string]any{"requestId": req(108), "level": "district", "parentId": "P-HKBP", "nodeId": x.ID}, 200)
			if v.Node.ID != x.ID || v.Node.Name != x.Name {
				t.Fatal("existing master identity changed")
			}
			break
		}
	}
	if e = api.Ready(ctx); e != nil {
		t.Fatal("runtime after org operations", e)
	}
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", a, 200)
}
