package main

import (
	kh "HKBP/internal/handler/keuangan"
	"context"
	"errors"
	"flag"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"os"
	"time"

	"HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func run() error {
	mode := flag.String("mode", "validate", "validate | initialize | check")
	hierarchy := flag.String("hierarchy", "../../data/local/hierarchy.json", "Master wilayah lokal")
	config := flag.String("config", ".env.keuangan.final", "Konfigurasi khusus final")
	balige := flag.Int64("balige-opening", -1, "Saldo awal Balige dalam rupiah")
	sim := flag.Int64("simaremare-opening", -1, "Saldo awal Simaremare dalam rupiah")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("Argumen tambahan tidak didukung")
	}
	if *mode != "validate" && *mode != "initialize" && *mode != "check" {
		return errors.New("Mode tidak dikenal")
	}
	raw, e := os.ReadFile(*hierarchy)
	if e != nil {
		return errors.New("Master lokal tidak ditemukan atau tidak dapat dibaca")
	}
	openings := seeder.FinalOpenings{Balige: *balige, Simaremare: *sim}
	if *mode == "validate" || *mode == "initialize" {
		p, e := seeder.BuildFinalSeedPlan(raw, openings)
		if e != nil {
			return e
		}
		if p.MasterSHA != seeder.FinalVerifiedMasterSHA {
			return errors.New("Fingerprint master berbeda dari baseline resmi; gunakan master lokal dari ZIP awal")
		}
		fmt.Printf("MASTER OK: %d distrik, %d ressort, %d Huria; 2 managed Huria, 3 akun rencana. Canonical SHA256 %s\n", len(p.Districts), len(p.Resorts), len(p.Huria), p.MasterSHA)
		if *mode == "validate" {
			return nil
		}
	}
	// Read, don't load into environment; legacy .env is never consulted.
	cfg, e := godotenv.Read(*config)
	if e != nil {
		return errors.New("Konfigurasi final tidak dapat dibaca")
	}
	if !keuanganstore.IsProjectDatabase(cfg["HKBP_FINAL_DB"]) || cfg["HKBP_FINAL_MONGO_URI"] == "" {
		return errors.New("HKBP_FINAL_DB wajib memakai prefiks hkbp_pg003_ dan URI wajib diisi")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(cfg["HKBP_FINAL_MONGO_URI"]).SetServerSelectionTimeout(10 * time.Second))
	if e != nil {
		return errors.New("Konfigurasi koneksi MongoDB tidak valid")
	}
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		_ = client.Disconnect(c)
	}()
	if e = client.Ping(ctx, readpref.Primary()); e != nil {
		return errors.New("MongoDB tidak dapat diakses; periksa server, URI dan izin lokal")
	}
	db := client.Database(cfg["HKBP_FINAL_DB"])
	var meta seeder.FinalSeedMetadata
	lookup := db.Collection("metadata").FindOne(ctx, bson.M{"_id": seeder.FinalSeedID}).Decode(&meta)
	if lookup != nil && !errors.Is(lookup, mongo.ErrNoDocuments) {
		return errors.New("Metadata database tidak dapat diperiksa")
	}
	if lookup == nil && meta.SeedState == seeder.SeedReady {
		if *mode == "initialize" && openings != meta.Openings {
			return errors.New("Saldo awal tersimpan berbeda. Database tidak diubah")
		}
		plan, err := seeder.BuildFinalSeedPlan(raw, meta.Openings)
		if err != nil || plan.MasterSHA != meta.MasterSHA {
			return errors.New("Master dan metadata tidak cocok")
		}
		server, err := kh.NewFinalServer(db)
		if err != nil {
			return err
		}
		if err = server.Ready(ctx); err != nil {
			return err
		}
		fmt.Println("CHECK OK: runtime READY; akun, saldo, dan riwayat tetap tersimpan.")
		return nil
	}
	if *mode == "check" {
		if e = seeder.CheckFinalInitialization(ctx, db, raw); e != nil {
			return e
		}
		fmt.Println("CHECK OK: database final READY; initial empty checkpoint terverifikasi.")
		return nil
	}
	passwords := [3]string{os.Getenv("HKBP_FINAL_BALIGE_PASSWORD"), os.Getenv("HKBP_FINAL_SIMAREMARE_PASSWORD"), os.Getenv("HKBP_FINAL_PUSAT_PASSWORD")}
	for _, k := range []string{"HKBP_FINAL_BALIGE_PASSWORD", "HKBP_FINAL_SIMAREMARE_PASSWORD", "HKBP_FINAL_PUSAT_PASSWORD"} {
		_ = os.Unsetenv(k)
	}
	created, e := seeder.InitializeFinal(ctx, db, raw, openings, passwords)
	if e != nil {
		return e
	}
	if created {
		fmt.Println("INITIALIZE OK:", db.Name(), "READY")
	} else {
		fmt.Println("CHECK OK: database sudah READY; tidak ada perubahan data atau password.")
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "GAGAL:", e)
		os.Exit(1)
	}
}
