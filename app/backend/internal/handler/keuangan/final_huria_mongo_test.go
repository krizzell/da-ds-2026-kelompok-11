package keuanganhttp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Opt-in end-to-end writes. This test never targets the developer database or
// legacy database. Test credentials and financial records are fixtures only.
func TestFinalHuriaMongoIntegration(t *testing.T) {
	uri := os.Getenv("HKBP_FINAL_TEST_MONGO_URI")
	if uri == "" {
		t.Skip("set explicit test URI and local master")
	}
	master := os.Getenv("HKBP_FINAL_TEST_MASTER")
	if master == "" {
		t.Fatal("HKBP_FINAL_TEST_MASTER required")
	}
	raw, e := os.ReadFile(master)
	if e != nil {
		t.Fatal("master unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	client, e := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second))
	if e != nil {
		t.Fatal("invalid Mongo config")
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		if client.Disconnect(c) != nil {
			t.Error("disconnect failed")
		}
	})
	if e = client.Ping(ctx, readpref.Primary()); e != nil {
		t.Fatal("Mongo unavailable")
	}
	var suffix [16]byte
	if _, e = rand.Read(suffix[:]); e != nil {
		t.Fatal(e)
	}
	db := client.Database("hkbp_keuangan_final_test_" + hex.EncodeToString(suffix[:]))
	names, e := db.ListCollectionNames(ctx, bson.M{})
	if e != nil || len(names) != 0 {
		t.Fatal("test namespace not empty; refuse writes")
	}
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if db.Drop(c) != nil {
			t.Error("test namespace cleanup failed")
		}
	})
	passwords := [3]string{"Test-only-Huria1!", "Test-only-Huria2!", "Test-only-Huria3!"}
	if created, e := seeder.InitializeFinal(ctx, db, raw, seeder.FinalOpenings{Balige: 300000, Simaremare: 700000}, passwords); e != nil || !created {
		t.Fatal("initialize test namespace", e)
	}
	api, e := NewFinalServer(db)
	if e != nil {
		t.Fatal(e)
	}
	if e = api.Ready(ctx); e != nil {
		t.Fatal(e)
	}
	h := api.Handler()
	a := finalLoginFixture(t, h, "balige@hkbp.test", passwords[0])
	b := finalLoginFixture(t, h, "simaremarejae@hkbp.test", passwords[1])
	p := finalLoginFixture(t, h, "pusat@hkbp.test", passwords[2])
	repo := store.FinalStore{DB: db}
	a0, b0 := huriaRead(t, h, a), huriaRead(t, h, b)
	if a0.Finance.ID != seeder.BaligeID || b0.Finance.ID != seeder.SimaremareID || a0.Balance.Cash != 300000 || b0.Balance.Cash != 700000 {
		t.Fatal("scope/opening")
	}
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", p, 403)
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance?huriaId="+seeder.SimaremareID, "", a, 400)
	fields := huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "tmp-child", Amount: 10000000, Checked: true}))
	fields["newCategories"] = []keuangan.NewCategory{{ID: "tmp-parent", Name: "Pelean Uji"}, {ID: "tmp-child", Name: "Rincian Uji", ParentID: "tmp-parent"}}
	pv := huriaOK(t, h, a, "preview-report", 1, fields)
	if !pv.Preview || pv.Finance.Version != 1 || pv.Balance.Cash != 4800000 || !reflect.DeepEqual(a0, huriaRead(t, h, a)) {
		t.Fatal("preview persisted or wrong nominal")
	}
	for _, col := range []string{store.Reports, store.Plans, store.Audit} {
		n, e := db.Collection(col).CountDocuments(ctx, bson.M{})
		if e != nil || n != 0 {
			t.Fatal("preview wrote", col, n, e)
		}
	}
	v := huriaOK(t, h, a, "report", 1, fields)
	child := huriaCategory(t, v, "Rincian Uji")
	if v.Finance.Version != 2 || v.Balance.Cash != 4800000 || v.Preview {
		t.Fatal("report commit")
	}
	actual, e := repo.Read(ctx, seeder.BaligeID)
	if e != nil || actual.Version != 2 || actual.Balance().Cash != 4800000 {
		t.Fatal("persisted report", e)
	}
	r, ok := actual.Report("2023-01-01", keuangan.Income)
	if !ok {
		t.Fatal("missing report")
	}
	var total, local, central int64
	for _, row := range r.Rows {
		total += row.Amount
		local += row.Local
		central += row.Central
	}
	if total != 10000000 || local != 4500000 || central != 5500000 {
		t.Fatal("stored allocation")
	}
	huriaPost(t, h, a, "report", 1, fields, 409)
	huriaPost(t, h, b, "rename", 1, map[string]any{"id": child.ID, "name": "Foreign edit"}, 400)
	v = huriaOK(t, h, a, "plan", 2, huriaPlan("2023-01", "create", huriaRows(keuangan.Input{ID: "E-LISTRIK", Amount: 2000000, Checked: true})))
	v = huriaOK(t, h, a, "report", 3, huriaReport("2023-01-01", keuangan.Expense, "create", huriaRows(keuangan.Input{ID: "E-LISTRIK", Amount: 1000000, Checked: true})))
	if v.Balance.Cash != 3800000 || v.Balance.Reserved != 1000000 || v.Balance.Available != 2800000 {
		t.Fatal("budget balance")
	}
	v = huriaOK(t, h, a, "facility-toggle", 4, map[string]any{"enabled": true})
	noChange := huriaOK(t, h, a, "facility-toggle", 5, map[string]any{"enabled": true})
	if noChange.Changed || noChange.Finance.Version != 5 || !noChange.FacilityActive {
		t.Fatal("toggle idempotence")
	}
	v = huriaOK(t, h, a, "facility-category", 5, map[string]any{"name": "Sewa Uji"})
	if !huriaCategory(t, v, "Sewa Uji").Facility {
		t.Fatal("facility")
	}
	for _, w := range keuangan.Weeks("2023-01")[1:] {
		v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport(w.ID, keuangan.Income, "create", huriaRows()))
	}
	// Real Pusat HTTP approval, against the same isolated test namespace.
	ready := pusatDetail(t, h, p, seeder.BaligeID, "2023-01")
	if !ready.Review.CanApprove || ready.Review.ReportedCentral == nil || *ready.Review.ReportedCentral != 5500000 {
		t.Fatal("central review fixture")
	}
	accepted := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", ready, "", 200))
	if !accepted.Changed || accepted.Review.AcceptedCentral == nil || *accepted.Review.AcceptedCentral != 5500000 {
		t.Fatal("real HTTP approval")
	}
	retry := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", ready, "", 200))
	if retry.Changed || retry.Review.Version != accepted.Review.Version {
		t.Fatal("duplicate approval committed")
	}
	next, e := repo.Read(ctx, seeder.BaligeID)
	if e != nil || next.Version != accepted.Review.Version {
		t.Fatal("persist HTTP approval", e)
	}
	rawStatus := huriaCheck(t, h, "GET", finalHuriaBase+"/acceptance?month=2023-01", "", a, 200)
	var status struct {
		Version    int64                          `json:"version"`
		Acceptance keuangan.HuriaAcceptanceStatus `json:"acceptance"`
	}
	if e = json.Unmarshal([]byte(rawStatus), &status); e != nil || status.Acceptance.Status != keuangan.CentralAccepted || status.Version != next.Version {
		t.Fatal("approval status", e)
	}
	huriaPost(t, h, a, "cancel-report", next.Version, map[string]any{"week": "2023-01-01", "kind": keuangan.Income, "reason": "test lock"}, 409)
	huriaPost(t, h, a, "report", next.Version, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows()), 409)
	v = huriaOK(t, h, a, "report", next.Version, huriaReport("2023-01-08", keuangan.Expense, "create", huriaRows()))
	if v.Finance.Version != next.Version+1 || !reflect.DeepEqual(b0, huriaRead(t, h, b)) {
		t.Fatal("expense independence / other Huria changed")
	}
	saved, e := repo.Read(ctx, seeder.BaligeID)
	if e != nil || saved.Version != v.Finance.Version {
		t.Fatal("final read", e)
	}
	if total, e := saved.RecognizedCentral(time.Now()); e != nil || total != 5500000 {
		t.Fatal("central recognition", total, e)
	}
	history, e := repo.History(ctx, seeder.BaligeID, 100)
	if e != nil || int64(len(history)) != saved.Version-1 || history[0].Change.Actor != "balige@hkbp.test" {
		t.Fatal("audit history", e)
	}
	if old, e := repo.ReadVersion(ctx, seeder.BaligeID, 1); e != nil || len(old.Reports) != 0 || old.Opening != 300000 {
		t.Fatal("historic version", e)
	}
	if e = api.Ready(ctx); e != nil {
		t.Fatal("nonempty runtime readiness", e)
	}
	// Read models must reconcile against actual published Mongo revisions and
	// leave the current state and immutable collections unchanged.
	t.Run("read-models", func(t *testing.T) {
		before := huriaRead(t, h, a)
		cols := []string{store.Heads, store.Opening, store.Reports, store.Plans, store.Closures, store.Audit, store.Categories, store.Facilities, store.Approvals, store.Targets}
		counts := map[string]int64{}
		for _, col := range cols {
			n, err := db.Collection(col).CountDocuments(ctx, bson.M{})
			if err != nil {
				t.Fatal("count before read", col, err)
			}
			counts[col] = n
		}
		d := huriaReadDashboard(t, h, a, "2023-01")
		if d.ID != seeder.BaligeID || d.Version != saved.Version || d.Dashboard.Month.Gross == nil || *d.Dashboard.Month.Gross != 10000000 || d.Dashboard.Month.Income.Reported != 5 || d.Dashboard.Month.ExpenseCoverage.Reported != 2 || d.Dashboard.Month.Expense == nil || *d.Dashboard.Month.Expense != 1000000 || d.Dashboard.Month.RecordedCash != 3800000 || d.Dashboard.Month.RemainingReserve != 1000000 {
			t.Fatal("dashboard reconciliation", d)
		}
		for _, basis := range []string{"gross", "local", "central"} {
			q := keuangan.FinalDatasetRequest{From: "2023-01-01", To: "2023-01-31", Mode: "month", Kind: keuangan.Income, Basis: basis, CategoryIDs: []string{child.ParentID, child.ID}}
			r := huriaReadDataset(t, h, a, readBody(t, q, false))
			want := map[string]int64{"gross": 10000000, "local": 4500000, "central": 5500000}[basis]
			if r.ID != seeder.BaligeID || r.Version != saved.Version || r.Dataset.Total.Value == nil || *r.Dataset.Total.Value != want || !r.Dataset.Total.Complete || len(r.Dataset.SelectedIDs) != 1 || r.Dataset.Periods[0].Coverage.Reported != 5 {
				t.Fatal("dataset reconciliation", r)
			}
			other := huriaReadDataset(t, h, b, readBody(t, q, true))
			if other.ID != seeder.SimaremareID || other.Dataset.Total.Value != nil || len(other.Dataset.Observations) != 0 {
				t.Fatal("dataset owner isolation", other)
			}
		}
		huriaCheck(t, h, "GET", finalHuriaBase+"/dashboard?month=2023-01", "", p, 403)
		huriaCheck(t, h, "POST", finalHuriaBase+"/dataset", `{}`, p, 403)
		if !reflect.DeepEqual(before, huriaRead(t, h, a)) {
			t.Fatal("read changed finance")
		}
		for _, col := range cols {
			n, err := db.Collection(col).CountDocuments(ctx, bson.M{})
			if err != nil || n != counts[col] {
				t.Fatal("read changed revision collection", col, n, err)
			}
		}
	})
	// Real Mongo history traverses the published audit chain. Downloads reuse
	// exactly the stored data queried by DatasetFinal. No financial writes.
	t.Run("history-exports", func(t *testing.T) {
		baseline := huriaRead(t, h, a)
		cols := []string{store.Heads, store.Opening, store.Reports, store.Plans, store.Closures, store.Audit, store.Categories, store.Facilities, store.Approvals, store.Targets}
		counts := map[string]int64{}
		for _, col := range cols {
			n, err := db.Collection(col).CountDocuments(ctx, bson.M{})
			if err != nil {
				t.Fatal(err)
			}
			counts[col] = n
		}
		expected := strconv.FormatInt(saved.Version, 10)
		page := readHistoryFixture(t, h, a, "/history?limit=2", expected)
		if page.ID != seeder.BaligeID || page.Version != saved.Version || len(page.Events) != 2 || page.NextBeforeVersion == nil || page.Events[0].Version != saved.Version || page.Events[1].Action != "PENERIMAAN_DITERIMA" || page.Events[1].Source != "PUSAT_HKBP" {
			t.Fatal("history page", page)
		}
		older := readHistoryFixture(t, h, a, "/history?limit=100&beforeVersion="+strconv.FormatInt(*page.NextBeforeVersion, 10), expected)
		if len(older.Events) != int(saved.Version)-3 || older.NextBeforeVersion != nil {
			t.Fatal("history pagination", older)
		}
		initial := readSnapshotFixture(t, h, a, "/history/version?version=1", expected)
		if initial.ID != seeder.BaligeID || initial.SnapshotVersion != 1 || initial.Version != saved.Version || !initial.ReadOnly || len(initial.Finance.Reports) != 0 || initial.Balance.Cash != 300000 {
			t.Fatal("initial snapshot", initial)
		}
		historic := readSnapshotFixture(t, h, a, "/history/version?version=2", expected)
		if historic.SnapshotVersion != 2 || historic.Balance.Cash != 4800000 || len(historic.Finance.Reports) != 1 {
			t.Fatal("stored snapshot", historic)
		}
		other := readHistoryFixture(t, h, b, "/history", "")
		if other.ID != seeder.SimaremareID || other.Version != 1 || len(other.Events) != 0 {
			t.Fatal("foreign history", other)
		}
		checkVersionResponse(t, h, "GET", finalHuriaBase+"/history/version?version=2", "", b, "", 400)
		checkVersionResponse(t, h, "GET", finalHuriaBase+"/history", "", p, "", 403)
		checkVersionResponse(t, h, "GET", finalHuriaBase+"/history/version?version=1", "", p, "", 403)
		checkVersionResponse(t, h, "GET", finalHuriaBase+"/history", "", a, "1", 409)
		for _, tc := range []struct{ kind, basis string }{{keuangan.Income, "gross"}, {keuangan.Income, "local"}, {keuangan.Income, "central"}, {keuangan.Expense, "gross"}} {
			q := keuangan.FinalDatasetRequest{From: "2023-01-01", To: "2023-01-31", Mode: "week", Kind: tc.kind, Basis: tc.basis}
			if tc.kind == keuangan.Income {
				q.CategoryIDs = []string{child.ParentID, child.ID}
			}
			body := readBody(t, q, q.CategoryIDs == nil)
			d := huriaReadDataset(t, h, a, body)
			checkExportCSV(t, checkVersionResponse(t, h, "POST", finalHuriaBase+"/export/csv", body, a, expected, 200), d)
			checkExportXLSX(t, checkVersionResponse(t, h, "POST", finalHuriaBase+"/export/xlsx", body, a, expected, 200), d)
			for _, format := range []string{"csv", "xlsx"} {
				checkVersionResponse(t, h, "POST", finalHuriaBase+"/export/"+format, body, p, "", 403)
				checkVersionResponse(t, h, "POST", finalHuriaBase+"/export/"+format, body, a, "1", 409)
			}
			// Explicitly empty selection stays empty in both download formats.
			none := strings.TrimSuffix(readBody(t, q, true), "}") + `,"categoryIds":[]}`
			nd := huriaReadDataset(t, h, a, none)
			checkExportCSV(t, checkVersionResponse(t, h, "POST", finalHuriaBase+"/export/csv", none, a, expected, 200), nd)
			checkExportXLSX(t, checkVersionResponse(t, h, "POST", finalHuriaBase+"/export/xlsx", none, a, expected, 200), nd)
		}
		if !reflect.DeepEqual(baseline, huriaRead(t, h, a)) || !reflect.DeepEqual(b0, huriaRead(t, h, b)) {
			t.Fatal("history/export changed state")
		}
		for _, col := range cols {
			n, err := db.Collection(col).CountDocuments(ctx, bson.M{})
			if err != nil || n != counts[col] {
				t.Fatal("history/export changed collection", col, n, err)
			}
		}
	})
	// Exercise reopen/correction/reapproval through actual HTTP and storage.
	t.Run("pusat-reporting", func(t *testing.T) {
		before := huriaRead(t, h, a)
		other := huriaRead(t, h, b)
		path := finalPusatReportingBase + "/review?huriaId=" + seeder.BaligeID + "&month=2023-01"
		huriaCheck(t, h, "GET", path, "", a, 403)
		huriaCheck(t, h, "GET", finalPusatReportingBase+"/review?huriaId=H-1&month=2023-01", "", p, 404)
		raw := huriaCheck(t, h, "GET", finalPusatReportingBase+"?month=2023-01", "", p, 200)
		pusatNoPrivate(t, raw)
		var list finalReportingList
		if err := json.Unmarshal([]byte(raw), &list); err != nil || list.TotalManaged != 2 || len(list.Rows) != 2 {
			t.Fatal("managed report list", err)
		}
		for _, r := range list.Rows {
			if r.Huria.ID == seeder.SimaremareID && (r.Report.Status != keuangan.CentralNotReported || r.Report.ReportedCentral != nil || r.Report.AcceptedCentral != nil) {
				t.Fatal("missing data treated as zero")
			}
		}
		accepted := pusatDetail(t, h, p, seeder.BaligeID, "2023-01")
		if !accepted.CanReopen || accepted.Review.Version != before.Finance.Version || accepted.Review.AcceptedCentral == nil || *accepted.Review.AcceptedCentral != 5500000 {
			t.Fatal("accepted state")
		}
		pusatCmd(t, h, a, "reopen", accepted, "Unauthorized", 403)
		reopened := pusatDecodeDetail(t, pusatCmd(t, h, p, "reopen", accepted, "Koreksi uji integrasi", 200))
		if reopened.Review.Status != keuangan.CentralReopened || reopened.Review.AcceptedCentral != nil || reopened.Decision.ReopenReason != "Koreksi uji integrasi" {
			t.Fatal("reopen state")
		}
		state, err := repo.Read(ctx, seeder.BaligeID)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := state.RecognizedCentral(time.Now()); err != nil || n != 0 {
			t.Fatal("receipt not reversed", n, err)
		}
		pusatCmd(t, h, p, "reopen", accepted, "Stale", 409)
		v := huriaOK(t, h, a, "report", reopened.Review.Version, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows(keuangan.Input{ID: child.ID, Amount: 12000000, Checked: true})))
		review := pusatDetail(t, h, p, seeder.BaligeID, "2023-01")
		if review.Review.Version != v.Finance.Version || !review.Review.CanApprove {
			t.Fatal("corrected review")
		}
		final := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", review, "", 200))
		if final.Review.AcceptedCentral == nil || *final.Review.AcceptedCentral != 6600000 || final.Review.Sequence != 3 {
			t.Fatal("reapproval")
		}
		state, err = repo.Read(ctx, seeder.BaligeID)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := state.RecognizedCentral(time.Now()); err != nil || n != 6600000 {
			t.Fatal("receipt double count", n, err)
		}
		old, err := repo.ReadVersion(ctx, seeder.BaligeID, accepted.Review.Version)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := old.RecognizedCentral(time.Now()); err != nil || n != 5500000 {
			t.Fatal("old approval overwritten", n, err)
		}
		if !reflect.DeepEqual(other, huriaRead(t, h, b)) {
			t.Fatal("foreign owner changed")
		}
		if err = api.Ready(ctx); err != nil {
			t.Fatal("runtime after reapproval", err)
		}
	})
	t.Run("pusat-analytics-target", func(t *testing.T) { testFinalPusatAnalyticsMongo(t, ctx, db, h, a, b, p) })
	t.Run("org-lifecycle", func(t *testing.T) { testFinalOrgMongo(t, ctx, db, api, h, a, p) })
	for _, token := range []string{a, b, p} {
		huriaCheck(t, h, "POST", "/api/auth/logout", "", token, 200)
	}
}
