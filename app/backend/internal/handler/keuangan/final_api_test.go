package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// In-memory interface tests exercise the same HTTP handlers as the Mongo adapter.
// No actual passwords, emails or private financial records are used.
type finalFakeAPI struct {
	ready                        bool
	accounts                     map[string]finalCredential
	sessions                     map[string]finalSession
	managed                      map[string]bool
	fail                         string
	passwordChecks               int
	financeMu                    sync.Mutex
	finances                     map[string]keuangan.Finance
	financeReads, financeCommits int
	commitError                  error
	changes                      []keuangan.Audit
	historic                     map[string]map[int64]keuangan.Finance
	events                       map[string][]store.FinalHistoryEvent
	historyError                 error
}

func (f *finalFakeAPI) readyMarker(context.Context) error {
	if !f.ready {
		return errors.New("marker not ready")
	}
	return nil
}
func (f *finalFakeAPI) startup(ctx context.Context) error { return f.readyMarker(ctx) }
func (f *finalFakeAPI) credential(_ context.Context, email string) (finalCredential, error) {
	if f.fail == "account" {
		return finalCredential{}, errors.New("private mongo URI")
	}
	c, ok := f.accounts[email]
	if !ok {
		return c, errFinalNotFound
	}
	return c, nil
}
func (f *finalFakeAPI) scope(_ context.Context, u FinalIdentity) (FinalIdentity, error) {
	if u.Role == finalRoleHuria && !f.managed[u.HuriaID] {
		return FinalIdentity{}, errFinalScope
	}
	return u, nil
}
func (f *finalFakeAPI) passwordOK(hash, pass string) bool {
	f.passwordChecks++
	return hash == "fixture-hash" && pass == "FixturePass!"
}
func (f *finalFakeAPI) putSession(_ context.Context, s finalSession) error {
	if f.fail == "put" {
		return errors.New("private driver detail")
	}
	f.sessions[s.ID] = s
	return nil
}
func (f *finalFakeAPI) session(_ context.Context, key string, now time.Time) (finalSession, error) {
	if f.fail == "session" {
		return finalSession{}, errors.New("private driver detail")
	}
	s, ok := f.sessions[key]
	if !ok || !s.Expires.After(now) {
		return finalSession{}, errFinalNotFound
	}
	return s, nil
}
func (f *finalFakeAPI) removeSession(_ context.Context, key string) error {
	if f.fail == "delete" {
		return errors.New("private driver detail")
	}
	delete(f.sessions, key)
	return nil
}
func (f *finalFakeAPI) directory(_ context.Context, managed bool) (finalDirectory, error) {
	d := finalDirectory{Source: "TEST", Scope: "full", Districts: []finalDirectoryNode{{ID: "D1", Name: "D1", Parent: "P-HKBP", Managed: true}, {ID: "D2", Name: "D2", Parent: "P-HKBP"}}, Resorts: []finalDirectoryNode{{ID: "R1", Name: "R1", Parent: "D1", Managed: true}, {ID: "R2", Name: "R2", Parent: "D2"}}, Huria: []finalDirectoryNode{{ID: "H1", Name: "H1", Parent: "R1", Managed: true}, {ID: "H2", Name: "H2", Parent: "R1", Managed: true}, {ID: "H3", Name: "H3", Parent: "R2"}}}
	if managed {
		d.Scope = "managed"
		d.Districts = d.Districts[:1]
		d.Resorts = d.Resorts[:1]
		d.Huria = d.Huria[:2]
	}
	return d, finalValidateDirectory(d, managed)
}
func newFinalFake(t *testing.T) (*finalFakeAPI, FinalServer, *time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	f := &finalFakeAPI{ready: true, accounts: map[string]finalCredential{}, sessions: map[string]finalSession{}, managed: map[string]bool{"H1": true, "H2": true}}
	for _, u := range []FinalIdentity{{Email: "a@test.invalid", Name: "A", Role: finalRoleHuria, HuriaID: "H1"}, {Email: "b@test.invalid", Name: "B", Role: finalRoleHuria, HuriaID: "H2"}, {Email: "center@test.invalid", Name: "Center", Role: finalRolePusat}} {
		f.accounts[u.Email] = finalCredential{FinalIdentity: u, PasswordHash: "fixture-hash"}
	}
	return f, FinalServer{data: f, now: func() time.Time { return now }, database: "test", schema: "test-schema"}, &now
}
func finalRequest(h http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func finalLoginFixture(t *testing.T, h http.Handler, email, pass string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": pass})
	w := finalRequest(h, "POST", "/api/auth/login", string(body), "")
	if w.Code != 200 {
		t.Fatalf("login %d: %s", w.Code, w.Body.String())
	}
	var out struct {
		Token string        `json:"token"`
		User  FinalIdentity `json:"user"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil || len(out.Token) != 64 || out.User.Email != finalEmail(email) {
		t.Fatal("response", e)
	}
	if strings.Contains(w.Body.String(), "passwordHash") || strings.Contains(w.Body.String(), "fixture-hash") {
		t.Fatal("credential leaked")
	}
	return out.Token
}
func TestFinalAPIIdentityLifecycle(t *testing.T) {
	f, s, now := newFinalFake(t)
	h := s.Handler()
	if e := s.Ready(context.Background()); e != nil {
		t.Fatal(e)
	}
	a := finalLoginFixture(t, h, " A@Test.Invalid ", "FixturePass!")
	b := finalLoginFixture(t, h, "b@test.invalid", "FixturePass!")
	if a == b || len(f.sessions) != 2 {
		t.Fatal("session collision")
	}
	sess := f.sessions[finalDigest(a)]
	if sess.Email != "a@test.invalid" || sess.ID == a || sess.Expires != now.Add(finalSessionTTL) {
		t.Fatal("session contract")
	}
	if _, ok := f.sessions[a]; ok {
		t.Fatal("raw token persisted")
	}
	for _, v := range []struct{ token, id string }{{a, "H1"}, {b, "H2"}} {
		w := finalRequest(h, "GET", "/api/auth/me", "", v.token)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"idHuria":"`+v.id+`"`) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if w := finalRequest(h, "POST", "/api/auth/logout", "", a); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w := finalRequest(h, "GET", "/api/auth/me", "", a); w.Code != 401 {
		t.Fatal("logout not revoked")
	}
	if w := finalRequest(h, "GET", "/api/auth/me", "", b); w.Code != 200 {
		t.Fatal("other session affected")
	}
	*now = now.Add(finalSessionTTL)
	if w := finalRequest(h, "GET", "/api/auth/me", "", b); w.Code != 401 {
		t.Fatal("expired session allowed")
	}
}
func TestFinalAPILoginRejectsInvalidInput(t *testing.T) {
	f, s, _ := newFinalFake(t)
	h := s.Handler()
	for _, x := range []struct {
		name, body string
		code       int
	}{{"malformed", "{", 400}, {"trailing", `{"email":"a@test.invalid","password":"FixturePass!"} {}`, 400}, {"role-injection", `{"email":"a@test.invalid","password":"FixturePass!","role":"PUSAT_HKBP"}`, 400}, {"weak", `{"email":"a@test.invalid","password":"short"}`, 400}, {"long", `{"email":"a@test.invalid","password":"` + strings.Repeat("A", 73) + `"}`, 400}, {"oversize", strings.Repeat(" ", 17<<10) + `{}`, 400}, {"unknown", `{"email":"missing@test.invalid","password":"FixturePass!"}`, 401}, {"wrong", `{"email":"a@test.invalid","password":"WrongPassword!"}`, 401}} {
		t.Run(x.name, func(t *testing.T) {
			w := finalRequest(h, "POST", "/api/auth/login", x.body, "")
			if w.Code != x.code {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
	if len(f.sessions) != 0 || f.passwordChecks != 2 {
		t.Fatal("invalid input issued session or bypassed dummy verification")
	}
}
func TestFinalAPIRoleAndDirectory(t *testing.T) {
	_, s, _ := newFinalFake(t)
	h := s.Handler()
	a := finalLoginFixture(t, h, "a@test.invalid", "FixturePass!")
	p := finalLoginFixture(t, h, "center@test.invalid", "FixturePass!")
	for _, x := range []struct {
		token, path string
		code, count int
	}{{a, "/api/keuangan/hierarchy", 200, 3}, {p, "/api/keuangan/hierarchy?scope=full", 200, 3}, {p, "/api/keuangan/hierarchy?scope=managed", 200, 2}, {a, "/api/keuangan/hierarchy?scope=managed", 403, 0}, {p, "/api/keuangan/hierarchy?scope=bad", 400, 0}, {p, "/api/keuangan/hierarchy?scope=full&scope=managed", 400, 0}, {"", "/api/keuangan/hierarchy", 401, 0}} {
		w := finalRequest(h, "GET", x.path, "", x.token)
		if w.Code != x.code {
			t.Fatal(x, w.Code, w.Body.String())
		}
		if x.code == 200 {
			var d finalDirectory
			if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil || len(d.Huria) != x.count {
				t.Fatal("directory mismatch", e)
			}
			for _, bad := range []string{"passwordHash", "gross", "central", "local", "opening", "amount", "reports", "target"} {
				if strings.Contains(w.Body.String(), `"`+bad+`"`) {
					t.Fatal("private field", bad)
				}
			}
		}
	}
	// The role middleware will also be reused by the future finance endpoints.
	wrapped := s.auth(finalRolePusat, func(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
		finalJSON(w, 200, map[string]bool{"ok": true})
	})
	if finalRequest(wrapped, "GET", "/", "", a).Code != 403 || finalRequest(wrapped, "GET", "/", "", p).Code != 200 {
		t.Fatal("RBAC")
	}
}
func TestFinalAPIMembershipAndDisabledRevocation(t *testing.T) {
	f, s, _ := newFinalFake(t)
	h := s.Handler()
	a := finalLoginFixture(t, h, "a@test.invalid", "FixturePass!")
	f.managed["H1"] = false
	if finalRequest(h, "GET", "/api/auth/me", "", a).Code != 401 {
		t.Fatal("inactive membership accepted")
	}
	f.managed["H1"] = true
	c := f.accounts["a@test.invalid"]
	c.Disabled = true
	f.accounts[c.Email] = c
	if finalRequest(h, "GET", "/api/auth/me", "", a).Code != 401 {
		t.Fatal("disabled account accepted")
	}
	c.Disabled = false
	c.Role = "ADMIN"
	f.accounts[c.Email] = c
	if finalRequest(h, "GET", "/api/auth/me", "", a).Code != 401 {
		t.Fatal("legacy role accepted")
	}
}
func TestFinalAPIFailClosedAndSafeErrors(t *testing.T) {
	f, s, _ := newFinalFake(t)
	h := s.Handler()
	a := finalLoginFixture(t, h, "a@test.invalid", "FixturePass!")
	f.ready = false
	if s.Ready(context.Background()) == nil {
		t.Fatal("ready marker ignored")
	}
	for _, path := range []string{"/api/health", "/api/auth/me", "/api/keuangan/hierarchy"} {
		if finalRequest(h, "GET", path, "", a).Code != 503 {
			t.Fatal(path)
		}
	}
	f.ready = true
	for _, stage := range []string{"account", "put"} {
		f.fail = stage
		w := finalRequest(h, "POST", "/api/auth/login", `{"email":"a@test.invalid","password":"FixturePass!"}`, "")
		if w.Code != 503 || strings.Contains(w.Body.String(), "private") || len(f.sessions) != 1 {
			t.Fatal("unsafe login failure", w.Code, w.Body.String())
		}
	}
	f.fail = "session"
	if w := finalRequest(h, "GET", "/api/auth/me", "", a); w.Code != 503 || strings.Contains(w.Body.String(), "private") {
		t.Fatal("unsafe error")
	}
	f.fail = "delete"
	if w := finalRequest(h, "POST", "/api/auth/logout", "", a); w.Code != 503 || len(f.sessions) != 1 {
		t.Fatal("false logout success")
	}
	f.fail = ""
	if w := finalRequest(h, "GET", "/api/health", "", ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"stage":"S1B-FINAL"`) {
		t.Fatal("health scope")
	}
}
func TestFinalAPICORSAndNoLegacyFallback(t *testing.T) {
	_, s, _ := newFinalFake(t)
	h := s.Handler()
	p := finalLoginFixture(t, h, "center@test.invalid", "FixturePass!")
	for _, path := range []string{"/api/keuangan/pusat", "/api/keuangan/finance", "/api/keuangan/history", "/api/keuangan/export", "/api/keuangan/report", "/api/analytics/ml/predict"} {
		if w := finalRequest(h, "GET", path, "", p); w.Code != 404 {
			t.Fatal("legacy fallback", path, w.Code)
		}
	}
	for _, origin := range []string{"http://localhost:5174", "http://127.0.0.1:5174", "https://not-allowed.invalid"} {
		r := httptest.NewRequest("OPTIONS", "/api/auth/login", nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if strings.HasPrefix(origin, "https:") {
			if w.Code != 403 || w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("CORS bypass")
			}
		} else if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != origin {
			t.Fatal("CORS failed")
		}
	}
	r := httptest.NewRequest("GET", "/api/auth/me", nil)
	r.Header.Add("Authorization", "Bearer "+p)
	r.Header.Add("Authorization", "Bearer "+p)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("duplicate authorization accepted")
	}
}
func TestFinalAPIDynamicHierarchyValidation(t *testing.T) {
	f, _, _ := newFinalFake(t)
	d, e := f.directory(context.Background(), true)
	if e != nil {
		t.Fatal(e)
	}
	d.Districts = append(d.Districts, finalDirectoryNode{ID: "D3", Name: "New district", Parent: "P-HKBP", Managed: true})
	d.Resorts = append(d.Resorts, finalDirectoryNode{ID: "R3", Name: "New ressort", Parent: "D3", Managed: true})
	if e = finalValidateDirectory(d, true); e != nil {
		t.Fatal("new empty branch rejected", e)
	}
	for _, k := range []string{"orphan", "duplicate", "unmanaged"} {
		t.Run(k, func(t *testing.T) {
			x := d
			x.Huria = append([]finalDirectoryNode{}, d.Huria...)
			switch k {
			case "orphan":
				x.Huria[0].Parent = "missing"
			case "duplicate":
				x.Huria[0].ID = "D3"
			case "unmanaged":
				x.Huria[0].Managed = false
			}
			if finalValidateDirectory(x, true) == nil {
				t.Fatal("invalid directory accepted")
			}
		})
	}
}
