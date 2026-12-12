package keuangan

import (
	"errors"
	"sort"
	"time"
)

type SeriesRequest struct {
	From        string   `json:"from"`
	To          string   `json:"to"`
	Mode        string   `json:"mode"`
	Kind        string   `json:"kind"`
	Basis       string   `json:"basis"`
	CategoryIDs []string `json:"categoryIds"`
}
type Point struct {
	Period   string `json:"period"`
	Value    *int64 `json:"value"`
	Expected int    `json:"expected"`
	Reported int    `json:"reported"`
}
type CategorySeries struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Group  string  `json:"group"`
	Points []Point `json:"points"`
}

func MonthRange(f Finance, from, to string, now time.Time) ([]string, error) {
	a, e := time.ParseInLocation("2006-01", from, WIB)
	if e != nil {
		return nil, e
	}
	b, e := time.ParseInLocation("2006-01", to, WIB)
	if e != nil || a.After(b) || from < f.Start[:7] || to > Day(now)[:7] {
		return nil, errors.New("Rentang bulan tidak valid atau di luar cakupan")
	}
	out := []string{}
	for x := a; !x.After(b); x = x.AddDate(0, 1, 0) {
		out = append(out, x.Format("2006-01"))
		if len(out) > 120 {
			return nil, errors.New("Rentang maksimal 120 bulan")
		}
	}
	return out, nil
}
func (f Finance) Series(q SeriesRequest, now time.Time) ([]CategorySeries, error) {
	if !ValidKind(q.Kind) || (q.Mode != "week" && q.Mode != "month" && q.Mode != "year") || (q.Basis != "gross" && q.Basis != "local" && q.Basis != "central") {
		return nil, errors.New("Jenis, mode atau dasar nominal tidak valid")
	}
	if q.Kind == Expense && q.Basis != "gross" {
		return nil, errors.New("Pengeluaran hanya memakai nominal aktual")
	}
	ms, e := MonthRange(f, q.From, q.To, now)
	if e != nil {
		return nil, e
	}
	ids := map[string]bool{}
	for _, id := range q.CategoryIDs {
		c, ok := f.Category(id)
		if !ok || c.Kind != q.Kind {
			return nil, errors.New("Kategori tidak valid")
		}
		ids[id] = true
	}
	reps := map[string]Report{}
	for _, r := range f.Reports {
		if r.Kind == q.Kind {
			reps[r.Week] = r
		}
	}
	out := []CategorySeries{}
	for _, c := range f.Categories {
		if c.Kind != q.Kind || (len(ids) > 0 && !ids[c.ID]) {
			continue
		}
		s := CategorySeries{ID: c.ID, Name: c.Name, Group: c.Group, Points: []Point{}}
		mp := map[string]*Point{}
		for _, m := range ms {
			for _, w := range Weeks(m) {
				if w.ID < f.Start {
					continue
				}
				period := w.ID
				if q.Mode == "month" {
					period = m
				}
				if q.Mode == "year" {
					period = m[:4]
				}
				p := mp[period]
				if p == nil {
					p = &Point{Period: period}
					mp[period] = p
				}
				if !c.Active(w.ID) {
					continue
				}
				p.Expected++
				r, ok := reps[w.ID]
				if !ok {
					continue
				}
				for _, row := range r.Rows {
					if row.CategoryID == c.ID {
						v := row.Amount
						if q.Kind == Income {
							if q.Basis == "local" {
								v = row.Local
							} else if q.Basis == "central" {
								v = row.Central
							}
						}
						add(&p.Value, v)
						p.Reported++
						break
					}
				}
			}
		}
		for _, p := range mp {
			s.Points = append(s.Points, *p)
		}
		sort.Slice(s.Points, func(i, j int) bool { return s.Points[i].Period < s.Points[j].Period })
		out = append(out, s)
	}
	return out, nil
}
