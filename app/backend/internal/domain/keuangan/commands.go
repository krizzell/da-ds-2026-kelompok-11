package keuangan

import (
	"errors"
	"strings"
	"time"
)

type NewCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Change struct {
	Mode          string        `json:"mode,omitempty"`
	Reason        string        `json:"reason,omitempty"`
	NewCategories []NewCategory `json:"newCategories,omitempty"`

	Version int64   `json:"version"`
	Week    string  `json:"week"`
	Month   string  `json:"month"`
	Kind    string  `json:"kind"`
	Name    string  `json:"name"`
	ID      string  `json:"id"`
	Rows    []Input `json:"rows"`
}

// clone copies slices modified by domain operations. Rows are immutable during
// operations; SaveReport/SavePlan always construct new rows.
func Clone(f Finance) Finance {
	f.Categories = append([]Category{}, f.Categories...)
	f.Reports = append([]Report{}, f.Reports...)
	f.Plans = append([]Plan{}, f.Plans...)
	f.Closed = append([]string{}, f.Closed...)
	return f
}
func ApplyChange(f *Finance, c Change, action string, now time.Time, newID func() (string, error)) error {
	if len(c.Reason) > 500 {
		return errors.New("Alasan maksimal 500 byte")
	}
	if len(c.NewCategories) > 0 && action != "report" && action != "preview-report" {
		return errors.New("Kategori tambahan hanya untuk laporan")
	}
	switch action {
	case "category":
		if c.Week == "" {
			c.Week = Sunday(now)
		}
		if c.Week > Sunday(now) {
			return errors.New("Kategori belum boleh berlaku di masa depan")
		}
		id, e := newID()
		if e != nil {
			return e
		}
		return f.AddCategory(id, c.Name, c.Kind, c.Week)
	case "rename":
		return f.RenameCategory(c.ID, c.Name)
	case "disable":
		return f.DisableCategory(c.ID, now)
	case "report", "preview-report":
		_, exists := f.Report(c.Week, c.Kind)
		if c.Mode != "" && c.Mode != "create" && c.Mode != "update" {
			return errors.New("Mode tidak valid")
		}
		if c.Mode == "create" && exists {
			return errors.New("Laporan sudah ada; gunakan edit")
		}
		if c.Mode == "update" && !exists {
			return errors.New("Laporan belum ada; gunakan tambah")
		}
		if len(c.NewCategories) > 20 {
			return errors.New("Maksimal 20 kategori tambahan per laporan")
		}
		// New local categories and report are staged as one logical mutation.
		refs := map[string]string{}
		for _, n := range c.NewCategories {
			if n.ID == "" || refs[n.ID] != "" {
				return errors.New("ID sementara kategori ganda/kosong")
			}
			if _, ok := f.Category(n.ID); ok {
				return errors.New("ID sementara bertabrakan dengan kategori lama")
			}
			id, e := newID()
			if e != nil {
				return e
			}
			if e = f.AddCategory(id, n.Name, c.Kind, c.Week); e != nil {
				return e
			}
			refs[n.ID] = id
		}
		c.Rows = append([]Input(nil), c.Rows...)
		for i, r := range c.Rows {
			if v, ok := refs[r.ID]; ok {
				c.Rows[i].ID = v
			}
		}
		return f.SaveReport(c.Week, c.Kind, c.Rows, now)
	case "plan", "preview-plan":
		_, exists := f.Plan(c.Month, c.Kind)
		if c.Mode != "" && c.Mode != "create" && c.Mode != "update" {
			return errors.New("Mode tidak valid")
		}
		if c.Mode == "create" && exists {
			return errors.New("Rencana sudah ada; gunakan edit")
		}
		if c.Mode == "update" && !exists {
			return errors.New("Rencana belum ada")
		}
		return f.SavePlan(c.Month, c.Kind, c.Rows, now)
	case "cancel-report":
		return f.CancelReport(c.Week, c.Kind, c.Reason)
	case "cancel-plan":
		return f.CancelPlan(c.Month, c.Kind, c.Reason)
	case "close":
		return f.Close(c.Month, now)
	case "reopen":
		if strings.TrimSpace(c.Reason) == "" {
			return errors.New("Alasan buka kembali wajib diisi")
		}
		return f.Reopen(c.Month)
	default:
		return errors.New("Operasi tidak dikenal")
	}
}
