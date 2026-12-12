package keuanganhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
)

func (f *finalFakeAPI) finance(_ context.Context, hid string) (keuangan.Finance, error) {
	f.financeMu.Lock()
	defer f.financeMu.Unlock()
	f.financeReads++
	v, ok := f.finances[hid]
	if !ok {
		return keuangan.Finance{}, errFinalNotFound
	}
	return keuangan.Clone(v), nil
}
func (f *finalFakeAPI) commitFinance(_ context.Context, before, next keuangan.Finance, a keuangan.Audit) error {
	f.financeMu.Lock()
	defer f.financeMu.Unlock()
	if f.commitError != nil {
		return f.commitError
	}
	old, ok := f.finances[before.ID]
	if !ok || old.Version != before.Version {
		return store.ErrConflict
	}
	if before.ID != next.ID || next.Version != before.Version+1 {
		return errors.New("bad transition")
	}
	if f.historic == nil {
		f.historic = map[string]map[int64]keuangan.Finance{}
		f.events = map[string][]store.FinalHistoryEvent{}
	}
	if f.historic[before.ID] == nil {
		f.historic[before.ID] = map[int64]keuangan.Finance{}
	}
	f.historic[before.ID][before.Version] = keuangan.Clone(before)
	f.events[before.ID] = append(f.events[before.ID], store.FinalHistoryEvent{Version: next.Version, Change: a})
	f.finances[next.ID] = keuangan.Clone(next)
	f.financeCommits++
	f.changes = append(f.changes, a)
	return nil
}
func newHuriaFixture(t *testing.T) (*finalFakeAPI, FinalServer, *time.Time, http.Handler, string, string, string) {
	t.Helper()
	f, s, now := newFinalFake(t)
	f.finances = map[string]keuangan.Finance{}
	for i, id := range []string{"H1", "H2"} {
		v, e := keuangan.NewFinalFinance(id, "2023-01-01", int64(300000+i*400000))
		if e != nil {
			t.Fatal(e)
		}
		f.finances[id] = v
	}
	h := s.Handler()
	a := finalLoginFixture(t, h, "a@test.invalid", "FixturePass!")
	b := finalLoginFixture(t, h, "b@test.invalid", "FixturePass!")
	p := finalLoginFixture(t, h, "center@test.invalid", "FixturePass!")
	return f, s, now, h, a, b, p
}
func huriaBody(t *testing.T, version int64, fields map[string]any) string {
	t.Helper()
	m := map[string]any{"version": version}
	for k, v := range fields {
		m[k] = v
	}
	b, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func huriaRows(rows ...keuangan.Input) []keuangan.Input { return append([]keuangan.Input{}, rows...) }
func huriaReport(week, kind, mode string, rows []keuangan.Input) map[string]any {
	return map[string]any{"week": week, "kind": kind, "mode": mode, "rows": rows}
}
func huriaPlan(month, mode string, rows []keuangan.Input) map[string]any {
	return map[string]any{"month": month, "kind": keuangan.Expense, "mode": mode, "rows": rows}
}
func huriaCheck(t *testing.T, h http.Handler, method, path, body, token string, status int) string {
	t.Helper()
	w := finalRequest(h, method, path, body, token)
	if w.Code != status {
		t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w.Body.String()
}
func huriaView(t *testing.T, raw string) finalHuriaResponse {
	t.Helper()
	var v finalHuriaResponse
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.Finance.ID == "" || v.Ruleset != keuangan.FinalRuleset {
		t.Fatalf("invalid state response: %v", e)
	}
	return v
}
func huriaRead(t *testing.T, h http.Handler, token string) finalHuriaResponse {
	return huriaView(t, huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", token, 200))
}
func huriaPost(t *testing.T, h http.Handler, token, action string, version int64, body map[string]any, status int) string {
	return huriaCheck(t, h, "POST", finalHuriaBase+"/commands/"+action, huriaBody(t, version, body), token, status)
}
func huriaOK(t *testing.T, h http.Handler, token, action string, version int64, body map[string]any) finalHuriaResponse {
	return huriaView(t, huriaPost(t, h, token, action, version, body, 200))
}
func huriaCategory(t *testing.T, v finalHuriaResponse, name string) keuangan.Category {
	t.Helper()
	for _, c := range v.Finance.Categories {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("category %s not found", name)
	return keuangan.Category{}
}
func huriaReportAt(t *testing.T, v finalHuriaResponse, week, kind string) keuangan.Report {
	t.Helper()
	for _, r := range v.Finance.Reports {
		if r.Week == week && r.Kind == kind {
			return r
		}
	}
	t.Fatal("report not found", week, kind)
	return keuangan.Report{}
}

func TestFinalHuriaOwnershipAndAllowlist(t *testing.T) {
	f, _, _, h, a, b, p := newHuriaFixture(t)
	for _, path := range []string{"/finance", "/acceptance?month=2026-11"} {
		huriaCheck(t, h, "GET", finalHuriaBase+path, "", "", 401)
		huriaCheck(t, h, "GET", finalHuriaBase+path, "", p, 403)
	}
	if f.financeReads != 0 {
		t.Fatal("unauthorized read reached storage")
	}
	va, vb := huriaRead(t, h, a), huriaRead(t, h, b)
	if va.Finance.ID != "H1" || vb.Finance.ID != "H2" || va.Balance.Cash != 300000 || vb.Balance.Cash != 700000 || va.FacilityActive || vb.FacilityActive {
		t.Fatal("scope incorrect")
	}
	for _, action := range []string{"category", "facility-toggle", "facility-category", "reactivate", "rename", "disable", "preview-report", "report", "preview-plan", "plan", "cancel-report", "cancel-plan", "close", "reopen"} {
		huriaCheck(t, h, "POST", finalHuriaBase+"/commands/"+action, `{}`, p, 403)
	}
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance?huriaId=H2", "", a, 400)
	huriaCheck(t, h, "POST", finalHuriaBase+"/commands/category?huriaId=H2", `{}`, a, 400)
	huriaCheck(t, h, "POST", finalHuriaBase+"/commands/central-approve", `{}`, a, 404)
	huriaCheck(t, h, "GET", "/api/keuangan/finance", "", a, 404)
	huriaCheck(t, h, "POST", finalHuriaBase+"/commands/category", `{"version":1,"kind":"PEMASUKAN","name":"New","huriaId":"H2"}`, a, 400)
	if f.financeCommits != 0 {
		t.Fatal("unauthorized commit")
	}
	f.finances["H1"] = f.finances["H2"]
	huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", a, 503)
}
func TestFinalHuriaStrictCommandInput(t *testing.T) {
	f, _, _, h, a, _, _ := newHuriaFixture(t)
	bad := []string{
		`null`, `[]`, `{}`, `{"version":0,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[]}`,
		`{"version":1,"version":2,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":null}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create"}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","checked":true}]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":5}]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":1,"checked":false}]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":1.5,"checked":true}]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":-1,"checked":true}]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":1,"checked":true,"central":999}]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[{"id":"I-1A","amount":1,"Amount":2,"checked":true}]}`,
		`{"version":1,"week":"2023-01-1","kind":"PEMASUKAN","mode":"create","rows":[]}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[]} {}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[],"actor":"Pusat"}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[],"reason":"` + strings.Repeat("x", 501) + `"}`,
		`{"version":1,"week":"2023-01-01","kind":"PEMASUKAN","mode":"create","rows":[],"reason":"` + strings.Repeat("x", finalHuriaMaxBody) + `"}`,
	}
	for i, body := range bad {
		w := finalRequest(h, "POST", finalHuriaBase+"/commands/report", body, a)
		if w.Code != 400 {
			t.Fatalf("bad input %d accepted: %d", i, w.Code)
		}
	}
	if f.financeReads != 0 || f.financeCommits != 0 {
		t.Fatal("bad shape reached storage")
	}
	for _, path := range []string{"/acceptance", "/acceptance?month=2026-11&month=2026-12", "/acceptance?month=2027-01", "/acceptance?month=2026-1", "/acceptance?month=2026-11&huriaId=H2", "/acceptance?month=%ZZ"} {
		huriaCheck(t, h, "GET", finalHuriaBase+path, "", a, 400)
	}
	v := huriaOK(t, h, a, "report", 1, huriaReport("2023-01-01", keuangan.Income, "create", huriaRows()))
	if v.Finance.Version != 2 || keuangan.Sum(v.Finance.Reports[0].Rows) != 0 || v.Finance.Reports[0].Rows == nil {
		t.Fatal("explicit zero report")
	}
}
func TestFinalHuriaCategoryLifecycle(t *testing.T) {
	f, _, _, h, a, b, _ := newHuriaFixture(t)
	v := huriaOK(t, h, a, "category", 1, map[string]any{"name": "Pelean Khusus", "kind": keuangan.Income})
	parent := huriaCategory(t, v, "Pelean Khusus")
	v = huriaOK(t, h, a, "category", 2, map[string]any{"name": "Pelean Anak", "kind": keuangan.Income, "parentId": parent.ID})
	child := huriaCategory(t, v, "Pelean Anak")
	if child.ParentID != parent.ID || !strings.HasPrefix(child.ID, "C-") {
		t.Fatal("parent or generated ID")
	}
	huriaPost(t, h, a, "category", 3, map[string]any{"name": "Third", "kind": keuangan.Income, "parentId": child.ID}, 400)
	huriaPost(t, h, a, "disable", 3, map[string]any{"id": parent.ID}, 400)
	v = huriaOK(t, h, a, "rename", 3, map[string]any{"id": child.ID, "name": "Pelean Anak Baru"})
	if huriaCategory(t, v, "Pelean Anak Baru").ID != child.ID {
		t.Fatal("ID changed")
	}
	v = huriaOK(t, h, a, "disable", 4, map[string]any{"id": child.ID})
	if huriaCategory(t, v, "Pelean Anak Baru").Until == "" {
		t.Fatal("disable")
	}
	v = huriaOK(t, h, a, "reactivate", 5, map[string]any{"id": child.ID})
	if huriaCategory(t, v, "Pelean Anak Baru").Until != "" {
		t.Fatal("reactivate")
	}
	huriaPost(t, h, b, "rename", 1, map[string]any{"id": child.ID, "name": "foreign"}, 400)
	if f.financeCommits != 5 || huriaRead(t, h, b).Finance.Version != 1 {
		t.Fatal("category isolation")
	}
}
func TestFinalHuriaFacilityMixedAllocation(t *testing.T) {
	f, _, now, h, a, b, _ := newHuriaFixture(t)
	huriaPost(t, h, a, "facility-category", 1, map[string]any{"name": "Sewa Aula"}, 400)
	v := huriaOK(t, h, a, "facility-toggle", 1, map[string]any{"enabled": true})
	if !v.FacilityActive || v.Finance.Version != 2 {
		t.Fatal("toggle")
	}
	v = huriaOK(t, h, a, "facility-toggle", 2, map[string]any{"enabled": true})
	if v.Changed || v.Finance.Version != 2 || f.financeCommits != 1 {
		t.Fatal("toggle no-op")
	}
	v = huriaOK(t, h, a, "facility-category", 2, map[string]any{"name": "Sewa Aula"})
	c := huriaCategory(t, v, "Sewa Aula")
	if !c.Facility || c.ParentID != keuangan.FacilityRootID {
		t.Fatal("facility classification")
	}
	*now = time.Date(2026, 12, 21, 8, 0, 0, 0, time.UTC)
	a = finalLoginFixture(t, h, "a@test.invalid", "FixturePass!")
	fields := huriaReport("2026-12-13", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 10000000, Checked: true}, keuangan.Input{ID: c.ID, Amount: 2000000, Checked: true}))
	pv := huriaOK(t, h, a, "preview-report", 3, fields)
	if !pv.Preview || pv.Finance.Version != 3 || pv.Balance.Cash != 6800000 || len(huriaRead(t, h, a).Finance.Reports) != 0 {
		t.Fatal("preview")
	}
	v = huriaOK(t, h, a, "report", 3, fields)
	var local, central int64
	for _, r := range huriaReportAt(t, v, "2026-12-13", keuangan.Income).Rows {
		local += r.Local
		central += r.Central
	}
	if v.Preview || v.Finance.Version != 4 || local != 6500000 || central != 5500000 || v.Balance.Cash != 6800000 {
		t.Fatal("allocation")
	}
	v = huriaOK(t, h, a, "facility-toggle", 4, map[string]any{"enabled": false})
	if v.FacilityActive || len(v.Finance.Reports) != 1 || v.Balance.Cash != 6800000 {
		t.Fatal("facility history")
	}
	*now = time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	a = finalLoginFixture(t, h, "a@test.invalid", "FixturePass!")
	b = finalLoginFixture(t, h, "b@test.invalid", "FixturePass!")
	huriaPost(t, h, a, "report", 5, huriaReport("2026-12-27", keuangan.Income, "create", huriaRows(keuangan.Input{ID: c.ID, Amount: 1, Checked: true})), 400)
	if huriaRead(t, h, b).FacilityActive || f.financeCommits != 4 {
		t.Fatal("facility isolation")
	}
}
func TestFinalHuriaInlinePreviewAndRevision(t *testing.T) {
	f, _, _, h, a, _, _ := newHuriaFixture(t)
	fields := huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "tmp-child", Amount: 1000000, Checked: true}))
	fields["newCategories"] = []keuangan.NewCategory{{ID: "tmp-parent", Name: "Pelean Baru"}, {ID: "tmp-child", Name: "Rincian Baru", ParentID: "tmp-parent"}}
	bad := huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "tmp-parent", Amount: 100, Checked: true}))
	bad["newCategories"] = fields["newCategories"]
	huriaPost(t, h, a, "report", 1, bad, 400)
	if len(huriaRead(t, h, a).Finance.Categories) != 17 || f.financeCommits != 0 {
		t.Fatal("partial category")
	}
	pv := huriaOK(t, h, a, "preview-report", 1, fields)
	if !pv.Preview || pv.Finance.Version != 1 || len(pv.Finance.Categories) != 19 || f.financeCommits != 0 {
		t.Fatal("inline preview")
	}
	v := huriaOK(t, h, a, "report", 1, fields)
	child := huriaCategory(t, v, "Rincian Baru")
	parent := huriaCategory(t, v, "Pelean Baru")
	if child.ParentID != parent.ID || v.Finance.Version != 2 || v.Balance.Cash != 750000 {
		t.Fatal("inline save")
	}
	huriaPost(t, h, a, "report", 1, fields, 409)
	huriaPost(t, h, a, "report", 2, fields, 400)
	v = huriaOK(t, h, a, "rename", 2, map[string]any{"id": child.ID, "name": "Nama Baru"})
	first := huriaReportAt(t, v, "2023-01-01", keuangan.Income)
	v = huriaOK(t, h, a, "report", 3, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows(keuangan.Input{ID: child.ID, Amount: 2000000, Checked: true})))
	latest := huriaReportAt(t, v, "2023-01-01", keuangan.Income)
	if latest.FirstSaved != first.FirstSaved || v.Balance.Cash != 1200000 {
		t.Fatal("correction")
	}
	for _, r := range latest.Rows {
		if r.CategoryID == child.ID && r.Name != "Rincian Baru" {
			t.Fatal("historic name changed")
		}
	}
	huriaPost(t, h, a, "cancel-report", 4, map[string]any{"week": "2023-01-01", "kind": keuangan.Income, "reason": ""}, 400)
	v = huriaOK(t, h, a, "cancel-report", 4, map[string]any{"week": "2023-01-01", "kind": keuangan.Income, "reason": "Koreksi sumber"})
	if len(v.Finance.Reports) != 0 || v.Balance.Cash != 300000 || f.changes[len(f.changes)-1].Actor != "a@test.invalid" || f.changes[len(f.changes)-1].Reason != "Koreksi sumber" {
		t.Fatal("cancel/audit")
	}
}
func TestFinalHuriaExpenseBudgetAndClosure(t *testing.T) {
	f, _, _, h, a, _, _ := newHuriaFixture(t)
	v := huriaOK(t, h, a, "report", 1, huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 10000000, Checked: true})))
	plan := huriaPlan("2023-01", "create", huriaRows(keuangan.Input{ID: "E-LISTRIK", Amount: 2000000, Checked: true}))
	pv := huriaOK(t, h, a, "preview-plan", v.Finance.Version, plan)
	if !pv.Preview || pv.Balance.Reserved != 2000000 || huriaRead(t, h, a).Balance.Reserved != 0 {
		t.Fatal("plan preview")
	}
	v = huriaOK(t, h, a, "plan", 2, plan)
	if v.Balance.Cash != 4800000 || v.Balance.Reserved != 2000000 || v.Balance.Available != 2800000 {
		t.Fatal("plan")
	}
	bad := huriaPlan("2023-01", "create", huriaRows())
	bad["kind"] = keuangan.Income
	huriaPost(t, h, a, "plan", 3, bad, 400)
	v = huriaOK(t, h, a, "report", 3, huriaReport("2023-01-01", keuangan.Expense, "create", huriaRows(keuangan.Input{ID: "E-LISTRIK", Amount: 1000000, Checked: true})))
	if v.Balance.Cash != 3800000 || v.Balance.Reserved != 1000000 || v.Balance.Available != 2800000 {
		t.Fatal("expense reserve")
	}
	huriaPost(t, h, a, "close", 4, map[string]any{"month": "2023-01"}, 400)
	for _, week := range keuangan.Weeks("2023-01")[1:] {
		for _, kind := range []string{keuangan.Income, keuangan.Expense} {
			v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport(week.ID, kind, "create", huriaRows()))
		}
	}
	v = huriaOK(t, h, a, "close", v.Finance.Version, map[string]any{"month": "2023-01"})
	if v.Balance.Reserved != 0 || len(v.Finance.Closed) != 1 {
		t.Fatal("close release")
	}
	huriaPost(t, h, a, "cancel-plan", v.Finance.Version, map[string]any{"month": "2023-01", "kind": keuangan.Expense, "reason": "change"}, 400)
	v = huriaOK(t, h, a, "reopen", v.Finance.Version, map[string]any{"month": "2023-01", "reason": "audit"})
	if v.Balance.Reserved != 1000000 {
		t.Fatal("reopen restore")
	}
	v = huriaOK(t, h, a, "cancel-plan", v.Finance.Version, map[string]any{"month": "2023-01", "kind": keuangan.Expense, "reason": "cancel"})
	if v.Balance.Reserved != 0 || len(v.Finance.Plans) != 0 {
		t.Fatal("cancel plan")
	}
	if f.financeCommits < 10 {
		t.Fatal("unexpected commit count")
	}
}
func TestFinalHuriaAcceptanceAndLock(t *testing.T) {
	f, _, now, h, a, _, _ := newHuriaFixture(t)
	v := f.finances["H1"]
	for _, w := range keuangan.Weeks("2023-01") {
		if e := v.SaveReport(w.ID, keuangan.Income, huriaRows(), *now); e != nil {
			t.Fatal(e)
		}
	}
	review, e := v.ReviewCentralMonth("2023-01", *now)
	if e != nil {
		t.Fatal(e)
	}
	if ok, e := v.ApproveCentralMonth("2023-01", v.Version, review.ReviewToken, "center@test.invalid", *now); e != nil || !ok {
		t.Fatal("approve fixture", e)
	}
	v.Version++
	f.finances["H1"] = v
	raw := huriaCheck(t, h, "GET", finalHuriaBase+"/acceptance?month=2023-01", "", a, 200)
	var status struct {
		Version    int64                          `json:"version"`
		Acceptance keuangan.HuriaAcceptanceStatus `json:"acceptance"`
	}
	if e = json.Unmarshal([]byte(raw), &status); e != nil || status.Acceptance.Status != keuangan.CentralAccepted || status.Acceptance.Sequence != 1 {
		t.Fatal("acceptance response", raw, e)
	}
	for _, s := range []string{"total", "reviewToken", "acceptedBy", "reportDigest", "weeks", "gross", "targets", "approvalRefs"} {
		if strings.Contains(raw, `"`+s+`"`) {
			t.Fatal("private acceptance field", s)
		}
	}
	raw = huriaCheck(t, h, "GET", finalHuriaBase+"/finance", "", a, 200)
	for _, s := range []string{"approvals", "targets", "audit", "reviewToken", "acceptedBy", "reportRefs", "head", "basis"} {
		if strings.Contains(raw, `"`+s+`"`) {
			t.Fatal("private finance field", s)
		}
	}
	huriaPost(t, h, a, "report", 2, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows()), 409)
	huriaPost(t, h, a, "cancel-report", 2, map[string]any{"week": "2023-01-01", "kind": keuangan.Income, "reason": "cancel"}, 409)
	v2 := huriaOK(t, h, a, "report", 2, huriaReport("2023-01-01", keuangan.Expense, "create", huriaRows()))
	if v2.Finance.Version != 3 || f.financeCommits != 1 {
		t.Fatal("local expense independent")
	}
}
func TestFinalHuriaCASAndStorageFailure(t *testing.T) {
	f, _, _, h, a, _, _ := newHuriaFixture(t)
	body := huriaBody(t, 1, map[string]any{"name": "Pelean Serentak", "kind": keuangan.Income})
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- finalRequest(h, "POST", finalHuriaBase+"/commands/category", body, a).Code
		}()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for c := range codes {
		counts[c]++
	}
	if counts[200] != 1 || counts[409] != 1 || f.financeCommits != 1 {
		t.Fatal("CAS", counts)
	}
	f.commitError = errors.New("private DB connection and raw BSON")
	before := huriaRead(t, h, a)
	raw := huriaPost(t, h, a, "facility-toggle", 2, map[string]any{"enabled": true}, 503)
	if strings.Contains(raw, "private") || strings.Contains(raw, "BSON") {
		t.Fatal("storage leak")
	}
	if !reflect.DeepEqual(before, huriaRead(t, h, a)) || f.financeCommits != 1 {
		t.Fatal("failed commit changed state")
	}
	f.commitError = store.ErrConflict
	huriaPost(t, h, a, "facility-toggle", 2, map[string]any{"enabled": true}, 409)
}
func TestFinalHuriaPreviewStorageLimits(t *testing.T) {
	f, _, _, h, a, _, _ := newHuriaFixture(t)
	v := f.finances["H1"]
	for i := len(v.Categories); i < 300; i++ {
		id := "X-" + strings.Repeat("X", i/100) + string(rune('A'+i%26)) + time.Date(2023, 1, 1, 0, 0, i, 0, time.UTC).Format("150405")
		if e := v.AddHierarchicalCategory(id, "Pelean Batas "+id, keuangan.Income, "", v.Start); e != nil {
			t.Fatal(e)
		}
	}
	f.finances["H1"] = v
	fields := huriaReport("2023-01-01", keuangan.Income, "create", huriaRows())
	fields["newCategories"] = []keuangan.NewCategory{{ID: "tmp", Name: "Di atas batas"}}
	huriaPost(t, h, a, "preview-report", 1, fields, 400)
	huriaPost(t, h, a, "report", 1, fields, 400)
	if f.financeCommits != 0 || len(huriaRead(t, h, a).Finance.Categories) != 300 {
		t.Fatal("storage cap not enforced")
	}
}
