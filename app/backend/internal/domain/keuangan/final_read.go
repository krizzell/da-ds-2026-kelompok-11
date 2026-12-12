package keuangan

// PG-003 read models. They read the currently published aggregate, not a
// historical as-of version. No mutation, synthetic rows or local income target.
import (
	"errors"
	"sort"
	"time"
)

const FinalReadMaxCells = 60000

type FinalCoverage struct {
	Scheduled int `json:"scheduled"` // calendar Sundays in scope, including unended weeks
	Expected  int `json:"expected"`  // elapsed Sundays (reportable starting Monday WIB)
	Reported  int `json:"reported"`
}

func (c FinalCoverage) complete() bool { return c.Expected > 0 && c.Expected == c.Reported }

type FinalMonthWeek struct {
	Week          Week   `json:"week"`
	IncomeStatus  string `json:"incomeStatus"`
	ExpenseStatus string `json:"expenseStatus"`
	Elapsed       bool   `json:"elapsed"`
	Gross         *int64 `json:"gross"`
	Local         *int64 `json:"local"`
	Central       *int64 `json:"central"`
	Expense       *int64 `json:"expense"`
	Facility      *int64 `json:"facility,omitempty"`
	RecordedCash  int64  `json:"recordedCash"`
}
type FinalMonthRead struct {
	Month            string           `json:"month"`
	Income           FinalCoverage    `json:"incomeCoverage"`
	ExpenseCoverage  FinalCoverage    `json:"expenseCoverage"`
	Opening          int64            `json:"opening"`
	RecordedCash     int64            `json:"recordedCash"`
	Gross            *int64           `json:"gross"`
	Local            *int64           `json:"local"`
	Central          *int64           `json:"central"`
	Expense          *int64           `json:"expense"`
	FacilityRelevant bool             `json:"facilityRelevant"`
	Facility         *int64           `json:"facility,omitempty"`
	Budget           *int64           `json:"budget"`
	RemainingReserve int64            `json:"remainingReserve"`
	Closed           bool             `json:"closed"`
	Weeks            []FinalMonthWeek `json:"weeks"`
}
type FinalKPI struct {
	Key        string   `json:"key"`
	Current    *int64   `json:"current"`
	Previous   *int64   `json:"previous"`
	Difference *int64   `json:"difference"`
	Percent    *float64 `json:"percent"`
	Status     string   `json:"status"`
}
type FinalDashboard struct {
	Month      FinalMonthRead  `json:"month"`
	Previous   *FinalMonthRead `json:"previous"`
	Comparison string          `json:"comparison"`
	KPI        []FinalKPI      `json:"kpi"`
	Balance    Balance         `json:"balance"` // current aggregate, not a historical reserve snapshot
}

func readReports(f Finance, kind string) map[string]Report {
	m := map[string]Report{}
	for _, r := range f.Reports {
		if r.Kind == kind {
			m[r.Week] = r
		}
	}
	return m
}
func recordedCashBefore(f Finance, day string) int64 {
	cash := f.Opening
	for _, r := range f.Reports {
		if r.Week < day {
			for _, row := range r.Rows {
				if r.Kind == Income {
					cash += row.Local
				} else {
					cash -= row.Amount
				}
			}
		}
	}
	return cash
}

// limit is the number of first calendar Sundays to compare, -1 means full month.
// Budget/remaining reserve is the active whole-month plan, not prorated.
func finalMonthRead(f Finance, month string, limit int, now time.Time) FinalMonthRead {
	m := FinalMonthRead{Month: month, Opening: recordedCashBefore(f, month+"-01"), Closed: f.IsClosed(month), Weeks: []FinalMonthWeek{}}
	m.RecordedCash = m.Opening
	iw, ew := readReports(f, Income), readReports(f, Expense)
	weeks := Weeks(month)
	if limit >= 0 && limit < len(weeks) {
		weeks = weeks[:limit]
	}
	for _, w := range weeks {
		if w.ID < f.Start {
			continue
		}
		i, hasI := iw[w.ID]
		e, hasE := ew[w.ID]
		x := FinalMonthWeek{Week: w, Elapsed: w.ID < Day(now), IncomeStatus: Status(w, i, hasI, now), ExpenseStatus: Status(w, e, hasE, now)}
		m.Income.Scheduled++
		m.ExpenseCoverage.Scheduled++
		relevant := f.FacilityActive(w.ID)
		if x.Elapsed {
			m.Income.Expected++
			m.ExpenseCoverage.Expected++
			if hasI {
				m.Income.Reported++
				x.Gross = ptr(0)
				x.Local = ptr(0)
				x.Central = ptr(0)
				for _, row := range i.Rows {
					*x.Gross += row.Amount
					*x.Local += row.Local
					*x.Central += row.Central
					if row.Facility {
						relevant = true
						add(&x.Facility, row.Amount)
					}
				}
				add(&m.Gross, *x.Gross)
				add(&m.Local, *x.Local)
				add(&m.Central, *x.Central)
				m.RecordedCash += *x.Local
				if x.Facility != nil {
					add(&m.Facility, *x.Facility)
				}
			}
			if hasE {
				m.ExpenseCoverage.Reported++
				x.Expense = ptr(Sum(e.Rows))
				add(&m.Expense, *x.Expense)
				m.RecordedCash -= *x.Expense
			}
		}
		m.FacilityRelevant = m.FacilityRelevant || relevant
		x.RecordedCash = m.RecordedCash
		m.Weeks = append(m.Weeks, x)
	}
	for _, p := range f.Plans {
		if p.Month == month && p.Kind == Expense {
			m.Budget = ptr(Sum(p.Rows))
			if !m.Closed {
				for _, row := range p.Rows {
					actual := f.Actual(month, Expense, row.CategoryID)
					if row.Amount > actual {
						m.RemainingReserve += row.Amount - actual
					}
				}
			}
		}
	}
	return m
}
func finalKPI(key string, current, previous *int64, comparable bool) FinalKPI {
	k := FinalKPI{Key: key, Current: current, Previous: previous, Status: "NOT_COMPARABLE"}
	if !comparable || current == nil || previous == nil {
		return k
	}
	k.Difference = ptr(*current - *previous)
	if *previous == 0 {
		k.Status = "ZERO_BASE"
		return k
	}
	p := float64(*k.Difference) / float64(*previous) * 100
	k.Percent = &p
	k.Status = "COMPARABLE"
	return k
}

// Calendar months are compared as whole months when both have ended. For the
// current month compare only the first N elapsed Sundays of the prior month.
// No percentage for incomplete coverage, onboarding partials or zero base.
func (f Finance) DashboardFinal(month string, now time.Time) (FinalDashboard, error) {
	var out FinalDashboard
	if !f.IsFinal() || len(f.Start) != 10 {
		return out, errors.New("State final diperlukan")
	}
	t, e := time.ParseInLocation("2006-01", month, WIB)
	if e != nil || t.Format("2006-01") != month || month < f.Start[:7] || month > Day(now)[:7] {
		return out, errors.New("Bulan di luar cakupan")
	}
	out.Month = finalMonthRead(f, month, -1, now)
	out.Balance = f.Balance()
	out.Comparison = "UNAVAILABLE"
	pmonth := t.AddDate(0, -1, 0).Format("2006-01")
	prev := FinalMonthRead{}
	comparable := false
	if pmonth >= f.Start[:7] && len(Weeks(pmonth)) > 0 && Weeks(pmonth)[0].ID >= f.Start && len(Weeks(month)) > 0 && Weeks(month)[0].ID >= f.Start {
		limit := -1
		if month == Day(now)[:7] {
			limit = out.Month.Income.Expected
		}
		if limit != 0 && (limit < 0 || limit <= len(Weeks(pmonth))) {
			prev = finalMonthRead(f, pmonth, limit, now)
			out.Previous = &prev
			comparable = true
			out.Comparison = "FULL_MONTH"
			if limit >= 0 {
				out.Comparison = "SAME_ELAPSED_WEEKS"
			}
		}
	}
	iok := comparable && out.Month.Income.complete() && prev.Income.complete()
	eok := comparable && out.Month.ExpenseCoverage.complete() && prev.ExpenseCoverage.complete()
	var pcash *int64
	if comparable {
		pcash = ptr(prev.RecordedCash)
	}
	out.KPI = []FinalKPI{
		finalKPI("cash", ptr(out.Month.RecordedCash), pcash, iok && eok),
		finalKPI("gross", out.Month.Gross, prev.Gross, iok),
		finalKPI("local", out.Month.Local, prev.Local, iok),
		finalKPI("central", out.Month.Central, prev.Central, iok),
		finalKPI("expense", out.Month.Expense, prev.Expense, eok),
	}
	return out, nil
}

type FinalDatasetRequest struct {
	From        string   `json:"from"`
	To          string   `json:"to"`
	Mode        string   `json:"mode"`
	Kind        string   `json:"kind"`
	Basis       string   `json:"basis"`
	CategoryIDs []string `json:"categoryIds"` // nil = all relevant roots; [] = none
}
type FinalReadCategory struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Group       string `json:"group"`
	ParentID    string `json:"parentId,omitempty"`
	Facility    bool   `json:"facility,omitempty"`
	HasChildren bool   `json:"hasChildren"`
}
type FinalReadPoint struct {
	Period        string `json:"period"`
	Value         *int64 `json:"value"`
	ExpectedCells int    `json:"expectedCells"` // eligible leaf-category / elapsed Sunday
	ObservedCells int    `json:"observedCells"` // actual stored rows, including zero
	Complete      bool   `json:"complete"`
}
type FinalReadPeriod struct {
	Period   string         `json:"period"`
	Coverage FinalCoverage  `json:"coverage"` // report level, independent of filter selection
	Selected FinalReadPoint `json:"selected"`
}
type FinalReadSeries struct {
	Category FinalReadCategory `json:"category"`
	Points   []FinalReadPoint  `json:"points"`
}
type FinalObservation struct {
	Week       string `json:"week"`
	Period     string `json:"period"`
	SeriesID   string `json:"seriesId"`
	CategoryID string `json:"categoryId"`
	Name       string `json:"name"` // immutable report snapshot label
	ParentID   string `json:"parentId,omitempty"`
	ParentName string `json:"parentName,omitempty"`
	Group      string `json:"group"`
	Facility   bool   `json:"facility,omitempty"`
	Checked    bool   `json:"checked"`
	Value      int64  `json:"value"`
}
type FinalDataset struct {
	Request      FinalDatasetRequest `json:"request"`
	Categories   []FinalReadCategory `json:"categories"`
	SelectedIDs  []string            `json:"selectedIds"` // effective, disjoint grouping
	Periods      []FinalReadPeriod   `json:"periods"`
	Series       []FinalReadSeries   `json:"series"`
	Observations []FinalObservation  `json:"observations"`
	Total        FinalReadPoint      `json:"total"`
}

func finalPeriod(week, mode string) string {
	switch mode {
	case "month":
		return week[:7]
	case "year":
		return week[:4]
	default:
		return week
	}
}
func readValue(r Row, q FinalDatasetRequest) int64 {
	if q.Kind == Income {
		switch q.Basis {
		case "local":
			return r.Local
		case "central":
			return r.Central
		}
	}
	return r.Amount
}
func finishPoint(p *FinalReadPoint) {
	p.Complete = p.ExpectedCells > 0 && p.ExpectedCells == p.ObservedCells
}

// All group membership uses stable IDs. Current names are filter metadata;
// observation names/groups are historical snapshots. Parent subtotal and child
// selected together map to one group, so totals and histogram never duplicate.
func (f Finance) DatasetFinal(q FinalDatasetRequest, now time.Time) (FinalDataset, error) {
	out := FinalDataset{Request: q, Categories: []FinalReadCategory{}, SelectedIDs: []string{}, Periods: []FinalReadPeriod{}, Series: []FinalReadSeries{}, Observations: []FinalObservation{}, Total: FinalReadPoint{Period: "TOTAL"}}
	if !f.IsFinal() || len(f.Start) != 10 || !ValidKind(q.Kind) || (q.Mode != "week" && q.Mode != "month" && q.Mode != "year") || (q.Basis != "gross" && q.Basis != "local" && q.Basis != "central") || (q.Kind == Expense && q.Basis != "gross") {
		return out, errors.New("Jenis, mode atau dasar nominal tidak valid")
	}
	a, e := Date(q.From)
	b, eb := Date(q.To)
	if e != nil || eb != nil || Day(a) != q.From || Day(b) != q.To || a.After(b) || q.From < f.Start[:7]+"-01" || q.To > Day(now) || q.To >= a.AddDate(10, 0, 0).Format("2006-01-02") {
		return out, errors.New("Rentang tanggal tidak valid; maksimal 10 tahun")
	}
	weeks := []string{}
	for d := a.AddDate(0, 0, (7-int(a.Weekday()))%7); !d.After(b); d = d.AddDate(0, 0, 7) {
		w := Day(d)
		if w >= f.Start {
			weeks = append(weeks, w)
		}
	}
	reports := readReports(f, q.Kind)
	cats := map[string]Category{}
	childFrom := map[string]string{}
	for _, c := range f.Categories {
		if c.Kind == q.Kind {
			cats[c.ID] = c
			if c.ParentID != "" {
				old := childFrom[c.ParentID]
				if old == "" || c.firstFrom() < old {
					childFrom[c.ParentID] = c.firstFrom()
				}
			}
		}
	}
	relevant := map[string]bool{}
	eligible := func(c Category, w string) bool {
		if !c.Active(w) || (childFrom[c.ID] != "" && childFrom[c.ID] <= w) || c.Facility && !f.FacilityActive(w) {
			return false
		}
		if c.ParentID != "" {
			p, ok := cats[c.ParentID]
			return ok && p.Active(w)
		}
		return true
	}
	mark := func(id string) {
		relevant[id] = true
		if c, ok := cats[id]; ok && c.ParentID != "" {
			relevant[c.ParentID] = true
		}
	}
	for _, w := range weeks {
		for _, c := range cats {
			if eligible(c, w) {
				mark(c.ID)
			}
		}
		if r, ok := reports[w]; ok {
			for _, row := range r.Rows {
				mark(row.CategoryID)
			}
		}
	}
	meta := map[string]FinalReadCategory{}
	for id, c := range cats {
		if relevant[id] {
			meta[id] = FinalReadCategory{ID: id, Name: c.Name, Group: c.Group, ParentID: c.ParentID, Facility: c.Facility, HasChildren: childFrom[id] != ""}
		}
	}
	for _, c := range meta {
		out.Categories = append(out.Categories, c)
	}
	sort.Slice(out.Categories, func(i, j int) bool { return out.Categories[i].ID < out.Categories[j].ID })
	selected := map[string]bool{}
	if q.CategoryIDs == nil {
		for _, c := range out.Categories {
			if c.ParentID == "" {
				selected[c.ID] = true
			}
		}
	} else {
		for _, id := range q.CategoryIDs {
			if selected[id] || !relevant[id] || cats[id].ID == "" {
				return out, errors.New("Kategori tidak tersedia atau ganda pada periode ini")
			}
			selected[id] = true
		}
	}
	for id := range selected {
		if p := cats[id].ParentID; p != "" && selected[p] {
			delete(selected, id)
		}
	}
	for id := range selected {
		out.SelectedIDs = append(out.SelectedIDs, id)
	}
	sort.Strings(out.SelectedIDs)
	seriesFor := func(id string) string {
		if selected[id] {
			return id
		}
		if p := cats[id].ParentID; selected[p] {
			return p
		}
		return ""
	}
	// Bound both materialized groups x periods and category-week cells. No silent truncation.
	periodIndex := map[string]int{}
	for _, w := range weeks {
		p := finalPeriod(w, q.Mode)
		if _, ok := periodIndex[p]; !ok {
			periodIndex[p] = len(out.Periods)
			out.Periods = append(out.Periods, FinalReadPeriod{Period: p, Selected: FinalReadPoint{Period: p}})
		}
	}
	if len(out.SelectedIDs)*len(out.Periods) > FinalReadMaxCells {
		return out, errors.New("Persempit periode atau kategori")
	}
	si := map[string]int{}
	for _, id := range out.SelectedIDs {
		si[id] = len(out.Series)
		s := FinalReadSeries{Category: meta[id], Points: []FinalReadPoint{}}
		for _, p := range out.Periods {
			s.Points = append(s.Points, FinalReadPoint{Period: p.Period})
		}
		out.Series = append(out.Series, s)
	}
	for _, w := range weeks {
		p := &out.Periods[periodIndex[finalPeriod(w, q.Mode)]]
		p.Coverage.Scheduled++
		if w >= Day(now) {
			continue
		}
		p.Coverage.Expected++
		r, has := reports[w]
		if has {
			p.Coverage.Reported++
		}
		expected := map[string]bool{}
		for _, c := range cats {
			if seriesFor(c.ID) != "" && eligible(c, w) {
				expected[c.ID] = true
			}
		}
		rows := append([]Row(nil), r.Rows...)
		sort.Slice(rows, func(i, j int) bool { return rows[i].CategoryID < rows[j].CategoryID })
		for _, row := range rows {
			if seriesFor(row.CategoryID) != "" {
				expected[row.CategoryID] = true
			}
		}
		for id := range expected {
			sid := seriesFor(id)
			point := &out.Series[si[sid]].Points[periodIndex[p.Period]]
			point.ExpectedCells++
			p.Selected.ExpectedCells++
			out.Total.ExpectedCells++
			if out.Total.ExpectedCells > FinalReadMaxCells {
				return out, errors.New("Persempit periode atau kategori")
			}
		}
		for _, row := range rows {
			sid := seriesFor(row.CategoryID)
			if sid == "" {
				continue
			}
			v := readValue(row, q)
			point := &out.Series[si[sid]].Points[periodIndex[p.Period]]
			add(&point.Value, v)
			point.ObservedCells++
			add(&p.Selected.Value, v)
			p.Selected.ObservedCells++
			add(&out.Total.Value, v)
			out.Total.ObservedCells++
			out.Observations = append(out.Observations, FinalObservation{Week: w, Period: p.Period, SeriesID: sid, CategoryID: row.CategoryID, Name: row.Name, ParentID: row.ParentID, ParentName: row.ParentName, Group: row.Group, Facility: row.Facility, Checked: row.Checked, Value: v})
		}
	}
	for i := range out.Periods {
		finishPoint(&out.Periods[i].Selected)
	}
	for i := range out.Series {
		for j := range out.Series[i].Points {
			finishPoint(&out.Series[i].Points[j])
		}
	}
	finishPoint(&out.Total)
	return out, nil
}
