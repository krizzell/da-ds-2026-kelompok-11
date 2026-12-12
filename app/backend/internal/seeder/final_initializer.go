package seeder

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
	"golang.org/x/crypto/bcrypt"
)

type FinalSeedMetadata struct {
	ID        string        `bson:"_id"`
	Contract  string        `bson:"contract"`
	Schema    string        `bson:"schema"`
	Ruleset   string        `bson:"ruleset"`
	SeedState string        `bson:"seedState"`
	Source    string        `bson:"source"`
	MasterSHA string        `bson:"masterSHA256"`
	Openings  FinalOpenings `bson:"openings"`
	Start     string        `bson:"start"`
	Finance   string        `bson:"finance"`
	SeededAt  time.Time     `bson:"seededAt"`
	ReadyAt   time.Time     `bson:"readyAt,omitempty"`
}
type finalUserDoc struct {
	FinalAccount `bson:",inline"`
	PasswordHash string `bson:"passwordHash" json:"-"`
}
type seedRule struct {
	ID       string   `bson:"_id"`
	Priority int      `bson:"priority"`
	Kind     string   `bson:"kind"`
	Group    string   `bson:"group"`
	Keywords []string `bson:"keywords"`
}
type seedGroup struct {
	ID   string `bson:"_id"`
	Kind string `bson:"kind"`
	Name string `bson:"name"`
}
type seedAllocation struct {
	ID    string `bson:"_id"`
	Huria int    `bson:"huriaPercent"`
	Pusat int    `bson:"pusatPercent"`
}
type seedCalendar struct {
	ID            string `bson:"_id"`
	StartDay      string `bson:"startDay"`
	EndDay        string `bson:"endDay"`
	Timezone      string `bson:"timezone"`
	Deadline      int    `bson:"deadlineDays"`
	MonthBasis    string `bson:"monthBasis"`
	FinalAfterEnd bool   `bson:"finalAfterEnd"`
	TargetCycle   string `bson:"targetCycle"`
}

func finalSeedDBAllowed(db *mongo.Database) bool {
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
func finalCol(db *mongo.Database, name string) *mongo.Collection {
	return db.Collection(name, options.Collection().SetWriteConcern(writeconcern.Majority()).SetReadPreference(readpref.Primary()))
}
func seedMeta(ctx context.Context, db *mongo.Database) (FinalSeedMetadata, error) {
	var m FinalSeedMetadata
	e := finalCol(db, "metadata").FindOne(ctx, bson.M{"_id": FinalSeedID}).Decode(&m)
	return m, e
}
func seedRules(p FinalSeedPlan) ([]seedRule, []seedGroup) {
	rules := []seedRule{}
	groups := map[string]seedGroup{}
	add := func(kind, name string) { key := kind + "/" + name; groups[key] = seedGroup{key, kind, name} }
	for i, r := range keuangan.ClassificationRules() {
		rules = append(rules, seedRule{fmt.Sprintf("R-%02d", i+1), i + 1, r.Kind, r.Group, r.Keywords})
		add(r.Kind, r.Group)
	}
	for _, kind := range []string{keuangan.Income, keuangan.Expense} {
		add(kind, "Belum terkelompok")
	}
	for _, f := range p.Finances {
		for _, c := range f.Categories {
			add(c.Kind, c.Group)
		}
	}
	out := []seedGroup{}
	for _, g := range groups {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return rules, out
}
func allocations() []seedAllocation {
	return []seedAllocation{{"standar", 45, 55}, {"fasilitas", 100, 0}}
}
func calendar() seedCalendar {
	return seedCalendar{"standar", "SENIN", "MINGGU", "Asia/Jakarta", 3, "END_DATE", true, "DESEMBER-NOVEMBER"}
}
func seedCollections() []string {
	return []string{"metadata", "pusat", "distrik", "resort", "huria", "users", "sessions", "aturan_alokasi", "aturan_klasifikasi", "kelompok_kategori", "aturan_pelaporan", store.Heads, store.Categories, store.Reports, store.Plans, store.Closures, store.Opening, store.Audit, store.Facilities, store.Approvals, store.Targets}
}

type mongoFinalSeed struct {
	db    *mongo.Database
	plan  FinalSeedPlan
	users []finalUserDoc
	meta  FinalSeedMetadata
}

func (s *mongoFinalSeed) inspect(ctx context.Context) (string, error) {
	names, e := s.db.ListCollectionNames(ctx, bson.M{})
	if e != nil {
		return "", e
	}
	if len(names) == 0 {
		return "EMPTY", nil
	}
	m, e := seedMeta(ctx, s.db)
	if e != nil {
		return "NONEMPTY", nil
	}
	if m.Contract != FinalSeedContract || m.Schema != store.FinalSchema || m.Ruleset != keuangan.FinalRuleset {
		return "NONEMPTY", nil
	}
	if m.MasterSHA != s.plan.MasterSHA || m.Openings != s.plan.Openings || m.Source != s.plan.Source || m.Start != FinalStart {
		return "", errors.New("Master atau saldo awal berbeda dari metadata; tidak ada perubahan")
	}
	s.meta = m
	return m.SeedState, nil
}
func (s *mongoFinalSeed) claim(ctx context.Context) error {
	s.meta = FinalSeedMetadata{ID: FinalSeedID, Contract: FinalSeedContract, Schema: store.FinalSchema, Ruleset: keuangan.FinalRuleset, SeedState: SeedInitializing, Source: s.plan.Source, MasterSHA: s.plan.MasterSHA, Openings: s.plan.Openings, Start: FinalStart, Finance: "DEMO_PREPARATION_EMPTY", SeededAt: time.Now().UTC()}
	_, e := finalCol(s.db, "metadata").InsertOne(ctx, s.meta)
	return e
}
func insertSeed[T any](ctx context.Context, db *mongo.Database, name string, values []T) error {
	if len(values) == 0 {
		return nil
	}
	docs := make([]any, len(values))
	for i, v := range values {
		docs[i] = v
	}
	_, e := finalCol(db, name).InsertMany(ctx, docs)
	if e != nil {
		return fmt.Errorf("Insert %s: %w", name, e)
	}
	return nil
}
func (s *mongoFinalSeed) stage(ctx context.Context) error {
	db, p := s.db, s.plan
	for _, n := range []struct {
		name string
		v    []FinalNode
	}{{"pusat", []FinalNode{p.Center}}, {"distrik", p.Districts}, {"resort", p.Resorts}, {"huria", p.Huria}} {
		if e := insertSeed(ctx, db, n.name, n.v); e != nil {
			return e
		}
	}
	if e := insertSeed(ctx, db, "users", s.users); e != nil {
		return e
	}
	rules, groups := seedRules(p)
	if e := insertSeed(ctx, db, "aturan_klasifikasi", rules); e != nil {
		return e
	}
	if e := insertSeed(ctx, db, "kelompok_kategori", groups); e != nil {
		return e
	}
	if e := insertSeed(ctx, db, "aturan_alokasi", allocations()); e != nil {
		return e
	}
	if e := insertSeed(ctx, db, "aturan_pelaporan", []seedCalendar{calendar()}); e != nil {
		return e
	}
	// Indexes also create empty collections where appropriate. No index enforces
	// uniqueness of an immutable revision's logical key across history.
	fs := store.FinalStore{DB: db}
	if e := fs.EnsureIndexes(ctx); e != nil {
		return e
	}
	for _, c := range []string{"distrik", "resort", "huria"} {
		if _, e := finalCol(db, c).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "parent", Value: 1}, {Key: "managed", Value: 1}}}); e != nil {
			return e
		}
	}
	if _, e := finalCol(db, "users").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "huriaId", Value: 1}}, Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"role": "HURIA"})}); e != nil {
		return e
	}
	if _, e := finalCol(db, "sessions").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "expires", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)}); e != nil {
		return e
	}
	for _, f := range p.Finances {
		if e := fs.Create(ctx, f); e != nil {
			return fmt.Errorf("Create finance %s: %w", f.ID, e)
		}
	}
	return nil
}
func readSeed[T any](ctx context.Context, db *mongo.Database, name string) ([]T, error) {
	cur, e := finalCol(db, name).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	var rows []T
	e = cur.All(ctx, &rows)
	return rows, e
}
func verifySeed[T any](ctx context.Context, db *mongo.Database, name string, want []T, key func(T) string) error {
	got, e := readSeed[T](ctx, db, name)
	if e != nil {
		return e
	}
	// Sort a copy because plan slice order may be used by caller.
	expected := append([]T(nil), want...)
	sort.Slice(expected, func(i, j int) bool { return key(expected[i]) < key(expected[j]) })
	if !reflect.DeepEqual(got, expected) {
		return fmt.Errorf("Readback %s tidak cocok", name)
	}
	return nil
}
func (s *mongoFinalSeed) verify(ctx context.Context) error {
	p, db := s.plan, s.db
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil {
		return e
	}
	want := seedCollections()
	sort.Strings(names)
	sort.Strings(want)
	if !reflect.DeepEqual(names, want) {
		return errors.New("Daftar collection awal tidak cocok")
	}
	m, e := seedMeta(ctx, db)
	if e != nil {
		return e
	}
	if m.Contract != FinalSeedContract || m.Schema != store.FinalSchema || m.Ruleset != keuangan.FinalRuleset || m.Start != FinalStart || m.MasterSHA != p.MasterSHA || m.Source != p.Source || m.Openings != p.Openings || m.Finance != "DEMO_PREPARATION_EMPTY" || m.SeededAt.IsZero() || !(m.SeedState == SeedInitializing || m.SeedState == SeedReady) || m.SeedState == SeedReady && m.ReadyAt.IsZero() {
		return errors.New("Metadata awal tidak cocok")
	}
	for _, g := range []struct {
		name string
		v    []FinalNode
	}{{"pusat", []FinalNode{p.Center}}, {"distrik", p.Districts}, {"resort", p.Resorts}, {"huria", p.Huria}} {
		if e := verifySeed(ctx, db, g.name, g.v, func(n FinalNode) string { return n.ID }); e != nil {
			return e
		}
	}
	users, e := readSeed[finalUserDoc](ctx, db, "users")
	if e != nil {
		return e
	}
	if len(users) != len(p.Accounts) {
		return errors.New("Jumlah akun awal tidak cocok")
	}
	byEmail := map[string]FinalAccount{}
	for _, a := range p.Accounts {
		byEmail[a.Email] = a
	}
	for _, u := range users {
		if a, ok := byEmail[u.Email]; !ok || a != u.FinalAccount {
			return errors.New("Identitas akun awal tidak cocok")
		}
		cost, e := bcrypt.Cost([]byte(u.PasswordHash))
		if e != nil || cost < bcrypt.DefaultCost {
			return errors.New("Hash akun awal tidak valid")
		}
	}
	rules, groups := seedRules(p)
	if e := verifySeed(ctx, db, "aturan_klasifikasi", rules, func(r seedRule) string { return r.ID }); e != nil {
		return e
	}
	if e := verifySeed(ctx, db, "kelompok_kategori", groups, func(r seedGroup) string { return r.ID }); e != nil {
		return e
	}
	if e := verifySeed(ctx, db, "aturan_alokasi", allocations(), func(r seedAllocation) string { return r.ID }); e != nil {
		return e
	}
	if e := verifySeed(ctx, db, "aturan_pelaporan", []seedCalendar{calendar()}, func(r seedCalendar) string { return r.ID }); e != nil {
		return e
	}
	// This checker is intentionally pre-cutover: it must not approve an unknown
	// partial seed or replace financial records once the application is used.
	counts := map[string]int64{"metadata": 1, "sessions": 0, store.Heads: 2, store.Categories: 34, store.Opening: 2, store.Facilities: 2, store.Reports: 0, store.Plans: 0, store.Closures: 0, store.Audit: 0, store.Approvals: 0, store.Targets: 0}
	for col, n := range counts {
		got, e := finalCol(db, col).CountDocuments(ctx, bson.M{})
		if e != nil {
			return e
		}
		if got != n {
			return fmt.Errorf("Jumlah %s awal tidak cocok: %d != %d", col, got, n)
		}
	}
	fs := store.FinalStore{DB: db}
	for _, expected := range p.Finances {
		got, e := fs.Read(ctx, expected.ID)
		if e != nil {
			return e
		}
		if !got.IsFinal() || got.Version != 1 || got.Start != expected.Start || got.Opening != expected.Opening || len(got.Reports)+len(got.Plans)+len(got.Closed)+len(got.Approvals)+len(got.Targets)+len(got.FacilityPeriods) != 0 {
			return errors.New("Aggregate awal tidak cocok")
		}
		a, b := append([]keuangan.Category(nil), got.Categories...), append([]keuangan.Category(nil), expected.Categories...)
		sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
		sort.Slice(b, func(i, j int) bool { return b[i].ID < b[j].ID })
		if !reflect.DeepEqual(a, b) {
			return errors.New("Kategori awal tidak cocok")
		}
	}
	return nil
}
func (s *mongoFinalSeed) ready(ctx context.Context) error {
	res, e := finalCol(s.db, "metadata").UpdateOne(ctx, bson.M{"_id": FinalSeedID, "seedState": SeedInitializing, "masterSHA256": s.plan.MasterSHA, "contract": FinalSeedContract}, bson.M{"$set": bson.M{"seedState": SeedReady, "readyAt": time.Now().UTC()}})
	if e != nil {
		return e
	}
	if res.MatchedCount != 1 {
		return errors.New("Metadata berubah sebelum READY")
	}
	return nil
}

// InitializeFinal never drops a database, reuses a legacy namespace, or silently
// changes existing passwords. The only published READY state follows readback.
func InitializeFinal(ctx context.Context, db *mongo.Database, raw []byte, openings FinalOpenings, passwords [3]string) (bool, error) {
	if !finalSeedDBAllowed(db) {
		return false, errors.New("Nama database initializer tidak diizinkan")
	}
	p, e := BuildFinalSeedPlan(raw, openings)
	if e != nil {
		return false, e
	}
	if store.IsProjectDatabase(db.Name()) && p.MasterSHA != FinalVerifiedMasterSHA {
		return false, errors.New("Fingerprint master berbeda dari baseline resmi; gunakan hierarchy.json yang diverifikasi")
	}
	// Check and hash all inputs before any Mongo writes.
	users := []finalUserDoc{}
	for i, a := range p.Accounts {
		if e := ValidateFinalPassword(passwords[i]); e != nil {
			return false, fmt.Errorf("Password %s: %w", a.Email, e)
		}
		h, e := bcrypt.GenerateFromPassword([]byte(passwords[i]), bcrypt.DefaultCost)
		if e != nil {
			return false, errors.New("Hash password gagal")
		}
		users = append(users, finalUserDoc{a, string(h)})
	}
	return runFinalSeed(ctx, &mongoFinalSeed{db: db, plan: p, users: users}, false)
}

// CheckFinalInitialization is read-only and only verifies the initial, empty
// demo preparation checkpoint. Runtime readiness after import belongs to S1B/S4.
func CheckFinalInitialization(ctx context.Context, db *mongo.Database, raw []byte) error {
	if !finalSeedDBAllowed(db) {
		return errors.New("Nama database initializer tidak diizinkan")
	}
	m, e := seedMeta(ctx, db)
	if e != nil {
		return errors.New("Metadata final tidak ditemukan; database belum siap")
	}
	if m.SeedState != SeedReady {
		return fmt.Errorf("Seed state %s, belum READY; jangan overwrite", m.SeedState)
	}
	p, e := BuildFinalSeedPlan(raw, m.Openings)
	if e != nil {
		return e
	}
	if store.IsProjectDatabase(db.Name()) && p.MasterSHA != FinalVerifiedMasterSHA {
		return errors.New("Fingerprint master berbeda dari baseline resmi")
	}
	_, e = runFinalSeed(ctx, &mongoFinalSeed{db: db, plan: p}, true)
	return e
}
