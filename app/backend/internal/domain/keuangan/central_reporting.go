package keuangan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
)

const (
	CentralNotApplicable = "NOT_APPLICABLE"
	CentralNotReported   = "NOT_REPORTED"
	CentralPending       = "PENDING"
	CentralReady         = "READY"
	CentralAccepted      = "ACCEPTED"
	CentralReopened      = "REOPENED"
)

var ErrCentralConflict = errors.New("Data peninjauan berubah; muat dan periksa ulang")
var ErrIncomeApproved = errors.New("Pemasukan bulan telah diterima Pusat; buka kembali persetujuan dahulu")

// CentralRow is a positive allow-list, not a redaction of Row. No gross,
// local, facility amount, expense, or balance is included in this projection.
// Amount is the already calculated central share (including explicit zero).
type CentralRow struct {
	CategoryID string `json:"categoryId" bson:"categoryId"`
	Name       string `json:"name" bson:"name"`
	Group      string `json:"group" bson:"group"`
	ParentID   string `json:"parentId,omitempty" bson:"parentId,omitempty"`
	ParentName string `json:"parentName,omitempty" bson:"parentName,omitempty"`
	Amount     int64  `json:"amount" bson:"amount"`
}

type CentralWeek struct {
	Week     string `json:"week" bson:"week"`
	Start    string `json:"start" bson:"start"`
	Deadline string `json:"deadline" bson:"deadline"`
	Number   int    `json:"number" bson:"number"`
	Status   string `json:"status" bson:"status"`
	// nil = missing, &0 = an explicit report with zero central allocation.
	Central *int64       `json:"central" bson:"central"`
	Rows    []CentralRow `json:"rows" bson:"rows"`
	// Internal fingerprint of the full immutable income report. S1A-2B must
	// also bind the approval to the actual published report revision IDs.
	ReportDigest string `json:"-" bson:"reportDigest,omitempty"`
}

// MonthlyApproval is the latest decision for a Huria/month. Reopening retains
// the last accepted snapshot but invalidates its recognition. The repository
// must preserve each decision as an immutable revision under the same head CAS.
// This type is deliberately not an API response (Finance hides Approvals).
type MonthlyApproval struct {
	Month           string        `json:"month" bson:"month"`
	Sequence        int64         `json:"sequence" bson:"sequence"`
	State           string        `json:"state" bson:"state"`
	Total           int64         `json:"total" bson:"total"`
	Weeks           []CentralWeek `json:"weeks" bson:"weeks"`
	ReviewToken     string        `json:"-" bson:"reviewToken"`
	ReviewedVersion int64         `json:"-" bson:"reviewedVersion"`
	AcceptedAt      string        `json:"acceptedAt" bson:"acceptedAt"`
	AcceptedBy      string        `json:"-" bson:"acceptedBy"`
	ReopenedAt      string        `json:"reopenedAt,omitempty" bson:"reopenedAt,omitempty"`
	ReopenedBy      string        `json:"-" bson:"reopenedBy,omitempty"`
	ReopenReason    string        `json:"-" bson:"reopenReason,omitempty"`
}

type CentralMonthReview struct {
	HuriaID          string        `json:"huriaId"`
	Month            string        `json:"month"`
	Status           string        `json:"status"`
	Expected         int           `json:"expected"`
	Reported         int           `json:"reported"`
	CalendarComplete bool          `json:"calendarComplete"`
	ReportedCentral  *int64        `json:"reportedCentral"`
	AcceptedCentral  *int64        `json:"acceptedCentral"`
	CanApprove       bool          `json:"canApprove"`
	Version          int64         `json:"version"`
	Sequence         int64         `json:"sequence"`
	ReviewToken      string        `json:"reviewToken,omitempty"`
	AcceptedAt       string        `json:"acceptedAt,omitempty"`
	ReopenedAt       string        `json:"reopenedAt,omitempty"`
	Weeks            []CentralWeek `json:"weeks"`
}

func hashJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func copyCentralWeeks(in []CentralWeek) []CentralWeek {
	if in == nil {
		return nil
	}
	out := append([]CentralWeek{}, in...)
	for i := range out {
		out[i].Rows = append([]CentralRow{}, in[i].Rows...)
		if in[i].Central != nil {
			out[i].Central = ptr(*in[i].Central)
		}
	}
	return out
}

func (f Finance) approval(month string) (MonthlyApproval, bool, error) {
	var a MonthlyApproval
	found := false
	for _, v := range f.Approvals {
		if v.Month != month {
			continue
		}
		if found {
			return a, false, errors.New("Persetujuan bulanan ganda")
		}
		a = v
		found = true
	}
	return a, found, nil
}

func (f Finance) incomeUnlocked(month string) error {
	if !f.IsFinal() {
		return nil
	}
	a, ok, err := f.approval(month)
	if err != nil {
		return err
	}
	if ok {
		if a.State == CentralAccepted {
			return ErrIncomeApproved
		}
		if a.State != CentralReopened {
			return errors.New("Status persetujuan tidak valid")
		}
	}
	return nil
}

func validDecisionActor(actor string) bool {
	return strings.TrimSpace(actor) == actor && actor != "" && len(actor) <= 200
}

// Validate report arithmetic without using recomputed amounts as output.
// The persisted central share, not a second allocation, is projected.
func centralWeek(w Week, r Report, now time.Time) (CentralWeek, error) {
	out := CentralWeek{Week: w.ID, Start: w.Start, Deadline: w.Deadline, Number: w.Number, Status: Status(w, r, true, now), Rows: []CentralRow{}}
	saved, e := time.Parse(time.RFC3339Nano, r.FirstSaved)
	updated, e2 := time.Parse(time.RFC3339Nano, r.Updated)
	if e != nil || e2 != nil || Day(saved) <= w.ID || updated.Before(saved) || updated.After(now) || r.Week != w.ID || r.Kind != Income || len(r.Rows) == 0 || len(r.Rows) > 300 {
		return out, errors.New("Laporan pemasukan tidak valid")
	}
	seen := map[string]bool{}
	copyRows := append([]Row(nil), r.Rows...)
	for _, row := range r.Rows {
		if row.CategoryID == "" || seen[row.CategoryID] || row.Amount < 0 || row.Amount > MaxMoney || (!row.Checked && row.Amount != 0) || row.Local < 0 || row.Central < 0 || row.Local > row.Amount || row.Central != row.Amount-row.Local || (row.Facility && row.Central != 0) {
			return out, errors.New("Rincian alokasi pemasukan tidak valid")
		}
		seen[row.CategoryID] = true
	}
	Allocate(copyRows)
	var total int64
	for i, row := range r.Rows {
		if copyRows[i].Central != row.Central || copyRows[i].Local != row.Local {
			return out, errors.New("Alokasi laporan tidak konsisten")
		}
		if row.Facility {
			continue
		}
		total += row.Central
		out.Rows = append(out.Rows, CentralRow{CategoryID: row.CategoryID, Name: row.Name, Group: row.Group, ParentID: row.ParentID, ParentName: row.ParentName, Amount: row.Central})
	}
	sort.Slice(out.Rows, func(i, j int) bool { return out.Rows[i].CategoryID < out.Rows[j].CategoryID })
	out.Central = ptr(total)
	// Canonicalize row ordering so storage read order does not invalidate a review.
	snapshot := r
	snapshot.Rows = append([]Row(nil), r.Rows...)
	sort.Slice(snapshot.Rows, func(i, j int) bool { return snapshot.Rows[i].CategoryID < snapshot.Rows[j].CategoryID })
	out.ReportDigest, e = hashJSON(snapshot)
	return out, e
}

// ReviewCentralMonth reads only the active aggregate. The caller must obtain
// the current head and server clock, not a client-provided historical clock.
// Pusat authorization and CAS are mandatory at the future service boundary.
func (f Finance) ReviewCentralMonth(month string, now time.Time) (CentralMonthReview, error) {
	out := CentralMonthReview{HuriaID: f.ID, Month: month, Version: f.Version, Weeks: []CentralWeek{}}
	ws := Weeks(month)
	if !f.IsFinal() || len(ws) == 0 || f.Version < 1 {
		return out, errors.New("Ruleset atau periode tidak valid")
	}
	if _, err := WeekOf(f.Start); err != nil {
		return out, err
	}
	a, hasApproval, err := f.approval(month)
	if err != nil {
		return out, err
	}
	active := map[string]Report{}
	validWeeks := map[string]bool{}
	for _, w := range ws {
		if w.ID >= f.Start {
			validWeeks[w.ID] = true
		}
	}
	for _, r := range f.Reports {
		if r.Kind != Income || !strings.HasPrefix(r.Week, month+"-") {
			continue
		}
		if !validWeeks[r.Week] {
			return out, errors.New("Minggu pemasukan di luar periode aktif")
		}
		if _, exists := active[r.Week]; exists {
			return out, errors.New("Laporan pemasukan ganda")
		}
		active[r.Week] = r
	}
	var total int64
	for _, w := range ws {
		if w.ID < f.Start {
			continue
		}
		out.Expected++
		if r, ok := active[w.ID]; ok {
			cw, e := centralWeek(w, r, now)
			if e != nil {
				return out, e
			}
			out.Reported++
			total += *cw.Central
			out.Weeks = append(out.Weeks, cw)
		} else {
			out.Weeks = append(out.Weeks, CentralWeek{Week: w.ID, Start: w.Start, Deadline: w.Deadline, Number: w.Number, Status: Status(w, Report{}, false, now), Rows: []CentralRow{}})
		}
	}
	out.CalendarComplete = out.Expected == len(ws) && out.Reported == len(ws) && month < Day(now)[:7]
	if out.Reported > 0 {
		out.ReportedCentral = ptr(total)
	}
	ready := out.Expected > 0 && out.Reported == out.Expected && month < Day(now)[:7]
	switch {
	case out.Expected == 0:
		out.Status = CentralNotApplicable
	case out.Reported == 0:
		out.Status = CentralNotReported
	case ready:
		out.Status = CentralReady
		out.CanApprove = true
	default:
		out.Status = CentralPending
	}
	if hasApproval {
		if a.Sequence < 1 || a.Total < 0 || !validDecisionActor(a.AcceptedBy) || a.ReviewToken == "" || a.ReviewedVersion < 1 || a.ReviewedVersion > f.Version {
			return out, errors.New("Snapshot persetujuan tidak valid")
		}
		accepted, e := time.Parse(time.RFC3339Nano, a.AcceptedAt)
		if e != nil || accepted.After(now) || Day(accepted)[:7] <= month {
			return out, errors.New("Waktu persetujuan tidak valid; histori as-of memerlukan revisi")
		}
		out.Sequence = a.Sequence
		switch a.State {
		case CentralAccepted:
			// A read of an accepted month must fail closed on corruption or an
			// unauthorized change to the active report. Never silently recalculate it.
			for _, r := range active {
				updated, _ := time.Parse(time.RFC3339Nano, r.Updated)
				if updated.After(accepted) {
					return out, errors.New("Revisi laporan lebih baru daripada persetujuan")
				}
			}
			if !ready || a.Total != total || !reflect.DeepEqual(a.Weeks, out.Weeks) {
				return out, errors.New("Snapshot persetujuan tidak cocok dengan laporan aktif")
			}
			out.Status = CentralAccepted
			out.CanApprove = false
			out.AcceptedCentral = ptr(a.Total)
			out.AcceptedAt = a.AcceptedAt
			out.Weeks = copyCentralWeeks(a.Weeks)
		case CentralReopened:
			reopened, e := time.Parse(time.RFC3339Nano, a.ReopenedAt)
			if e != nil || reopened.Before(accepted) || reopened.After(now) || !validDecisionActor(a.ReopenedBy) || strings.TrimSpace(a.ReopenReason) == "" {
				return out, errors.New("Riwayat buka kembali tidak valid")
			}
			if out.Expected == 0 {
				return out, errors.New("Persetujuan di luar periode aktif")
			}
			out.Status = CentralReopened
			out.CanApprove = ready
			out.ReopenedAt = a.ReopenedAt
		default:
			return out, errors.New("Status persetujuan tidak valid")
		}
	}
	if out.CanApprove {
		// The token is a stale-review guard, not authentication. It covers only
		// the public projection + head version/sequence. The full report digest is
		// kept private and pinned in the accepted snapshot.
		token, e := hashJSON(out)
		if e != nil {
			return out, e
		}
		out.ReviewToken = token
	}
	return out, nil
}

func (f *Finance) putApproval(a MonthlyApproval) {
	for i, v := range f.Approvals {
		if v.Month == a.Month {
			f.Approvals[i] = a
			return
		}
	}
	f.Approvals = append(f.Approvals, a)
}

// ApproveCentralMonth returns changed=false for an exact retry of the active
// approval. A service must skip Commit in that case. For a new decision, the
// service increments Version and publishes the whole mutation using head CAS.
func (f *Finance) ApproveCentralMonth(month string, expectedVersion int64, token, actor string, now time.Time) (bool, error) {
	if !f.IsFinal() || !validDecisionActor(actor) || token == "" {
		return false, errors.New("Permintaan validasi tidak valid")
	}
	review, err := f.ReviewCentralMonth(month, now)
	if err != nil {
		return false, err
	}
	prior, exists, err := f.approval(month)
	if err != nil {
		return false, err
	}
	if exists && prior.State == CentralAccepted {
		if prior.ReviewToken == token && prior.ReviewedVersion == expectedVersion {
			return false, nil
		}
		return false, ErrCentralConflict
	}
	if expectedVersion != f.Version || token != review.ReviewToken {
		return false, ErrCentralConflict
	}
	if !review.CanApprove || review.ReportedCentral == nil {
		return false, errors.New("Bulan belum selesai atau laporan belum lengkap")
	}
	if review.Sequence == int64(^uint64(0)>>1) {
		return false, errors.New("Batas revisi persetujuan")
	}
	f.putApproval(MonthlyApproval{Month: month, Sequence: review.Sequence + 1, State: CentralAccepted, Total: *review.ReportedCentral, Weeks: copyCentralWeeks(review.Weeks), ReviewToken: token, ReviewedVersion: expectedVersion, AcceptedAt: now.UTC().Format(time.RFC3339Nano), AcceptedBy: actor})
	return true, nil
}

func (f *Finance) ReopenCentralMonth(month string, expectedVersion int64, actor, reason string, now time.Time) error {
	reason = strings.TrimSpace(reason)
	if !f.IsFinal() || !validDecisionActor(actor) || reason == "" || len(reason) > 500 {
		return errors.New("Aktor dan alasan buka kembali wajib valid")
	}
	if expectedVersion != f.Version {
		return ErrCentralConflict
	}
	review, err := f.ReviewCentralMonth(month, now)
	if err != nil {
		return err
	}
	if review.Status != CentralAccepted {
		return errors.New("Bulan belum diterima Pusat")
	}
	a, _, err := f.approval(month)
	if err != nil {
		return err
	}
	if a.Sequence == int64(^uint64(0)>>1) {
		return errors.New("Batas revisi persetujuan")
	}
	a.Sequence++
	a.State = CentralReopened
	a.ReopenedAt = now.UTC().Format(time.RFC3339Nano)
	a.ReopenedBy = actor
	a.ReopenReason = reason
	f.putApproval(a)
	return nil
}

// RecognizedCentral is an administrative receipt total, not a bank balance.
// No separate mutable cash counter is maintained. Pending months are excluded.
func (f Finance) RecognizedCentral(now time.Time) (int64, error) {
	if !f.IsFinal() {
		return 0, errors.New("Ruleset final diperlukan")
	}
	var total int64
	seen := map[string]bool{}
	for _, a := range f.Approvals {
		if seen[a.Month] {
			return 0, errors.New("Persetujuan bulanan ganda")
		}
		seen[a.Month] = true
		r, e := f.ReviewCentralMonth(a.Month, now)
		if e != nil {
			return 0, fmt.Errorf("%s: %w", a.Month, e)
		}
		if r.AcceptedCentral != nil {
			if *r.AcceptedCentral > int64(^uint64(0)>>1)-total {
				return 0, errors.New("Total penerimaan melampaui batas integer")
			}
			total += *r.AcceptedCentral
		}
	}
	return total, nil
}

// HuriaAcceptanceStatus is a minimal status projection for the owner of this
// aggregate. It never includes target decisions, review tokens or Pusat actors.
// Notifications must be derived from committed approval sequences in S1B/S3.
type HuriaAcceptanceStatus struct {
	Month      string `json:"month"`
	Status     string `json:"status"`
	Sequence   int64  `json:"sequence"`
	AcceptedAt string `json:"acceptedAt,omitempty"`
}

func (f Finance) HuriaAcceptance(month string, now time.Time) (HuriaAcceptanceStatus, error) {
	r, e := f.ReviewCentralMonth(month, now)
	if e != nil {
		return HuriaAcceptanceStatus{}, e
	}
	return HuriaAcceptanceStatus{Month: month, Status: r.Status, Sequence: r.Sequence, AcceptedAt: r.AcceptedAt}, nil
}
