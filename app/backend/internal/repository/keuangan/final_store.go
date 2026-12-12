package keuanganstore

import (
	"HKBP/internal/domain/keuangan"
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

// FinalStore is opt-in. The existing HTTP router and seeder continue to use
// Store until the separately tested final initializer/API cutover. Construction
// does not create a database or collections.
type FinalStore struct{ DB *mongo.Database }

func (s FinalStore) engine() (finalStore, error) {
	if s.DB == nil || !isFinalDBName(s.DB.Name()) {
		return finalStore{}, errors.New("FinalStore hanya untuk database final yang eksplisit")
	}
	return finalStore{io: mongoRevisionIO{s.DB}, newID: id, now: time.Now}, nil
}
func (s FinalStore) Read(ctx context.Context, hid string) (keuangan.Finance, error) {
	e, err := s.engine()
	if err != nil {
		return keuangan.Finance{}, err
	}
	return e.Read(ctx, hid)
}
func (s FinalStore) Create(ctx context.Context, f keuangan.Finance) error {
	e, err := s.engine()
	if err != nil {
		return err
	}
	return e.Create(ctx, f)
}
func (s FinalStore) Commit(ctx context.Context, before, next keuangan.Finance, change keuangan.Audit) error {
	e, err := s.engine()
	if err != nil {
		return err
	}
	return e.Commit(ctx, before, next, change)
}
func (s FinalStore) History(ctx context.Context, hid string, limit int) ([]AuditRecord, error) {
	e, err := s.engine()
	if err != nil {
		return nil, err
	}
	return e.History(ctx, hid, limit)
}
func (s FinalStore) ReadVersion(ctx context.Context, hid string, version int64) (keuangan.Finance, error) {
	e, err := s.engine()
	if err != nil {
		return keuangan.Finance{}, err
	}
	return e.ReadVersion(ctx, hid, version)
}

// Immutable revision IDs and the head _id are unique by MongoDB's built-in
// _id index. Logical keys deliberately are NOT unique across revisions.
// Initializer must call this explicitly only in the new DB. No collection
// deletion or automatic migration is performed here.
func (s FinalStore) EnsureIndexes(ctx context.Context) error {
	if _, e := s.engine(); e != nil {
		return e
	}
	io := mongoRevisionIO{s.DB}
	for _, col := range append(finalCollections(), Opening, Audit) {
		keys := bson.D{{Key: "huriaId", Value: 1}, {Key: "key", Value: 1}}
		if col == Audit {
			keys = bson.D{{Key: "huriaId", Value: 1}, {Key: "version", Value: 1}}
		}
		if _, e := io.collection(col).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: keys, Options: options.Index()}); e != nil {
			return fmt.Errorf("Index %s: %w", col, e)
		}
	}
	return nil
}

type mongoRevisionIO struct{ db *mongo.Database }

func (m mongoRevisionIO) collection(col string) *mongo.Collection {
	// Staged revisions must be acknowledged before a head is published. Primary
	// reads prevent a lagging secondary from observing an incomplete snapshot.
	return m.db.Collection(col, options.Collection().SetWriteConcern(writeconcern.Majority()).SetReadPreference(readpref.Primary()))
}
func (m mongoRevisionIO) one(ctx context.Context, col, id, hid string, out any) error {
	filter := bson.M{"_id": id}
	if hid != "" {
		filter["huriaId"] = hid
	}
	return m.collection(col).FindOne(ctx, filter).Decode(out)
}
func (m mongoRevisionIO) many(ctx context.Context, col, hid string, ids []string, out any) error {
	cur, e := m.collection(col).Find(ctx, bson.M{"_id": bson.M{"$in": ids}, "huriaId": hid})
	if e != nil {
		return e
	}
	defer cur.Close(ctx)
	return cur.All(ctx, out)
}
func (m mongoRevisionIO) insert(ctx context.Context, col string, docs []any) error {
	if len(docs) == 0 {
		return nil
	}
	// MongoDB has a hard BSON document limit. Keep head and audit safely below
	// it. Never overwrite a revision on duplicate-key or ambiguous write errors.
	for _, d := range docs {
		raw, e := bson.Marshal(d)
		if e != nil {
			return e
		}
		limit := 12 * 1024 * 1024
		if col == Heads {
			limit = finalHeadBudget
		}
		if len(raw) > limit {
			return fmt.Errorf("Dokumen %s melampaui batas aman", col)
		}
	}
	if len(docs) == 1 {
		_, e := m.collection(col).InsertOne(ctx, docs[0])
		return e
	}
	_, e := m.collection(col).InsertMany(ctx, docs)
	return e
}
func (m mongoRevisionIO) publish(ctx context.Context, old, next Head) error {
	raw, e := bson.Marshal(next)
	if e != nil {
		return e
	}
	if len(raw) > finalHeadBudget {
		return errors.New("Indeks histori final mencapai batas; perlu pengarsipan")
	}
	// Include the previous audit reference and schema marker, not just version.
	filter := bson.M{"_id": old.ID, "version": old.Version, "ruleset": old.Ruleset, "schemaVersion": old.SchemaVersion}
	if old.LastAudit == "" {
		filter["lastAudit"] = bson.M{"$exists": false}
	} else {
		filter["lastAudit"] = old.LastAudit
	}
	res, e := m.collection(Heads).ReplaceOne(ctx, filter, next)
	if e != nil {
		return e
	}
	if res.MatchedCount != 1 {
		return ErrConflict
	}
	return nil
}

func (s FinalStore) HistoryPage(ctx context.Context, hid string, expected, before int64, limit int) (FinalHistoryPage, error) {
	e, err := s.engine()
	if err != nil {
		return FinalHistoryPage{}, err
	}
	return e.HistoryPage(ctx, hid, expected, before, limit)
}
func (s FinalStore) HistoryVersion(ctx context.Context, hid string, expected, version int64) (keuangan.Finance, int64, error) {
	e, err := s.engine()
	if err != nil {
		return keuangan.Finance{}, 0, err
	}
	return e.HistoryVersion(ctx, hid, expected, version)
}
