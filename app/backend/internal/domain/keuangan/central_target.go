package keuangan

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

const GrowthMethod = "PERTUMBUHAN_HISTORIS_V1_BUKAN_ML"

// Technical limit, not an HKBP policy cap. Values remain exactly representable
// as integer rupiah in the existing JavaScript client.
const MaxAnnualMoney int64 = 9_007_199_254_740_991

type AnnualMonth struct {
	Month            string `json:"month" bson:"month"`
	Accepted         *int64 `json:"accepted" bson:"accepted"`
	Sequence         int64  `json:"sequence" bson:"sequence"`
	AcceptedAt       string `json:"acceptedAt,omitempty" bson:"acceptedAt,omitempty"`
	CalendarComplete bool   `json:"calendarComplete" bson:"calendarComplete"`
}

type AnnualCycle struct {
	EndYear        int           `json:"endYear" bson:"endYear"`
	From           string        `json:"from" bson:"from"`
	Until          string        `json:"until" bson:"until"`
	AcceptedMonths int           `json:"acceptedMonths" bson:"acceptedMonths"`
	FullMonths     int           `json:"fullMonths" bson:"fullMonths"`
	Complete       bool          `json:"complete" bson:"complete"`
	Total          *int64        `json:"total" bson:"total"`
	Months         []AnnualMonth `json:"months" bson:"months"`
}

type TargetRecommendation struct {
	EndYear       int         `json:"endYear" bson:"endYear"`
	Method        string      `json:"method" bson:"method"`
	AsOf          string      `json:"asOf" bson:"asOf"`
	A             AnnualCycle `json:"a" bson:"a"`
	B             AnnualCycle `json:"b" bson:"b"`
	Delta         *int64      `json:"delta" bson:"delta"`
	GrowthPercent *float64    `json:"growthPercent" bson:"growthPercent"`
	Suggested     *int64      `json:"suggested" bson:"suggested"`
	Reason        string      `json:"reason" bson:"reason"`
	Warning       string      `json:"warning,omitempty" bson:"warning,omitempty"`
}

// AnnualTarget is one active decision per Huria and cycle. The recommendation
// is captured at the decision time; later report edits never rewrite it.
// S1A-2B will preserve prior decisions through immutable target revisions.
type AnnualTarget struct {
	EndYear  int                  `json:"endYear" bson:"endYear"`
	Sequence int64                `json:"sequence" bson:"sequence"`
	Amount   int64                `json:"amount" bson:"amount"`
	SetAt    string               `json:"setAt" bson:"setAt"`
	SetBy    string               `json:"-" bson:"setBy"`
	Reason   string               `json:"reason" bson:"reason"`
	Basis    TargetRecommendation `json:"basis" bson:"basis"`
}

type AnnualTargetProgress struct {
	Actual             AnnualCycle   `json:"actual"`
	Target             *AnnualTarget `json:"target"`
	AchievementPercent *float64      `json:"achievementPercent"`
	Gap                *int64        `json:"gap"`
}

func CycleEndYear(t time.Time) int {
	t = t.In(WIB)
	y := t.Year()
	if t.Month() == time.December {
		y++
	}
	return y
}

func cycleMonths(endYear int) ([]string, error) {
	if endYear < 1901 || endYear > 9999 {
		return nil, errors.New("Tahun akhir siklus tidak valid")
	}
	start := time.Date(endYear-1, time.December, 1, 0, 0, 0, 0, WIB)
	out := make([]string, 12)
	for i := range out {
		out[i] = start.AddDate(0, i, 0).Format("2006-01")
	}
	return out, nil
}

// AnnualActual uses currently active accepted months only. It does not
// reconstruct a past database state. The repository must resolve the relevant
// historical head if a true as-of/backtest is requested later.
func (f Finance) AnnualActual(endYear int, now time.Time) (AnnualCycle, error) {
	out := AnnualCycle{EndYear: endYear, Months: []AnnualMonth{}}
	if !f.IsFinal() {
		return out, errors.New("Ruleset final diperlukan")
	}
	months, e := cycleMonths(endYear)
	if e != nil {
		return out, e
	}
	out.From = months[0] + "-01"
	out.Until = months[11] + "-30"
	var total int64
	for _, m := range months {
		a := AnnualMonth{Month: m}
		// Future months cannot have an active accepted decision.
		r, err := f.ReviewCentralMonth(m, now)
		if err != nil {
			return out, fmt.Errorf("%s: %w", m, err)
		}
		if r.AcceptedCentral != nil {
			a.Accepted = ptr(*r.AcceptedCentral)
			a.Sequence = r.Sequence
			a.AcceptedAt = r.AcceptedAt
			a.CalendarComplete = r.CalendarComplete
			out.AcceptedMonths++
			if r.CalendarComplete {
				out.FullMonths++
			}
			if *a.Accepted > MaxAnnualMoney-total {
				return out, errors.New("Total tahunan melampaui batas nominal aman")
			}
			total += *a.Accepted
		}
		out.Months = append(out.Months, a)
	}
	if out.AcceptedMonths > 0 {
		out.Total = ptr(total)
	}
	out.Complete = out.FullMonths == 12 && Day(now) > out.Until
	return out, nil
}

// Rounded B^2/A equals B*(1+(B-A)/A). Use exact integer arithmetic to avoid
// overflow and floating-point errors; half a rupiah rounds upward.
func growthSuggested(a, b int64) (int64, error) {
	if a <= 0 || b < 0 || a > MaxAnnualMoney || b > MaxAnnualMoney {
		return 0, errors.New("Basis pertumbuhan tidak valid")
	}
	n := new(big.Int).Mul(big.NewInt(b), big.NewInt(b))
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(n, big.NewInt(a), r)
	if r.Lsh(r, 1).Cmp(big.NewInt(a)) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if !q.IsInt64() || q.Int64() > MaxAnnualMoney {
		return 0, errors.New("Saran melampaui batas nominal aman")
	}
	return q.Int64(), nil
}

func (f Finance) RecommendAnnualTarget(endYear int, now time.Time) (TargetRecommendation, error) {
	out := TargetRecommendation{EndYear: endYear, Method: GrowthMethod, AsOf: now.UTC().Format(time.RFC3339Nano)}
	if endYear < 1903 || endYear > 9999 {
		return out, errors.New("Siklus rekomendasi tidak valid")
	}
	var e error
	out.A, e = f.AnnualActual(endYear-2, now)
	if e != nil {
		return out, e
	}
	out.B, e = f.AnnualActual(endYear-1, now)
	if e != nil {
		return out, e
	}
	if !out.A.Complete || !out.B.Complete || out.A.Total == nil || out.B.Total == nil {
		out.Reason = "Dua siklus pembanding belum lengkap dan tervalidasi"
		return out, nil
	}
	a, b := *out.A.Total, *out.B.Total
	out.Delta = ptr(b - a)
	if a == 0 {
		out.Reason = "Penerimaan siklus pertama nol; persentase pertumbuhan tidak terdefinisi"
		return out, nil
	}
	g := 100 * float64(b-a) / float64(a)
	out.GrowthPercent = &g
	suggested, e := growthSuggested(a, b)
	if e != nil {
		out.Reason = e.Error()
		out.Warning = "Tetapkan target secara manual"
		return out, nil
	}
	out.Suggested = ptr(suggested)
	out.Reason = "Ekstrapolasi pertumbuhan dua siklus penerimaan tervalidasi; target akhir ditentukan Pusat"
	switch {
	case g >= 100:
		out.Warning = "Pertumbuhan sangat tinggi; periksa sumber dan kewajaran saran sebelum menetapkan target"
	case b == 0:
		out.Warning = "Siklus terakhir bernilai nol meski laporan lengkap; periksa konteks sebelum menetapkan target"
	case g < 0:
		out.Warning = "Penerimaan menurun; saran bukan kewajiban menurunkan target"
	}
	return out, nil
}

func copyCycle(in AnnualCycle) AnnualCycle {
	if in.Total != nil {
		in.Total = ptr(*in.Total)
	}
	if in.Months != nil {
		in.Months = append([]AnnualMonth{}, in.Months...)
	}
	for i := range in.Months {
		if in.Months[i].Accepted != nil {
			in.Months[i].Accepted = ptr(*in.Months[i].Accepted)
		}
	}
	return in
}
func copyRecommendation(in TargetRecommendation) TargetRecommendation {
	in.A = copyCycle(in.A)
	in.B = copyCycle(in.B)
	if in.Delta != nil {
		in.Delta = ptr(*in.Delta)
	}
	if in.Suggested != nil {
		in.Suggested = ptr(*in.Suggested)
	}
	if in.GrowthPercent != nil {
		v := *in.GrowthPercent
		in.GrowthPercent = &v
	}
	return in
}
func copyAnnualTarget(in AnnualTarget) AnnualTarget {
	in.Basis = copyRecommendation(in.Basis)
	return in
}
func copyAnnualTargets(in []AnnualTarget) []AnnualTarget {
	if in == nil {
		return nil
	}
	out := append([]AnnualTarget{}, in...)
	for i := range out {
		out[i] = copyAnnualTarget(out[i])
	}
	return out
}

func (f Finance) annualTarget(endYear int) (AnnualTarget, bool, error) {
	var a AnnualTarget
	found := false
	for _, v := range f.Targets {
		if v.EndYear != endYear {
			continue
		}
		if found {
			return a, false, errors.New("Target tahunan ganda")
		}
		a = v
		found = true
	}
	return a, found, nil
}

// SetAnnualTarget requires an authorized Pusat service, a trusted server
// clock, and the same CAS version used when reviewing the recommendation.
// No target is generated or changed automatically by report/approval writes.
// Historical entry is explicitly dated now, never backdated as a past plan.
func (f *Finance) SetAnnualTarget(endYear int, amount, expectedVersion int64, actor, reason string, now time.Time) error {
	reason = strings.TrimSpace(reason)
	if !f.IsFinal() || !validDecisionActor(actor) || amount < 0 || amount > MaxAnnualMoney || len(reason) > 500 {
		return errors.New("Permintaan target tidak valid")
	}
	if expectedVersion != f.Version {
		return ErrCentralConflict
	}
	if _, e := WeekOf(f.Start); e != nil {
		return e
	}
	months, e := cycleMonths(endYear)
	if e != nil {
		return e
	}
	if months[11] < f.Start[:7] || endYear > CycleEndYear(now)+1 {
		return errors.New("Siklus target di luar cakupan aktif/perencanaan berikutnya")
	}
	basis, e := f.RecommendAnnualTarget(endYear, now)
	if e != nil {
		return e
	}
	old, exists, e := f.annualTarget(endYear)
	if e != nil {
		return e
	}
	if (exists || basis.Suggested == nil || *basis.Suggested != amount) && reason == "" {
		return errors.New("Alasan penetapan manual/revisi target wajib diisi")
	}
	sequence := int64(1)
	if exists {
		if old.Sequence < 1 || old.Sequence == int64(^uint64(0)>>1) {
			return errors.New("Revisi target tidak valid")
		}
		oldTime, err := time.Parse(time.RFC3339Nano, old.SetAt)
		if err != nil || oldTime.After(now) {
			return errors.New("Waktu target tidak valid")
		}
		sequence = old.Sequence + 1
	}
	next := AnnualTarget{EndYear: endYear, Sequence: sequence, Amount: amount, SetAt: now.UTC().Format(time.RFC3339Nano), SetBy: actor, Reason: reason, Basis: copyRecommendation(basis)}
	for i, v := range f.Targets {
		if v.EndYear == endYear {
			f.Targets[i] = next
			return nil
		}
	}
	f.Targets = append(f.Targets, next)
	return nil
}

func (f Finance) TargetProgress(endYear int, now time.Time) (AnnualTargetProgress, error) {
	out := AnnualTargetProgress{}
	var e error
	out.Actual, e = f.AnnualActual(endYear, now)
	if e != nil {
		return out, e
	}
	t, exists, e := f.annualTarget(endYear)
	if e != nil {
		return out, e
	}
	if !exists {
		return out, nil
	}
	setAt, e := time.Parse(time.RFC3339Nano, t.SetAt)
	if e != nil || setAt.After(now) || t.Amount < 0 || t.Amount > MaxAnnualMoney || t.Sequence < 1 {
		return out, errors.New("Target aktif tidak valid; histori as-of memerlukan revisi")
	}
	snapshot := copyAnnualTarget(t)
	out.Target = &snapshot
	if out.Actual.Total != nil {
		actual := *out.Actual.Total
		out.Gap = ptr(t.Amount - actual)
		if t.Amount > 0 {
			v := 100 * float64(actual) / float64(t.Amount)
			out.AchievementPercent = &v
		}
	}
	return out, nil
}
