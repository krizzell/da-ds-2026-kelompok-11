package main

// Local-only final runtime. Legacy entry point remains unchanged until the
// compatible UI and finance routes are ready. No initialization or migration.
import (
	"HKBP/internal/projectconfig"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"

	keuanganhttp "HKBP/internal/handler/keuangan"
	store "HKBP/internal/repository/keuangan"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func run() error {
	config := flag.String("config", ".env.keuangan.final", "Konfigurasi final lokal")
	port := flag.Int("port", 0, "Port final lokal terpisah dari legacy (8081)")
	flag.Parse()
	if flag.NArg() != 0 || *port != 0 && (*port < 1024 || *port > 65535 || *port == 8081) {
		return errors.New("Port final tidak valid atau bentrok dengan port legacy 8081")
	}
	cfg, e := godotenv.Read(*config)
	if e != nil {
		return errors.New("Konfigurasi final tidak tersedia")
	}
	if !store.IsProjectDatabase(cfg["HKBP_FINAL_DB"]) || cfg["HKBP_FINAL_MONGO_URI"] == "" {
		return errors.New("HKBP_FINAL_DB wajib memakai prefiks hkbp_pg003_ dan URI wajib diisi")
	}
	if *port == 0 {
		*port, e = projectconfig.Port(cfg)
		if e != nil {
			return e
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client, e := mongo.Connect(options.Client().ApplyURI(cfg["HKBP_FINAL_MONGO_URI"]).SetServerSelectionTimeout(10 * time.Second))
	if e != nil {
		return errors.New("Konfigurasi MongoDB tidak valid")
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = client.Disconnect(c)
	}()
	ready, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if e = client.Ping(ready, readpref.Primary()); e != nil {
		return errors.New("MongoDB final tidak dapat diakses")
	}
	api, e := keuanganhttp.NewFinalServer(client.Database(cfg["HKBP_FINAL_DB"]))
	if e != nil {
		return errors.New("Runtime final tidak valid")
	}
	if e = api.Ready(ready); e != nil {
		return errors.New("Database final belum siap untuk runtime; periksa metadata, master, akun dan head keuangan")
	}
	address := "127.0.0.1:" + strconv.Itoa(*port)
	listener, e := net.Listen("tcp", address)
	if e != nil {
		return errors.New("Port final tidak dapat dibuka; periksa proses lain")
	}
	defer listener.Close()
	srv := &http.Server{Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 40 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	fmt.Printf("FINAL API READY: http://%s (%s; S1B-FINAL identity-directory-huria-pusat-reporting-analytics-target-org)\n", address, cfg["HKBP_FINAL_DB"])
	select {
	case e = <-done:
		if !errors.Is(e, http.ErrServerClosed) {
			return errors.New("Server final berhenti tidak normal")
		}
	case <-ctx.Done():
		c, s := context.WithTimeout(context.Background(), 10*time.Second)
		defer s()
		if e = srv.Shutdown(c); e != nil {
			_ = srv.Close()
			return errors.New("Shutdown final tidak selesai")
		}
		<-done
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "GAGAL:", e)
		os.Exit(1)
	}
}
