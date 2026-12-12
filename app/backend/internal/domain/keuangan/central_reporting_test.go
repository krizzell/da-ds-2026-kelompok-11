package keuangan

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func centralReview(t *testing.T, f Finance, m string, now time.Time) CentralMonthReview {
	t.Helper()
	r, e := f.ReviewCentralMonth(m, now)
	mustOK(t, e)
	return r
}
func recognized(t *testing.T, f Finance, now time.Time) int64 {
	t.Helper()
	r, e := f.RecognizedCentral(now)
	mustOK(t, e)
	return r
}
func approveFixture(t *testing.T, f *Finance, m string, now time.Time) CentralMonthReview {
	t.Helper()
	r := centralReview(t, *f, m, now)
	if !r.CanApprove || r.ReviewToken == "" {
		t.Fatalf("not ready: %+v", r)
	}
	changed, e := f.ApproveCentralMonth(m, r.Version, r.ReviewToken, "PUSAT-TEST", now)
	mustOK(t, e)
	if !changed {
		t.Fatal("approval did not change")
	}
	f.Version++ // emulate CAS publication
	return r
}
func fillCentralMonth(t *testing.T, f *Finance, m string, gross int64) {
	t.Helper()
	for _, w := range Weeks(m) {
		if w.ID < f.Start {
			continue
		}
		d, e := Date(w.ID)
		mustOK(t, e)
		mustOK(t, f.SaveReport(w.ID, Income, []Input{{"I-1A", gross, true}}, d.AddDate(0, 0, 1).Add(12*time.Hour)))
		f.Version++
	}
}
func TestCentralMonthlyReadinessAndNoDoubleCounting(t *testing.T) {
	f := finalFixture(t)
	now := at("2026-12-01")
	r := centralReview(t, f, "2026-10", now)
	if r.Status != CentralNotApplicable || r.ReportedCentral != nil || r.CanApprove {
		t.Fatal(r)
	}
	r = centralReview(t, f, "2026-11", now)
	if r.Status != CentralNotReported || r.Expected != 5 || r.AcceptedCentral != nil || r.ReportedCentral != nil {
		t.Fatal(r)
	}
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	for i, w := range Weeks("2026-11") {
		if i == 4 {
			break
		}
		d, _ := Date(w.ID)
		mustOK(t, f.SaveReport(w.ID, Income, []Input{{"I-1A", 2000000, true}, {"F-SEWA-GEDUNG", 3000000, true}}, d.AddDate(0, 0, 1).Add(12*time.Hour)))
		f.Version++
	}
	r = centralReview(t, f, "2026-11", now)
	if r.Status != CentralPending || r.Reported != 4 || *r.ReportedCentral != 4400000 || r.Weeks[4].Central != nil || recognized(t, f, now) != 0 || r.CanApprove {
		t.Fatal(r)
	}
	mustOK(t, f.SaveReport("2026-11-29", Income, []Input{{"I-1A", 2000000, true}}, at("2026-11-30")))
	f.Version++
	r = centralReview(t, f, "2026-11", at("2026-11-30"))
	if r.CanApprove || r.Status != CentralPending {
		t.Fatal(r)
	}
	r = centralReview(t, f, "2026-11", now)
	if !r.CalendarComplete || r.Status != CentralReady || r.Reported != 5 || *r.ReportedCentral != 5500000 {
		t.Fatal(r)
	}
	before := f.Balance()
	orig := approveFixture(t, &f, "2026-11", now)
	a := centralReview(t, f, "2026-11", now)
	if a.Status != CentralAccepted || *a.AcceptedCentral != 5500000 || a.CanApprove || f.Balance() != before || recognized(t, f, now) != 5500000 {
		t.Fatal(a)
	}
	changed, e := f.ApproveCentralMonth("2026-11", orig.Version, orig.ReviewToken, "PUSAT-TEST", at("2026-12-02"))
	mustOK(t, e)
	if changed || len(f.Approvals) != 1 || recognized(t, f, now) != 5500000 {
		t.Fatal("double approval")
	}
	// Income and expense reporting are independent. The absence of expense
	// reports did not block approval; expense can still be entered.
	mustOK(t, f.SaveReport(f.Start, Expense, []Input{{"E-LISTRIK", 1000, true}}, at("2026-12-02")))
	if recognized(t, f, at("2026-12-02")) != 5500000 {
		t.Fatal("expense changed receipts")
	}
}
func TestCentralStaleReviewAndReopen(t *testing.T) {
	f := finalFixture(t)
	fillCentralMonth(t, &f, "2026-11", 2000000)
	now := at("2026-12-02")
	stale := centralReview(t, f, "2026-11", now)
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-1A", 3000000, true}}, now))
	f.Version++
	if _, e := f.ApproveCentralMonth("2026-11", stale.Version, stale.ReviewToken, "PUSAT-TEST", now); !errors.Is(e, ErrCentralConflict) {
		t.Fatal(e)
	}
	r := approveFixture(t, &f, "2026-11", now)
	if recognized(t, f, now) != 6050000 {
		t.Fatal("wrong accepted amount")
	}
	if e := f.SaveReport(f.Start, Income, nil, now); !errors.Is(e, ErrIncomeApproved) {
		t.Fatal(e)
	}
	if e := f.CancelReport(f.Start, Income, "test"); !errors.Is(e, ErrIncomeApproved) {
		t.Fatal(e)
	}
	before := Clone(f)
	mustFail(t, f.ReopenCentralMonth("2026-11", f.Version, "PUSAT-TEST", " ", now))
	if !reflect.DeepEqual(before, f) {
		t.Fatal("failed reopen mutated state")
	}
	mustOK(t, f.ReopenCentralMonth("2026-11", f.Version, "PUSAT-TEST", "Koreksi", now))
	f.Version++
	x := centralReview(t, f, "2026-11", now)
	if x.Status != CentralReopened || !x.CanApprove || x.AcceptedCentral != nil || recognized(t, f, now) != 0 || f.Approvals[0].Total != 6050000 {
		t.Fatal(x)
	}
	if _, e := f.ApproveCentralMonth("2026-11", r.Version, r.ReviewToken, "PUSAT-TEST", now); !errors.Is(e, ErrCentralConflict) {
		t.Fatal(e)
	}
	mustOK(t, f.CancelReport(f.Start, Income, "Koreksi"))
	f.Version++
	x = centralReview(t, f, "2026-11", now)
	if x.CanApprove || x.Reported != 4 || x.Status != CentralReopened {
		t.Fatal(x)
	}
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-1A", 4000000, true}}, now))
	f.Version++
	approveFixture(t, &f, "2026-11", now)
	if recognized(t, f, now) != 6600000 || f.Approvals[0].Sequence != 3 || len(f.Approvals) != 1 {
		t.Fatal(f.Approvals)
	}
}
func TestCentralExplicitZeroPartialStartAndLate(t *testing.T) {
	f, e := NewFinalFinance("NEW", "2026-11-15", 0)
	mustOK(t, e)
	now := at("2026-12-05")
	for _, w := range Weeks("2026-11") {
		if w.ID >= f.Start {
			mustOK(t, f.SaveReport(w.ID, Income, nil, now))
			f.Version++
		}
	}
	r := centralReview(t, f, "2026-11", now)
	if !r.CanApprove || r.Expected != 3 || r.Reported != 3 || r.CalendarComplete || r.ReportedCentral == nil || *r.ReportedCentral != 0 || r.Weeks[0].Status != "TERLAMBAT_SUDAH_LAPOR" {
		t.Fatal(r)
	}
	approveFixture(t, &f, "2026-11", now)
	r = centralReview(t, f, "2026-11", now)
	if r.AcceptedCentral == nil || *r.AcceptedCentral != 0 || r.Status != CentralAccepted {
		t.Fatal(r)
	}
	c, e := f.AnnualActual(2026, now)
	mustOK(t, e)
	if c.Total == nil || *c.Total != 0 || c.Complete || c.AcceptedMonths != 1 || c.FullMonths != 0 {
		t.Fatal(c)
	}
}
func TestCentralLocalClosureIndependent(t *testing.T) {
	f := finalFixture(t)
	fillCentralMonth(t, &f, "2026-11", 1000000)
	now := at("2026-12-02")
	for _, w := range Weeks("2026-11") {
		mustOK(t, f.SaveReport(w.ID, Expense, nil, now))
	}
	mustOK(t, f.Close("2026-11", now))
	approveFixture(t, &f, "2026-11", now)
	mustOK(t, f.Reopen("2026-11"))
	mustFail(t, f.SaveReport(f.Start, Income, nil, now))
	mustOK(t, f.Close("2026-11", now))
	mustOK(t, f.ReopenCentralMonth("2026-11", f.Version, "PUSAT-TEST", "Koreksi", now))
	f.Version++
	mustFail(t, f.SaveReport(f.Start, Income, nil, now))
	mustOK(t, f.Reopen("2026-11"))
	mustOK(t, f.SaveReport(f.Start, Income, nil, now))
}
func TestCentralProjectionAndSnapshotIsolation(t *testing.T) {
	f := finalFixture(t)
	mustOK(t, f.SetFacility(true, at("2026-11-01")))
	fillCentralMonth(t, &f, "2026-11", 1000000)
	now := at("2026-12-02")
	mustOK(t, f.SaveReport(f.Start, Income, []Input{{"I-1A", 1000000, true}, {"F-SEWA-GEDUNG", 123456789, true}}, now))
	f.Version++
	approveFixture(t, &f, "2026-11", now)
	r := centralReview(t, f, "2026-11", now)
	raw, e := json.Marshal(r)
	mustOK(t, e)
	for _, s := range []string{`"gross"`, `"local"`, `"facility"`, `"reportDigest"`, `F-SEWA-GEDUNG`, `123456789`, `"acceptedBy"`, `"opening"`} {
		if strings.Contains(string(raw), s) {
			t.Fatalf("private field leaked %s", s)
		}
	}
	r.Weeks[0].Rows[0].Amount = 999
	*r.Weeks[0].Central = 999
	if recognized(t, f, now) != 2750000 {
		t.Fatal("projection mutated aggregate")
	}
	clone := Clone(f)
	clone.Approvals[0].Weeks[0].Rows[0].Amount = 111
	if recognized(t, f, now) != 2750000 {
		t.Fatal("clone alias")
	}
	h, e := f.HuriaAcceptance("2026-11", now)
	mustOK(t, e)
	b, e := json.Marshal(h)
	mustOK(t, e)
	if h.Status != CentralAccepted || strings.Contains(string(b), "central") || strings.Contains(string(b), "target") || strings.Contains(string(b), "reviewToken") {
		t.Fatal(string(b))
	}
	b, e = json.Marshal(f)
	mustOK(t, e)
	if strings.Contains(string(b), `"approvals"`) || strings.Contains(string(b), `"targets"`) {
		t.Fatal("internal state exposed")
	}
}
func TestCentralRejectsCorruptOrDuplicateReport(t *testing.T) {
	f := finalFixture(t)
	fillCentralMonth(t, &f, "2026-11", 1000000)
	now := at("2026-12-02")
	bad := Clone(f)
	bad.Reports = append(bad.Reports, bad.Reports[0])
	_, e := bad.ReviewCentralMonth("2026-11", now)
	mustFail(t, e)
	bad = Clone(f)
	bad.Reports[0].Rows = append([]Row(nil), bad.Reports[0].Rows...)
	bad.Reports[0].Rows[0].Central++
	_, e = bad.ReviewCentralMonth("2026-11", now)
	mustFail(t, e)
	approveFixture(t, &f, "2026-11", now)
	bad = Clone(f)
	bad.Reports[0].Updated = at("2026-12-03").UTC().Format(time.RFC3339Nano)
	_, e = bad.RecognizedCentral(at("2026-12-04"))
	mustFail(t, e)
	bad = Clone(f)
	bad.Approvals = append(bad.Approvals, bad.Approvals[0])
	_, e = bad.RecognizedCentral(now)
	mustFail(t, e)
	_, e = f.ReviewCentralMonth("2026-13", now)
	mustFail(t, e)
	_, e = f.RecognizedCentral(at("2026-11-30"))
	mustFail(t, e)
}
func TestCentralLegacyGuardAndGenericCommands(t *testing.T) {
	f := Finance{ID: "OLD", Version: 1, Start: "2026-11-01"}
	now := at("2026-12-02")
	_, e := f.ReviewCentralMonth("2026-11", now)
	mustFail(t, e)
	_, e = f.ApproveCentralMonth("2026-11", 1, "token", "PUSAT", now)
	mustFail(t, e)
	mustFail(t, f.SetAnnualTarget(2027, 100, 1, "PUSAT", "manual", now))
	g := finalFixture(t)
	mustFail(t, ApplyChange(&g, Change{Month: "2026-11"}, "approve", now, nil))
	mustFail(t, ApplyChange(&g, Change{}, "target", now, nil))
	if len(g.Approvals) != 0 || len(g.Targets) != 0 {
		t.Fatal("generic mutation allowed Pusat operation")
	}
}

func TestCentralReviewBoundToHuriaAndVersion(t *testing.T) {
	f := finalFixture(t)
	g := finalFixture(t)
	g.ID = "OTHER-HURIA"
	now := at("2026-12-03")
	fillCentralMonth(t, &f, "2026-11", 1000000)
	fillCentralMonth(t, &g, "2026-11", 1000000)
	r := centralReview(t, f, "2026-11", now)
	if _, e := g.ApproveCentralMonth("2026-11", r.Version, r.ReviewToken, "PUSAT-TEST", now); !errors.Is(e, ErrCentralConflict) {
		t.Fatal(e)
	}
	if len(g.Approvals) != 0 {
		t.Fatal("cross-Huria mutation")
	}
	// An unrelated committed mutation also invalidates the old head version.
	f.Version++
	if _, e := f.ApproveCentralMonth("2026-11", r.Version, r.ReviewToken, "PUSAT-TEST", now); !errors.Is(e, ErrCentralConflict) {
		t.Fatal(e)
	}
	approveFixture(t, &f, "2026-11", now)
	if recognized(t, g, now) != 0 || recognized(t, f, now) != 2750000 {
		t.Fatal("cross-Huria receipt")
	}
}
