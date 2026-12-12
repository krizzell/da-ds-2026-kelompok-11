package main

import (
	d "HKBP/internal/datafinal"
	k "HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"context"
	"crypto/rand"
	"encoding/hex"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFinalS4MongoIntegration(t *testing.T) {
	uri, master := os.Getenv("HKBP_FINAL_TEST_MONGO_URI"), os.Getenv("HKBP_FINAL_TEST_MASTER")
	if uri == "" || master == "" {
		t.Skip("explicit local test URI and exact master required")
	}
	if uri != "mongodb://127.0.0.1:27017" {
		t.Fatal("S4 test only local URI")
	}
	if k.Day(time.Now()) <= d.DemoCutoff {
		t.Skip("demo cutoff not elapsed")
	}
	raw, e := os.ReadFile(master)
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		c, x := context.WithTimeout(context.Background(), 10*time.Second)
		defer x()
		if e := client.Disconnect(c); e != nil {
			t.Error(e)
		}
	})
	if e = client.Ping(ctx, readpref.Primary()); e != nil {
		t.Fatal(e)
	}
	var random [16]byte
	if _, e = rand.Read(random[:]); e != nil {
		t.Fatal(e)
	}
	db := client.Database("hkbp_keuangan_final_test_" + hex.EncodeToString(random[:]))
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("refuse nonempty fixture namespace")
	}
	t.Cleanup(func() {
		c, x := context.WithTimeout(context.Background(), 20*time.Second)
		defer x()
		if e := db.Drop(c); e != nil {
			t.Error(e)
		}
	})
	created, e := seeder.InitializeFinal(ctx, db, raw, seeder.FinalOpenings{Balige: 300000, Simaremare: 300000}, [3]string{"Fixture-S4-A!", "Fixture-S4-B!", "Fixture-S4-P!"})
	if e != nil || !created {
		t.Fatal("seed", e)
	}
	s := store.FinalStore{DB: db}
	now := time.Now()
	for _, id := range []string{"H-1657", "H-520"} {
		before, e := s.Read(ctx, id)
		if e != nil {
			t.Fatal(e)
		}
		next, e := d.BuildDemo(before, now)
		if e != nil {
			t.Fatal(e)
		}
		if e = d.VerifyDemoFile(filepath.Join("..", "..", "..", "..", "data", "synthetic"), next); e != nil {
			t.Fatal(e)
		}
		a := k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: d.DemoActor, Action: d.DemoAction, Before: "S4-DEMO-V1", Reason: d.DemoReason}
		if e = s.Commit(ctx, before, next, a); e != nil {
			t.Fatal(e)
		}
		got, e := s.Read(ctx, id)
		if e != nil || !d.SameDemo(got, a) {
			t.Fatal("readback", e)
		}
		if e = d.VerifyDemoFile(filepath.Join("..", "..", "..", "..", "data", "synthetic"), got); e != nil {
			t.Fatal(e)
		}
		original, known, e := originalDemo(ctx, s, got)
		if e != nil || !known || len(original) != len(got.Reports) {
			t.Fatal("provenance", e)
		}
	}
	snap, e := readSnapshot(ctx, db, s, time.Now())
	if e != nil || len(snap.Finances) != 2 {
		t.Fatal("snapshot", e)
	}
	for _, o := range snap.Finances {
		if o.RecognizedCentral != 0 {
			t.Fatal("fabricated approval")
		}
		for _, p := range o.Provenance {
			if p != "DEMO_SYNTHETIC" {
				t.Fatal("provenance")
			}
		}
	}
	// A later edit must never turn imported data into certified historical data.
	before, e := s.Read(ctx, "H-1657")
	if e != nil {
		t.Fatal(e)
	}
	next := k.Clone(before)
	now = time.Now()
	if e = next.SaveReport(d.DemoStart(before.ID), k.Income, []k.Input{{ID: "I-1A", Amount: 50000000, Checked: true}}, now); e != nil {
		t.Fatal(e)
	}
	next.Version++
	if e = s.Commit(ctx, before, next, k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: "fixture", Action: "report"}); e != nil {
		t.Fatal(e)
	}
	snap, e = readSnapshot(ctx, db, s, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	for _, o := range snap.Finances {
		if o.ID == "H-1657" && o.Provenance[d.DemoStart(o.ID)+"/"+k.Income] != "DEMO_EDITED" {
			t.Fatal("edit lineage lost")
		}
	}
}
