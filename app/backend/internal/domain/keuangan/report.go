package keuangan

import (
	"errors"
	"time"
)

func (f *Finance) SaveReport(week, kind string, inputs []Input, now time.Time) error {
	w, e := WeekOf(week)
	if e != nil || week < f.Start || week > Day(now) || f.IsClosed(w.Month) {
		return errors.New("Periode belum berakhir, sebelum awal data, atau bulan ditutup")
	}
	if week == Day(now) {
		return errors.New("Laporan final dapat disimpan mulai Senin setelah periode selesai")
	}
	if kind == Income {
		if err := f.incomeUnlocked(w.Month); err != nil {
			return err
		}
	}
	old, exists := f.Report(week, kind)
	var rows []Row
	if f.IsFinal() {
		rows, e = f.finalRows(kind, []Week{w}, inputs, old.Rows, now, false)
	} else {
		rows, e = f.rows(kind, week, week, inputs, old.Rows)
	}
	if e != nil {
		return e
	}
	if kind == Income {
		Allocate(rows)
	}
	t := now.UTC().Format(time.RFC3339Nano)
	r := Report{week, kind, rows, t, t}
	if exists {
		r.FirstSaved = old.FirstSaved
	}
	copyReports := append([]Report(nil), f.Reports...)
	if exists {
		for i, x := range f.Reports {
			if x.Week == week && x.Kind == kind {
				f.Reports[i] = r
				break
			}
		}
	} else {
		f.Reports = append(f.Reports, r)
	}
	if e = f.ValidateCash(); e != nil {
		f.Reports = copyReports
		return e
	}
	return nil
}
func (f *Finance) SavePlan(month, kind string, inputs []Input, now time.Time) error {
	if f.IsFinal() && kind != Expense {
		return errors.New("Huria hanya dapat membuat anggaran pengeluaran")
	}
	ws := Weeks(month)
	if len(ws) == 0 || month < f.Start[:7] || month > Day(now)[:7] || f.IsClosed(month) {
		return errors.New("Bulan tidak valid atau sudah ditutup")
	}
	old, exists := f.Plan(month, kind)
	var rows []Row
	var e error
	if f.IsFinal() {
		rows, e = f.finalRows(kind, ws, inputs, old.Rows, now, true)
	} else {
		rows, e = f.rows(kind, ws[0].ID, ws[len(ws)-1].ID, inputs, old.Rows)
	}
	if e != nil {
		return e
	}
	p := Plan{month, kind, rows, now.UTC().Format(time.RFC3339Nano)}
	backup := append([]Plan(nil), f.Plans...)
	if exists {
		for i, x := range f.Plans {
			if x.Month == month && x.Kind == kind {
				f.Plans[i] = p
				break
			}
		}
	} else {
		f.Plans = append(f.Plans, p)
	}
	if e = f.ValidateCash(); e != nil {
		f.Plans = backup
		return e
	}
	return nil
}
func (f *Finance) Close(month string, now time.Time) error {
	ws := Weeks(month)
	if len(ws) == 0 || month >= Day(now)[:7] || month < f.Start[:7] || f.IsClosed(month) {
		return errors.New("Hanya bulan lampau yang belum ditutup")
	}
	for _, w := range ws {
		if w.ID < f.Start {
			continue
		}
		for _, k := range []string{Income, Expense} {
			if _, ok := f.Report(w.ID, k); !ok {
				return errors.New("Laporan mingguan belum lengkap")
			}
		}
	}
	f.Closed = append(f.Closed, month)
	return nil
}
func (f *Finance) Reopen(month string) error {
	for i, x := range f.Closed {
		if x == month {
			old := append([]string(nil), f.Closed...)
			f.Closed = append(f.Closed[:i], f.Closed[i+1:]...)
			if e := f.ValidateCash(); e != nil {
				f.Closed = old
				return e
			}
			return nil
		}
	}
	return errors.New("Bulan belum ditutup")
}
