package keuangan

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

func (f *Finance) Actual(month, kind, id string) int64 {
	var n int64
	for _, r := range f.Reports {
		if strings.HasPrefix(r.Week, month) && r.Kind == kind {
			for _, row := range r.Rows {
				if row.CategoryID == id {
					if kind == Income {
						n += row.Local
					} else {
						n += row.Amount
					}
				}
			}
		}
	}
	return n
}
func (f *Finance) Balance() Balance {
	b := Balance{Cash: f.Opening}
	actual := map[string]int64{}
	for _, r := range f.Reports {
		for _, row := range r.Rows {
			if r.Kind == Income {
				b.Cash += row.Local
			} else {
				b.Cash -= row.Amount
				actual[r.Week[:7]+"/"+row.CategoryID] += row.Amount
			}
		}
	}
	for _, p := range f.Plans {
		if p.Kind == Expense && !f.IsClosed(p.Month) {
			for _, r := range p.Rows {
				n := r.Amount - actual[p.Month+"/"+r.CategoryID]
				if n > 0 {
					b.Reserved += n
				}
			}
		}
	}
	b.Available = b.Cash - b.Reserved
	return b
}
func (f *Finance) ValidateCash() error {
	b := f.Balance()
	if b.Cash < 0 || b.Available < 0 {
		return errors.New("Kas tidak mencukupi setelah memperhitungkan sisa anggaran")
	}
	moves := map[string]int64{}
	for _, r := range f.Reports {
		for _, row := range r.Rows {
			if r.Kind == Income {
				moves[r.Week] += row.Local
			} else {
				moves[r.Week] -= row.Amount
			}
		}
	}
	keys := []string{}
	for k := range moves {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	balance := f.Opening
	for _, k := range keys {
		balance += moves[k]
		if balance < 0 {
			return fmt.Errorf("Saldo historis negatif pada %s", k)
		}
	}
	return nil
}
