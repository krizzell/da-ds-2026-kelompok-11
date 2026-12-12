package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	"fmt"
	"net/http"
	"time"
)

func sendXLSX(w http.ResponseWriter, sheets []keuangan.Sheet, hid string) {
	data, e := keuangan.XLSXFile(sheets)
	if e != nil {
		fail(w, 500, "Ekspor gagal")
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="HKBP_%s.xlsx"`, hid))
	_, _ = w.Write(data)
}
func (s Server) export(w http.ResponseWriter, r *http.Request, u User) {
	if v := r.URL.Query().Get("format"); v != "" && v != "xlsx" {
		fail(w, 400, "Ekspor hanya Excel (.xlsx)")
		return
	}
	p := r.URL.Query().Get("period")
	if p == "" {
		p = r.URL.Query().Get("month")
	}
	f, e := s.finance(r, u)
	if e != nil {
		fail(w, 503, "Data belum tersedia")
		return
	}
	sheets, e := keuangan.ExportPeriod(f, p, time.Now())
	if e != nil {
		fail(w, 400, e.Error())
		return
	}
	sendXLSX(w, sheets, u.HuriaID)
}
func (s Server) customExport(w http.ResponseWriter, r *http.Request, u User) {
	var q keuangan.ExportSelection
	if e := decode(w, r, &q); e != nil {
		fail(w, 400, "Pilihan ekspor tidak valid")
		return
	}
	f, e := s.finance(r, u)
	if e != nil {
		fail(w, 503, "Data belum tersedia")
		return
	}
	sheets, e := f.CustomExport(q, time.Now())
	if e != nil {
		fail(w, 400, e.Error())
		return
	}
	sendXLSX(w, sheets, u.HuriaID)
}
