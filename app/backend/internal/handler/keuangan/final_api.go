package keuanganhttp

// S1B-3A: isolated HTTP contract for identity, directory and Huria operations, reads, history and exports.
// The legacy Server is intentionally untouched.
import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const finalRoleHuria = "HURIA"
const finalRolePusat = "PUSAT_HKBP"
const finalSessionTTL = 12 * time.Hour

var errFinalNotFound = errors.New("record tidak tersedia")
var errFinalScope = errors.New("cakupan akun tidak valid")

// Deliberate allow-list; credentials and finance aggregates are never serialized.
type FinalIdentity struct {
	Email              string `json:"email" bson:"_id"`
	Name               string `json:"nama" bson:"name"`
	Role               string `json:"role" bson:"role"`
	HuriaID            string `json:"idHuria" bson:"huriaId"`
	HuriaName          string `json:"namaHuria" bson:"huriaName"`
	ResortName         string `json:"namaResort" bson:"resortName"`
	DistrictName       string `json:"namaDistrik" bson:"districtName"`
	MustChangePassword bool   `json:"mustChangePassword,omitempty" bson:"-"`
}
type finalCredential struct {
	FinalIdentity  `bson:",inline"`
	PasswordHash   string `json:"-" bson:"passwordHash"`
	Disabled       bool   `json:"-" bson:"disabled,omitempty"`
	AuthVersion    int64  `json:"-" bson:"authVersion,omitempty"`
	MustChange     bool   `json:"-" bson:"mustChangePassword,omitempty"`
	LastOrgRequest string `json:"-" bson:"lastOrgRequest,omitempty"`
}
type finalSession struct {
	ID          string    `bson:"_id" json:"-"`
	Email       string    `bson:"email" json:"-"`
	Expires     time.Time `bson:"expires" json:"-"`
	AuthVersion int64     `bson:"authVersion,omitempty" json:"-"`
}
type finalDirectoryNode struct {
	ID        string `json:"id" bson:"_id"`
	Name      string `json:"name" bson:"name"`
	Parent    string `json:"parent" bson:"parent"`
	Managed   bool   `json:"managed" bson:"managed"`
	Duplicate bool   `json:"duplicate,omitempty" bson:"duplicate,omitempty"`
}
type finalDirectory struct {
	Source    string               `json:"source"`
	Scope     string               `json:"scope"`
	Districts []finalDirectoryNode `json:"districts"`
	Resorts   []finalDirectoryNode `json:"resorts"`
	Huria     []finalDirectoryNode `json:"huria"`
}
type finalAPIStore interface {
	readyMarker(context.Context) error
	startup(context.Context) error
	credential(context.Context, string) (finalCredential, error)
	scope(context.Context, FinalIdentity) (FinalIdentity, error)
	passwordOK(string, string) bool
	putSession(context.Context, finalSession) error
	session(context.Context, string, time.Time) (finalSession, error)
	removeSession(context.Context, string) error
	directory(context.Context, bool) (finalDirectory, error)
	finance(context.Context, string) (keuangan.Finance, error)
	commitFinance(context.Context, keuangan.Finance, keuangan.Finance, keuangan.Audit) error
	historyPage(context.Context, string, int64, int64, int) (store.FinalHistoryPage, error)
	historyVersion(context.Context, string, int64, int64) (keuangan.Finance, int64, error)
}

type FinalServer struct {
	data     finalAPIStore
	now      func() time.Time
	database string
	schema   string
	gate     *sync.RWMutex
}

func (s FinalServer) Ready(ctx context.Context) error {
	if s.data == nil || s.now == nil {
		return errors.New("Runtime final belum dikonfigurasi")
	}
	return s.data.startup(ctx)
}
func finalJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func finalError(w http.ResponseWriter, status int, msg string) {
	finalJSON(w, status, map[string]string{"error": msg})
}
func finalDecode(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return errors.New("Body tidak valid")
	}
	return nil
}
func finalEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
func finalValidEmail(email string) bool {
	return len(email) > 0 && len(email) <= 254 && strings.Count(email, "@") == 1 && !strings.ContainsAny(email, " \t\r\n") && !strings.HasPrefix(email, "@") && !strings.HasSuffix(email, "@")
}
func finalValidPassword(p string) bool {
	if len(p) < 10 || len(p) > 72 {
		return false
	}
	for i := range p {
		if p[i] < 33 || p[i] > 126 {
			return false
		}
	}
	return true
}
func finalValidIdentity(u FinalIdentity) bool {
	if !finalValidEmail(u.Email) || u.Email != finalEmail(u.Email) || strings.TrimSpace(u.Name) == "" {
		return false
	}
	return (u.Role == finalRolePusat && u.HuriaID == "") || (u.Role == finalRoleHuria && strings.TrimSpace(u.HuriaID) != "")
}
func finalToken() (string, error) {
	var b [32]byte
	_, e := rand.Read(b[:])
	if e != nil {
		return "", e
	}
	return hex.EncodeToString(b[:]), nil
}
func finalDigest(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
func finalBearer(r *http.Request) (string, bool) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return "", false
	}
	t, ok := strings.CutPrefix(values[0], "Bearer ")
	if !ok || len(t) != 64 || strings.ToLower(t) != t {
		return "", false
	}
	_, e := hex.DecodeString(t)
	return t, e == nil
}
func (s FinalServer) marker(w http.ResponseWriter, r *http.Request) bool {
	if s.data == nil || s.now == nil || s.data.readyMarker(r.Context()) != nil {
		finalError(w, 503, "Database final belum siap")
		return false
	}
	return true
}
func (s FinalServer) scoped(ctx context.Context, c finalCredential) (FinalIdentity, error) {
	if c.Disabled || c.AuthVersion < 0 || c.AuthVersion > keuangan.MaxAnnualMoney || !finalValidIdentity(c.FinalIdentity) {
		return FinalIdentity{}, errFinalScope
	}
	u, e := s.data.scope(ctx, c.FinalIdentity)
	if e != nil {
		return FinalIdentity{}, e
	}
	if !finalValidIdentity(u) || u.Email != c.Email || u.Role != c.Role || u.HuriaID != c.HuriaID {
		return FinalIdentity{}, errFinalScope
	}
	u.MustChangePassword = c.MustChange
	return u, nil
}
func (s FinalServer) login(w http.ResponseWriter, r *http.Request) {
	if !s.marker(w, r) {
		return
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if finalDecode(w, r, &in) != nil || !finalValidEmail(finalEmail(in.Email)) || !finalValidPassword(in.Password) {
		finalError(w, 400, "Input login tidak valid")
		return
	}
	c, e := s.data.credential(r.Context(), finalEmail(in.Email))
	if e != nil && !errors.Is(e, errFinalNotFound) {
		finalError(w, 503, "Login sementara tidak tersedia")
		return
	}
	// The adapter uses a dummy bcrypt verification for a missing account.
	ok := s.data.passwordOK(c.PasswordHash, in.Password)
	if e != nil || !ok || c.Email != finalEmail(in.Email) {
		finalError(w, 401, "Email atau kata sandi salah")
		return
	}
	u, e := s.scoped(r.Context(), c)
	if errors.Is(e, errFinalScope) || errors.Is(e, errFinalNotFound) {
		finalError(w, 401, "Email atau kata sandi salah")
		return
	}
	if e != nil {
		finalError(w, 503, "Login sementara tidak tersedia")
		return
	}
	t, e := finalToken()
	if e != nil {
		finalError(w, 500, "Gagal membuat sesi")
		return
	}
	if e = s.data.putSession(r.Context(), finalSession{ID: finalDigest(t), Email: u.Email, Expires: s.now().Add(finalSessionTTL), AuthVersion: c.AuthVersion}); e != nil {
		finalError(w, 503, "Gagal menyimpan sesi")
		return
	}
	finalJSON(w, 200, struct {
		User  FinalIdentity `json:"user"`
		Token string        `json:"token"`
	}{u, t})
}
func (s FinalServer) authenticate(r *http.Request) (FinalIdentity, string, error) {
	t, ok := finalBearer(r)
	if !ok {
		return FinalIdentity{}, "", errFinalScope
	}
	key := finalDigest(t)
	now := s.now()
	sess, e := s.data.session(r.Context(), key, now)
	if e != nil {
		return FinalIdentity{}, "", e
	}
	if sess.ID != key || !sess.Expires.After(now) || !finalValidEmail(sess.Email) {
		return FinalIdentity{}, "", errFinalScope
	}
	c, e := s.data.credential(r.Context(), sess.Email)
	if e != nil {
		return FinalIdentity{}, "", e
	}
	if c.Email != sess.Email || c.AuthVersion != sess.AuthVersion {
		return FinalIdentity{}, "", errFinalScope
	}
	u, e := s.scoped(r.Context(), c)
	return u, key, e
}
func (s FinalServer) auth(role string, fn func(http.ResponseWriter, *http.Request, FinalIdentity, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.marker(w, r) {
			return
		}
		u, key, e := s.authenticate(r)
		if errors.Is(e, errFinalNotFound) || errors.Is(e, errFinalScope) {
			finalError(w, 401, "Sesi tidak valid atau kedaluwarsa")
			return
		}
		if e != nil {
			finalError(w, 503, "Autentikasi sementara tidak tersedia")
			return
		}
		if u.MustChangePassword && r.URL.Path != "/api/auth/me" && r.URL.Path != "/api/auth/logout" && r.URL.Path != "/api/auth/password" {
			finalError(w, 403, "Ganti kata sandi sementara terlebih dahulu")
			return
		}
		if role != "" && role != u.Role {
			finalError(w, 403, "Akses ditolak")
			return
		}
		fn(w, r, u, key)
	}
}
func (s FinalServer) hierarchy(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	q := r.URL.Query()
	scope := "full"
	if v, ok := q["scope"]; ok {
		if len(v) != 1 || (v[0] != "full" && v[0] != "managed") {
			finalError(w, 400, "Scope wilayah tidak valid")
			return
		}
		scope = v[0]
	}
	if scope == "managed" && u.Role != finalRolePusat {
		finalError(w, 403, "Akses ditolak")
		return
	}
	d, e := s.data.directory(r.Context(), scope == "managed")
	if e != nil {
		finalError(w, 503, "Master wilayah belum tersedia")
		return
	}
	finalJSON(w, 200, d)
}
func (s FinalServer) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		if s.marker(w, r) {
			finalJSON(w, 200, map[string]string{"status": "ok", "database": s.database, "schema": s.schema, "version": "PG-003", "stage": "S1B-FINAL", "scope": "identity-directory-huria-pusat-reporting-analytics-target-org"})
		}
	})
	m.HandleFunc("POST /api/auth/login", s.login)
	m.HandleFunc("GET /api/auth/me", s.auth("", func(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
		finalJSON(w, 200, map[string]FinalIdentity{"user": u})
	}))
	m.HandleFunc("POST /api/auth/logout", s.auth("", func(w http.ResponseWriter, r *http.Request, _ FinalIdentity, key string) {
		if s.data.removeSession(r.Context(), key) != nil {
			finalError(w, 503, "Gagal mengakhiri sesi")
			return
		}
		finalJSON(w, 200, map[string]bool{"ok": true})
	}))
	m.HandleFunc("GET /api/keuangan/hierarchy", s.auth("", s.hierarchy))
	m.HandleFunc("GET /api/keuangan/pusat/decision-history", s.auth(finalRolePusat, s.decisionHistory))
	m.HandleFunc("GET /api/keuangan/pusat/target/cycles", s.auth(finalRolePusat, s.cycles))
	m.HandleFunc("GET /api/keuangan/pusat/forecast", s.auth(finalRolePusat, s.forecast))
	m.HandleFunc("GET /api/keuangan/pusat/decision-revision", s.auth(finalRolePusat, s.decisionRevision))
	s.registerHuriaCommands(m)
	s.registerHuriaReads(m)
	s.registerHuriaHistoryExports(m)
	s.registerPusatReporting(m)
	s.registerPusatReads(m)
	s.registerPusatOrg(m)
	// Never forward unmatched routes to legacy handlers (which include private
	// local/gross fields). Explicitly fail closed until those routes are built.
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { finalError(w, 404, "Endpoint final belum tersedia") })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if origin != "" {
			if origin != "http://localhost:5174" && origin != "http://127.0.0.1:5174" {
				finalError(w, 403, "Origin tidak diizinkan")
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-HKBP-Expected-Version, X-HKBP-Snapshot-Token")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Disposition, X-HKBP-Finance-Version, X-HKBP-Dataset-Day, X-HKBP-Snapshot-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		ctx, stop := context.WithTimeout(r.Context(), 30*time.Second)
		defer stop()
		// Single local runtime: serialize organization/password changes against
		// in-flight requests; durable intent additionally guards interrupted writes.
		if s.gate != nil {
			if r.Method == http.MethodPost && (strings.HasPrefix(r.URL.Path, finalOrgBase+"/") || r.URL.Path == "/api/auth/password") {
				s.gate.Lock()
				defer s.gate.Unlock()
			} else {
				s.gate.RLock()
				defer s.gate.RUnlock()
			}
		}
		if ctx.Err() != nil {
			finalError(w, 503, "Request kedaluwarsa")
			return
		}
		m.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Validate a dynamic hierarchy without fixed seed counts. Empty managed
// districts/ressorts are permitted for future onboarding. A managed child
// cannot have an unmanaged parent, and no ID may appear in two levels.
func finalValidateDirectory(d finalDirectory, managed bool) error {
	parents := map[string]finalDirectoryNode{"P-HKBP": {ID: "P-HKBP", Managed: true}}
	seen := map[string]bool{"P-HKBP": true}
	for _, nodes := range [][]finalDirectoryNode{d.Districts, d.Resorts, d.Huria} {
		next := map[string]finalDirectoryNode{}
		for _, n := range nodes {
			p, ok := parents[n.Parent]
			if !ok || strings.TrimSpace(n.ID) == "" || strings.TrimSpace(n.Name) == "" || seen[n.ID] || (n.Managed && !p.Managed) || (managed && !n.Managed) {
				return errors.New("Relasi master final tidak valid")
			}
			seen[n.ID] = true
			next[n.ID] = n
		}
		parents = next
	}
	return nil
}
