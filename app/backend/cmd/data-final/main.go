// Offline, local-only S4 import/snapshot. No credentials, collection drop,
// initializer, raw ledger writes, or simulated Pusat approval.
package main

import (
	"HKBP/internal/projectconfig"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"time"

	d "HKBP/internal/datafinal"
	k "HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type directory struct {
	Districts []seeder.FinalNode `json:"districts"`
	Resorts   []seeder.FinalNode `json:"resorts"`
	Huria     []seeder.FinalNode `json:"huria"`
}
type snapshot struct {
	Schema       string `json:"schema"`
	Database     string `json:"database"`
	Contract     string `json:"contract"`
	MasterSHA    string `json:"masterSHA256"`
	AsOf         string `json:"asOf"`
	GeneratedUTC string `json:"generatedUTC"`
	directory
	Finances []d.Owner `json:"finances"`
}

func metadata(ctx context.Context, db *mongo.Database) (seeder.FinalSeedMetadata, error) {
	var m seeder.FinalSeedMetadata
	e := db.Collection("metadata").FindOne(ctx, bson.M{"_id": seeder.FinalSeedID, "orgPending": bson.M{"$exists": false}}).Decode(&m)
	if e != nil || m.SeedState != seeder.SeedReady || m.Schema != store.FinalSchema || m.Ruleset != k.FinalRuleset || m.MasterSHA != seeder.FinalVerifiedMasterSHA || m.Start != seeder.FinalStart || m.ReadyAt.IsZero() || (m.Contract != seeder.FinalSeedContract && m.Contract != "PG-003-RUNTIME-ORG-1") {
		return m, errors.New("Metadata final belum siap, atau terdapat intent organisasi; jangan bypass")
	}
	return m, nil
}
func readDirectory(ctx context.Context, db *mongo.Database) (directory, error) {
	var out directory
	for _, x := range []struct {
		name string
		dst  *[]seeder.FinalNode
	}{{"distrik", &out.Districts}, {"resort", &out.Resorts}, {"huria", &out.Huria}} {
		cur, e := db.Collection(x.name).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
		if e != nil {
			return out, e
		}
		e = cur.All(ctx, x.dst)
		_ = cur.Close(ctx)
		if e != nil {
			return out, e
		}
	}
	ds := map[string]seeder.FinalNode{}
	rs := map[string]seeder.FinalNode{}
	hs := map[string]bool{}
	for _, x := range out.Districts {
		if x.ID == "" || x.Name == "" || x.Parent != "P-HKBP" || ds[x.ID].ID != "" {
			return out, errors.New("Distrik rusak")
		}
		ds[x.ID] = x
	}
	for _, x := range out.Resorts {
		p := ds[x.Parent]
		if x.ID == "" || x.Name == "" || p.ID == "" || rs[x.ID].ID != "" || (x.Managed && !p.Managed) {
			return out, errors.New("Ressort rusak")
		}
		rs[x.ID] = x
	}
	for _, x := range out.Huria {
		p := rs[x.Parent]
		if x.ID == "" || x.Name == "" || p.ID == "" || hs[x.ID] || (x.Managed && !p.Managed) {
			return out, errors.New("Huria rusak")
		}
		hs[x.ID] = true
	}
	return out, nil
}
func headVersions(ctx context.Context, db *mongo.Database, dir directory) (map[string]int64, error) {
	want := map[string]bool{}
	for _, h := range dir.Huria {
		if h.Managed {
			want[h.ID] = true
		}
	}
	cur, e := db.Collection(store.Heads).Find(ctx, bson.M{}, options.Find().SetProjection(bson.M{"_id": 1, "version": 1}))
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	out := map[string]int64{}
	for cur.Next(ctx) {
		var h store.Head
		if e = cur.Decode(&h); e != nil {
			return nil, e
		}
		if !want[h.ID] || h.Version < 1 || out[h.ID] != 0 {
			return nil, errors.New("Head tidak cocok master")
		}
		out[h.ID] = h.Version
	}
	if e = cur.Err(); e != nil {
		return nil, e
	}
	if len(out) != len(want) || len(out) == 0 {
		return nil, errors.New("Head terkelola belum lengkap")
	}
	return out, nil
}
func originalScenario(ctx context.Context, s store.FinalStore, f k.Finance) (map[string]k.Report, bool, string, error) {
	out := map[string]k.Report{}
	if d.DemoStart(f.ID) == "" || f.Version == 1 {
		return out, true, "", nil
	}
	if f.Version > 1001 {
		return out, false, "", nil
	}
	events, e := s.History(ctx, f.ID, int(f.Version-1))
	if e != nil {
		return nil, false, "", e
	}
	if len(events) != int(f.Version-1) || events[len(events)-1].Version != 2 {
		return nil, false, "", errors.New("Rantai audit tidak lengkap")
	}
	first := events[len(events)-1].Change
	if first.Action != d.DemoAction && first.Action != d.ModelAction {
		return out, true, "", nil
	}
	old, e := s.ReadVersion(ctx, f.ID, 2)
	if e != nil {
		return nil, false, "", e
	}
	if first.Action == d.ModelAction {
		p, e := d.ReadModelPlan(filepath.Join("..", "..", "data", "local", "model", "model_plan.json"))
		if e != nil {
			return out, false, "", nil
		}
		if !d.SameModel(old, first, p) {
			return nil, false, "", errors.New("Provenance model tidak cocok snapshot asli")
		}
	} else if !d.SameDemo(old, first) {
		return nil, false, "", errors.New("Provenance demo tidak cocok snapshot asli")
	}
	for _, r := range old.Reports {
		out[r.Week+"/"+r.Kind] = r
	}
	return out, true, first.Action, nil
}
func originalDemo(ctx context.Context, s store.FinalStore, f k.Finance) (map[string]k.Report, bool, error) {
	m, known, _, e := originalScenario(ctx, s, f)
	return m, known, e
}
func readSnapshot(ctx context.Context, db *mongo.Database, s store.FinalStore, now time.Time) (snapshot, error) {
	m, e := metadata(ctx, db)
	if e != nil {
		return snapshot{}, e
	}
	dir, e := readDirectory(ctx, db)
	if e != nil {
		return snapshot{}, e
	}
	vs, e := headVersions(ctx, db, dir)
	if e != nil {
		return snapshot{}, e
	}
	out := snapshot{Schema: d.SnapshotSchema, Database: db.Name(), Contract: m.Contract, MasterSHA: m.MasterSHA, AsOf: k.Day(now), GeneratedUTC: now.UTC().Format(time.RFC3339Nano), directory: dir, Finances: []d.Owner{}}
	ids := []string{}
	for id := range vs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		f, e := s.Read(ctx, id)
		if e != nil {
			return out, e
		}
		if f.Version != vs[id] {
			return out, errors.New("Versi berubah saat snapshot")
		}
		origin, known, action, e := originalScenario(ctx, s, f)
		if e != nil {
			return out, e
		}
		o, e := d.BuildOwner(f, origin, known, now)
		if e != nil {
			return out, e
		}
		if action == d.ModelAction {
			for key, value := range o.Provenance {
				if value == "DEMO_SYNTHETIC" {
					o.Provenance[key] = "MODEL_SCENARIO"
				} else if value == "DEMO_EDITED" {
					o.Provenance[key] = "MODEL_EDITED"
				}
			}
		}
		out.Finances = append(out.Finances, o)
	}
	dir2, e := readDirectory(ctx, db)
	if e != nil || !reflect.DeepEqual(dir, dir2) {
		return out, errors.New("Master berubah saat snapshot")
	}
	vs2, e := headVersions(ctx, db, dir2)
	if e != nil || !reflect.DeepEqual(vs, vs2) {
		return out, errors.New("Head berubah saat snapshot")
	}
	m2, e := metadata(ctx, db)
	if e != nil || !reflect.DeepEqual(m, m2) || k.Day(time.Now()) != k.Day(now) {
		return out, errors.New("Metadata atau hari berubah saat snapshot")
	}
	return out, nil
}
func writeNew(path string, v any) error {
	// Never truncate a previous snapshot. Caller chooses a fresh private path.
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	e = enc.Encode(v)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		_ = os.Remove(path)
	}
	return e
}
func run() error {
	mode := flag.String("mode", "preview", "preview | apply-demo | preview-model | apply-model | snapshot")
	config := flag.String("config", ".env.keuangan.final", "Konfigurasi final lokal")
	confirm := flag.String("confirm", "", "Konfirmasi skenario demo/model")
	out := flag.String("out", "", "Path snapshot baru di data/local")
	flag.Parse()
	modelMode := *mode == "preview-model" || *mode == "apply-model"
	apply := *mode == "apply-demo" || *mode == "apply-model"
	scenario := *mode == "demonstrate" && *confirm == "PG003-DEMO"
	validMode := scenario || *mode == "preview" || *mode == "apply-demo" || modelMode || *mode == "snapshot"
	if flag.NArg() != 0 || !validMode || (*mode == "apply-demo" && *confirm != d.DemoConfirm) || (*mode == "apply-model" && *confirm != d.ModelConfirm) || (!apply && !scenario && *confirm != "") {
		return errors.New("Mode atau konfirmasi tidak valid")
	}

	if *mode == "snapshot" && *out == "" {
		return errors.New("Path output wajib")
	}
	if *mode == "snapshot" {
		root, e := filepath.Abs(filepath.Join("..", "..", "data", "local"))
		if e != nil {
			return e
		}
		target, e := filepath.Abs(*out)
		if e != nil {
			return e
		}
		parent, e := filepath.EvalSymlinks(filepath.Dir(target))
		if e != nil {
			return e
		}
		root, e = filepath.EvalSymlinks(root)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, filepath.Join(parent, filepath.Base(target)))
		if e != nil || rel == ".." || filepath.IsAbs(rel) || len(rel) >= 3 && rel[:3] == ".."+string(os.PathSeparator) || filepath.Ext(target) != ".json" {
			return errors.New("Snapshot harus file JSON baru di data/local")
		}
	}
	cfg, e := godotenv.Read(*config)
	if e != nil || !store.IsProjectDatabase(cfg["HKBP_FINAL_DB"]) || cfg["HKBP_FINAL_MONGO_URI"] == "" {
		return errors.New("Konfigurasi PG-003 tidak valid")
	}
	port, e := projectconfig.Port(cfg)
	if e != nil {
		return e
	}
	listener, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if e != nil {
		return errors.New("Hentikan backend sebelum pemeliharaan")
	}
	defer listener.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(cfg["HKBP_FINAL_MONGO_URI"]).SetServerSelectionTimeout(10 * time.Second).SetReadPreference(readpref.Primary()))
	if e != nil {
		return errors.New("MongoDB tidak tersedia")
	}
	defer func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		_ = client.Disconnect(c)
	}()
	if e = client.Ping(ctx, readpref.Primary()); e != nil {
		return errors.New("MongoDB tidak dapat diakses")
	}
	db := client.Database(cfg["HKBP_FINAL_DB"])
	s := store.FinalStore{DB: db}
	now := time.Now()
	if scenario {
		return demonstrate(ctx, s, now)
	}
	if *mode == "snapshot" {
		v, e := readSnapshot(ctx, db, s, now)
		if e != nil {
			return e
		}
		if e = writeNew(*out, v); e != nil {
			return e
		}
		fmt.Printf("S4 SNAPSHOT OK: %d owner; %s\n", len(v.Finances), k.Day(now))
		return nil
	}
	demoDir := filepath.Join("..", "..", "data", "synthetic")
	modelDir := filepath.Join("..", "..", "data", "local", "model")
	var plan d.ModelPlan
	if modelMode {
		plan, e = d.ReadModelPlan(filepath.Join(modelDir, "model_plan.json"))
		if e != nil {
			return e
		}
	}
	isModel := func(id string) bool { return modelMode && id == "H-1657" }
	same := func(f k.Finance, a k.Audit) bool {
		if isModel(f.ID) {
			return d.SameModel(f, a, plan)
		}
		return d.SameDemo(f, a)
	}
	verify := func(f k.Finance) error {
		if isModel(f.ID) {
			return d.VerifyModelCSV(f, plan, filepath.Join(modelDir, d.ModelFile))
		}
		return d.VerifyDemoFile(demoDir, f)
	}
	build := func(f k.Finance) (k.Finance, error) {
		if isModel(f.ID) {
			return d.BuildModel(f, plan, now)
		}
		return d.BuildDemo(f, now)
	}

	m, e := metadata(ctx, db)
	if e != nil {
		return e
	}
	if m.Openings.Balige != 300000 || m.Openings.Simaremare != 300000 {
		return errors.New("Opening berbeda dari checkpoint PM")
	}
	dir, e := readDirectory(ctx, db)
	if e != nil {
		return e
	}
	vs, e := headVersions(ctx, db, dir)
	if e != nil {
		return e
	}
	type pair struct{ before, next k.Finance }
	pending := []pair{}
	for _, id := range []string{"H-1657", "H-520"} {
		f, e := s.Read(ctx, id)
		if e != nil || f.Version != vs[id] {
			return errors.New("Head owner demo tidak dapat diverifikasi")
		}
		if f.Version > 2 {
			_, known, origin, err := originalScenario(ctx, s, f)
			want := d.DemoAction
			if isModel(id) {
				want = d.ModelAction
			}
			if err != nil || !known || origin != want {
				return fmt.Errorf("%s bukan skenario impor yang diminta", id)
			}
			imported, err := s.ReadVersion(ctx, id, 2)
			if err != nil {
				return err
			}
			if err = verify(imported); err != nil {
				return err
			}
			fmt.Println(id, "CSV cocok dengan revisi impor; revisi berikutnya dipertahankan")
			continue
		}
		if f.Version == 2 {
			events, e := s.History(ctx, id, 1)
			if e != nil || len(events) != 1 || !same(f, events[0].Change) {
				return errors.New("Versi 2 bukan skenario identik; tidak ada overwrite")
			}
			if e = verify(f); e != nil {
				return e
			}
			fmt.Println(id, "SUDAH SKENARIO IDENTIK, CSV COCOK")
			continue
		}
		next, e := build(f)
		if e != nil {
			return fmt.Errorf("%s: %w", id, e)
		}
		if e = store.ValidateFinalFinance(next, now); e != nil {
			return e
		}
		if e = verify(next); e != nil {
			return e
		}
		fmt.Printf("%s: %d laporan skenario, saldo akhir skenario %d, CSV COCOK, belum ada persetujuan\n", id, len(next.Reports), next.Balance().Cash)
		pending = append(pending, pair{f, next})
	}
	if !apply {
		fmt.Println("S4 SCENARIO PREVIEW OK; tidak ada write")
		return nil
	}
	// Each owner's full import is one CAS. A partial two-owner completion can
	// be resumed only while published state is the identical version-2 demo.
	for _, p := range pending {
		if _, e = metadata(ctx, db); e != nil {
			return e
		}
		if e = verify(p.next); e != nil {
			return e
		}
		a := k.Audit{At: now.UTC().Format(time.RFC3339Nano), Actor: d.DemoActor, Action: d.DemoAction, Before: "S4-DEMO-V1", Reason: d.DemoReason}
		if isModel(p.before.ID) {
			a.Action = d.ModelAction
			a.Before = d.ModelBefore
			a.Reason = d.ModelReason
		}
		if e = s.Commit(ctx, p.before, p.next, a); e != nil {
			return fmt.Errorf("Commit %s belum terkonfirmasi; hentikan dan jalankan preview untuk diagnosis: %w", p.before.ID, e)
		}
		f, e := s.Read(ctx, p.before.ID)
		if e != nil || !same(f, a) {
			return errors.New("Readback skenario belum terverifikasi")
		}
		if e = verify(f); e != nil {
			return fmt.Errorf("Readback CSV: %w", e)
		}
		fmt.Println(p.before.ID, "SCENARIO IMPORT OK, CSV COCOK")
	}
	fmt.Println("S4 SCENARIO IMPORT OK: tidak ada approval/target otomatis")
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "GAGAL:", e)
		os.Exit(1)
	}
}
