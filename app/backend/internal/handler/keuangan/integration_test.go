package keuanganhttp

import (
	"HKBP/internal/database"
	"HKBP/internal/domain/keuangan"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Integration test: only touches an EMPTY hkbp_keuangan_huria_test database. Opt-in explicitly.
func TestMongoIntegration(t *testing.T) {
	uri := os.Getenv("HKBP_KEUANGAN_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set HKBP_KEUANGAN_TEST_MONGO_URI to local test MongoDB")
	}
	db, err := database.Connect(uri, "hkbp_keuangan_huria_test")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	names, err := db.ListCollectionNames(ctx, bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) > 0 {
		t.Fatal("hkbp_keuangan_huria_test must be empty; refusing to overwrite")
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if e := db.Drop(c); e != nil {
			t.Error(e)
		}
	})
	// Test-only passwords, not the passwords of any dev/production account.
	for _, k := range []string{"HKBP_KEUANGAN_BALIGE_PASSWORD", "HKBP_KEUANGAN_SIMAREMARE_PASSWORD", "HKBP_KEUANGAN_PUSAT_PASSWORD"} {
		t.Setenv(k, "integration-test-only-123")
	}
	s := Server{DB: db}
	now := time.Now()
	if err = s.Seed(ctx, "../../../../../data/local/hierarchy.json", false, now); err != nil {
		t.Fatal(err)
	}
	for col, want := range map[string]int64{"pusat": 1, "distrik": 34, "resort": 858, "huria": 3869, "users": 3, "keuangan_huria": 2, "metadata": 1} {
		n, e := db.Collection(col).CountDocuments(ctx, bson.M{})
		if e != nil || n != want {
			t.Fatalf("%s: %d want %d (%v)", col, n, want, e)
		}
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	call := func(method, path, token string, body any, want int) []byte {
		t.Helper()
		var r io.Reader
		if body != nil {
			b, e := json.Marshal(body)
			if e != nil {
				t.Fatal(e)
			}
			r = bytes.NewReader(b)
		}
		req, e := http.NewRequest(method, ts.URL+path, r)
		if e != nil {
			t.Fatal(e)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", "application/json")
		res, e := ts.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		out, e := io.ReadAll(res.Body)
		if e != nil {
			t.Fatal(e)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, res.StatusCode, want, out)
		}
		return out
	}
	login := func(email string) string {
		var result struct {
			Token string `json:"token"`
		}
		b := call("POST", "/api/auth/login", "", map[string]string{"email": email, "password": "integration-test-only-123"}, 200)
		if e := json.Unmarshal(b, &result); e != nil || len(result.Token) != 64 {
			t.Fatal("invalid token", e)
		}
		return result.Token
	}
	a, b, p := login("balige@hkbp.test"), login("simaremarejae@hkbp.test"), login("pusat@hkbp.test")
	var fa, fb struct {
		Finance keuangan.Finance `json:"finance"`
	}
	if e := json.Unmarshal(call("GET", "/api/keuangan/finance", a, nil, 200), &fa); e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(call("GET", "/api/keuangan/finance", b, nil, 200), &fb); e != nil {
		t.Fatal(e)
	}
	if fa.Finance.ID != "H-1657" || fb.Finance.ID != "H-520" {
		t.Fatal("scope incorrect")
	}
	// Use an existing report in the previous (still open) month, then verify
	// replacement and cancellation against a fresh DB read. No dev data touched.
	previous := keuangan.Day(now.In(keuangan.WIB).AddDate(0, 0, -now.In(keuangan.WIB).Day()))[:7]
	var sample keuangan.Report
	for _, rep := range fa.Finance.Reports {
		if rep.Kind == keuangan.Expense && rep.Week[:7] == previous {
			sample = rep
			break
		}
	}
	if sample.Week == "" {
		t.Fatal("fixture previous month expense missing")
	}
	inputs := []keuangan.Input{}
	for _, row := range sample.Rows {
		inputs = append(inputs, keuangan.Input{ID: row.CategoryID, Amount: row.Amount, Checked: row.Checked})
	}
	call("POST", "/api/keuangan/report", a, Change{Version: fa.Finance.Version, Week: sample.Week, Kind: sample.Kind, Mode: "update", Rows: inputs}, 200)
	call("POST", "/api/keuangan/cancel-report", a, Change{Version: fa.Finance.Version + 1, Week: sample.Week, Kind: sample.Kind, Reason: "Integration test"}, 200)
	call("POST", "/api/keuangan/report", a, Change{Version: fa.Finance.Version + 2, Week: sample.Week, Kind: sample.Kind, Mode: "create", Rows: inputs}, 200)
	if e := json.Unmarshal(call("GET", "/api/keuangan/finance", a, nil, 200), &fa); e != nil {
		t.Fatal(e)
	}
	if fa.Finance.Version != 4 {
		t.Fatal("version did not advance")
	}
	var afterB struct {
		Finance keuangan.Finance `json:"finance"`
	}
	if e := json.Unmarshal(call("GET", "/api/keuangan/finance", b, nil, 200), &afterB); e != nil || afterB.Finance.Version != fb.Finance.Version {
		t.Fatal("scope isolation failed", e)
	}
	call("GET", "/api/keuangan/finance", "", nil, 401)
	call("GET", "/api/keuangan/finance", p, nil, 403)
	call("GET", "/api/keuangan/pusat?month="+keuangan.Day(now)[:7], a, nil, 403)
	call("GET", "/api/keuangan/pusat?month="+keuangan.Day(now)[:7], p, nil, 200)
	call("GET", "/api/keuangan/hierarchy", a, nil, 200)
	c := Change{Version: fa.Finance.Version, Kind: keuangan.Income, Name: "Kategori integrasi", Week: keuangan.Sunday(now)}
	call("POST", "/api/keuangan/category", a, c, 200)
	call("POST", "/api/keuangan/category", a, c, 409)
	call("POST", "/api/keuangan/category", a, map[string]any{"version": fa.Finance.Version + 1, "huria_id": "H-520"}, 400)
	call("GET", "/api/keuangan/month?month="+keuangan.Day(now)[:7], a, nil, 200)
	call("GET", "/api/keuangan/series?from="+keuangan.Day(now)[:7]+"&to="+keuangan.Day(now)[:7]+"&mode=week&kind=PEMASUKAN&basis=local", a, nil, 200)
	call("GET", "/api/keuangan/history", a, nil, 200)
	call("POST", "/api/keuangan/export", a, keuangan.ExportSelection{From: keuangan.Day(now)[:7], To: keuangan.Day(now)[:7], Tables: []string{"ringkasan", "mingguan"}}, 200)
	call("GET", "/api/keuangan/export?period="+keuangan.Day(now)[:4]+"&format=xlsx", a, nil, 200)
	call("POST", "/api/auth/logout", a, nil, 200)
	call("GET", "/api/keuangan/finance", a, nil, 401)
}
