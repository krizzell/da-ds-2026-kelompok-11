package keuangan

// Central analytics operates on the stored central projection only. There is
// no gross/local split calculation, nor any facility or expense projection.
import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

const CentralReadMaxOwners = 50
const CentralReadMaxCells = 60000

type CentralQuery struct {
	From         string   `json:"from"`
	To           string   `json:"to"`
	Mode         string   `json:"mode"`
	Status       string   `json:"status"` // accepted (default), pending (not accepted), reported (all recorded)
	DistrictIDs  []string `json:"districtIds"`
	ResortIDs    []string `json:"resortIds"`
	HuriaIDs     []string `json:"huriaIds"`
	CategoryMode string   `json:"categoryMode"` // group, detail (only one Huria)
	CategoryKeys []string `json:"categoryKeys"` // nil all; [] none
}
type CentralOwner struct {
	ID           string `json:"huriaId"`
	Name         string `json:"huriaName"`
	DistrictID   string `json:"districtId"`
	DistrictName string `json:"districtName"`
	ResortID     string `json:"resortId"`
	ResortName   string `json:"resortName"`
	Version      int64  `json:"version"`
	Start        string `json:"start"`
}

// Finance is internal and never marshalled from this type.
type CentralSource struct {
	Owner   CentralOwner
	Finance Finance `json:"-"`
}
type CentralCategory struct {
	Key               string   `json:"key"`
	Name              string   `json:"name"`
	ParentKey         string   `json:"parentKey,omitempty"`
	AvailableHuriaIDs []string `json:"availableHuriaIds"`
	Comparable        bool     `json:"comparable"`
}
type CentralCoverage struct {
	Scheduled int `json:"scheduled"`
	Expected  int `json:"expected"`
	Reported  int `json:"reported"`
	Accepted  int `json:"accepted"`
	Pending   int `json:"pending"`
}
type CentralPoint struct {
	Availability  string          `json:"availability"`
	Period        string          `json:"period"`
	Value         *int64          `json:"value"`
	ExpectedCells int             `json:"expectedCells"`
	ObservedCells int             `json:"observedCells"`
	Complete      bool            `json:"complete"`
	Coverage      CentralCoverage `json:"coverage"`
}
type CentralOwnerPeriod struct {
	HuriaID string `json:"huriaId"`
	CentralPoint
}
type CentralSeriesRow struct {
	HuriaID     string `json:"huriaId"`
	CategoryKey string `json:"categoryKey"`
	CentralPoint
}
type CentralObservation struct {
	HuriaID     string `json:"huriaId"`
	Week        string `json:"week"`
	Period      string `json:"period"`
	CategoryKey string `json:"categoryKey"`
	CategoryID  string `json:"categoryId"`
	Name        string `json:"name"`
	ParentID    string `json:"parentId,omitempty"`
	ParentName  string `json:"parentName,omitempty"`
	Group       string `json:"group"`
	Value       int64  `json:"value"`
}
type EligibleDetail struct {
	HuriaID string `json:"huriaId"`
	ID      string `json:"categoryId"`
	Name    string `json:"name"`
	Group   string `json:"group"`
}
type CentralDataset struct {
	EligibleDetails []EligibleDetail     `json:"eligibleDetails,omitempty"`
	Request         CentralQuery         `json:"request"`
	Today           string               `json:"today"`
	Owners          []CentralOwner       `json:"owners"`
	Categories      []CentralCategory    `json:"categories"`
	SelectedKeys    []string             `json:"selectedKeys"`
	Periods         []CentralPoint       `json:"periods"`
	ByHuria         []CentralOwnerPeriod `json:"byHuria"`
	Rows            []CentralSeriesRow   `json:"rows"`
	Observations    []CentralObservation `json:"observations"`
	Total           CentralPoint         `json:"total"`
	SnapshotToken   string               `json:"snapshotToken"`
}

func (q *CentralQuery) Validate(now time.Time) error {
	if q.Status == "" {
		q.Status = "accepted"
	}
	if q.CategoryMode == "" {
		q.CategoryMode = "group"
	}
	a, e := Date(q.From)
	b, eb := Date(q.To)
	if e != nil || eb != nil || Day(a) != q.From || Day(b) != q.To || q.From < "1901-01-01" || a.After(b) || q.To > Day(now) || !b.Before(a.AddDate(10, 0, 0)) {
		return errors.New("Rentang Pusat tidak valid; maksimal 10 tahun")
	}
	if q.Mode != "week" && q.Mode != "month" && q.Mode != "year" {
		return errors.New("Mode Pusat tidak valid")
	}
	if q.Status != "accepted" && q.Status != "pending" && q.Status != "reported" {
		return errors.New("Status Pusat tidak valid")
	}
	if q.CategoryMode != "group" && q.CategoryMode != "detail" {
		return errors.New("Mode kategori tidak valid")
	}
	if len(q.CategoryKeys) > 300 {
		return errors.New("Terlalu banyak kategori")
	}
	return nil
}
func centralAdd(p **int64, v int64) error {
	if v < 0 || v > MaxAnnualMoney || (*p != nil && v > MaxAnnualMoney-**p) {
		return errors.New("Total Pusat melampaui batas integer aman")
	}
	add(p, v)
	return nil
}
func addCentralCoverage(c *CentralCoverage, w CentralWeek, accepted bool, today string) {
	c.Scheduled++
	if w.Week < today {
		c.Expected++
		if w.Central != nil {
			c.Reported++
			if accepted {
				c.Accepted++
			} else {
				c.Pending++
			}
		}
	}
}
func sumCentralPoint(dst *CentralPoint, src CentralPoint) error {
	if src.Value != nil {
		if e := centralAdd(&dst.Value, *src.Value); e != nil {
			return e
		}
	}
	dst.ExpectedCells += src.ExpectedCells
	dst.ObservedCells += src.ObservedCells
	return nil
}
func finishCentralPoint(p *CentralPoint) {
	p.Complete = p.ExpectedCells > 0 && p.ExpectedCells == p.ObservedCells
	switch {
	case p.Value == nil && p.ExpectedCells == 0:
		p.Availability = "NOT_APPLICABLE"
	case p.Value == nil:
		p.Availability = "AVAILABLE_NOT_REPORTED"
	case p.ExpectedCells > p.ObservedCells:
		p.Availability = "PARTIAL"
	case *p.Value == 0:
		p.Availability = "AVAILABLE_ZERO"
	default:
		p.Availability = "AVAILABLE_REPORTED"
	}
}
func canonicalCentralGroup(group string) bool {
	for _, r := range ClassificationRules() {
		if r.Kind == Income && r.Group == group {
			return true
		}
	}
	return false
}
func centralCategoryKey(mode, hid, id, group string) string {
	if mode == "detail" {
		return "id:" + id
	}
	if canonicalCentralGroup(group) {
		return "group:" + group
	}
	// Unmapped categories cannot be compared across Huria merely by name.
	return "owner:" + hid + ":" + id
}

type centralWeekInput struct {
	owner    CentralOwner
	week     CentralWeek
	accepted bool
	expected map[string]string
}
type centralMeta struct {
	cat    CentralCategory
	owners map[string]bool
}

func BuildCentralDataset(sources []CentralSource, q CentralQuery, now time.Time) (CentralDataset, error) {
	out := CentralDataset{Request: q, Today: Day(now), Owners: []CentralOwner{}, Categories: []CentralCategory{}, SelectedKeys: []string{}, Periods: []CentralPoint{}, ByHuria: []CentralOwnerPeriod{}, Rows: []CentralSeriesRow{}, Observations: []CentralObservation{}, Total: CentralPoint{Period: "TOTAL"}}
	if e := q.Validate(now); e != nil {
		return out, e
	}
	out.Request = q
	if len(sources) > CentralReadMaxOwners {
		return out, errors.New("Persempit cakupan; maksimal 50 Huria")
	}
	if q.CategoryMode == "detail" && len(sources) > 1 {
		return out, errors.New("Kategori rinci hanya untuk satu Huria")
	}
	a, _ := Date(q.From)
	b, _ := Date(q.To)
	weeks := []string{}
	for d := a.AddDate(0, 0, (7-int(a.Weekday()))%7); !d.After(b); d = d.AddDate(0, 0, 7) {
		weeks = append(weeks, Day(d))
	}
	if len(weeks)*len(sources) > CentralReadMaxCells {
		return out, errors.New("Persempit periode/cakupan")
	}
	srcs := append([]CentralSource(nil), sources...)
	sort.Slice(srcs, func(i, j int) bool { return srcs[i].Owner.ID < srcs[j].Owner.ID })
	details := map[string]EligibleDetail{}
	meta := map[string]*centralMeta{}
	inputs := []centralWeekInput{}
	totalExpected := 0
	seen := map[string]bool{}
	mark := func(key, name, parent, hid string) {
		m := meta[key]
		if m == nil {
			m = &centralMeta{cat: CentralCategory{Key: key, Name: name, ParentKey: parent, AvailableHuriaIDs: []string{}}, owners: map[string]bool{}}
			meta[key] = m
		}
		m.owners[hid] = true
	}
	for _, src := range srcs {
		f := src.Finance
		o := src.Owner
		if !f.IsFinal() || f.ID != o.ID || f.Version < 1 || f.Version > MaxAnnualMoney || seen[o.ID] {
			return out, errors.New("Aggregate Pusat tidak valid")
		}
		seen[o.ID] = true
		o.Version = f.Version
		o.Start = f.Start
		out.Owners = append(out.Owners, o)
		cats := map[string]Category{}
		for _, c := range f.Categories {
			if c.Kind == Income && !c.Facility {
				cats[c.ID] = c
			}
		}
		markCat := func(id, group, name string) string {
			details[o.ID+"/"+id] = EligibleDetail{o.ID, id, name, group}
			key := centralCategoryKey(q.CategoryMode, o.ID, id, group)
			if q.CategoryMode == "group" {
				if canonicalCentralGroup(group) {
					name = group
				} else {
					name = name + " (" + o.Name + "; belum terpetakan)"
				}
				mark(key, name, "", o.ID)
				return key
			}
			c := cats[id]
			parent := ""
			if c.ParentID != "" {
				p := cats[c.ParentID]
				parent = "id:" + p.ID
				mark(parent, p.Name, "", o.ID)
			}
			if c.ID != "" {
				name = c.Name
			}
			mark(key, name, parent, o.ID)
			return key
		}
		reviews := map[string]CentralMonthReview{}
		for _, w := range weeks {
			if w < f.Start {
				continue
			}
			month := w[:7]
			review, ok := reviews[month]
			if !ok {
				var e error
				review, e = f.ReviewCentralMonth(month, now)
				if e != nil {
					return out, e
				}
				reviews[month] = review
			}
			var cw CentralWeek
			for _, x := range review.Weeks {
				if x.Week == w {
					cw = x
					break
				}
			}
			if cw.Week != w {
				return out, errors.New("Minggu review tidak valid")
			}
			expected := map[string]string{}
			// Existing observed row wins over current metadata/group (historical label).
			for _, row := range cw.Rows {
				if _, ok := cats[row.CategoryID]; !ok {
					return out, errors.New("Kategori central tidak valid")
				}
				expected[row.CategoryID] = markCat(row.CategoryID, row.Group, row.Name)
			}
			for _, c := range cats {
				if _, ok := expected[c.ID]; !ok && f.LeafAt(c, w) {
					expected[c.ID] = markCat(c.ID, c.Group, c.Name)
				}
			}
			totalExpected += len(expected)
			if totalExpected > CentralReadMaxCells {
				return out, errors.New("Persempit cakupan kategori/periode")
			}
			inputs = append(inputs, centralWeekInput{o, cw, review.Status == CentralAccepted, expected})
		}
	}
	for _, v := range details {
		out.EligibleDetails = append(out.EligibleDetails, v)
	}
	sort.Slice(out.EligibleDetails, func(i, j int) bool {
		a, b := out.EligibleDetails[i], out.EligibleDetails[j]
		if a.HuriaID == b.HuriaID {
			return a.ID < b.ID
		}
		return a.HuriaID < b.HuriaID
	})
	for _, m := range meta {
		for id := range m.owners {
			m.cat.AvailableHuriaIDs = append(m.cat.AvailableHuriaIDs, id)
		}
		sort.Strings(m.cat.AvailableHuriaIDs)
		m.cat.Comparable = len(m.owners) == len(out.Owners) && len(out.Owners) > 0
		out.Categories = append(out.Categories, m.cat)
	}
	sort.Slice(out.Categories, func(i, j int) bool { return out.Categories[i].Key < out.Categories[j].Key })
	selected := map[string]bool{}
	if q.CategoryKeys == nil {
		for _, m := range out.Categories {
			if m.ParentKey == "" {
				selected[m.Key] = true
			}
		}
	} else {
		for _, k := range q.CategoryKeys {
			m := meta[k]
			if selected[k] || m == nil || !m.cat.Comparable {
				return out, errors.New("Kategori tidak tersedia/sebanding pada seluruh cakupan")
			}
			selected[k] = true
		}
	}
	for k := range selected {
		if selected[meta[k].cat.ParentKey] {
			delete(selected, k)
		}
	}
	for k := range selected {
		out.SelectedKeys = append(out.SelectedKeys, k)
	}
	sort.Strings(out.SelectedKeys)
	keyFor := func(k string) string {
		if selected[k] {
			return k
		}
		if m := meta[k]; m != nil && selected[m.cat.ParentKey] {
			return m.cat.ParentKey
		}
		return ""
	}
	periods := []string{}
	pIndex := map[string]int{}
	for _, w := range weeks {
		p := finalPeriod(w, q.Mode)
		if _, ok := pIndex[p]; !ok {
			pIndex[p] = len(periods)
			periods = append(periods, p)
			out.Periods = append(out.Periods, CentralPoint{Period: p})
		}
	}
	if len(periods)*(len(out.Owners)+len(out.Owners)*len(out.SelectedKeys)) > CentralReadMaxCells {
		return out, errors.New("Persempit kelompok/periode")
	}
	ownerIndex := map[string]int{}
	rowIndex := map[string]int{}
	for _, o := range out.Owners {
		for _, p := range periods {
			ownerIndex[o.ID+"\x00"+p] = len(out.ByHuria)
			out.ByHuria = append(out.ByHuria, CentralOwnerPeriod{HuriaID: o.ID, CentralPoint: CentralPoint{Period: p}})
			for _, k := range out.SelectedKeys { // unavailable category cells remain null, never fake zero
				rowIndex[o.ID+"\x00"+p+"\x00"+k] = len(out.Rows)
				out.Rows = append(out.Rows, CentralSeriesRow{HuriaID: o.ID, CategoryKey: k, CentralPoint: CentralPoint{Period: p}})
			}
		}
	}
	for _, x := range inputs {
		w := x.week
		p := finalPeriod(w.Week, q.Mode)
		pi := pIndex[p]
		oi := ownerIndex[x.owner.ID+"\x00"+p]
		op := &out.ByHuria[oi].CentralPoint
		pp := &out.Periods[pi]
		addCentralCoverage(&op.Coverage, w, x.accepted, out.Today)
		addCentralCoverage(&pp.Coverage, w, x.accepted, out.Today)
		addCentralCoverage(&out.Total.Coverage, w, x.accepted, out.Today)
		if w.Week >= out.Today {
			continue
		}
		include := q.Status == "reported" || q.Status == "accepted" && x.accepted || q.Status == "pending" && !x.accepted
		// Pending is a separate slice, not a second copy of recognized receipts.
		eligibleStage := q.Status != "pending" || !x.accepted
		keys := map[string]bool{}
		if eligibleStage {
			for _, k := range x.expected {
				sid := keyFor(k)
				if sid == "" {
					continue
				}
				rp := &out.Rows[rowIndex[x.owner.ID+"\x00"+p+"\x00"+sid]].CentralPoint
				rp.ExpectedCells++
				keys[sid] = true
			}
		}
		for k := range keys {
			rp := &out.Rows[rowIndex[x.owner.ID+"\x00"+p+"\x00"+k]].CentralPoint
			addCentralCoverage(&rp.Coverage, w, x.accepted, out.Today)
		}
		if !include || w.Central == nil {
			continue
		}
		// A real report containing only non-eligible rows is explicitly central
		// zero at report level, but has no category observations to fabricate.
		if q.CategoryKeys == nil && len(w.Rows) == 0 {
			if e := centralAdd(&op.Value, *w.Central); e != nil {
				return out, e
			}
		}
		for _, r := range w.Rows {
			sid := keyFor(x.expected[r.CategoryID])
			if sid == "" {
				continue
			}
			rp := &out.Rows[rowIndex[x.owner.ID+"\x00"+p+"\x00"+sid]].CentralPoint
			if e := centralAdd(&rp.Value, r.Amount); e != nil {
				return out, e
			}
			rp.ObservedCells++
			out.Observations = append(out.Observations, CentralObservation{x.owner.ID, w.Week, p, sid, r.CategoryID, r.Name, r.ParentID, r.ParentName, r.Group, r.Amount})
		}
	}
	for i := range out.Rows {
		r := &out.Rows[i]
		finishCentralPoint(&r.CentralPoint)
		op := &out.ByHuria[ownerIndex[r.HuriaID+"\x00"+r.Period]].CentralPoint
		if e := sumCentralPoint(op, r.CentralPoint); e != nil {
			return out, e
		}
	}
	for i := range out.ByHuria {
		r := &out.ByHuria[i]
		finishCentralPoint(&r.CentralPoint)
		if e := sumCentralPoint(&out.Periods[pIndex[r.Period]], r.CentralPoint); e != nil {
			return out, e
		}
	}
	for i := range out.Periods {
		p := &out.Periods[i]
		finishCentralPoint(p)
		if e := sumCentralPoint(&out.Total, *p); e != nil {
			return out, e
		}
	}
	finishCentralPoint(&out.Total)
	// This is a reproducibility token over the actual selection, time and
	// per-owner versions, NOT a cross-Huria transaction or authorization token.
	raw, e := json.Marshal(struct {
		Request CentralQuery
		Today   string
		Owners  []CentralOwner
	}{out.Request, out.Today, out.Owners})
	if e != nil {
		return out, e
	}
	sum := sha256.Sum256(raw)
	out.SnapshotToken = hex.EncodeToString(sum[:])
	return out, nil
}

// A month/year dashboard uses the same central read model, one immutable head
// per Huria for all panels in this response. It never adds pending to accepted.
type CentralTargetTotals struct {
	EndYear          int      `json:"endYear"`
	OwnersWithTarget int      `json:"ownersWithTarget"`
	OwnersWithActual int      `json:"ownersWithActual"`
	Target           *int64   `json:"target"`
	Actual           *int64   `json:"actual"`
	Achievement      *float64 `json:"achievementPercent"`
}

func CentralTargetSummary(src []CentralSource, endYear int, now time.Time) (CentralTargetTotals, error) {
	o := CentralTargetTotals{EndYear: endYear}
	for _, s := range src {
		p, e := s.Finance.TargetProgress(endYear, now)
		if e != nil {
			return o, e
		}
		if p.Target == nil {
			continue
		}
		o.OwnersWithTarget++
		if e = centralAdd(&o.Target, p.Target.Amount); e != nil {
			return o, e
		}
		if p.Actual.Total != nil {
			o.OwnersWithActual++
			if e = centralAdd(&o.Actual, *p.Actual.Total); e != nil {
				return o, e
			}
		}
	}
	if o.Target != nil && *o.Target > 0 && o.Actual != nil {
		v := 100 * float64(*o.Actual) / float64(*o.Target)
		o.Achievement = &v
	}
	return o, nil
}

type CentralDashboard struct {
	Accepted                 CentralDataset       `json:"accepted"`
	Pending                  CentralDataset       `json:"pending"`
	PreviousAccepted         *CentralPoint        `json:"previousAccepted"`
	CalendarComparison       string               `json:"calendarComparison"`
	TotalKPI                 FinalKPI             `json:"totalKpi"`
	AverageKPI               FinalKPI             `json:"averageKpi"`
	AverageDenominator       int                  `json:"averageDenominator"`
	ReportingPercent         *float64             `json:"reportingPercent"`
	PreviousReportingPercent *float64             `json:"previousReportingPercent"`
	Target                   CentralTargetTotals  `json:"target"`
	PreviousTarget           CentralTargetTotals  `json:"previousTarget"`
	TargetKPI                FinalKPI             `json:"targetKpi"`
	AnnualByHuria            []CentralOwnerPeriod `json:"annualByHuria"`
	Annual                   []CentralPoint       `json:"annual"`
}

func avgCentral(d CentralDataset) (*int64, int) {
	ids := map[string]bool{}
	for _, r := range d.ByHuria {
		if r.Value != nil {
			ids[r.HuriaID] = true
		}
	}
	if d.Total.Value == nil || len(ids) == 0 {
		return nil, len(ids)
	}
	n := int64(len(ids))
	v := *d.Total.Value / n
	if *d.Total.Value%n*2 >= n {
		v++
	}
	return &v, len(ids)
}
func reportingPct(c CentralCoverage) *float64 {
	if c.Expected == 0 {
		return nil
	}
	v := 100 * float64(c.Reported) / float64(c.Expected)
	return &v
}
func BuildCentralDashboard(src []CentralSource, q CentralQuery, cycle int, now time.Time) (CentralDashboard, error) {
	o := CentralDashboard{}
	var e error
	// Dashboard filters are owner scope + full calendar month or year; categories
	// are always all eligible so totals, average and target label cannot drift.
	q.CategoryMode = "group"
	q.CategoryKeys = nil
	q.Status = "accepted"
	o.Accepted, e = BuildCentralDataset(src, q, now)
	if e != nil {
		return o, e
	}
	q.Status = "pending"
	o.Pending, e = BuildCentralDataset(src, q, now)
	if e != nil {
		return o, e
	}
	avg, n := avgCentral(o.Accepted)
	o.AverageDenominator = n
	o.ReportingPercent = reportingPct(o.Accepted.Total.Coverage)
	a, _ := Date(q.From)
	b, _ := Date(q.To)
	var prevFrom, prevTo time.Time
	// Compare complete calendar month/year with previous complete calendar
	// period, or matching elapsed Sundays for an incomplete calendar period.
	if q.Mode == "month" {
		prevFrom = a.AddDate(0, -1, 0)
		prevTo = a.AddDate(0, 0, -1)
	} else if q.Mode == "year" {
		prevFrom = a.AddDate(-1, 0, 0)
		prevTo = a.AddDate(0, 0, -1)
	} else {
		return o, errors.New("Dashboard memerlukan bulan/tahun kalender")
	}
	end := a.AddDate(0, 1, -1)
	if q.Mode == "year" {
		end = a.AddDate(1, 0, -1)
	}
	comparable := len(src) > 0 && a.Day() == 1 && (q.Mode != "year" || a.Month() == time.January)
	o.CalendarComparison = "FULL_CALENDAR"
	if b.Before(end) || Day(end) >= Day(now) {
		o.CalendarComparison = "MATCHED_ELAPSED_SUNDAYS"
		count := 0
		for d := a.AddDate(0, 0, (7-int(a.Weekday()))%7); !d.After(b) && Day(d) < Day(now); d = d.AddDate(0, 0, 7) {
			count++
		}
		first := prevFrom.AddDate(0, 0, (7-int(prevFrom.Weekday()))%7)
		last := first.AddDate(0, 0, 7*(count-1))
		if count == 0 || last.After(prevTo) {
			comparable = false
		} else {
			prevTo = last
		}
	}
	var previousAvg *int64
	var previousTotal *int64
	if comparable {
		for _, s := range src {
			if s.Finance.Start > Day(prevFrom.AddDate(0, 0, (7-int(prevFrom.Weekday()))%7)) {
				comparable = false
			}
		}
	}
	if comparable {
		p := q
		p.Status = "accepted"
		p.From = Day(prevFrom)
		p.To = Day(prevTo)
		prev, e := BuildCentralDataset(src, p, now)
		if e != nil {
			return o, e
		}
		o.PreviousAccepted = &prev.Total
		previousTotal = prev.Total.Value
		previousAvg, _ = avgCentral(prev)
		o.PreviousReportingPercent = reportingPct(prev.Total.Coverage)
		comparable = o.Accepted.Total.Coverage.Expected > 0 && o.Accepted.Total.Coverage.Accepted == o.Accepted.Total.Coverage.Expected && prev.Total.Coverage.Expected > 0 && prev.Total.Coverage.Accepted == prev.Total.Coverage.Expected
	}
	o.TotalKPI = finalKPI("accepted", o.Accepted.Total.Value, previousTotal, comparable)
	o.AverageKPI = finalKPI("averagePerAcceptedHuria", avg, previousAvg, comparable)
	o.Target, e = CentralTargetSummary(src, cycle, now)
	if e != nil {
		return o, e
	}
	o.PreviousTarget, e = CentralTargetSummary(src, cycle-1, now)
	if e != nil {
		return o, e
	}
	// Same owners must have targets in both cycles for comparable target KPI.
	targetComparable := len(src) > 0 && o.Target.OwnersWithTarget == len(src) && o.PreviousTarget.OwnersWithTarget == len(src)
	o.TargetKPI = finalKPI("annualTarget", o.Target.Target, o.PreviousTarget.Target, targetComparable)
	trend := q
	trend.Status = "accepted"
	trend.Mode = "year"
	trend.From = "2023-01-01"
	trend.To = Day(now)
	if strings.Compare(trend.To, trend.From) < 0 {
		return o, nil
	}
	if now.In(WIB).Year() > 2032 {
		trend.From = time.Date(now.In(WIB).Year()-9, 1, 1, 0, 0, 0, 0, WIB).Format("2006-01-02")
	}
	annual, e := BuildCentralDataset(src, trend, now)
	if e != nil {
		return o, e
	}
	o.Annual = annual.Periods
	o.AnnualByHuria = annual.ByHuria
	return o, nil
}
