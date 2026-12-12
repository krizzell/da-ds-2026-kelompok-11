// Package keuanganstore stores immutable revisions in separate collections.
// A single compare-and-swap of the head publishes the complete logical change.
// This avoids multi-document transaction requirements on standalone MongoDB.
package keuanganstore

import (
	"HKBP/internal/domain/keuangan"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"sort"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Store struct{ DB *mongo.Database }

func id() (string, error) {
	b := make([]byte, 16)
	_, e := rand.Read(b)
	return hex.EncodeToString(b), e
}
func (s Store) head(ctx context.Context, hid string) (Head, error) {
	if err := s.checkLegacyDB(); err != nil {
		return Head{}, err
	}
	var h Head
	e := s.DB.Collection(Heads).FindOne(ctx, bson.M{"_id": hid}).Decode(&h)
	if e == nil && (h.SchemaVersion != "" || h.Ruleset != "") {
		return Head{}, errors.New("Head final tidak boleh dibaca melalui store legacy")
	}
	return h, e
}
func load[T any](ctx context.Context, s Store, h Head, col string) ([]T, error) {
	refs := h.Refs[col]
	result := make([]T, 0, len(refs))
	if len(refs) == 0 {
		return result, nil
	}
	ids := make([]string, 0, len(refs))
	for _, v := range refs {
		ids = append(ids, v)
	}
	cur, e := s.DB.Collection(col).Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "huriaId": h.ID})
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	var rows []Revision[T]
	if e = cur.All(ctx, &rows); e != nil {
		return nil, e
	}
	if len(rows) != len(refs) {
		return nil, fmt.Errorf("Revisi %s tidak lengkap", col)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Key < rows[j].Key })
	for _, r := range rows {
		if refs[r.Key] != r.ID {
			return nil, fmt.Errorf("Referensi %s tidak cocok", col)
		}
		result = append(result, r.Value)
	}
	return result, nil
}
func (s Store) Read(ctx context.Context, hid string) (keuangan.Finance, error) {
	h, e := s.head(ctx, hid)
	if e != nil {
		return keuangan.Finance{}, e
	}
	return s.readHead(ctx, h)
}
func (s Store) readHead(ctx context.Context, h Head) (f keuangan.Finance, e error) {
	f.ID, f.Version, f.Start = h.ID, h.Version, h.Start
	var opening Revision[int64]
	if e = s.DB.Collection(Opening).FindOne(ctx, bson.M{"_id": h.OpeningRef, "huriaId": h.ID}).Decode(&opening); e != nil {
		return
	}
	f.Opening = opening.Value
	if f.Categories, e = load[keuangan.Category](ctx, s, h, Categories); e != nil {
		return
	}
	if f.Reports, e = load[keuangan.Report](ctx, s, h, Reports); e != nil {
		return
	}
	if f.Plans, e = load[keuangan.Plan](ctx, s, h, Plans); e != nil {
		return
	}
	f.Closed, e = load[string](ctx, s, h, Closures)
	if e == nil && hasFinalState(f) {
		return keuangan.Finance{}, errors.New("State final tidak boleh dibaca melalui store legacy")
	}
	return
}

// stage writes only changed entities. Existing revision documents are never edited.
func stage[T any](ctx context.Context, s Store, hid, col string, prior map[string]string, old, next []T, key func(T) string) (map[string]string, error) {
	before := map[string]T{}
	for _, v := range old {
		before[key(v)] = v
	}
	refs := map[string]string{}
	docs := []any{}
	for _, v := range next {
		k := key(v)
		if _, exists := refs[k]; exists {
			return nil, fmt.Errorf("Kunci ganda %s/%s", col, k)
		}
		if previous, ok := before[k]; ok && prior[k] != "" && reflect.DeepEqual(previous, v) {
			refs[k] = prior[k]
			continue
		}
		rid, e := id()
		if e != nil {
			return nil, e
		}
		refs[k] = rid
		docs = append(docs, Revision[T]{rid, hid, k, v})
	}
	if len(docs) > 0 {
		if _, e := s.DB.Collection(col).InsertMany(ctx, docs); e != nil {
			return nil, e
		}
	}
	return refs, nil
}
func (s Store) build(ctx context.Context, h Head, before, next keuangan.Finance) (Head, error) {
	n := Head{ID: next.ID, Version: next.Version, Start: next.Start, OpeningRef: h.OpeningRef, LastAudit: h.LastAudit, Refs: map[string]map[string]string{}}
	var e error
	if n.OpeningRef == "" {
		rid, e := id()
		if e != nil {
			return n, e
		}
		if _, e = s.DB.Collection(Opening).InsertOne(ctx, Revision[int64]{rid, next.ID, "opening", next.Opening}); e != nil {
			return n, e
		}
		n.OpeningRef = rid
	}
	if n.Refs[Categories], e = stage(ctx, s, next.ID, Categories, h.Refs[Categories], before.Categories, next.Categories, func(v keuangan.Category) string { return v.ID }); e != nil {
		return n, e
	}
	if n.Refs[Reports], e = stage(ctx, s, next.ID, Reports, h.Refs[Reports], before.Reports, next.Reports, func(v keuangan.Report) string { return v.Week + "/" + v.Kind }); e != nil {
		return n, e
	}
	if n.Refs[Plans], e = stage(ctx, s, next.ID, Plans, h.Refs[Plans], before.Plans, next.Plans, func(v keuangan.Plan) string { return v.Month + "/" + v.Kind }); e != nil {
		return n, e
	}
	if n.Refs[Closures], e = stage(ctx, s, next.ID, Closures, h.Refs[Closures], before.Closed, next.Closed, func(v string) string { return v }); e != nil {
		return n, e
	}
	raw, e := bson.Marshal(n)
	if e != nil {
		return n, e
	}
	if len(raw) > 8*1024*1024 {
		return n, errors.New("Indeks histori mencapai batas; perlu pengarsipan")
	}
	return n, nil
}
func (s Store) Create(ctx context.Context, f keuangan.Finance) error {
	if hasFinalState(f) {
		return errors.New("Ruleset final belum dapat dipersist oleh store lama; gunakan paket S1A-2")
	}
	if err := s.checkLegacyDB(); err != nil {
		return err
	}
	h, e := s.build(ctx, Head{}, keuangan.Finance{}, f)
	if e != nil {
		return e
	}
	_, e = s.DB.Collection(Heads).InsertOne(ctx, h)
	return e
}
func (s Store) Commit(ctx context.Context, before, next keuangan.Finance, change keuangan.Audit) error {
	if hasFinalState(before) || hasFinalState(next) {
		return errors.New("Ruleset final belum dapat dipersist oleh store lama; gunakan paket S1A-2")
	}
	if before.ID != next.ID || next.Version != before.Version+1 || next.Opening != before.Opening || next.Start != before.Start {
		return errors.New("Identitas/versi perubahan tidak valid")
	}
	h, e := s.head(ctx, before.ID)
	if e != nil {
		return e
	}
	if h.Version != before.Version {
		return ErrConflict
	}
	n, e := s.build(ctx, h, before, next)
	if e != nil {
		return e
	}
	aid, e := id()
	if e != nil {
		return e
	}
	n.LastAudit = aid
	if _, e = s.DB.Collection(Audit).InsertOne(ctx, AuditRecord{aid, h.ID, h.LastAudit, n.Version, change, h}); e != nil {
		return e
	}
	// No reader observes staged revisions until the head CAS succeeds. On failure
	// they remain unreachable; never purge automatically while readers may exist.
	res, e := s.DB.Collection(Heads).ReplaceOne(ctx, bson.M{"_id": h.ID, "version": h.Version}, n)
	if e != nil {
		return e
	}
	if res.MatchedCount != 1 {
		return ErrConflict
	}
	return nil
}
func (s Store) History(ctx context.Context, hid string, limit int) ([]AuditRecord, error) {
	h, e := s.head(ctx, hid)
	if e != nil {
		return nil, e
	}
	out := []AuditRecord{}
	next := h.LastAudit
	for next != "" && len(out) < limit {
		var r AuditRecord
		if e = s.DB.Collection(Audit).FindOne(ctx, bson.M{"_id": next, "huriaId": hid}).Decode(&r); e != nil {
			return nil, e
		}
		out = append(out, r)
		next = r.Previous
	}
	return out, nil
}
func (s Store) EnsureIndexes(ctx context.Context) error {
	if err := s.checkLegacyDB(); err != nil {
		return err
	}
	for _, col := range []string{Categories, Reports, Plans, Closures, Opening, Audit} {
		if _, e := s.DB.Collection(col).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "huriaId", Value: 1}, {Key: "key", Value: 1}}, Options: options.Index()}); e != nil {
			return e
		}
	}
	return nil
}

func (s Store) checkLegacyDB() error {
	if s.DB == nil {
		return errors.New("Database legacy belum dikonfigurasi")
	}
	if isFinalDBName(s.DB.Name()) {
		return errors.New("Database final tidak boleh diakses melalui store legacy")
	}
	return nil
}

// A missing ruleset marker must not turn a final aggregate into a legacy one.
func hasFinalState(f keuangan.Finance) bool {
	if f.Ruleset != "" || len(f.FacilityPeriods) != 0 || len(f.Approvals) != 0 || len(f.Targets) != 0 {
		return true
	}
	for _, c := range f.Categories {
		if c.ParentID != "" || c.Facility || len(c.PastPeriods) > 0 {
			return true
		}
	}
	for _, r := range f.Reports {
		for _, v := range r.Rows {
			if v.ParentID != "" || v.ParentName != "" || v.Facility {
				return true
			}
		}
	}
	for _, p := range f.Plans {
		for _, v := range p.Rows {
			if v.ParentID != "" || v.ParentName != "" || v.Facility {
				return true
			}
		}
	}
	return false
}
