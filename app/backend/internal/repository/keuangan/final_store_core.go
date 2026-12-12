package keuanganstore

// The final engine is deliberately independent of the Mongo driver. Both the
// real adapter and deterministic failure/concurrency tests use this exact code.
import (
	"HKBP/internal/domain/keuangan"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

const FinalDatabase = "hkbp_pg003_final_dev"
const FinalSchema = "huria-revisi-pg003-1"
const Facilities = "pengaturan_fasilitas"
const Approvals = "validasi_laporan_bulanan"
const Targets = "target_tahunan_pusat"
const FinalActionApprove = "central-approve"
const FinalActionReopen = "central-reopen"
const FinalActionTarget = "central-target"
const finalHeadBudget = 8 * 1024 * 1024

// IsProjectDatabase restricts configurable names to the separate PG-003 namespace.
func IsProjectDatabase(name string) bool {
	const prefix = "hkbp_pg003_"
	if !strings.HasPrefix(name, prefix) || len(name) <= len(prefix) || len(name) > 55 {
		return false
	}
	for _, r := range name[len(prefix):] {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

func isFinalDBName(name string) bool {
	if IsProjectDatabase(name) {
		return true
	}
	const prefix = "hkbp_keuangan_final_test_"
	suffix := strings.TrimPrefix(name, prefix)
	if suffix == name || len(suffix) != 32 {
		return false
	}
	_, err := hex.DecodeString(suffix)
	return err == nil
}

// Approval and target revision payloads pin actual immutable Mongo IDs, never
// just logical keys or domain digests. Their fields are not public DTOs.
type ApprovalRevision struct {
	Approval   keuangan.MonthlyApproval `bson:"approval"`
	ReportRefs map[string]string        `bson:"reportRefs"`
}
type TargetRevision struct {
	Target       keuangan.AnnualTarget `bson:"target"`
	ApprovalRefs map[string]string     `bson:"approvalRefs"`
}

// Every read is restricted by owner when reading a revision. The CAS adapter
// publishes precisely one head; staging may leave unreachable revisions on
// failure. Acknowledged writes and primary reads are required of the adapter.
type revisionIO interface {
	one(context.Context, string, string, string, any) error
	many(context.Context, string, string, []string, any) error
	insert(context.Context, string, []any) error
	publish(context.Context, Head, Head) error
}
type finalStore struct {
	io    revisionIO
	newID func() (string, error)
	now   func() time.Time
}
type finalSnapshot struct {
	finance   keuangan.Finance
	approvals map[string]ApprovalRevision
	targets   map[string]TargetRevision
}

func finalCollections() []string {
	return []string{Categories, Reports, Plans, Closures, Facilities, Approvals, Targets}
}
func reportKey(r keuangan.Report) string       { return r.Week + "/" + r.Kind }
func planKey(p keuangan.Plan) string           { return p.Month + "/" + p.Kind }
func targetKey(t keuangan.AnnualTarget) string { return strconv.Itoa(t.EndYear) }
func validRef(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, e := hex.DecodeString(id)
	return e == nil
}
func validateHead(h Head, hid string) error {
	if h.ID != hid || strings.TrimSpace(hid) == "" || h.SchemaVersion != FinalSchema || h.Ruleset != keuangan.FinalRuleset || h.Version < 1 || !validRef(h.OpeningRef) {
		return errors.New("Head PG-003 tidak valid")
	}
	if _, e := keuangan.WeekOf(h.Start); e != nil {
		return e
	}
	if (h.Version == 1 && h.LastAudit != "") || (h.Version > 1 && !validRef(h.LastAudit)) {
		return errors.New("Referensi audit head tidak valid")
	}
	if len(h.Refs) != len(finalCollections()) {
		return errors.New("Collection referensi head tidak lengkap")
	}
	for _, col := range finalCollections() {
		refs, ok := h.Refs[col]
		if !ok {
			return fmt.Errorf("Referensi %s tidak ada", col)
		}
		seen := map[string]bool{}
		for k, v := range refs {
			if k == "" || !validRef(v) || seen[v] {
				return fmt.Errorf("Referensi %s rusak atau ganda", col)
			}
			seen[v] = true
		}
	}
	if len(h.Refs[Facilities]) != 1 || !validRef(h.Refs[Facilities]["facility"]) {
		return errors.New("Referensi pengaturan fasilitas tidak valid")
	}
	return nil
}
func (s finalStore) head(ctx context.Context, hid string) (Head, error) {
	var h Head
	e := s.io.one(ctx, Heads, hid, "", &h)
	if e != nil {
		return h, e
	}
	return h, validateHead(h, hid)
}

func readFinalRevisions[T any](ctx context.Context, s finalStore, hid, col string, refs map[string]string, key func(T) string) ([]T, error) {
	out := make([]T, 0, len(refs))
	if len(refs) == 0 {
		return out, nil
	}
	ids := make([]string, 0, len(refs))
	for _, id := range refs {
		ids = append(ids, id)
	}
	var docs []Revision[T]
	if e := s.io.many(ctx, col, hid, ids, &docs); e != nil {
		return nil, e
	}
	if len(docs) != len(refs) {
		return nil, fmt.Errorf("Revisi %s tidak lengkap", col)
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Key < docs[j].Key })
	seen := map[string]bool{}
	for _, r := range docs {
		if r.HuriaID != hid || seen[r.Key] || refs[r.Key] != r.ID || key(r.Value) != r.Key {
			return nil, fmt.Errorf("Referensi %s tidak cocok", col)
		}
		seen[r.Key] = true
		out = append(out, r.Value)
	}
	return out, nil
}
func readFinalOne[T any](ctx context.Context, s finalStore, hid, col, key, ref string) (T, error) {
	var d Revision[T]
	e := s.io.one(ctx, col, ref, hid, &d)
	if e != nil {
		return d.Value, e
	}
	if d.ID != ref || d.HuriaID != hid || d.Key != key {
		return d.Value, fmt.Errorf("Referensi %s/%s tidak cocok", col, key)
	}
	return d.Value, nil
}
func stageFinal[T any](ctx context.Context, s finalStore, hid, col string, prior map[string]string, old, next []T, key func(T) string) (map[string]string, error) {
	before := map[string]T{}
	for _, v := range old {
		before[key(v)] = v
	}
	refs := map[string]string{}
	docs := []any{}
	for _, v := range next {
		k := key(v)
		if k == "" || refs[k] != "" {
			return nil, fmt.Errorf("Kunci ganda/kosong %s/%s", col, k)
		}
		if p, ok := before[k]; ok && prior[k] != "" && reflect.DeepEqual(p, v) {
			refs[k] = prior[k]
			continue
		}
		rid, e := s.newID()
		if e != nil {
			return nil, e
		}
		if !validRef(rid) {
			return nil, errors.New("ID revisi tidak valid")
		}
		refs[k] = rid
		docs = append(docs, Revision[T]{rid, hid, k, v})
	}
	if len(docs) > 0 {
		if e := s.io.insert(ctx, col, docs); e != nil {
			return nil, e
		}
	}
	return refs, nil
}
func reportDigest(r keuangan.Report) (string, error) {
	// Match the domain canonicalization even if an importer changes row order.
	r.Rows = append([]keuangan.Row(nil), r.Rows...)
	sort.Slice(r.Rows, func(i, j int) bool { return r.Rows[i].CategoryID < r.Rows[j].CategoryID })
	b, e := json.Marshal(r)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// Verify an accepted snapshot against exact report refs, including the old
// refs retained on a reopened approval. Never reconstruct from current totals.
func (s finalStore) verifyApproval(ctx context.Context, h Head, f keuangan.Finance, a ApprovalRevision, now time.Time) error {
	v := a.Approval
	if len(v.Weeks) == 0 || len(a.ReportRefs) != len(v.Weeks) {
		return errors.New("Pin laporan persetujuan tidak lengkap")
	}
	refs := map[string]string{}
	active := map[string]keuangan.Report{}
	for _, r := range f.Reports {
		active[reportKey(r)] = r
	}
	historical := []keuangan.Report{}
	for _, w := range v.Weeks {
		k := w.Week + "/" + keuangan.Income
		rid := a.ReportRefs[k]
		if !validRef(rid) || refs[k] != "" || w.Central == nil {
			return errors.New("Pin laporan persetujuan tidak valid")
		}
		refs[k] = rid
		if v.State == keuangan.CentralAccepted && h.Refs[Reports][k] != rid {
			return errors.New("Revisi pemasukan diterima berubah")
		}
		r, ok := active[k]
		if !ok || h.Refs[Reports][k] != rid {
			var e error
			r, e = readFinalOne[keuangan.Report](ctx, s, h.ID, Reports, k, rid)
			if e != nil {
				return e
			}
		}
		if reportKey(r) != k {
			return errors.New("Identitas laporan pin tidak cocok")
		}
		digest, e := reportDigest(r)
		if e != nil || digest != w.ReportDigest {
			return errors.New("Digest laporan pin tidak cocok")
		}
		historical = append(historical, r)
	}
	if v.State == keuangan.CentralReopened {
		// Revalidate the prior accepted snapshot even if the active reports changed.
		prior := keuangan.Clone(f)
		prior.Approvals = []keuangan.MonthlyApproval{v}
		prior.Approvals[0].State = keuangan.CentralAccepted
		prior.Reports = historical
		if _, e := prior.ReviewCentralMonth(v.Month, now); e != nil {
			return fmt.Errorf("Snapshot lama: %w", e)
		}
	}
	return nil
}
func basisMonths(t keuangan.AnnualTarget) map[string]keuangan.AnnualMonth {
	out := map[string]keuangan.AnnualMonth{}
	for _, c := range []keuangan.AnnualCycle{t.Basis.A, t.Basis.B} {
		for _, m := range c.Months {
			if m.Accepted != nil {
				out[m.Month] = m
			}
		}
	}
	return out
}
func (s finalStore) verifyTarget(ctx context.Context, h Head, t TargetRevision, loaded map[string]ApprovalRevision) error {
	expected := basisMonths(t.Target)
	if len(expected) != len(t.ApprovalRefs) {
		return errors.New("Pin basis target tidak lengkap")
	}
	for month, m := range expected {
		rid := t.ApprovalRefs[month]
		if !validRef(rid) {
			return errors.New("Pin basis target tidak valid")
		}
		a, ok := loaded[month]
		if !ok || h.Refs[Approvals][month] != rid {
			var e error
			a, e = readFinalOne[ApprovalRevision](ctx, s, h.ID, Approvals, month, rid)
			if e != nil {
				return e
			}
		}
		v := a.Approval
		if v.Month != month || v.State != keuangan.CentralAccepted || v.Sequence != m.Sequence || v.Total != *m.Accepted || v.AcceptedAt != m.AcceptedAt {
			return errors.New("Basis target tidak cocok dengan revisi persetujuan")
		}
	}
	return nil
}
func (s finalStore) readHead(ctx context.Context, h Head) (finalSnapshot, error) {
	out := finalSnapshot{approvals: map[string]ApprovalRevision{}, targets: map[string]TargetRevision{}}
	if e := validateHead(h, h.ID); e != nil {
		return out, e
	}
	f := keuangan.Finance{ID: h.ID, Version: h.Version, Start: h.Start, Ruleset: h.Ruleset}
	var e error
	if f.Opening, e = readFinalOne[int64](ctx, s, h.ID, Opening, "opening", h.OpeningRef); e != nil {
		return out, e
	}
	if f.Categories, e = readFinalRevisions(ctx, s, h.ID, Categories, h.Refs[Categories], func(v keuangan.Category) string { return v.ID }); e != nil {
		return out, e
	}
	if f.Reports, e = readFinalRevisions(ctx, s, h.ID, Reports, h.Refs[Reports], reportKey); e != nil {
		return out, e
	}
	if f.Plans, e = readFinalRevisions(ctx, s, h.ID, Plans, h.Refs[Plans], planKey); e != nil {
		return out, e
	}
	if f.Closed, e = readFinalRevisions(ctx, s, h.ID, Closures, h.Refs[Closures], func(v string) string { return v }); e != nil {
		return out, e
	}
	if f.FacilityPeriods, e = readFinalOne[[]keuangan.WeekRange](ctx, s, h.ID, Facilities, "facility", h.Refs[Facilities]["facility"]); e != nil {
		return out, e
	}
	ar, e := readFinalRevisions(ctx, s, h.ID, Approvals, h.Refs[Approvals], func(v ApprovalRevision) string { return v.Approval.Month })
	if e != nil {
		return out, e
	}
	tr, e := readFinalRevisions(ctx, s, h.ID, Targets, h.Refs[Targets], func(v TargetRevision) string { return targetKey(v.Target) })
	if e != nil {
		return out, e
	}
	for _, a := range ar {
		f.Approvals = append(f.Approvals, a.Approval)
		out.approvals[a.Approval.Month] = a
	}
	for _, t := range tr {
		f.Targets = append(f.Targets, t.Target)
		out.targets[targetKey(t.Target)] = t
	}
	now := s.now()
	if e = validateFinalState(f, now); e != nil {
		return out, e
	}
	for _, a := range ar {
		if e = s.verifyApproval(ctx, h, f, a, now); e != nil {
			return out, e
		}
	}
	for _, t := range tr {
		if e = s.verifyTarget(ctx, h, t, out.approvals); e != nil {
			return out, e
		}
	}
	out.finance = f
	return out, nil
}

// Normalize order and nil/empty collections before comparing a caller's copy
// against a published head; no caller-supplied before-state is used for staging.
func normalizedFinance(f keuangan.Finance) keuangan.Finance {
	f = keuangan.Clone(f)
	f.Audit = nil
	if len(f.FacilityPeriods) == 0 {
		f.FacilityPeriods = nil
	}
	if len(f.Approvals) == 0 {
		f.Approvals = nil
	}
	if len(f.Targets) == 0 {
		f.Targets = nil
	}
	sort.Slice(f.Categories, func(i, j int) bool { return f.Categories[i].ID < f.Categories[j].ID })
	sort.Slice(f.Reports, func(i, j int) bool { return reportKey(f.Reports[i]) < reportKey(f.Reports[j]) })
	sort.Slice(f.Plans, func(i, j int) bool { return planKey(f.Plans[i]) < planKey(f.Plans[j]) })
	sort.Strings(f.Closed)
	sort.Slice(f.Approvals, func(i, j int) bool { return f.Approvals[i].Month < f.Approvals[j].Month })
	sort.Slice(f.Targets, func(i, j int) bool { return f.Targets[i].EndYear < f.Targets[j].EndYear })
	return f
}
func sameState(a, b keuangan.Finance) bool {
	return reflect.DeepEqual(normalizedFinance(a), normalizedFinance(b))
}

// Domain methods are the business-rule entry point. This storage guard checks
// keys, money, calendars and central invariants before publication; it is not
// an authorization substitute or a general-purpose importer.
// ValidateFinalFinance applies the same structural and monetary checks used by
// FinalStore before publication. API previews can therefore fail without writes
// for a state the repository would reject. It does not replace Commit/CAS or
// validation of persisted revision references.
func ValidateFinalFinance(f keuangan.Finance, now time.Time) error {
	return validateFinalState(f, now)
}

func validateFinalState(f keuangan.Finance, now time.Time) error {
	if !f.IsFinal() || strings.TrimSpace(f.ID) == "" || f.Version < 1 || f.Opening < 0 || f.Opening > keuangan.MaxMoney {
		return errors.New("State final tidak valid")
	}
	if _, e := keuangan.WeekOf(f.Start); e != nil {
		return e
	}
	validKind := func(k string) bool { return k == keuangan.Income || k == keuangan.Expense }
	if len(f.Categories) > 300 {
		return errors.New("Batas kategori final")
	}
	cats := map[string]keuangan.Category{}
	for _, c := range f.Categories {
		if !safeCategoryKey(c.ID) || c.Name == "" || !validKind(c.Kind) || cats[c.ID].ID != "" {
			return errors.New("Kategori final rusak/ganda")
		}
		cats[c.ID] = c
	}
	root, ok := cats[keuangan.FacilityRootID]
	if !ok || !root.Facility || root.Kind != keuangan.Income || root.ParentID != "" {
		return errors.New("Kategori fasilitas wajib valid")
	}
	for _, c := range f.Categories {
		if c.ParentID != "" {
			p, ok := cats[c.ParentID]
			if !ok || p.ParentID != "" || p.Kind != c.Kind || p.Facility != c.Facility || p.ID == c.ID {
				return errors.New("Hierarki kategori rusak")
			}
		}
		if c.Facility && c.ID != keuangan.FacilityRootID && c.ParentID != keuangan.FacilityRootID {
			return errors.New("Kategori fasilitas di luar induk")
		}
	}
	last := ""
	for i, p := range f.FacilityPeriods {
		if _, e := keuangan.WeekOf(p.From); e != nil || p.From < f.Start || i > 0 && (last == "" || p.From < last) {
			return errors.New("Interval fasilitas tidak valid")
		}
		if p.Until != "" {
			if _, e := keuangan.WeekOf(p.Until); e != nil || p.Until <= p.From {
				return errors.New("Akhir interval fasilitas tidak valid")
			}
		}
		last = p.Until
	}
	var grossAndBudgets int64 = f.Opening
	addMoney := func(rows []keuangan.Row) error {
		for _, r := range rows {
			if r.Amount < 0 || r.Amount > keuangan.MaxMoney || r.Amount > keuangan.MaxAnnualMoney-grossAndBudgets {
				return errors.New("Total nominal state melampaui batas integer aman")
			}
			grossAndBudgets += r.Amount
		}
		return nil
	}
	reportKeys := map[string]bool{}
	months := map[string]bool{}
	for _, r := range f.Reports {
		w, e := keuangan.WeekOf(r.Week)
		if e != nil || r.Week < f.Start || r.Week >= keuangan.Day(now) || !validKind(r.Kind) || reportKeys[reportKey(r)] {
			return errors.New("Kunci laporan tidak valid")
		}
		reportKeys[reportKey(r)] = true
		if e = addMoney(r.Rows); e != nil {
			return e
		}
		for _, row := range r.Rows {
			c, ok := cats[row.CategoryID]
			if !ok || c.Kind != r.Kind || c.Facility != row.Facility || c.ParentID != row.ParentID {
				return errors.New("Identitas kategori laporan tidak cocok")
			}
			if row.Facility && !f.FacilityActive(r.Week) {
				return errors.New("Fasilitas tidak aktif pada minggu laporan")
			}
		}
		if r.Kind == keuangan.Income {
			months[w.Month] = true
		} else {
			if e = validateExpenseRows(r.Rows); e != nil {
				return e
			}
		}
	}
	plans := map[string]bool{}
	for _, p := range f.Plans {
		if p.Kind != keuangan.Expense || len(keuangan.Weeks(p.Month)) == 0 || p.Month < f.Start[:7] || p.Month > keuangan.Day(now)[:7] || plans[planKey(p)] {
			return errors.New("Anggaran final tidak valid")
		}
		plans[planKey(p)] = true
		if e := addMoney(p.Rows); e != nil {
			return e
		}
		for _, row := range p.Rows {
			c, ok := cats[row.CategoryID]
			if !ok || c.Kind != p.Kind || c.Facility || c.ParentID != row.ParentID {
				return errors.New("Identitas kategori anggaran tidak cocok")
			}
		}
		if e := validateExpenseRows(p.Rows); e != nil {
			return e
		}
	}
	closed := map[string]bool{}
	for _, m := range f.Closed {
		if len(keuangan.Weeks(m)) == 0 || closed[m] || m < f.Start[:7] || m >= keuangan.Day(now)[:7] {
			return errors.New("Penutupan final tidak valid")
		}
		closed[m] = true
		for _, w := range keuangan.Weeks(m) {
			if w.ID >= f.Start && (!reportKeys[w.ID+"/"+keuangan.Income] || !reportKeys[w.ID+"/"+keuangan.Expense]) {
				return errors.New("Bulan tertutup tidak lengkap")
			}
		}
	}
	for _, a := range f.Approvals {
		months[a.Month] = true
	}
	for m := range months {
		if _, e := f.ReviewCentralMonth(m, now); e != nil {
			return fmt.Errorf("Review %s: %w", m, e)
		}
	}
	seen := map[int]bool{}
	for _, t := range f.Targets {
		if seen[t.EndYear] || t.Basis.EndYear != t.EndYear || t.Basis.Method != keuangan.GrowthMethod {
			return errors.New("Target final tidak valid")
		}
		seen[t.EndYear] = true
		if _, e := f.TargetProgress(t.EndYear, now); e != nil {
			return e
		}
	}
	return f.ValidateCash()
}
func safeCategoryKey(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
func validateExpenseRows(rows []keuangan.Row) error {
	if len(rows) == 0 || len(rows) > 300 {
		return errors.New("Baris pengeluaran tidak valid")
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if r.CategoryID == "" || seen[r.CategoryID] || r.Amount < 0 || r.Amount > keuangan.MaxMoney || r.Facility || r.Central != 0 || r.Local != 0 || (!r.Checked && r.Amount != 0) {
			return errors.New("Nominal pengeluaran/anggaran tidak valid")
		}
		seen[r.CategoryID] = true
	}
	return nil
}

// Verify a central mutation by replaying the domain action against the actual
// published before-state. Exactly one decision per CAS; local writes cannot
// silently remove or rewrite accepted snapshots or targets.
func validateTransition(before, next keuangan.Finance, change keuangan.Audit, now time.Time) error {
	if before.ID != next.ID || before.Version == int64(^uint64(0)>>1) || next.Version != before.Version+1 || next.Start != before.Start || next.Opening != before.Opening || next.Ruleset != before.Ruleset {
		return errors.New("Identitas/versi final tidak valid")
	}
	at, e := time.Parse(time.RFC3339Nano, change.At)
	if e != nil || at.After(now) || strings.TrimSpace(change.Actor) == "" || len(change.Actor) > 200 || strings.TrimSpace(change.Action) == "" || len(change.Action) > 100 || len(change.Reason) > 500 {
		return errors.New("Audit mutation final tidak valid")
	}
	oldA := map[string]keuangan.MonthlyApproval{}
	for _, a := range before.Approvals {
		oldA[a.Month] = a
	}
	oldT := map[int]keuangan.AnnualTarget{}
	for _, t := range before.Targets {
		oldT[t.EndYear] = t
	}
	expected := keuangan.Clone(before)
	changed := 0
	for _, a := range next.Approvals {
		old, ok := oldA[a.Month]
		delete(oldA, a.Month)
		if ok && reflect.DeepEqual(old, a) {
			continue
		}
		changed++
		switch a.State {
		case keuangan.CentralAccepted:
			if change.Action != FinalActionApprove || change.Actor != a.AcceptedBy || change.At != a.AcceptedAt {
				return errors.New("Audit persetujuan tidak cocok")
			}
			did, e := expected.ApproveCentralMonth(a.Month, before.Version, a.ReviewToken, change.Actor, at)
			if e != nil {
				return e
			}
			if !did {
				return errors.New("Retry tidak perlu commit")
			}
		case keuangan.CentralReopened:
			if !ok || change.Action != FinalActionReopen || change.Actor != a.ReopenedBy || change.At != a.ReopenedAt || strings.TrimSpace(change.Reason) != a.ReopenReason {
				return errors.New("Audit buka kembali tidak cocok")
			}
			if e := expected.ReopenCentralMonth(a.Month, before.Version, change.Actor, change.Reason, at); e != nil {
				return e
			}
		default:
			return errors.New("Status keputusan final tidak valid")
		}
	}
	for _, t := range next.Targets {
		old, ok := oldT[t.EndYear]
		delete(oldT, t.EndYear)
		if ok && reflect.DeepEqual(old, t) {
			continue
		}
		changed++
		if change.Action != FinalActionTarget || change.Actor != t.SetBy || change.At != t.SetAt || strings.TrimSpace(change.Reason) != t.Reason {
			return errors.New("Audit target tidak cocok")
		}
		if e := expected.SetAnnualTarget(t.EndYear, t.Amount, before.Version, change.Actor, change.Reason, at); e != nil {
			return e
		}
	}
	if len(oldA) > 0 || len(oldT) > 0 || changed > 1 {
		return errors.New("Keputusan tidak boleh dihapus atau digabung dalam satu commit")
	}
	central := change.Action == FinalActionApprove || change.Action == FinalActionReopen || change.Action == FinalActionTarget
	if changed == 1 {
		expected.Version = next.Version
		if !sameState(expected, next) {
			return errors.New("State keputusan berbeda dari hasil domain")
		}
	} else if central {
		return errors.New("Keputusan tidak berubah; jangan commit ulang")
	}
	return validateFinalState(next, now)
}

func (s finalStore) build(ctx context.Context, h Head, before finalSnapshot, next keuangan.Finance) (Head, error) {
	n := Head{ID: next.ID, Version: next.Version, Start: next.Start, Ruleset: next.Ruleset, SchemaVersion: FinalSchema, OpeningRef: h.OpeningRef, LastAudit: h.LastAudit, Refs: map[string]map[string]string{}}
	var e error
	if n.OpeningRef == "" {
		rid, e := s.newID()
		if e != nil {
			return n, e
		}
		if !validRef(rid) {
			return n, errors.New("ID opening tidak valid")
		}
		if e = s.io.insert(ctx, Opening, []any{Revision[int64]{rid, next.ID, "opening", next.Opening}}); e != nil {
			return n, e
		}
		n.OpeningRef = rid
	}
	f := before.finance
	if n.Refs[Categories], e = stageFinal(ctx, s, next.ID, Categories, h.Refs[Categories], f.Categories, next.Categories, func(v keuangan.Category) string { return v.ID }); e != nil {
		return n, e
	}
	if n.Refs[Reports], e = stageFinal(ctx, s, next.ID, Reports, h.Refs[Reports], f.Reports, next.Reports, reportKey); e != nil {
		return n, e
	}
	if n.Refs[Plans], e = stageFinal(ctx, s, next.ID, Plans, h.Refs[Plans], f.Plans, next.Plans, planKey); e != nil {
		return n, e
	}
	if n.Refs[Closures], e = stageFinal(ctx, s, next.ID, Closures, h.Refs[Closures], f.Closed, next.Closed, func(v string) string { return v }); e != nil {
		return n, e
	}
	if n.Refs[Facilities], e = stageFinal(ctx, s, next.ID, Facilities, h.Refs[Facilities], [][]keuangan.WeekRange{f.FacilityPeriods}, [][]keuangan.WeekRange{next.FacilityPeriods}, func([]keuangan.WeekRange) string { return "facility" }); e != nil {
		return n, e
	}
	oldA := []ApprovalRevision{}
	newA := []ApprovalRevision{}
	for _, a := range before.approvals {
		oldA = append(oldA, a)
	}
	for _, a := range next.Approvals {
		prior, ok := before.approvals[a.Month]
		p := ApprovalRevision{Approval: a, ReportRefs: map[string]string{}}
		if ok && (reflect.DeepEqual(a, prior.Approval) || a.State == keuangan.CentralReopened) {
			p.ReportRefs = prior.ReportRefs
		} else {
			for _, w := range a.Weeks {
				k := w.Week + "/" + keuangan.Income
				rid := n.Refs[Reports][k]
				if rid == "" {
					return n, errors.New("Revisi laporan untuk persetujuan tidak ditemukan")
				}
				p.ReportRefs[k] = rid
			}
		}
		if a.State == keuangan.CentralAccepted {
			for k, rid := range p.ReportRefs {
				if n.Refs[Reports][k] != rid {
					return n, errors.New("Revisi pemasukan diterima tidak boleh berubah")
				}
			}
		}
		newA = append(newA, p)
	}
	if n.Refs[Approvals], e = stageFinal(ctx, s, next.ID, Approvals, h.Refs[Approvals], oldA, newA, func(v ApprovalRevision) string { return v.Approval.Month }); e != nil {
		return n, e
	}
	oldT := []TargetRevision{}
	newT := []TargetRevision{}
	for _, t := range before.targets {
		oldT = append(oldT, t)
	}
	for _, t := range next.Targets {
		prior, ok := before.targets[targetKey(t)]
		p := TargetRevision{Target: t, ApprovalRefs: map[string]string{}}
		if ok && reflect.DeepEqual(t, prior.Target) {
			p.ApprovalRefs = prior.ApprovalRefs
		} else {
			for m := range basisMonths(t) {
				rid := n.Refs[Approvals][m]
				if rid == "" {
					return n, errors.New("Revisi persetujuan basis target tidak ditemukan")
				}
				p.ApprovalRefs[m] = rid
			}
		}
		newT = append(newT, p)
	}
	if n.Refs[Targets], e = stageFinal(ctx, s, next.ID, Targets, h.Refs[Targets], oldT, newT, func(v TargetRevision) string { return targetKey(v.Target) }); e != nil {
		return n, e
	}
	return n, nil
}
func (s finalStore) Read(ctx context.Context, hid string) (keuangan.Finance, error) {
	h, e := s.head(ctx, hid)
	if e != nil {
		return keuangan.Finance{}, e
	}
	p, e := s.readHead(ctx, h)
	return p.finance, e
}
func (s finalStore) Create(ctx context.Context, f keuangan.Finance) error {
	if f.Version != 1 || len(f.Approvals) != 0 || len(f.Targets) != 0 || len(f.Audit) != 0 || len(f.Reports) != 0 || len(f.Plans) != 0 || len(f.Closed) != 0 {
		return errors.New("Create final hanya aggregate awal tanpa histori; gunakan commit tervalidasi")
	}
	f = normalizedFinance(f)
	if e := validateFinalState(f, s.now()); e != nil {
		return e
	}
	h, e := s.build(ctx, Head{}, finalSnapshot{}, f)
	if e != nil {
		return e
	}
	if e = validateHead(h, f.ID); e != nil {
		return e
	}
	if staged, e := s.readHead(ctx, h); e != nil {
		return e
	} else if !sameState(staged.finance, f) {
		return errors.New("Round-trip state awal tidak cocok")
	}
	return s.io.insert(ctx, Heads, []any{h})
}
func (s finalStore) Commit(ctx context.Context, before, next keuangan.Finance, change keuangan.Audit) error {
	h, e := s.head(ctx, before.ID)
	if e != nil {
		return e
	}
	if h.Version != before.Version {
		return ErrConflict
	}
	p, e := s.readHead(ctx, h)
	if e != nil {
		return e
	}
	if !sameState(p.finance, before) {
		return ErrConflict
	}
	next = normalizedFinance(next)
	if e = validateTransition(p.finance, next, change, s.now()); e != nil {
		return e
	}
	n, e := s.build(ctx, h, p, next)
	if e != nil {
		return e
	}
	aid, e := s.newID()
	if e != nil {
		return e
	}
	n.LastAudit = aid
	if e = validateHead(n, n.ID); e != nil {
		return e
	}
	// Read staged data before publication. This checks serialization and all
	// pinned refs; a failed verification leaves the previous head intact.
	if staged, e := s.readHead(ctx, n); e != nil {
		return e
	} else if !sameState(staged.finance, next) {
		return errors.New("Round-trip state final tidak cocok")
	}
	if e = s.io.insert(ctx, Audit, []any{AuditRecord{ID: aid, HuriaID: h.ID, Previous: h.LastAudit, Version: n.Version, Change: change, Before: h}}); e != nil {
		return e
	}
	return s.io.publish(ctx, h, n)
}
func (s finalStore) auditStep(ctx context.Context, h Head) (AuditRecord, error) {
	var r AuditRecord
	e := s.io.one(ctx, Audit, h.LastAudit, h.ID, &r)
	if e != nil {
		return r, e
	}
	if r.ID != h.LastAudit || r.HuriaID != h.ID || r.Version != h.Version || r.Before.ID != h.ID || r.Before.Version != h.Version-1 || r.Previous != r.Before.LastAudit {
		return r, errors.New("Rantai audit final tidak cocok")
	}
	return r, validateHead(r.Before, h.ID)
}
func (s finalStore) History(ctx context.Context, hid string, limit int) ([]AuditRecord, error) {
	if limit < 1 || limit > 1000 {
		return nil, errors.New("Limit audit harus 1-1000")
	}
	h, e := s.head(ctx, hid)
	if e != nil {
		return nil, e
	}
	out := []AuditRecord{}
	for h.Version > 1 && len(out) < limit {
		r, e := s.auditStep(ctx, h)
		if e != nil {
			return nil, e
		}
		out = append(out, r)
		h = r.Before
	}
	return out, nil
}
func (s finalStore) ReadVersion(ctx context.Context, hid string, version int64) (keuangan.Finance, error) {
	h, e := s.head(ctx, hid)
	if e != nil {
		return keuangan.Finance{}, e
	}
	if version < 1 || version > h.Version {
		return keuangan.Finance{}, errors.New("Versi tidak tersedia")
	}
	for h.Version > version {
		r, e := s.auditStep(ctx, h)
		if e != nil {
			return keuangan.Finance{}, e
		}
		h = r.Before
	}
	p, e := s.readHead(ctx, h)
	return p.finance, e
}
