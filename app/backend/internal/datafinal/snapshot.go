package datafinal

import (
	k "HKBP/internal/domain/keuangan"
	"errors"
	"time"
)

const SnapshotSchema = "HKBP-S4-SNAPSHOT-1"

type Month struct {
	Month            string `json:"month"`
	Status           string `json:"status"`
	Expected         int    `json:"expected"`
	Reported         int    `json:"reported"`
	CalendarComplete bool   `json:"calendarComplete"`
	ReportedCentral  *int64 `json:"reportedCentral"`
	AcceptedCentral  *int64 `json:"acceptedCentral"`
	Sequence         int64  `json:"sequence"`
	AcceptedAt       string `json:"acceptedAt"`
}
type Target struct {
	EndYear        int    `json:"endYear"`
	Sequence       int64  `json:"sequence"`
	Amount         int64  `json:"amount"`
	SetAt          string `json:"setAt"`
	Method         string `json:"method"`
	BasisA         *int64 `json:"basisA"`
	BasisB         *int64 `json:"basisB"`
	Suggested      *int64 `json:"suggested"`
	Actual         *int64 `json:"actual"`
	AcceptedMonths int    `json:"acceptedMonths"`
	Complete       bool   `json:"complete"`
}
type Owner struct {
	ID                string            `json:"id"`
	Version           int64             `json:"version"`
	Start             string            `json:"start"`
	Opening           int64             `json:"opening"`
	Categories        []k.Category      `json:"categories"`
	Reports           []k.Report        `json:"reports"`
	Plans             []k.Plan          `json:"plans"`
	Closed            []string          `json:"closed"`
	FacilityPeriods   []k.WeekRange     `json:"facilityPeriods"`
	Balance           k.Balance         `json:"balance"`
	RecognizedCentral int64             `json:"recognizedCentral"`
	Reviews           []Month           `json:"reviews"`
	Targets           []Target          `json:"targets"`
	Provenance        map[string]string `json:"provenance"`
}

func BuildOwner(f k.Finance, original map[string]k.Report, known bool, now time.Time) (Owner, error) {
	o := Owner{ID: f.ID, Version: f.Version, Start: f.Start, Opening: f.Opening, Categories: append([]k.Category{}, f.Categories...), Reports: append([]k.Report{}, f.Reports...), Plans: append([]k.Plan{}, f.Plans...), Closed: append([]string{}, f.Closed...), FacilityPeriods: append([]k.WeekRange{}, f.FacilityPeriods...), Balance: f.Balance(), Reviews: []Month{}, Targets: []Target{}, Provenance: map[string]string{}}
	start, e := k.Date(f.Start)
	if e != nil || !f.IsFinal() || start.Year() < 2023 || start.Year() < now.In(k.WIB).Year()-50 {
		return Owner{}, errors.New("Periode snapshot tidak didukung")
	}
	for _, r := range f.Reports {
		o.Provenance[r.Week+"/"+r.Kind] = Origin(r, original, known)
	}
	for d := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, k.WIB); d.Format("2006-01") <= k.Day(now)[:7]; d = d.AddDate(0, 1, 0) {
		r, e := f.ReviewCentralMonth(d.Format("2006-01"), now)
		if e != nil {
			return Owner{}, e
		}
		o.Reviews = append(o.Reviews, Month{r.Month, r.Status, r.Expected, r.Reported, r.CalendarComplete, r.ReportedCentral, r.AcceptedCentral, r.Sequence, r.AcceptedAt})
	}
	o.RecognizedCentral, e = f.RecognizedCentral(now)
	if e != nil {
		return Owner{}, e
	}
	for _, t := range f.Targets {
		p, e := f.TargetProgress(t.EndYear, now)
		if e != nil {
			return Owner{}, e
		}
		o.Targets = append(o.Targets, Target{t.EndYear, t.Sequence, t.Amount, t.SetAt, t.Basis.Method, t.Basis.A.Total, t.Basis.B.Total, t.Basis.Suggested, p.Actual.Total, p.Actual.AcceptedMonths, p.Actual.Complete})
	}
	return o, nil
}
