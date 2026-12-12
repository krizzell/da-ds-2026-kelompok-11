package keuangan

import (
	"errors"
	"time"
)

// Only the start of the current interval may be extended. Historic periods,
// posted amounts and saved allocation snapshots remain untouched.
func (f *Finance) ActivateFacilityFrom(week string, now time.Time) error {
	start, err := Date(week)
	current := Sunday(now)
	if !f.IsFinal() || err != nil || start.Weekday() != time.Sunday || Day(start) != week || week < f.Start || week > current {
		return errors.New("Pilih hari Minggu dalam masa pencatatan sampai minggu berjalan")
	}
	periods := append([]WeekRange(nil), f.FacilityPeriods...)
	until := current
	if n := len(periods); n > 0 && periods[n-1].Until == "" {
		until = periods[n-1].From
		if week >= until {
			return nil
		}
		periods = periods[:n-1]
	}
	if n := len(periods); n > 0 && (periods[n-1].Until == "" || week < periods[n-1].Until) {
		return errors.New("Tanggal mulai bertabrakan dengan riwayat fasilitas")
	}
	for t := start; Day(t) <= until; t = t.AddDate(0, 0, 7) {
		month := Day(t)[:7]
		if f.IsClosed(month) || f.incomeUnlocked(month) != nil {
			return errors.New("Pilih minggu setelah bulan tertutup atau terkunci Pusat (" + month + ")")
		}
	}
	if n := len(periods); n > 0 && periods[n-1].Until == week {
		periods[n-1].Until = ""
	} else {
		periods = append(periods, WeekRange{From: week})
	}
	f.FacilityPeriods = periods
	return nil
}
