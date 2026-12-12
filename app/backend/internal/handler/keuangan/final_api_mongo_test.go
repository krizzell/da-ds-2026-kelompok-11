package keuanganhttp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func TestFinalAPIBSONIdentity(t *testing.T) {
	raw, e := bson.Marshal(bson.M{"_id": "a@test.invalid", "name": "A", "role": "HURIA", "huriaId": "H1", "passwordHash": "test-hash", "disabled": true})
	if e != nil {
		t.Fatal(e)
	}
	var c finalCredential
	if e = bson.Unmarshal(raw, &c); e != nil || c.Email != "a@test.invalid" || c.Name != "A" || c.HuriaID != "H1" || !c.Disabled || c.PasswordHash != "test-hash" {
		t.Fatal("BSON account shape mismatch", e)
	}
	v, e := json.Marshal(c.FinalIdentity)
	if e != nil || strings.Contains(string(v), "passwordHash") || strings.Contains(string(v), "test-hash") {
		t.Fatal("credential leaked", e)
	}
}
func TestFinalAPIMongoIntegration(t *testing.T) {
	uri := os.Getenv("HKBP_FINAL_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set explicit test URI and local master")
	}
	master := os.Getenv("HKBP_FINAL_TEST_MASTER")
	if master == "" {
		t.Fatal("HKBP_FINAL_TEST_MASTER is required when live API test is enabled")
	}
	raw, e := os.ReadFile(master)
	if e != nil {
		t.Fatal("master unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second))
	if e != nil {
		t.Fatal("invalid test Mongo configuration")
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if client.Disconnect(c) != nil {
			t.Error("disconnect failed")
		}
	})
	if e = client.Ping(ctx, readpref.Primary()); e != nil {
		t.Fatal("Mongo unavailable")
	}
	var suffix [16]byte
	if _, e = rand.Read(suffix[:]); e != nil {
		t.Fatal(e)
	}
	db := client.Database("hkbp_keuangan_final_test_" + hex.EncodeToString(suffix[:]))
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("test namespace not empty; refuse writes")
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if db.Drop(c) != nil {
			t.Error("test namespace cleanup failed")
		}
	})
	if _, e = NewFinalServer(client.Database("hkbp_keuangan_huria_dev")); e == nil {
		t.Fatal("legacy namespace accepted")
	}
	s, e := NewFinalServer(db)
	if e != nil {
		t.Fatal(e)
	}
	if s.Ready(ctx) == nil {
		t.Fatal("empty namespace ready")
	}
	passwords := [3]string{"Test-only-API1!", "Test-only-API2!", "Test-only-API3!"}
	if created, e := seeder.InitializeFinal(ctx, db, raw, seeder.FinalOpenings{Balige: 100, Simaremare: 200}, passwords); e != nil || !created {
		t.Fatal("test initialization failed", e)
	}
	if e = s.Ready(ctx); e != nil {
		t.Fatal("runtime readiness failed", e)
	}
	h := s.Handler()
	a := finalLoginFixture(t, h, "balige@hkbp.test", passwords[0])
	b := finalLoginFixture(t, h, "simaremarejae@hkbp.test", passwords[1])
	p := finalLoginFixture(t, h, "pusat@hkbp.test", passwords[2])
	if a == b || p == a || p == b {
		t.Fatal("token collision")
	}
	for _, x := range []struct{ token, id string }{{a, seeder.BaligeID}, {b, seeder.SimaremareID}, {p, ""}} {
		w := finalRequest(h, "GET", "/api/auth/me", "", x.token)
		if w.Code != 200 {
			t.Fatal("profile status", w.Code)
		}
		var v struct {
			User FinalIdentity `json:"user"`
		}
		if e = json.Unmarshal(w.Body.Bytes(), &v); e != nil || v.User.HuriaID != x.id {
			t.Fatal("profile scope", e)
		}
		var sess finalSession
		if e = db.Collection("sessions").FindOne(ctx, bson.M{"_id": finalDigest(x.token)}).Decode(&sess); e != nil || sess.Email != v.User.Email || sess.ID == x.token || !sess.Expires.After(time.Now()) {
			t.Fatal("hashed session mismatch", e)
		}
	}
	for _, x := range []struct {
		token, path   string
		code, d, r, h int
	}{{a, "/api/keuangan/hierarchy", 200, 34, 858, 3869}, {p, "/api/keuangan/hierarchy?scope=managed", 200, 2, 2, 2}, {a, "/api/keuangan/hierarchy?scope=managed", 403, 0, 0, 0}, {p, "/api/keuangan/pusat", 404, 0, 0, 0}} {
		w := finalRequest(h, "GET", x.path, "", x.token)
		if w.Code != x.code {
			t.Fatal("scope", x.path, w.Code)
		}
		if x.code == 200 {
			var d finalDirectory
			if e = json.Unmarshal(w.Body.Bytes(), &d); e != nil || len(d.Districts) != x.d || len(d.Resorts) != x.r || len(d.Huria) != x.h {
				t.Fatal("directory count", e)
			}
		}
	}
	if e = s.Ready(ctx); e != nil {
		t.Fatal("sessions must not invalidate runtime", e)
	}
	// A newly managed empty district is valid: no fixed seed counts at runtime.
	if _, e = db.Collection("distrik").InsertOne(ctx, bson.M{"_id": "TEST-NEW-DISTRICT", "name": "Test new district", "parent": "P-HKBP", "managed": true}); e != nil {
		t.Fatal(e)
	}
	if e = s.Ready(ctx); e != nil {
		t.Fatal("dynamic branch rejected", e)
	}
	if w := finalRequest(h, "POST", "/api/auth/logout", "", a); w.Code != 200 {
		t.Fatal("logout", w.Code)
	}
	if finalRequest(h, "GET", "/api/auth/me", "", a).Code != 401 || finalRequest(h, "GET", "/api/auth/me", "", b).Code != 200 {
		t.Fatal("logout isolation")
	}
	if _, e = db.Collection("sessions").UpdateOne(ctx, bson.M{"_id": finalDigest(b)}, bson.M{"$set": bson.M{"expires": time.Now().Add(-time.Minute)}}); e != nil {
		t.Fatal(e)
	}
	if finalRequest(h, "GET", "/api/auth/me", "", b).Code != 401 {
		t.Fatal("expired token accepted")
	}
	if _, e = db.Collection("huria").UpdateOne(ctx, bson.M{"_id": seeder.SimaremareID}, bson.M{"$set": bson.M{"managed": false}}); e != nil {
		t.Fatal(e)
	}
	if s.Ready(ctx) == nil {
		t.Fatal("orphan account/head accepted")
	}
	if _, e = db.Collection("huria").UpdateOne(ctx, bson.M{"_id": seeder.SimaremareID}, bson.M{"$set": bson.M{"managed": true}}); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Collection("metadata").UpdateOne(ctx, bson.M{"_id": seeder.FinalSeedID}, bson.M{"$set": bson.M{"seedState": seeder.SeedInitializing}}); e != nil {
		t.Fatal(e)
	}
	if finalRequest(h, "GET", "/api/auth/me", "", p).Code != 503 || s.Ready(ctx) == nil {
		t.Fatal("partial marker accepted")
	}
	for _, col := range []string{store.Reports, store.Plans, store.Approvals, store.Targets, store.Audit} {
		n, e := db.Collection(col).CountDocuments(ctx, bson.M{})
		if e != nil || n != 0 {
			t.Fatal("identity API wrote finance", col, n, e)
		}
	}
}
