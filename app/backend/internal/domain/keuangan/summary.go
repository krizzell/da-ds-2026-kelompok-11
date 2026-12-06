package keuangan

import (
	"errors"
	"strings"
	"time"
)

type WeekSummary struct {
	Week          Week   `json:"week"`
	IncomeStatus  string `json:"incomeStatus"`
	ExpenseStatus string `json:"expenseStatus"`
	Gross         *int64 `json:"gross"`
	Local         *int64 `json:"local"`
	Central       *int64 `json:"central"`
	Expense       *int64 `json:"expense"`
	Cash          int64  `json:"cash"`
}
type CategorySummary struct {
	Category         Category `json:"category"`
	Target           *int64   `json:"target"`
	Actual           *int64   `json:"actual"`
	Percentage       *float64 `json:"percentage"`
	Difference       *int64   `json:"difference"`
	RemainingReserve int64    `json:"remainingReserve"`
}
type MonthlySummary struct {
	Month           string            `json:"month"`
	Opening         int64             `json:"opening"`
	Cash            int64             `json:"cash"`
	Gross           *int64            `json:"gross"`
	Local           *int64            `json:"local"`
	Central         *int64            `json:"central"`
	Expense         *int64            `json:"expense"`
	Closed          bool              `json:"closed"`
	Expected        int               `json:"expected"`
	ReportedIncome  int               `json:"reportedIncome"`
	ReportedExpense int               `json:"reportedExpense"`
	DueMissing      int               `json:"dueMissing"`
	Weeks           []WeekSummary     `json:"weeks"`
	Categories      []CategorySummary `json:"categories"`
}

func ptr(v int64) *int64 { return &v }
func add(p **int64, n int64) {
	if *p == nil {
		*p = ptr(0)
	}
	**p += n
}
func (f Finance) MonthSummary(month string, now time.Time) (MonthlySummary, error) {
	m := MonthlySummary{Month: month, Opening: f.Opening, Closed: f.IsClosed(month), Weeks: []WeekSummary{}, Categories: []CategorySummary{}}
	ws := Weeks(month)
	if len(ws) == 0 || month < f.Start[:7] || month > Day(now)[:7] {
		return m, errors.New("Bulan di luar cakupan")
	}
	for _, r := range f.Reports {
		if r.Week[:7] < month {
			for _, row := range r.Rows {
				if r.Kind == Income {
					m.Opening += row.Local
				} else {
					m.Opening -= row.Amount
				}
			}
		}
	}
	running := m.Opening
	for _, w := range ws {
		if w.ID < f.Start {
			continue
		}
		m.Expected++
		x := WeekSummary{Week: w}
		ir, hasI := f.Report(w.ID, Income)
		er, hasE := f.Report(w.ID, Expense)
		x.IncomeStatus = Status(w, ir, hasI, now)
		x.ExpenseStatus = Status(w, er, hasE, now)
		if hasI {
			m.ReportedIncome++
			x.Gross = ptr(0)
			x.Local = ptr(0)
			x.Central = ptr(0)
			for _, r := range ir.Rows {
				*x.Gross += r.Amount
				*x.Local += r.Local
				*x.Central += r.Central
			}
			add(&m.Gross, *x.Gross)
			add(&m.Local, *x.Local)
			add(&m.Central, *x.Central)
			running += *x.Local
		}
		if hasE {
			m.ReportedExpense++
			x.Expense = ptr(Sum(er.Rows))
			add(&m.Expense, *x.Expense)
			running -= *x.Expense
		}
		if !hasI && Day(now) > w.ID {
			m.DueMissing++
		}
		if !hasE && Day(now) > w.ID {
			m.DueMissing++
		}
		x.Cash = running
		m.Weeks = append(m.Weeks, x)
	}
	m.Cash = running
	for _, c := range f.Categories {
		z := CategorySummary{Category: c}
		p, _ := f.Plan(month, c.Kind)
		for _, r := range p.Rows {
			if r.CategoryID == c.ID {
				z.Target = ptr(r.Amount)
			}
		}
		for _, r := range f.Reports {
			if r.Kind != c.Kind || !strings.HasPrefix(r.Week, month) {
				continue
			}
			for _, row := range r.Rows {
				if row.CategoryID == c.ID {
					v := row.Amount
					if c.Kind == Income {
						v = row.Local
					}
					add(&z.Actual, v)
				}
			}
		}
		if z.Target == nil && z.Actual == nil && (c.From > ws[len(ws)-1].ID || (c.Until != "" && c.Until <= ws[0].ID)) {
			continue
		}
		if z.Target != nil {
			actual := int64(0)
			if z.Actual != nil {
				actual = *z.Actual
				z.Difference = ptr(*z.Target - actual)
				if *z.Target > 0 {
					v := float64(actual) * 100 / float64(*z.Target)
					z.Percentage = &v
				}
			}
			if c.Kind == Expense && !m.Closed && *z.Target > actual {
				z.RemainingReserve = *z.Target - actual
			}
		}
		m.Categories = append(m.Categories, z)
	}
	return m, nil
}
