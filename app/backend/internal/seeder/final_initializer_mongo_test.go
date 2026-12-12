package seeder

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"
	"time"

	store "HKBP/internal/repository/keuangan"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"golang.org/x/crypto/bcrypt"
)

func TestFinalSeedMongoIntegration(t *testing.T) {
	uri := os.Getenv("HKBP_FINAL_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set explicit local test URI")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if e := client.Disconnect(c); e != nil {
			t.Error(e)
		}
	})
	if e = client.Ping(ctx, readpref.Primary()); e != nil {
		t.Fatal(e)
	}
	var suffix [16]byte
	if _, e = rand.Read(suffix[:]); e != nil {
		t.Fatal(e)
	}
	db := client.Database("hkbp_keuangan_final_test_" + hex.EncodeToString(suffix[:]))
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("test DB not empty; refuse writes/cleanup", e)
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := db.Drop(c); e != nil {
			t.Error(e)
		}
	})
	raw := seedFixture(t)
	openings := FinalOpenings{10000, 20000}
	passwords := [3]string{"Test-only-Pass1!", "Test-only-Pass2!", "Test-only-Pass3!"}
	if _, e = InitializeFinal(ctx, client.Database("hkbp_keuangan_huria_dev"), raw, openings, passwords); e == nil {
		t.Fatal("legacy DB accepted")
	}
	if e = CheckFinalInitialization(ctx, db, raw); e == nil {
		t.Fatal("empty ready")
	}
	if _, e = InitializeFinal(ctx, db, raw, openings, [3]string{}); e == nil {
		t.Fatal("invalid passwords accepted")
	}
	names, e = db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("invalid input wrote data", e)
	}
	created, e := InitializeFinal(ctx, db, raw, openings, passwords)
	if e != nil || !created {
		t.Fatal("initialize", e)
	}
	if e = CheckFinalInitialization(ctx, db, raw); e != nil {
		t.Fatal(e)
	}
	var u finalUserDoc
	if e = finalCol(db, "users").FindOne(ctx, bson.M{"_id": "balige@hkbp.test"}).Decode(&u); e != nil {
		t.Fatal(e)
	}
	if e = bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(passwords[0])); e != nil {
		t.Fatal("hash mismatch")
	}
	// Retry must not change the stored password even if new inputs are supplied.
	created, e = InitializeFinal(ctx, db, raw, openings, [3]string{"Different-Test1!", "Different-Test2!", "Different-Test3!"})
	if e != nil || created {
		t.Fatal("repeat initialization", e)
	}
	var after finalUserDoc
	if e = finalCol(db, "users").FindOne(ctx, bson.M{"_id": u.Email}).Decode(&after); e != nil || after.PasswordHash != u.PasswordHash {
		t.Fatal("password overwritten", e)
	}
	if _, e = InitializeFinal(ctx, db, raw, FinalOpenings{0, 0}, passwords); e == nil {
		t.Fatal("different opening accepted")
	}
	if _, e = finalCol(db, "users").InsertOne(ctx, finalUserDoc{FinalAccount: FinalAccount{Email: "duplicate@test.invalid", Role: "HURIA", HuriaID: BaligeID}, PasswordHash: u.PasswordHash}); !mongo.IsDuplicateKeyError(e) {
		t.Fatal("unique account per Huria not enforced", e)
	}
	f, e := (store.FinalStore{DB: db}).Read(ctx, BaligeID)
	if e != nil || f.Opening != 10000 || f.FacilityActive(FinalStart) {
		t.Fatal("initial finance", e)
	}
	// Simulate damaged/partial seed: check and initialize fail without repair.
	if _, e = finalCol(db, "metadata").UpdateOne(ctx, bson.M{"_id": FinalSeedID}, bson.M{"$set": bson.M{"seedState": SeedInitializing}}); e != nil {
		t.Fatal(e)
	}
	if e = CheckFinalInitialization(ctx, db, raw); e == nil {
		t.Fatal("partial ready")
	}
	if _, e = InitializeFinal(ctx, db, raw, openings, passwords); e == nil {
		t.Fatal("partial overwritten")
	}
}
