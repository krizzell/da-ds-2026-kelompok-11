package keuanganstore

import (
	"HKBP/internal/domain/keuangan"
	"context"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

// Memory adapter copies every value, including pointers and internal BSON
// fields. It intentionally does not pretend to test the Mongo driver or BSON.
// Failure injection and a barrier make orphan/race tests deterministic.
type memoryRevisionIO struct {
	mu          sync.Mutex
	docs        map[string]map[string]any
	failCol     string
	failPublish bool
	barrier     *sync.WaitGroup
}

func memoryIO() *memoryRevisionIO { return &memoryRevisionIO{docs: map[string]map[string]any{}} }
func cloneValue(v reflect.Value) reflect.Value {
	switch v.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		p := reflect.New(v.Type().Elem())
		p.Elem().Set(cloneValue(v.Elem()))
		return p
	case reflect.Map:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		m := reflect.MakeMapWithSize(v.Type(), v.Len())
		it := v.MapRange()
		for it.Next() {
			m.SetMapIndex(it.Key(), cloneValue(it.Value()))
		}
		return m
	case reflect.Slice:
		if v.IsNil() {
			return reflect.Zero(v.Type())
		}
		a := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			a.Index(i).Set(cloneValue(v.Index(i)))
		}
		return a
	case reflect.Struct:
		p := reflect.New(v.Type()).Elem()
		for i := 0; i < v.NumField(); i++ {
			p.Field(i).Set(cloneValue(v.Field(i)))
		}
		return p
	default:
		return v
	}
}
func owner(d any) string {
	v := reflect.ValueOf(d).FieldByName("HuriaID")
	if !v.IsValid() {
		return ""
	}
	return v.String()
}
func ident(d any) string { return reflect.ValueOf(d).FieldByName("ID").String() }
func (m *memoryRevisionIO) one(_ context.Context, col, id, hid string, out any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.docs[col][id]
	if !ok || hid != "" && owner(d) != hid {
		return errors.New("not found")
	}
	reflect.ValueOf(out).Elem().Set(cloneValue(reflect.ValueOf(d)))
	return nil
}
func (m *memoryRevisionIO) many(_ context.Context, col, hid string, ids []string, out any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	v := reflect.ValueOf(out).Elem()
	for _, id := range ids {
		d, ok := m.docs[col][id]
		if ok && owner(d) == hid {
			v.Set(reflect.Append(v, cloneValue(reflect.ValueOf(d))))
		}
	}
	return nil
}
func (m *memoryRevisionIO) insert(_ context.Context, col string, docs []any) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if col == m.failCol {
		return errors.New("injected insert failure")
	}
	if m.docs[col] == nil {
		m.docs[col] = map[string]any{}
	}
	for _, d := range docs {
		id := ident(d)
		if _, ok := m.docs[col][id]; ok {
			return errors.New("duplicate id")
		}
		m.docs[col][id] = cloneValue(reflect.ValueOf(d)).Interface()
	}
	return nil
}
func (m *memoryRevisionIO) publish(_ context.Context, old, next Head) error {
	if m.barrier != nil {
		m.barrier.Done()
		m.barrier.Wait()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failPublish {
		return errors.New("injected CAS failure")
	}
	h, ok := m.docs[Heads][old.ID].(Head)
	if !ok || h.Version != old.Version || h.LastAudit != old.LastAudit || h.Ruleset != old.Ruleset || h.SchemaVersion != old.SchemaVersion {
		return ErrConflict
	}
	m.docs[Heads][old.ID] = cloneValue(reflect.ValueOf(next)).Interface()
	return nil
}
func (m *memoryRevisionIO) count(col string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.docs[col])
}
func fixedDate(d string) time.Time {
	t, e := keuangan.Date(d)
	if e != nil {
		panic(e)
	}
	return t.Add(12 * time.Hour)
}
func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func engineFixture(t *testing.T, start string) (finalStore, *memoryRevisionIO) {
	t.Helper()
	m := memoryIO()
	var mu sync.Mutex
	var counter int
	s := finalStore{io: m, now: func() time.Time { return fixedDate("2026-12-11") }, newID: func() (string, error) {
		mu.Lock()
		defer mu.Unlock()
		counter++
		return fmt.Sprintf("%032x", counter), nil
	}}
	f, e := keuangan.NewFinalFinance("TEST-H", start, 100000000)
	check(t, e)
	check(t, s.Create(context.Background(), f))
	return s, m
}
func readFixture(t *testing.T, s finalStore) keuangan.Finance {
	t.Helper()
	f, e := s.Read(context.Background(), "TEST-H")
	check(t, e)
	return f
}
func mutateFixture(t *testing.T, s finalStore, at time.Time, action, reason string, fn func(*keuangan.Finance) error) {
	t.Helper()
	b := readFixture(t, s)
	n := keuangan.Clone(b)
	check(t, fn(&n))
	n.Version++
	check(t, s.Commit(context.Background(), b, n, keuangan.Audit{At: at.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: action, Reason: reason}))
}
func fillMonth(t *testing.T, s finalStore, month string, amount int64) {
	t.Helper()
	for _, w := range keuangan.Weeks(month) {
		at := fixedDate(w.ID).AddDate(0, 0, 1)
		mutateFixture(t, s, at, "report", "", func(f *keuangan.Finance) error {
			return f.SaveReport(w.ID, keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: amount, Checked: true}}, at)
		})
	}
}
func acceptFixture(t *testing.T, s finalStore, month string, at time.Time) {
	t.Helper()
	mutateFixture(t, s, at, FinalActionApprove, "", func(f *keuangan.Finance) error {
		r, e := f.ReviewCentralMonth(month, at)
		if e != nil {
			return e
		}
		changed, e := f.ApproveCentralMonth(month, f.Version, r.ReviewToken, "TEST-ACTOR", at)
		if e == nil && !changed {
			return errors.New("not changed")
		}
		return e
	})
}
func TestFinalStorageRoundTrip(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	initial := readFixture(t, s)
	if !initial.IsFinal() || len(initial.Categories) != 17 || initial.FacilityActive("2026-11-01") {
		t.Fatal(initial)
	}
	at := fixedDate("2026-11-01")
	mutateFixture(t, s, at, "facility-toggle", "", func(f *keuangan.Finance) error { return f.SetFacility(true, at) })
	at = fixedDate("2026-11-02")
	mutateFixture(t, s, at, "report", "", func(f *keuangan.Finance) error {
		return f.SaveReport("2026-11-01", keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: 1000000, Checked: true}, {ID: "F-SEWA-GEDUNG", Amount: 2000000, Checked: true}}, at)
	})
	f := readFixture(t, s)
	if !f.FacilityActive("2026-11-01") || f.Balance().Cash != 102450000 || m.count(Facilities) != 2 || m.count(Categories) != 17 {
		t.Fatalf("round trip mismatch %+v", f)
	}
	old, e := s.ReadVersion(ctx, f.ID, 1)
	check(t, e)
	if !sameState(old, initial) {
		t.Fatal("initial revision changed")
	}
	hist, e := s.History(ctx, f.ID, 10)
	check(t, e)
	if len(hist) != 2 || hist[0].Version != 3 || hist[1].Version != 2 {
		t.Fatal(hist)
	}
}
func TestFinalStorageApprovalPinsReopenAndRetry(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	fillMonth(t, s, "2026-11", 2000000)
	now := fixedDate("2026-12-01")
	b := readFixture(t, s)
	review, e := b.ReviewCentralMonth("2026-11", now)
	check(t, e)
	acceptFixture(t, s, "2026-11", now)
	f := readFixture(t, s)
	h, e := s.head(ctx, f.ID)
	check(t, e)
	snap, e := s.readHead(ctx, h)
	check(t, e)
	a := snap.approvals["2026-11"]
	if len(a.ReportRefs) != 5 || a.Approval.Total != 5500000 {
		t.Fatal(a)
	}
	acceptedRef := h.Refs[Approvals]["2026-11"]
	v := f.Version
	changed, e := f.ApproveCentralMonth("2026-11", review.Version, review.ReviewToken, "TEST-ACTOR", now)
	check(t, e)
	if changed || m.count(Approvals) != 1 {
		t.Fatal("retry")
	}
	n := keuangan.Clone(f)
	n.Version++
	n.Approvals = nil
	if s.Commit(ctx, f, n, keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: "report"}) == nil {
		t.Fatal("approval deletion accepted")
	}
	now = fixedDate("2026-12-02")
	mutateFixture(t, s, now, FinalActionReopen, "koreksi", func(f *keuangan.Finance) error {
		return f.ReopenCentralMonth("2026-11", f.Version, "TEST-ACTOR", "koreksi", now)
	})
	f = readFixture(t, s)
	tot, e := f.RecognizedCentral(now)
	check(t, e)
	if tot != 0 {
		t.Fatal(tot)
	}
	mutateFixture(t, s, now, "report", "", func(f *keuangan.Finance) error {
		return f.SaveReport("2026-11-01", keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: 3000000, Checked: true}}, now)
	})
	acceptFixture(t, s, "2026-11", now)
	f = readFixture(t, s)
	tot, e = f.RecognizedCentral(now)
	check(t, e)
	if tot != 6050000 || m.count(Approvals) != 3 {
		t.Fatal(tot)
	}
	h, e = s.head(ctx, f.ID)
	check(t, e)
	if h.Refs[Approvals]["2026-11"] == acceptedRef {
		t.Fatal("approval overwritten")
	}
	prior, e := s.ReadVersion(ctx, f.ID, v)
	check(t, e)
	tot, e = prior.RecognizedCentral(now)
	check(t, e)
	if tot != 5500000 {
		t.Fatal(tot)
	}
}
func TestFinalStorageTargetBasisPins(t *testing.T) {
	s, _ := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	fillMonth(t, s, "2026-11", 1000000)
	now := fixedDate("2026-12-01")
	acceptFixture(t, s, "2026-11", now)
	mutateFixture(t, s, now, FinalActionTarget, "manual", func(f *keuangan.Finance) error {
		return f.SetAnnualTarget(2027, 123456, f.Version, "TEST-ACTOR", "manual", now)
	})
	f := readFixture(t, s)
	h, e := s.head(ctx, f.ID)
	check(t, e)
	snap, e := s.readHead(ctx, h)
	check(t, e)
	tr := snap.targets["2027"]
	oldRef := h.Refs[Approvals]["2026-11"]
	if tr.ApprovalRefs["2026-11"] != oldRef || tr.Target.Amount != 123456 || tr.Target.Basis.B.Total == nil {
		t.Fatal(tr)
	}
	targetRef := h.Refs[Targets]["2027"]
	now = fixedDate("2026-12-02")
	mutateFixture(t, s, now, FinalActionReopen, "koreksi", func(f *keuangan.Finance) error {
		return f.ReopenCentralMonth("2026-11", f.Version, "TEST-ACTOR", "koreksi", now)
	})
	f = readFixture(t, s)
	h, e = s.head(ctx, f.ID)
	check(t, e)
	if h.Refs[Targets]["2027"] != targetRef || f.Targets[0].Amount != 123456 {
		t.Fatal("target changed")
	}
	snap, e = s.readHead(ctx, h)
	check(t, e)
	if snap.targets["2027"].ApprovalRefs["2026-11"] != oldRef {
		t.Fatal("pin changed")
	}
}
func TestFinalStorageFailedStagingAndCAS(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	b := readFixture(t, s)
	now := fixedDate("2026-11-02")
	n := keuangan.Clone(b)
	check(t, n.SaveReport("2026-11-01", keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: 100, Checked: true}}, now))
	n.Version++
	audit := keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: "report"}
	for _, col := range []string{Reports, Audit, "CAS"} {
		m.failCol = col
		m.failPublish = col == "CAS"
		if s.Commit(ctx, b, n, audit) == nil {
			t.Fatalf("expected %s failure", col)
		}
		f := readFixture(t, s)
		if !sameState(f, b) {
			t.Fatalf("head changed on %s", col)
		}
	}
	m.failCol = ""
	m.failPublish = false
	check(t, s.Commit(ctx, b, n, audit))
	hist, e := s.History(ctx, b.ID, 10)
	check(t, e)
	if len(hist) != 1 || m.count(Reports) < 2 || m.count(Audit) < 2 {
		t.Fatal("orphan was published or not staged")
	}
	if !errors.Is(s.Commit(ctx, b, n, audit), ErrConflict) {
		t.Fatal("stale version")
	}
}
func TestFinalStorageConcurrentEditVersusApprove(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	fillMonth(t, s, "2026-11", 1000000)
	b := readFixture(t, s)
	now := fixedDate("2026-12-01")
	r, e := b.ReviewCentralMonth("2026-11", now)
	check(t, e)
	approve := keuangan.Clone(b)
	changed, e := approve.ApproveCentralMonth("2026-11", b.Version, r.ReviewToken, "TEST-ACTOR", now)
	check(t, e)
	if !changed {
		t.Fatal("not changed")
	}
	approve.Version++
	edit := keuangan.Clone(b)
	check(t, edit.SaveReport("2026-11-01", keuangan.Income, []keuangan.Input{{ID: "I-1A", Amount: 2000000, Checked: true}}, now))
	edit.Version++
	barrier := &sync.WaitGroup{}
	barrier.Add(2)
	m.barrier = barrier
	out := make(chan error, 2)
	for _, x := range []struct {
		f      keuangan.Finance
		action string
	}{{approve, FinalActionApprove}, {edit, "report"}} {
		go func(f keuangan.Finance, action string) {
			out <- s.Commit(ctx, b, f, keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: action})
		}(x.f, x.action)
	}
	var wins, conflicts int
	for i := 0; i < 2; i++ {
		e := <-out
		if e == nil {
			wins++
		} else if errors.Is(e, ErrConflict) {
			conflicts++
		} else {
			t.Fatal(e)
		}
	}
	m.barrier = nil
	if wins != 1 || conflicts != 1 {
		t.Fatal(wins, conflicts)
	}
	f := readFixture(t, s)
	if f.Version != b.Version+1 {
		t.Fatal(f.Version)
	}
	r, e = f.ReviewCentralMonth("2026-11", now)
	check(t, e)
	if r.Status == keuangan.CentralAccepted && *r.AcceptedCentral != 2750000 || r.Status == keuangan.CentralReady && *r.ReportedCentral != 3300000 {
		t.Fatal(r)
	}
}
func TestFinalStorageRejectCorruptPinAndForeignRevision(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	fillMonth(t, s, "2026-11", 100)
	acceptFixture(t, s, "2026-11", fixedDate("2026-12-01"))
	h, e := s.head(ctx, "TEST-H")
	check(t, e)
	rid := h.Refs[Approvals]["2026-11"]
	doc := m.docs[Approvals][rid].(Revision[ApprovalRevision])
	doc.Value.ReportRefs["2026-11-01/PEMASUKAN"] = "00000000000000000000000000000000"
	m.docs[Approvals][rid] = doc
	if _, e = s.Read(ctx, h.ID); e == nil {
		t.Fatal("corrupt pin accepted")
	}
	doc.HuriaID = "OTHER"
	m.docs[Approvals][rid] = doc
	if _, e = s.Read(ctx, h.ID); e == nil {
		t.Fatal("foreign revision accepted")
	}
}
func TestFinalStorageRejectWrongModeAndForgedBefore(t *testing.T) {
	s, _ := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	b := readFixture(t, s)
	legacy := b
	legacy.Ruleset = ""
	if s.Create(ctx, legacy) == nil {
		t.Fatal("legacy created")
	}
	n := keuangan.Clone(b)
	n.Version++
	b.Opening++
	now := fixedDate("2026-12-01")
	if !errors.Is(s.Commit(ctx, b, n, keuangan.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: "report"}), ErrConflict) {
		t.Fatal("forged before")
	}
	if isFinalDBName("hkbp_keuangan_huria_dev") || !isFinalDBName(FinalDatabase) || isFinalDBName("hkbp_keuangan_final_test_any") {
		t.Fatal("database isolation")
	}
}

func TestFinalStorageLocalBudgetAndIndependentHuria(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	other, e := keuangan.NewFinalFinance("OTHER-H", "2026-11-01", 0)
	check(t, e)
	check(t, s.Create(ctx, other))
	at := fixedDate("2026-11-01")
	mutateFixture(t, s, at, "category", "", func(f *keuangan.Finance) error {
		return f.AddHierarchicalCategory("I-NEW", "Pelean Tambahan", keuangan.Income, "I-IBADAH", "2026-11-01")
	})
	mutateFixture(t, s, at, "plan", "", func(f *keuangan.Finance) error {
		return f.SavePlan("2026-11", keuangan.Expense, []keuangan.Input{{ID: "E-BANGUN", Amount: 1000000, Checked: true}}, at)
	})
	for _, w := range keuangan.Weeks("2026-11") {
		at = fixedDate(w.ID).AddDate(0, 0, 1)
		mutateFixture(t, s, at, "report", "", func(f *keuangan.Finance) error {
			return f.SaveReport(w.ID, keuangan.Income, []keuangan.Input{{ID: "I-NEW", Amount: 1000000, Checked: true}}, at)
		})
		mutateFixture(t, s, at, "report", "", func(f *keuangan.Finance) error {
			return f.SaveReport(w.ID, keuangan.Expense, []keuangan.Input{{ID: "E-BANGUN", Amount: 100000, Checked: true}}, at)
		})
	}
	at = fixedDate("2026-12-01")
	mutateFixture(t, s, at, "close", "", func(f *keuangan.Finance) error { return f.Close("2026-11", at) })
	acceptFixture(t, s, "2026-11", at)
	f := readFixture(t, s)
	if !f.IsClosed("2026-11") || f.Balance().Reserved != 0 || f.Balance().Cash != 101750000 {
		t.Fatalf("local balance %+v", f.Balance())
	}
	mutateFixture(t, s, at, "rename", "", func(f *keuangan.Finance) error { return f.RenameCategory("I-NEW", "Pelean Baru") })
	f = readFixture(t, s)
	r, e := f.ReviewCentralMonth("2026-11", at)
	check(t, e)
	if r.Status != keuangan.CentralAccepted {
		t.Fatal(r)
	}
	found := false
	for _, row := range r.Weeks[0].Rows {
		if row.CategoryID == "I-NEW" && row.Name == "Pelean Tambahan" {
			found = true
		}
	}
	if !found {
		t.Fatal("historical name lost")
	}
	second, e := s.Read(ctx, "OTHER-H")
	check(t, e)
	if !sameState(other, second) || len(second.Approvals) != 0 || m.count(Heads) != 2 {
		t.Fatal("Huria isolation")
	}
}

func TestFinalStorageRejectForgedDecisionAndMissingRevision(t *testing.T) {
	s, m := engineFixture(t, "2026-11-01")
	ctx := context.Background()
	fillMonth(t, s, "2026-11", 1000000)
	at := fixedDate("2026-12-01")
	b := readFixture(t, s)
	r, e := b.ReviewCentralMonth("2026-11", at)
	check(t, e)
	n := keuangan.Clone(b)
	changed, e := n.ApproveCentralMonth("2026-11", b.Version, r.ReviewToken, "TEST-ACTOR", at)
	check(t, e)
	if !changed {
		t.Fatal("not changed")
	}
	n.Version++
	n.Approvals[0].Total++
	if s.Commit(ctx, b, n, keuangan.Audit{At: at.UTC().Format(time.RFC3339Nano), Actor: "TEST-ACTOR", Action: FinalActionApprove}) == nil {
		t.Fatal("forged decision")
	}
	if !sameState(b, readFixture(t, s)) {
		t.Fatal("failed mutation published")
	}
	h, e := s.head(ctx, b.ID)
	check(t, e)
	delete(m.docs[Reports], h.Refs[Reports]["2026-11-01/PEMASUKAN"])
	if _, e = s.Read(ctx, b.ID); e == nil {
		t.Fatal("missing report revision silently ignored")
	}
}
