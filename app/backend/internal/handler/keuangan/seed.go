package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
	"os"
	"time"
)

func (s Server) Seed(ctx context.Context, path string, reset bool, now time.Time) error {
	if s.DB.Name() != "hkbp_keuangan_huria_dev" && s.DB.Name() != "hkbp_keuangan_huria_test" {
		return errors.New("Seed hanya diizinkan pada database baru Huria")
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	var h Hierarchy
	if e = json.Unmarshal(raw, &h); e != nil {
		return e
	}
	if len(h.Districts) != 34 || len(h.Resorts) != 858 || len(h.Huria) != 3869 {
		return errors.New("Master tidak sesuai jumlah sumber yang diverifikasi")
	}
	lookup := map[string]Node{}
	for _, ls := range [][]Node{h.Districts, h.Resorts, h.Huria} {
		for _, n := range ls {
			if n.ID == "" || n.Name == "" || lookup[n.ID].ID != "" {
				return errors.New("ID master tidak unik")
			}
			lookup[n.ID] = n
		}
	}
	for _, n := range h.Resorts {
		if lookup[n.Parent].ID == "" || !containsNode(h.Districts, n.Parent) {
			return errors.New("Resort tanpa distrik")
		}
	}
	for _, n := range h.Huria {
		if lookup[n.Parent].ID == "" || !containsNode(h.Resorts, n.Parent) {
			return errors.New("Huria tanpa resort")
		}
	}
	accounts := []struct{ email, env, id, name string }{{"balige@hkbp.test", "HKBP_KEUANGAN_BALIGE_PASSWORD", "H-1657", "Bendahara HKBP Balige"}, {"simaremarejae@hkbp.test", "HKBP_KEUANGAN_SIMAREMARE_PASSWORD", "H-520", "Bendahara HKBP Simaremare Jae"}, {"pusat@hkbp.test", "HKBP_KEUANGAN_PUSAT_PASSWORD", "", "Pusat HKBP"}}
	users := []any{}
	for _, a := range accounts {
		pass := os.Getenv(a.env)
		if len(pass) < 10 || len(pass) > 72 {
			return fmt.Errorf("%s harus 10–72 byte", a.env)
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		if e != nil {
			return e
		}
		u := User{Email: a.email, PasswordHash: string(hash), Name: a.name, Role: "PUSAT_HKBP"}
		if a.id != "" {
			n, ok := lookup[a.id]
			if !ok {
				return errors.New("Huria akun tidak ditemukan")
			}
			r := lookup[n.Parent]
			d := lookup[r.Parent]
			u.Role = "HURIA"
			u.HuriaID = n.ID
			u.HuriaName = n.Name
			u.ResortName = r.Name
			u.DistrictName = d.Name
		}
		users = append(users, u)
	}
	// Generate and validate all domain data before any database writes.
	finances := []keuangan.Finance{}
	for _, id := range []string{"H-1657", "H-520"} {
		f, e := keuangan.SeedFinance(id, now)
		if e != nil {
			return e
		}
		finances = append(finances, f)
	}
	names, e := s.DB.ListCollectionNames(ctx, bson.M{})
	if e != nil {
		return e
	}
	if reset {
		return errors.New("Reset otomatis tidak didukung; data lama tidak dihapus")
	}
	if len(names) > 0 {
		return errors.New("Database sudah berisi collection. Seed tidak menimpa data. Jika seed pernah selesai, langsung jalankan backend.")
	}
	insert := func(name string, ls []Node) error {
		docs := make([]any, len(ls))
		for i, v := range ls {
			docs[i] = v
		}
		_, e := s.DB.Collection(name).InsertMany(ctx, docs)
		return e
	}
	if _, e = s.DB.Collection("pusat").InsertOne(ctx, Node{ID: "P-HKBP", Name: "Pusat HKBP"}); e != nil {
		return e
	}
	for _, x := range []struct {
		name string
		ls   []Node
	}{{"distrik", h.Districts}, {"resort", h.Resorts}, {"huria", h.Huria}} {
		if e = insert(x.name, x.ls); e != nil {
			return e
		}
	}
	if _, e = s.DB.Collection("users").InsertMany(ctx, users); e != nil {
		return e
	}
	for _, f := range finances {
		if e = (store.Store{DB: s.DB}).Create(ctx, f); e != nil {
			return e
		}
	}
	if _, e = s.DB.Collection("aturan_alokasi").InsertOne(ctx, bson.M{"_id": "standar", "huriaPercent": 45, "pusatPercent": 55, "calendar": "SENIN-MINGGU", "deadlineDays": 3, "status": "ATURAN RANCANGAN"}); e != nil {
		return e
	}

	rules := []any{}
	groups := []any{}
	seen := map[string]bool{}
	for i, r := range keuangan.ClassificationRules() {
		rules = append(rules, bson.M{"_id": fmt.Sprintf("R-%02d", i+1), "priority": i + 1, "kind": r.Kind, "group": r.Group, "keywords": r.Keywords})
		key := r.Kind + "/" + r.Group
		if !seen[key] {
			seen[key] = true
			groups = append(groups, bson.M{"_id": key, "kind": r.Kind, "name": r.Group})
		}
	}
	for _, kind := range []string{keuangan.Income, keuangan.Expense} {
		groups = append(groups, bson.M{"_id": kind + "/Belum terkelompok", "kind": kind, "name": "Belum terkelompok"})
	}
	if _, e = s.DB.Collection("kelompok_kategori").InsertMany(ctx, groups); e != nil {
		return e
	}
	if _, e = s.DB.Collection("aturan_klasifikasi").InsertMany(ctx, rules); e != nil {
		return e
	}
	if _, e = s.DB.Collection("aturan_pelaporan").InsertOne(ctx, bson.M{"_id": "standar", "startDay": "SENIN", "endDay": "MINGGU", "timezone": "Asia/Jakarta", "deadlineDays": 3, "monthBasis": "END_DATE", "finalAfterEnd": true}); e != nil {
		return e
	}

	if e = s.EnsureIndexes(ctx); e != nil {
		return e
	}
	_, e = s.DB.Collection("metadata").InsertOne(ctx, bson.M{"_id": "hkbp-keuangan", "source": h.Source, "finance": "SIMULASI", "seededAt": now, "schema": store.Schema, "allocation": "45/55", "calendar": "SENIN-MINGGU", "deadlineDays": 3})
	if e == nil {
		fmt.Println("Seed baru berhasil: 34 distrik, 858 resort, 3869 unit, 2 akun Huria, 1 akun Pusat. Keuangan SIMULASI.")
	}
	return e
}

func containsNode(nodes []Node, id string) bool {
	for _, n := range nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}
