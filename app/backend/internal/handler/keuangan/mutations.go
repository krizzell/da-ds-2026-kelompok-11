package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

func (s Server) mutate(action string) func(http.ResponseWriter, *http.Request, User) {
	return func(w http.ResponseWriter, r *http.Request, u User) {
		var c Change
		if e := decode(w, r, &c); e != nil {
			fail(w, 400, "Input tidak valid")
			return
		}
		f, e := s.finance(r, u)
		if e != nil {
			fail(w, 503, "Data keuangan tidak tersedia")
			return
		}
		if c.Version != f.Version {
			fail(w, 409, "Data sudah berubah; muat ulang")
			return
		}
		next := keuangan.Clone(f)
		now := time.Now()
		if e = keuangan.ApplyChange(&next, c, action, now, randomID); e != nil {
			fail(w, 400, e.Error())
			return
		}
		if strings.HasPrefix(action, "preview-") {
			respond(w, 200, financeResponse(next))
			return
		}
		next.Version++
		change := keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: u.Email, Action: action, Reason: c.Reason, Before: c.Kind + " " + c.Week + " " + c.Month + " " + c.ID}
		e = (store.Store{DB: s.DB}).Commit(r.Context(), f, next, change)
		if errors.Is(e, store.ErrConflict) {
			fail(w, 409, e.Error())
			return
		}
		if e != nil {
			log.Printf("Commit keuangan: %v", e)
			fail(w, 500, "Penyimpanan belum terkonfirmasi; muat ulang sebelum mencoba lagi")
			return
		}
		respond(w, 200, financeResponse(next))
	}
}
func (s Server) month(w http.ResponseWriter, r *http.Request, u User) {
	f, e := s.finance(r, u)
	if e != nil {
		fail(w, 503, "Data belum tersedia")
		return
	}
	m, e := f.MonthSummary(r.URL.Query().Get("month"), time.Now())
	if e != nil {
		fail(w, 400, e.Error())
		return
	}
	respond(w, 200, map[string]any{"summary": m, "version": f.Version, "currentBalance": f.Balance(), "source": "SIMULASI", "targetEstimates": f.TargetEstimates(m.Month, time.Now())})
}
func (s Server) history(w http.ResponseWriter, r *http.Request, u User) {
	rows, e := (store.Store{DB: s.DB}).History(r.Context(), u.HuriaID, 100)
	if e != nil {
		fail(w, 503, "Riwayat belum tersedia")
		return
	}
	out := []map[string]any{}
	for _, x := range rows {
		out = append(out, map[string]any{"version": x.Version, "change": x.Change})
	}
	respond(w, 200, out)
}
