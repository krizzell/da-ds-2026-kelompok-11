package seeder

import (
	"context"
	"errors"
	"fmt"
)

// The same fail-closed sequencing is tested with a fake and used by the real
// Mongo initializer. Claim is atomic (unique metadata _id), not a read lock.
// A partial attempt is never automatically resumed or deleted.
type finalSeedIO interface {
	inspect(context.Context) (string, error)
	claim(context.Context) error
	stage(context.Context) error
	verify(context.Context) error
	ready(context.Context) error
}

func runFinalSeed(ctx context.Context, io finalSeedIO, checkOnly bool) (bool, error) {
	state, e := io.inspect(ctx)
	if e != nil {
		return false, e
	}
	if state == SeedReady {
		if e = io.verify(ctx); e != nil {
			return false, fmt.Errorf("Pemeriksaan database READY gagal: %w", e)
		}
		return false, nil
	}
	if state != "EMPTY" {
		return false, errors.New("Database tidak kosong atau inisialisasi belum selesai; tidak ada overwrite/reset otomatis")
	}
	if checkOnly {
		return false, errors.New("Database final belum diinisialisasi")
	}
	if e = io.claim(ctx); e != nil {
		return false, fmt.Errorf("Klaim initializer gagal: %w", e)
	}
	if e = io.stage(ctx); e != nil {
		return false, fmt.Errorf("Seed belum selesai (INITIALIZING); hentikan, periksa database: %w", e)
	}
	if e = io.verify(ctx); e != nil {
		return false, fmt.Errorf("Verifikasi sebelum READY gagal: %w", e)
	}
	if e = io.ready(ctx); e != nil {
		return false, fmt.Errorf("Publikasi READY gagal/ambigu; jalankan pemeriksaan ulang: %w", e)
	}
	return true, nil
}
