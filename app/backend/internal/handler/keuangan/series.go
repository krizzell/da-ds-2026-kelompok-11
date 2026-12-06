package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	"net/http"
	"time"
)

func (s Server) series(w http.ResponseWriter, r *http.Request, u User) {
	f, e := s.finance(r, u)
	if e != nil {
		fail(w, 503, "Data belum tersedia")
		return
	}
	q := r.URL.Query()
	data, e := f.Series(keuangan.SeriesRequest{From: q.Get("from"), To: q.Get("to"), Mode: q.Get("mode"), Kind: q.Get("kind"), Basis: q.Get("basis"), CategoryIDs: q["categoryId"]}, time.Now())
	if e != nil {
		fail(w, 400, e.Error())
		return
	}
	respond(w, 200, map[string]any{"series": data, "version": f.Version, "source": "SIMULASI"})
}
