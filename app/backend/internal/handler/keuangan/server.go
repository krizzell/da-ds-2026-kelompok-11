package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Node struct {
	ID        string `json:"id" bson:"_id"`
	Name      string `json:"name" bson:"name"`
	Parent    string `json:"parent" bson:"parent"`
	SourceNo  string `json:"sourceNo,omitempty" bson:"sourceNo,omitempty"`
	SourceRow string `json:"sourceRow,omitempty" bson:"sourceRow,omitempty"`
	Note      string `json:"note,omitempty" bson:"note,omitempty"`
	Duplicate bool   `json:"duplicate,omitempty" bson:"duplicate,omitempty"`
}
type Hierarchy struct {
	Source    string `json:"source"`
	Districts []Node `json:"districts"`
	Resorts   []Node `json:"resorts"`
	Huria     []Node `json:"huria"`
}
type User struct {
	Email        string `json:"email" bson:"_id"`
	PasswordHash string `json:"-" bson:"passwordHash"`
	Name         string `json:"nama" bson:"name"`
	Role         string `json:"role" bson:"role"`
	HuriaID      string `json:"idHuria" bson:"huriaId"`
	HuriaName    string `json:"namaHuria" bson:"huriaName"`
	ResortName   string `json:"namaResort" bson:"resortName"`
	DistrictName string `json:"namaDistrik" bson:"districtName"`
}
type Session struct {
	ID      string    `bson:"_id"`
	Email   string    `bson:"email"`
	Expires time.Time `bson:"expires"`
}
type Server struct{ DB *mongo.Database }
type Change = keuangan.Change

func respond(w http.ResponseWriter, status int, x any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(x)
}
func fail(w http.ResponseWriter, status int, msg string) {
	respond(w, status, map[string]string{"error": msg})
}
func decode(w http.ResponseWriter, r *http.Request, x any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if e := d.Decode(x); e != nil {
		return e
	}
	var extra any
	if e := d.Decode(&extra); e != io.EOF {
		return errors.New("Body tidak valid")
	}
	return nil
}
func randomID() (string, error) {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}
func digest(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }
func (s Server) user(r *http.Request) (User, error) {
	var u User
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || len(token) != 64 {
		return u, errors.New("Sesi tidak valid")
	}
	var sess Session
	e := s.DB.Collection("sessions").FindOne(r.Context(), bson.M{"_id": digest(token), "expires": bson.M{"$gt": time.Now()}}).Decode(&sess)
	if e != nil {
		return u, e
	}
	e = s.DB.Collection("users").FindOne(r.Context(), bson.M{"_id": sess.Email}).Decode(&u)
	if e != nil || !(u.Role == "PUSAT_HKBP" || (u.Role == "HURIA" && u.HuriaID != "")) {
		return u, errors.New("Akun tidak valid")
	}
	return u, nil
}
func (s Server) auth(role string, fn func(http.ResponseWriter, *http.Request, User)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, e := s.user(r)
		if e != nil {
			fail(w, 401, "Sesi tidak valid atau kedaluwarsa")
			return
		}
		if role != "" && u.Role != role {
			fail(w, 403, "Akses ditolak")
			return
		}
		fn(w, r, u)
	}
}
func (s Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if decode(w, r, &in) != nil || len(in.Password) > 72 {
		fail(w, 400, "Input login tidak valid")
		return
	}
	var u User
	e := s.DB.Collection("users").FindOne(r.Context(), bson.M{"_id": strings.ToLower(strings.TrimSpace(in.Email))}).Decode(&u)
	if e != nil || !(u.Role == "PUSAT_HKBP" || (u.Role == "HURIA" && u.HuriaID != "")) || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		fail(w, 401, "Email atau kata sandi salah")
		return
	}
	token, e := randomID()
	if e != nil {
		fail(w, 500, "Gagal membuat sesi")
		return
	}
	_, e = s.DB.Collection("sessions").InsertOne(r.Context(), Session{digest(token), u.Email, time.Now().Add(12 * time.Hour)})
	if e != nil {
		fail(w, 500, "Gagal menyimpan sesi")
		return
	}
	respond(w, 200, map[string]any{"user": u, "token": token})
}
func (s Server) Logout(w http.ResponseWriter, r *http.Request, u User) {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	_, e := s.DB.Collection("sessions").DeleteOne(r.Context(), bson.M{"_id": digest(token)})
	if e != nil {
		fail(w, 500, "Gagal mengakhiri sesi")
		return
	}
	respond(w, 200, map[string]bool{"ok": true})
}
func (s Server) finance(r *http.Request, u User) (keuangan.Finance, error) {
	return (store.Store{DB: s.DB}).Read(r.Context(), u.HuriaID)
}
func financeResponse(f keuangan.Finance) map[string]any {
	return map[string]any{"finance": f, "balance": f.Balance(), "today": keuangan.Day(time.Now()), "currentWeek": keuangan.Sunday(time.Now()), "source": "SIMULASI", "reminders": f.Reminders(time.Now())}
}
func (s Server) getFinance(w http.ResponseWriter, r *http.Request, u User) {
	f, e := s.finance(r, u)
	if e != nil {
		fail(w, 503, "Data keuangan belum tersedia. Jalankan seed baru.")
		return
	}
	respond(w, 200, financeResponse(f))
}
func listNodes(ctx context.Context, db *mongo.Database, collection string) ([]Node, error) {
	cur, e := db.Collection(collection).Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	rows := []Node{}
	e = cur.All(ctx, &rows)
	return rows, e
}
func (s Server) hierarchy(w http.ResponseWriter, r *http.Request, u User) {
	d, e := listNodes(r.Context(), s.DB, "distrik")
	if e != nil {
		fail(w, 503, "Master wilayah belum tersedia")
		return
	}
	rs, e := listNodes(r.Context(), s.DB, "resort")
	if e != nil {
		fail(w, 503, "Master wilayah belum tersedia")
		return
	}
	h, e := listNodes(r.Context(), s.DB, "huria")
	if e != nil {
		fail(w, 503, "Master wilayah belum tersedia")
		return
	}
	respond(w, 200, Hierarchy{"Master dari laporan Jan 2023–Nov 2026; ID internal, bukan ID resmi", d, rs, h})
}
func (s Server) pusat(w http.ResponseWriter, r *http.Request, u User) {
	month := r.URL.Query().Get("month")
	if len(keuangan.Weeks(month)) == 0 {
		fail(w, 400, "Bulan tidak valid")
		return
	}
	cur, e := s.DB.Collection("keuangan_huria").Find(r.Context(), bson.M{})
	if e != nil {
		fail(w, 503, "Data belum tersedia")
		return
	}
	defer cur.Close(r.Context())
	result := []map[string]any{}
	for cur.Next(r.Context()) {
		var hdoc store.Head
		if e = cur.Decode(&hdoc); e != nil {
			fail(w, 500, "Data tidak valid")
			return
		}
		f, e := (store.Store{DB: s.DB}).Read(r.Context(), hdoc.ID)
		if e != nil {
			fail(w, 503, "Data keuangan tidak tersedia")
			return
		}
		var h Node
		if e = s.DB.Collection("huria").FindOne(r.Context(), bson.M{"_id": f.ID}).Decode(&h); e != nil {
			fail(w, 500, "Master Huria tidak ditemukan")
			return
		}
		m, e := f.MonthSummary(month, time.Now())
		if e != nil {
			fail(w, 400, e.Error())
			return
		}
		result = append(result, map[string]any{"huria": h.Name, "id": h.ID, "gross": m.Gross, "local": m.Local, "central": m.Central, "reported": m.ReportedIncome, "expected": m.Expected, "closed": m.Closed, "source": "SIMULASI"})
	}
	if cur.Err() != nil {
		fail(w, 500, "Gagal membaca rekap")
		return
	}
	respond(w, 200, result)
}
func (s Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		var doc bson.M
		if e := s.DB.Collection("metadata").FindOne(r.Context(), bson.M{"_id": "hkbp-keuangan", "schema": store.Schema, "finance": "SIMULASI"}).Decode(&doc); e != nil {
			fail(w, 503, "Database baru belum diinisialisasi")
			return
		}
		respond(w, 200, map[string]string{"status": "ok", "database": s.DB.Name(), "version": "Keuangan Huria", "schema": store.Schema})
	})
	m.HandleFunc("POST /api/auth/login", s.login)
	m.HandleFunc("GET /api/auth/me", s.auth("", func(w http.ResponseWriter, r *http.Request, u User) { respond(w, 200, map[string]any{"user": u}) }))
	m.HandleFunc("POST /api/auth/logout", s.auth("", s.Logout))
	m.HandleFunc("GET /api/keuangan/finance", s.auth("HURIA", s.getFinance))
	for _, a := range []string{"category", "rename", "disable", "report", "plan", "close", "reopen", "cancel-report", "cancel-plan", "preview-report", "preview-plan"} {
		m.HandleFunc("POST /api/keuangan/"+a, s.auth("HURIA", s.mutate(a)))
	}
	m.HandleFunc("GET /api/keuangan/hierarchy", s.auth("", s.hierarchy))
	m.HandleFunc("GET /api/keuangan/pusat", s.auth("PUSAT_HKBP", s.pusat))
	m.HandleFunc("GET /api/keuangan/export", s.auth("HURIA", s.export))
	m.HandleFunc("POST /api/keuangan/export", s.auth("HURIA", s.customExport))
	m.HandleFunc("GET /api/keuangan/month", s.auth("HURIA", s.month))
	m.HandleFunc("GET /api/keuangan/history", s.auth("HURIA", s.history))
	m.HandleFunc("GET /api/keuangan/series", s.auth("HURIA", s.series))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
		} else if origin != "" {
			fail(w, 403, "Origin tidak diizinkan")
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		w.Header().Set("X-Content-Type-Options", "nosniff")
		m.ServeHTTP(w, r.WithContext(ctx))
	})
}
func (s Server) EnsureIndexes(ctx context.Context) error {
	_, e := s.DB.Collection("sessions").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "expires", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)})
	if e != nil {
		return fmt.Errorf("session TTL: %w", e)
	}
	for _, c := range []string{"distrik", "resort", "huria"} {
		_, e = s.DB.Collection(c).Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "parent", Value: 1}}})
		if e != nil {
			return e
		}
	}
	return (store.Store{DB: s.DB}).EnsureIndexes(ctx)
}

// Ready rejects a partial seed and the previous incompatible database schema.
func (s Server) Ready(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	var doc bson.M
	if e := s.DB.Collection("metadata").FindOne(ctx, bson.M{"_id": "hkbp-keuangan", "schema": store.Schema, "finance": "SIMULASI"}).Decode(&doc); e != nil {
		return e
	}
	for _, id := range []string{"H-1657", "H-520"} {
		if _, e := (store.Store{DB: s.DB}).Read(ctx, id); e != nil {
			return e
		}
	}
	return nil
}
