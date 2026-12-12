package keuangan

import (
	"errors"
	"strings"
	"time"
)

func (f *Finance) RenameCategory(id, name string) error {
	if f.IsFinal() {
		return f.renameFinalCategory(id, name)
	}
	name = strings.TrimSpace(name)
	if !ValidCategoryName(name) {
		return errors.New("Nama kategori tidak valid")
	}
	for i, c := range f.Categories {
		if c.ID == id {
			if c.Kind == Income && NonOperational(name) {
				return errors.New("Penerimaan non-operasional belum didukung")
			}
			for _, other := range f.Categories {
				if other.ID != id && other.Kind == c.Kind && strings.EqualFold(strings.Join(strings.Fields(other.Name), " "), strings.Join(strings.Fields(name), " ")) {
					return errors.New("Kategori sudah terdaftar")
				}
			}
			f.Categories[i].Name = name
			f.Categories[i].Group = Classify(name, c.Kind)
			return nil
		}
	}
	return errors.New("Kategori tidak ditemukan")
}
func (f *Finance) DisableCategory(id string, now time.Time) error {
	if f.IsFinal() {
		return f.disableFinalCategory(id, now)
	}
	for i, c := range f.Categories {
		if c.ID == id {
			if c.Until != "" {
				return errors.New("Kategori sudah nonaktif")
			}
			f.Categories[i].Until = Sunday(now.AddDate(0, 0, 7))
			return nil
		}
	}
	return errors.New("Kategori tidak ditemukan")
}
func (f *Finance) CancelReport(week, kind, reason string) error {
	w, e := WeekOf(week)
	if e != nil || !ValidKind(kind) || f.IsClosed(w.Month) || strings.TrimSpace(reason) == "" {
		return errors.New("Periode/jenis/alasan pembatalan tidak valid atau bulan ditutup")
	}
	if kind == Income {
		if err := f.incomeUnlocked(w.Month); err != nil {
			return err
		}
	}
	for i, r := range f.Reports {
		if r.Week == week && r.Kind == kind {
			old := append([]Report(nil), f.Reports...)
			f.Reports = append(f.Reports[:i], f.Reports[i+1:]...)
			if e = f.ValidateCash(); e != nil {
				f.Reports = old
				return e
			}
			return nil
		}
	}
	return errors.New("Laporan tidak ditemukan")
}
func (f *Finance) CancelPlan(month, kind, reason string) error {
	if f.IsFinal() && kind != Expense {
		return errors.New("Huria hanya mengelola anggaran pengeluaran")
	}
	if len(Weeks(month)) == 0 || !ValidKind(kind) || f.IsClosed(month) || strings.TrimSpace(reason) == "" {
		return errors.New("Periode/jenis/alasan pembatalan tidak valid atau bulan ditutup")
	}
	for i, p := range f.Plans {
		if p.Month == month && p.Kind == kind {
			old := append([]Plan(nil), f.Plans...)
			f.Plans = append(f.Plans[:i], f.Plans[i+1:]...)
			if e := f.ValidateCash(); e != nil {
				f.Plans = old
				return e
			}
			return nil
		}
	}
	return errors.New("Rencana tidak ditemukan")
}
