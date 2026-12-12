package keuangan

import (
	"errors"
	"time"
)

func Day(t time.Time) string           { return t.In(WIB).Format("2006-01-02") }
func Date(s string) (time.Time, error) { return time.ParseInLocation("2006-01-02", s, WIB) }
func Sunday(t time.Time) string        { t = t.In(WIB); return Day(t.AddDate(0, 0, (7-int(t.Weekday()))%7)) }
func WeekOf(s string) (Week, error) {
	t, e := Date(s)
	if e != nil || t.Weekday() != time.Sunday {
		return Week{}, errors.New("Periode harus tanggal hari Minggu")
	}
	return Week{s, Day(t.AddDate(0, 0, -6)), s[:7], (t.Day()-1)/7 + 1, Day(t.AddDate(0, 0, 3))}, nil
}
func Weeks(month string) []Week {
	t, e := time.ParseInLocation("2006-01", month, WIB)
	if e != nil {
		return nil
	}
	result := []Week{}
	for x := t; x.Month() == t.Month(); x = x.AddDate(0, 0, 1) {
		if x.Weekday() == time.Sunday {
			w, _ := WeekOf(Day(x))
			result = append(result, w)
		}
	}
	return result
}
func Status(w Week, r Report, exists bool, now time.Time) string {
	today := Day(now)
	if exists {
		t, e := time.Parse(time.RFC3339Nano, r.FirstSaved)
		if e != nil {
			return "WAKTU_TIDAK_VALID"
		}
		if Day(t) > w.Deadline {
			return "TERLAMBAT_SUDAH_LAPOR"
		}
		return "TEPAT_WAKTU"
	}
	if today <= w.ID {
		return "SEDANG_BERJALAN"
	}
	if today > w.Deadline {
		return "TERLAMBAT_BELUM_LAPOR"
	}
	if today == w.Deadline {
		return "JATUH_TEMPO"
	}
	return "MENUNGGU_LAPORAN"
}
