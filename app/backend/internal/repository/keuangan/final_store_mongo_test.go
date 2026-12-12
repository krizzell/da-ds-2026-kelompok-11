package keuanganstore

import (
	"HKBP/internal/domain/keuangan"
	"context"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Real driver serialization test: no live server or credentials required.
func TestFinalStorageBSON(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	fillMonth(t, s, "2026-11", 0)
	now := fixedDate("2026-12-01")
	acceptFixture(t, s, "2026-11", now)
	mutateFixture(t, s, now, FinalActionTarget, "manual", func(f *keuangan.Finance) error {
		return f.SetAnnualTarget(2027, 0, f.Version, "TEST-ACTOR", "manual", now)
	})
	before := readFixture(t, s)
	for col, docs := range m.docs {
		for id, d := range docs {
			raw, e := bson.Marshal(d)
			check(t, e)
			decoded := reflect.New(reflect.TypeOf(d))
			check(t, bson.Unmarshal(raw, decoded.Interface()))
			docs[id] = decoded.Elem().Interface()
			if ident(docs[id]) != id {
				t.Fatalf("%s ID lost", col)
			}
		}
	}
	after := readFixture(t, s)
	if !sameState(before, after) {
		t.Fatal("BSON round-trip changed final state")
	}
	a := after.Approvals[0]
	if a.AcceptedBy != "TEST-ACTOR" || a.Weeks[0].Central == nil || *a.Weeks[0].Central != 0 || a.Weeks[0].ReportDigest == "" || after.Targets[0].SetBy != "TEST-ACTOR" {
		t.Fatal("private or explicit-zero field lost")
	}
}

// Opt-in, unique throwaway database only. No existing dev/test DB is reused.
// Example: HKBP_FINAL_TEST_MONGO_URI=mongodb://127.0.0.1:27017
func TestFinalMongoIntegration(t *testing.T) {
	uri := os.Getenv("HKBP_FINAL_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set HKBP_FINAL_TEST_MONGO_URI to local MongoDB explicitly")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second))
	check(t, e)
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if e := client.Disconnect(c); e != nil {
			t.Error(e)
		}
	})
	check(t, client.Ping(ctx, readpref.Primary()))
	suffix, e := id()
	check(t, e)
	name := "hkbp_keuangan_final_test_" + suffix
	db := client.Database(name)
	names, e := db.ListCollectionNames(ctx, bson.M{})
	check(t, e)
	if len(names) != 0 {
		t.Fatal("test DB not empty; refuse cleanup/write")
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := db.Drop(c); e != nil {
			t.Error(e)
		}
	})
	store := FinalStore{DB: db}
	check(t, store.EnsureIndexes(ctx))
	// Negative gates before any data writes to a legacy database.
	if e := (Store{DB: db}).EnsureIndexes(ctx); e == nil {
		t.Fatal("legacy store accepted final DB")
	}
	if e := (FinalStore{DB: client.Database("hkbp_keuangan_huria_dev")}).EnsureIndexes(ctx); e == nil {
		t.Fatal("final store accepted legacy DB")
	}
	// Fixed historical fixture avoids dependence on current weekday. These are
	// test records only. Engine clock remains real time, never backdated reads.
	f, e := keuangan.NewFinalFinance("TEST-H", "2023-11-05", 100000000)
	check(t, e)
	check(t, store.Create(ctx, f))
	s, e := store.engine()
	check(t, e)
	at := fixedDate("2023-11-05")
	mutateFixture(t, s, at, "facility-toggle", "", func(f *keuangan.Finance) error { return f.SetFacility(true, at) })
	for i, w := range keuangan.Weeks("2023-11") {
		at = fixedDate(w.ID).AddDate(0, 0, 1)
		amount := int64(1000000)
		if i == 0 {
			amount = 0
		}
		mutateFixture(t, s, at, "report", "", func(f *keuangan.Finance) error {
			return f.SaveReport(w.ID, keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: amount, Checked: true}, {ID: "F-SEWA-GEDUNG", Amount: 2000000, Checked: true}}, at)
		})
	}
	at = fixedDate("2023-12-01")
	acceptFixture(t, s, "2023-11", at)
	f, e = store.Read(ctx, "TEST-H")
	check(t, e)
	total, e := f.RecognizedCentral(time.Now())
	check(t, e)
	if total != 1650000 || !f.FacilityActive("2023-11-05") || f.Approvals[0].Weeks[0].Central == nil || *f.Approvals[0].Weeks[0].Central != 0 {
		t.Fatal("stored central/zero/facility mismatch")
	}
	acceptedVersion := f.Version
	mutateFixture(t, s, at, FinalActionTarget, "manual", func(f *keuangan.Finance) error {
		return f.SetAnnualTarget(2024, 2000000, f.Version, "TEST-ACTOR", "manual", at)
	})
	at = fixedDate("2023-12-02")
	mutateFixture(t, s, at, FinalActionReopen, "koreksi", func(f *keuangan.Finance) error {
		return f.ReopenCentralMonth("2023-11", f.Version, "TEST-ACTOR", "koreksi", at)
	})
	b, e := store.Read(ctx, "TEST-H")
	check(t, e)
	n := keuangan.Clone(b)
	check(t, n.SaveReport("2023-11-05", keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: 1000000, Checked: true}}, at))
	n.Version++
	r, e := b.ReviewCentralMonth("2023-11", at)
	check(t, e)
	a := keuangan.Clone(b)
	changed, e := a.ApproveCentralMonth("2023-11", b.Version, r.ReviewToken, "TEST-ACTOR", at)
	check(t, e)
	if !changed {
		t.Fatal("no approval")
	}
	a.Version++
	// Two concurrent writes, same head. Driver must publish at most one.
	results := make(chan error, 2)
	for _, job := range []struct {
		f      keuangan.Finance
		action string
	}{{n, "report"}, {a, FinalActionApprove}} {
		go func(f keuangan.Finance, action string) {
			results <- store.Commit(ctx, b, f, keuangan.Audit{At: at.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: action})
		}(job.f, job.action)
	}
	wins, conflicts := 0, 0
	for i := 0; i < 2; i++ {
		err := <-results
		if err == nil {
			wins++
		} else if errors.Is(err, ErrConflict) {
			conflicts++
		} else {
			t.Fatal(err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatal(wins, conflicts)
	}
	f, e = store.Read(ctx, "TEST-H")
	check(t, e)
	if f.Version != b.Version+1 || f.Targets[0].Amount != 2000000 {
		t.Fatal("CAS or target history mismatch")
	}
	prior, e := store.ReadVersion(ctx, "TEST-H", acceptedVersion)
	check(t, e)
	total, e = prior.RecognizedCentral(time.Now())
	check(t, e)
	if total != 1650000 {
		t.Fatal("original approval lost")
	}
	hist, e := store.History(ctx, "TEST-H", 100)
	check(t, e)
	if int64(len(hist)) != f.Version-1 {
		t.Fatal("audit history incomplete")
	}
}
