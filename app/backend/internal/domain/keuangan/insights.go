package keuangan

import "time"

type TargetEstimate struct {
	CategoryID     string `json:"categoryId"`
	Actual         int64  `json:"actual"`
	Target         int64  `json:"target"`
	Remaining      int64  `json:"remaining"`
	EstimatedFinal int64  `json:"estimatedFinal"`
	Risk           bool   `json:"risk"`
	Method         string `json:"method"`
}

// TargetEstimates only issues a baseline before the last income report, when
// all preceding active observations are complete. It is not an ML prediction.
func (f Finance) TargetEstimates(month string, now time.Time) []TargetEstimate {
	out := []TargetEstimate{}
	if f.IsFinal() {
		return out
	}
	ws := Weeks(month)
	if len(ws) < 3 || f.IsClosed(month) || month != Day(now)[:7] {
		return out
	}
	last := ws[len(ws)-1]
	if _, ok := f.Report(last.ID, Income); ok {
		return out
	}
	if Day(now) < last.Start {
		return out
	}
	p, ok := f.Plan(month, Income)
	if !ok {
		return out
	}
	for _, target := range p.Rows {
		if target.Amount <= 0 {
			continue
		}
		c, ok := f.Category(target.CategoryID)
		if !ok || !c.Active(last.ID) {
			continue
		}
		var sum int64
		n := 0
		complete := true
		for _, w := range ws[:len(ws)-1] {
			if !c.Active(w.ID) || w.ID < f.Start {
				continue
			}
			r, ok := f.Report(w.ID, Income)
			if !ok {
				complete = false
				break
			}
			found := false
			for _, v := range r.Rows {
				if v.CategoryID == c.ID {
					sum += v.Local
					n++
					found = true
					break
				}
			}
			if !found {
				complete = false
				break
			}
		}
		if !complete || n < 2 {
			continue
		}
		estimate := sum + (sum+int64(n)/2)/int64(n)
		remaining := target.Amount - sum
		if remaining < 0 {
			remaining = 0
		}
		out = append(out, TargetEstimate{c.ID, sum, target.Amount, remaining, estimate, estimate < target.Amount, "RATA_RATA_MINGGU_TERCATAT_BUKAN_ML"})
	}
	return out
}

type Reminder struct {
	Week   Week   `json:"week"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

func (f Finance) Reminders(now time.Time) []Reminder {
	out := []Reminder{}
	start, e := Date(f.Start)
	if e != nil {
		return out
	}
	today := Day(now)
	for x := start; Day(x) < today; x = x.AddDate(0, 0, 7) {
		w, _ := WeekOf(Day(x))
		for _, kind := range []string{Income, Expense} {
			r, ok := f.Report(w.ID, kind)
			if ok {
				continue
			}
			out = append(out, Reminder{w, kind, Status(w, r, false, now)})
		}
	}
	return out
}
