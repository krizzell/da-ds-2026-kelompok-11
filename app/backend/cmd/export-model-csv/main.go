package main

import (
	d "HKBP/internal/datafinal"
	k "HKBP/internal/domain/keuangan"
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func run() error {
	plan := flag.String("plan", "", "Private plan JSON")
	out := flag.String("out", "", "Output directory")
	flag.Parse()
	if flag.NArg() != 0 || *plan == "" || *out == "" {
		return fmt.Errorf("-plan dan -out wajib")
	}
	p, e := d.ReadModelPlan(*plan)
	if e != nil {
		return e
	}
	f, e := k.NewFinalFinance("H-1657", "2023-01-01", 300000)
	if e != nil {
		return e
	}
	f, e = d.BuildModel(f, p, time.Now())
	if e != nil {
		return e
	}
	raw, e := d.ModelCSV(f, p)
	if e != nil {
		return e
	}
	path := filepath.Join(*out, d.ModelFile)
	if old, e := os.ReadFile(path); e == nil {
		if !bytes.Equal(old, raw) {
			return fmt.Errorf("CSV existing berbeda; jangan overwrite")
		}
	} else {
		if !os.IsNotExist(e) {
			return e
		}
		file, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		_, e = file.Write(raw)
		ce := file.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	if e = d.VerifyModelCSV(f, p, path); e != nil {
		return e
	}
	fmt.Printf("MODEL CSV OK: %d laporan; saldo skenario %d; belum disetujui Pusat\n", len(f.Reports), f.Balance().Cash)
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
