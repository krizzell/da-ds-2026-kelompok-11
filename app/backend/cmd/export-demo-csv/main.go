// Export only the synthetic fixtures. Never replace an existing file.
package main

import (
	d "HKBP/internal/datafinal"
	k "HKBP/internal/domain/keuangan"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func run() error {
	out := flag.String("out", "", "Folder keluaran baru")
	flag.Parse()
	if *out == "" || flag.NArg() != 0 {
		return fmt.Errorf("-out wajib")
	}
	for _, id := range []string{"H-1657", "H-520"} {
		f, e := k.NewFinalFinance(id, "2023-01-01", 300000)
		if e != nil {
			return e
		}
		f, e = d.BuildDemo(f, time.Now())
		if e != nil {
			return e
		}
		raw, e := d.DemoCSV(f)
		if e != nil {
			return e
		}
		p := filepath.Join(*out, d.DemoFile(id))
		file, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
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
		if e = d.VerifyDemoFile(*out, f); e != nil {
			return e
		}
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
