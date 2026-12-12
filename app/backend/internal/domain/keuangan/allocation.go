package keuangan

import (
	"errors"
	"sort"
)

// Largest remainder guarantees category totals reconcile exactly to weekly 55%.
func Allocate(rows []Row) {
	var total, base int64
	order := make([]int, 0, len(rows))
	for i := range rows {
		r := &rows[i]
		if r.Facility {
			r.Central = 0
			r.Local = r.Amount
			continue
		}
		total += r.Amount
		r.Central = r.Amount * 55 / 100
		base += r.Central
		order = append(order, i)
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := rows[order[i]], rows[order[j]]
		ra, rb := a.Amount*55%100, b.Amount*55%100
		if ra == rb {
			return a.CategoryID < b.CategoryID
		}
		return ra > rb
	})
	remaining := (total*55+50)/100 - base
	for _, i := range order {
		if remaining > 0 {
			rows[i].Central++
			remaining--
		}
		rows[i].Local = rows[i].Amount - rows[i].Central
	}
}
func (f *Finance) rows(kind, start, end string, inputs []Input, prior []Row) ([]Row, error) {
	if !ValidKind(kind) {
		return nil, errors.New("Jenis tidak valid")
	}
	allowed := map[string]Row{}
	for _, c := range f.Categories {
		if c.Kind == kind && c.From <= end && (c.Until == "" || c.Until > start) {
			allowed[c.ID] = Row{CategoryID: c.ID, Name: c.Name, Group: c.Group}
		}
	}
	for _, r := range prior {
		// Preserve the historical category label/group on correction.
		r.Amount, r.Local, r.Central = 0, 0, 0
		r.Checked = false
		allowed[r.CategoryID] = r
	}
	if len(allowed) == 0 {
		return nil, errors.New("Belum ada kategori aktif")
	}
	seen := map[string]bool{}
	for _, v := range inputs {
		r, ok := allowed[v.ID]
		if !ok || seen[v.ID] || v.Amount < 0 || v.Amount > MaxMoney || (!v.Checked && v.Amount != 0) {
			return nil, errors.New("Rincian kategori/nominal tidak valid")
		}
		seen[v.ID] = true
		r.Checked = v.Checked
		r.Amount = v.Amount
		allowed[v.ID] = r
	}
	rows := []Row{}
	for _, r := range allowed {
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].CategoryID < rows[j].CategoryID })
	return rows, nil
}
