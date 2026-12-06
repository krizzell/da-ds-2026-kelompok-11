package main

import (
	"HKBP/internal/database"
	keuanganhttp "HKBP/internal/handler/keuangan"
	"HKBP/internal/router"
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	seed := flag.Bool("seed", false, "Inisialisasi database simulasi kosong")
	hierarchy := flag.String("hierarchy", "../../data/local/hierarchy.json", "Lokasi master wilayah")
	flag.Parse()
	if e := godotenv.Load(".env.keuangan"); e != nil {
		log.Fatal("Buat app/backend/.env.keuangan dari template baru: ", e)
	}
	name := os.Getenv("HKBP_KEUANGAN_DB")
	uri := os.Getenv("HKBP_KEUANGAN_MONGO_URI")
	port := os.Getenv("HKBP_KEUANGAN_PORT")
	if name != "hkbp_keuangan_huria_dev" {
		log.Fatal("HKBP_KEUANGAN_DB harus hkbp_keuangan_huria_dev; database lama tidak digunakan")
	}
	p, e := strconv.Atoi(port)
	if e != nil || p < 1 || p > 65535 || uri == "" {
		log.Fatal("URI/port MongoDB/backend tidak valid")
	}
	db, e := database.Connect(uri, name)
	if e != nil {
		log.Fatal("MongoDB: ", e)
	}
	defer func() {
		ctx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = db.Client().Disconnect(ctx)
	}()
	s := keuanganhttp.Server{DB: db}
	if *seed {
		ctx, c := context.WithTimeout(context.Background(), 3*time.Minute)
		defer c()
		if e = s.Seed(ctx, *hierarchy, false, time.Now()); e != nil {
			log.Fatal("Seed gagal: ", e)
		}
		return
	}
	if e = s.Ready(context.Background()); e != nil {
		log.Fatal("Database belum siap: ", e)
	}
	log.Printf("HKBP Keuangan Huria: %s, http://127.0.0.1:%s", name, port)
	srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: router.NewKeuangan(s.Handler()), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
