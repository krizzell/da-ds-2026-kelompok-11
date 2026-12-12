package keuanganhttp

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
	"golang.org/x/crypto/bcrypt"
)

type mongoFinalAPI struct {
	db        *mongo.Database
	dummyHash []byte
}

func finalAPIDBAllowed(db *mongo.Database) bool {
	if db == nil {
		return false
	}
	if store.IsProjectDatabase(db.Name()) {
		return true
	}
	const prefix = "hkbp_keuangan_final_test_"
	suffix := strings.TrimPrefix(db.Name(), prefix)
	if suffix == db.Name() || len(suffix) != 32 {
		return false
	}
	_, e := hex.DecodeString(suffix)
	return e == nil
}

// NewFinalServer never opens the legacy DB or seeds anything. The random dummy
// hash is used only to avoid a cheap account-existence timing distinction.
func NewFinalServer(db *mongo.Database) (FinalServer, error) {
	if !finalAPIDBAllowed(db) {
		return FinalServer{}, errors.New("Runtime final hanya untuk namespace final eksplisit")
	}
	t, e := finalToken()
	if e != nil {
		return FinalServer{}, e
	}
	dummy, e := bcrypt.GenerateFromPassword([]byte(t), bcrypt.DefaultCost)
	if e != nil {
		return FinalServer{}, e
	}
	return FinalServer{data: mongoFinalAPI{db: db, dummyHash: dummy}, now: time.Now, database: db.Name(), schema: store.FinalSchema, gate: &sync.RWMutex{}}, nil
}
func (s mongoFinalAPI) col(name string) *mongo.Collection {
	return s.db.Collection(name, options.Collection().SetWriteConcern(writeconcern.Majority()).SetReadPreference(readpref.Primary()))
}
func finalMongoError(e error) error {
	if errors.Is(e, mongo.ErrNoDocuments) {
		return errFinalNotFound
	}
	return e
}
func (s mongoFinalAPI) seedMarker(ctx context.Context) error {
	var m seeder.FinalSeedMetadata
	e := s.col("metadata").FindOne(ctx, bson.M{"_id": seeder.FinalSeedID}).Decode(&m)
	if e != nil {
		return e
	}
	if (m.Contract != seeder.FinalSeedContract && m.Contract != finalOrgContract) || m.Schema != store.FinalSchema || m.Ruleset != keuangan.FinalRuleset || m.SeedState != seeder.SeedReady || m.ReadyAt.IsZero() || m.Start != seeder.FinalStart || strings.TrimSpace(m.Source) == "" || len(m.MasterSHA) != 64 {
		return errors.New("Metadata final belum siap")
	}
	if _, e = hex.DecodeString(m.MasterSHA); e != nil {
		return errors.New("Fingerprint master tidak valid")
	}
	if store.IsProjectDatabase(s.db.Name()) && m.MasterSHA != seeder.FinalVerifiedMasterSHA {
		return errors.New("Fingerprint master awal tidak sesuai")
	}
	return nil
}
func (s mongoFinalAPI) credential(ctx context.Context, email string) (finalCredential, error) {
	var c finalCredential
	e := s.col("users").FindOne(ctx, bson.M{"_id": email}).Decode(&c)
	return c, finalMongoError(e)
}
func (s mongoFinalAPI) passwordOK(hash, pass string) bool {
	if _, e := bcrypt.Cost([]byte(hash)); e != nil {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(pass))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}
func (s mongoFinalAPI) node(ctx context.Context, col, id string) (finalDirectoryNode, error) {
	var n finalDirectoryNode
	e := s.col(col).FindOne(ctx, bson.M{"_id": id, "managed": true}).Decode(&n)
	if e != nil {
		return n, finalMongoError(e)
	}
	if n.ID != id || !n.Managed || strings.TrimSpace(n.Name) == "" {
		return n, errFinalScope
	}
	return n, nil
}
func (s mongoFinalAPI) center(ctx context.Context) error {
	n, e := s.node(ctx, "pusat", "P-HKBP")
	if e != nil {
		return e
	}
	if n.Parent != "" {
		return errFinalScope
	}
	return nil
}
func (s mongoFinalAPI) scope(ctx context.Context, u FinalIdentity) (FinalIdentity, error) {
	if !finalValidIdentity(u) {
		return FinalIdentity{}, errFinalScope
	}
	if e := s.center(ctx); e != nil {
		return FinalIdentity{}, e
	}
	if u.Role == finalRolePusat {
		// Center profile cannot accidentally return a local church scope.
		u.HuriaName = ""
		u.ResortName = ""
		u.DistrictName = ""
		return u, nil
	}
	h, e := s.node(ctx, "huria", u.HuriaID)
	if e != nil {
		return FinalIdentity{}, e
	}
	r, e := s.node(ctx, "resort", h.Parent)
	if e != nil {
		return FinalIdentity{}, e
	}
	d, e := s.node(ctx, "distrik", r.Parent)
	if e != nil {
		return FinalIdentity{}, e
	}
	if d.Parent != "P-HKBP" {
		return FinalIdentity{}, errFinalScope
	}
	// Display names always reflect canonical organization data, not old snapshots.
	u.HuriaName = h.Name
	u.ResortName = r.Name
	u.DistrictName = d.Name
	return u, nil
}
func (s mongoFinalAPI) putSession(ctx context.Context, v finalSession) error {
	_, e := s.col("sessions").InsertOne(ctx, v)
	return e
}
func (s mongoFinalAPI) session(ctx context.Context, id string, now time.Time) (finalSession, error) {
	var v finalSession
	e := s.col("sessions").FindOne(ctx, bson.M{"_id": id, "expires": bson.M{"$gt": now}}).Decode(&v)
	return v, finalMongoError(e)
}
func (s mongoFinalAPI) removeSession(ctx context.Context, id string) error {
	_, e := s.col("sessions").DeleteOne(ctx, bson.M{"_id": id})
	return e
}
func (s mongoFinalAPI) nodes(ctx context.Context, col string, managed bool) ([]finalDirectoryNode, error) {
	q := bson.M{}
	if managed {
		q["managed"] = true
	}
	cur, e := s.col(col).Find(ctx, q, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	rows := []finalDirectoryNode{}
	if e = cur.All(ctx, &rows); e != nil {
		return nil, e
	}
	return rows, nil
}
func (s mongoFinalAPI) directory(ctx context.Context, managed bool) (finalDirectory, error) {
	d := finalDirectory{Source: "Master organisasi HKBP; ID internal", Scope: "full"}
	if managed {
		d.Scope = "managed"
	}
	if e := s.center(ctx); e != nil {
		return d, e
	}
	var e error
	if d.Districts, e = s.nodes(ctx, "distrik", managed); e != nil {
		return d, e
	}
	if d.Resorts, e = s.nodes(ctx, "resort", managed); e != nil {
		return d, e
	}
	if d.Huria, e = s.nodes(ctx, "huria", managed); e != nil {
		return d, e
	}
	return d, finalValidateDirectory(d, managed)
}

// Runtime startup is distinct from the empty-skeleton checker: valid reports,
// sessions, and new managed nodes do not invalidate readiness. Startup validates
// full directory, the one-to-one managed Huria/account/head relationship, and
// active aggregate integrity. No seed counts or empty-report restriction.
func (s mongoFinalAPI) startup(ctx context.Context) error {
	if e := s.seedMarker(ctx); e != nil {
		return e
	}
	if e := s.resumeOrg(ctx); e != nil {
		return e
	}
	d, e := s.directory(ctx, false)
	if e != nil {
		return e
	}
	managed := map[string]bool{}
	for _, h := range d.Huria {
		if h.Managed {
			managed[h.ID] = true
		}
	}
	cur, e := s.col("users").Find(ctx, bson.M{})
	if e != nil {
		return e
	}
	defer cur.Close(ctx)
	accounts := map[string]bool{}
	centerCount := 0
	for cur.Next(ctx) {
		var c finalCredential
		if e = cur.Decode(&c); e != nil {
			return e
		}
		if !finalValidIdentity(c.FinalIdentity) || c.AuthVersion < 0 || c.AuthVersion > keuangan.MaxAnnualMoney {
			return errors.New("Akun final tidak valid")
		}
		if _, e = bcrypt.Cost([]byte(c.PasswordHash)); e != nil {
			return errors.New("Hash akun final tidak valid")
		}
		if _, e = s.scope(ctx, c.FinalIdentity); e != nil {
			return errors.New("Relasi akun final tidak valid")
		}
		if c.Role == finalRolePusat {
			if !c.Disabled {
				centerCount++
			}
			continue
		}
		if !managed[c.HuriaID] || accounts[c.HuriaID] {
			return errors.New("Keanggotaan Huria dan akun tidak konsisten")
		}
		accounts[c.HuriaID] = true
	}
	if e = cur.Err(); e != nil {
		return e
	}
	if centerCount != 1 || len(accounts) != len(managed) {
		return errors.New("Akun Pusat atau Huria terkelola tidak lengkap")
	}
	heads, e := s.col(store.Heads).Find(ctx, bson.M{}, options.Find().SetProjection(bson.M{"_id": 1}))
	if e != nil {
		return e
	}
	defer heads.Close(ctx)
	found := map[string]bool{}
	for heads.Next(ctx) {
		var h struct {
			ID string `bson:"_id"`
		}
		if e = heads.Decode(&h); e != nil {
			return e
		}
		if !managed[h.ID] || found[h.ID] {
			return errors.New("Head keuangan tanpa keanggotaan Huria yang valid")
		}
		found[h.ID] = true
		if _, e = (store.FinalStore{DB: s.db}).Read(ctx, h.ID); e != nil {
			return errors.New("Aggregate keuangan final tidak valid")
		}
	}
	if e = heads.Err(); e != nil {
		return e
	}
	if len(found) != len(managed) {
		return errors.New("Head Huria terkelola belum lengkap")
	}
	return nil
}

// HTTP service supplies only the authenticated Huria ID or a Pusat-selected
// managed Huria ID after checking the current managed directory.
func (s mongoFinalAPI) finance(ctx context.Context, hid string) (keuangan.Finance, error) {
	return (store.FinalStore{DB: s.db}).Read(ctx, hid)
}
func (s mongoFinalAPI) commitFinance(ctx context.Context, before, next keuangan.Finance, change keuangan.Audit) error {
	return (store.FinalStore{DB: s.db}).Commit(ctx, before, next, change)
}

func (s mongoFinalAPI) historyPage(ctx context.Context, hid string, expected, before int64, limit int) (store.FinalHistoryPage, error) {
	return (store.FinalStore{DB: s.db}).HistoryPage(ctx, hid, expected, before, limit)
}
func (s mongoFinalAPI) historyVersion(ctx context.Context, hid string, expected, version int64) (keuangan.Finance, int64, error) {
	return (store.FinalStore{DB: s.db}).HistoryVersion(ctx, hid, expected, version)
}
