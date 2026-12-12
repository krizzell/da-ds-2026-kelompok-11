package keuanganhttp

import (
	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func pusatDetail(t *testing.T, h http.Handler, p, id, month string) finalReportingDetail {
	t.Helper()
	raw := huriaCheck(t, h, "GET", finalPusatReportingBase+"/review?huriaId="+id+"&month="+month, "", p, 200)
	return pusatDecodeDetail(t, raw)
}
func pusatDecodeDetail(t *testing.T, raw string) finalReportingDetail {
	t.Helper()
	var v finalReportingDetail
	if e := json.Unmarshal([]byte(raw), &v); e != nil || v.Huria.ID == "" || v.Review.HuriaID != v.Huria.ID {
		t.Fatal("review invalid", e)
	}
	pusatNoPrivate(t, raw)
	return v
}
func pusatNoPrivate(t *testing.T, raw string) {
	t.Helper()
	// Key allow-list projection plus regression against accidental Finance/Head.
	for _, k := range []string{"gross", "local", "cash", "balance", "expense", "opening", "plans", "closed", "facilityPeriods", "facility", "reportDigest", "reportRefs", "approvalRefs", "targets", "basis", "passwordHash", "audit", "refs", "head", "finance"} {
		if strings.Contains(raw, `"`+k+`"`+":") {
			t.Fatalf("private field: %s", k)
		}
	}
}
func pusatCmd(t *testing.T, h http.Handler, p, action string, v finalReportingDetail, reason string, status int) string {
	t.Helper()
	body := map[string]any{"huriaId": v.Huria.ID, "month": v.Review.Month, "version": v.Review.Version}
	if action == "approve" {
		body["reviewToken"] = v.Review.ReviewToken
	} else {
		body["reason"] = reason
	}
	raw, e := json.Marshal(body)
	if e != nil {
		t.Fatal(e)
	}
	return huriaCheck(t, h, "POST", finalPusatReportingBase+"/"+action, string(raw), p, status)
}
func TestFinalPusatReportingScopeAndQueries(t *testing.T) {
	f, _, _, h, a, _, p := newHuriaFixture(t)
	for _, path := range []string{"?month=2023-01", "/review?huriaId=H1&month=2023-01", "/months?huriaId=H1&year=2023"} {
		huriaCheck(t, h, "GET", finalPusatReportingBase+path, "", "", 401)
		huriaCheck(t, h, "GET", finalPusatReportingBase+path, "", a, 403)
	}
	for _, act := range []string{"approve", "reopen"} {
		huriaCheck(t, h, "POST", finalPusatReportingBase+"/"+act, "{}", a, 403)
		huriaCheck(t, h, "POST", finalPusatReportingBase+"/"+act, "{}", "", 401)
	}
	for _, path := range []string{"?month=2023-01&month=2023-02", "?month=2023-1", "?month=2027-01", "?month=2023-01&limit=51", "?month=2023-01&limit=0", "?month=2023-01&afterHuriaId=%ZZ", "/review?huriaId=H1&month=2023-01&basis=gross", "/months?huriaId=H1&year=2027", "/months?huriaId=H1&year=abcd"} {
		huriaCheck(t, h, "GET", finalPusatReportingBase+path, "", p, 400)
	}
	for _, id := range []string{"H3", "missing"} {
		huriaCheck(t, h, "GET", finalPusatReportingBase+"/review?huriaId="+id+"&month=2023-01", "", p, 404)
	}
	if f.financeReads != 0 || f.financeCommits != 0 {
		t.Fatal("bad request touched finance")
	}
	raw := huriaCheck(t, h, "GET", finalPusatReportingBase+"?month=2023-01&limit=1", "", p, 200)
	pusatNoPrivate(t, raw)
	var page finalReportingList
	if e := json.Unmarshal([]byte(raw), &page); e != nil || page.TotalManaged != 2 || len(page.Rows) != 1 || page.Rows[0].Huria.ID != "H1" || page.NextAfterHuriaID != "H1" || page.Rows[0].Report.ReportedCentral != nil || page.Rows[0].Report.AcceptedCentral != nil {
		t.Fatal("page", page, e)
	}
	raw = huriaCheck(t, h, "GET", finalPusatReportingBase+"?month=2023-01&limit=1&afterHuriaId=H1", "", p, 200)
	if e := json.Unmarshal([]byte(raw), &page); e != nil || len(page.Rows) != 1 || page.Rows[0].Huria.ID != "H2" {
		t.Fatal("page2", page, e)
	}
	v := pusatDetail(t, h, p, "H1", "2023-01")
	if v.Review.Status != keuangan.CentralNotReported || v.Review.Expected != 5 || v.Review.Reported != 0 || v.Review.CanApprove || v.Review.ReviewToken != "" || v.Decision != nil || v.CanReopen || len(v.Review.Weeks) != 5 {
		t.Fatal("missing review", v)
	}
	raw = huriaCheck(t, h, "GET", finalPusatReportingBase+"/months?huriaId=H1&year=2023", "", p, 200)
	var months struct {
		Months []finalReportingMonth `json:"months"`
	}
	if e := json.Unmarshal([]byte(raw), &months); e != nil || len(months.Months) != 12 {
		t.Fatal("months", e)
	}
	if f.financeCommits != 0 {
		t.Fatal("read wrote finance")
	}
}
func TestFinalPusatReportingLifecycle(t *testing.T) {
	f, _, now, h, a, b, p := newHuriaFixture(t)
	other := huriaRead(t, h, b)
	// Enable facilities in the fixture before the report's Sunday; the API
	// controls real activation prospectively. Include a private rental amount.
	at := *now
	*now = time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
	// Existing sessions expire in 2026 so still valid in this artificial clock.
	v := huriaOK(t, h, a, "facility-toggle", 1, map[string]any{"enabled": true})
	*now = at
	v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport("2023-01-01", keuangan.Income, "create", huriaRows(keuangan.Input{ID: "I-1A", Amount: 10000000, Checked: true}, keuangan.Input{ID: "F-SEWA-GEDUNG", Amount: 2000000, Checked: true})))
	partial := pusatDetail(t, h, p, "H1", "2023-01")
	if partial.Review.Status != keuangan.CentralPending || partial.Review.ReportedCentral == nil || *partial.Review.ReportedCentral != 5500000 || partial.Review.AcceptedCentral != nil || partial.Review.CanApprove {
		t.Fatal("partial", partial)
	}
	for _, week := range partial.Review.Weeks {
		for _, row := range week.Rows {
			if strings.HasPrefix(row.CategoryID, "F-") || row.CategoryID == keuangan.FacilityRootID {
				t.Fatal("facility leaked")
			}
		}
	}
	partial.Review.ReviewToken = strings.Repeat("a", 64)
	pusatCmd(t, h, p, "approve", partial, "", 409)
	for _, w := range keuangan.Weeks("2023-01")[1:] {
		v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport(w.ID, keuangan.Income, "create", huriaRows()))
	}
	review := pusatDetail(t, h, p, "H1", "2023-01")
	if !review.Review.CanApprove || review.Review.Status != keuangan.CentralReady || !review.Review.CalendarComplete || len(review.Review.ReviewToken) != 64 || *review.Review.ReportedCentral != 5500000 {
		t.Fatal("ready", review)
	}
	// A local expense change invalidates the reviewed head, even if the central
	// share is unchanged; reload before approving.
	v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport("2023-01-01", keuangan.Expense, "create", huriaRows(keuangan.Input{ID: "E-LISTRIK", Amount: 1000000, Checked: true})))
	pusatCmd(t, h, p, "approve", review, "", 409)
	review = pusatDetail(t, h, p, "H1", "2023-01")
	beforeCommits := f.financeCommits
	accepted := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", review, "", 200))
	if !accepted.Changed || !accepted.CanReopen || accepted.Review.Status != keuangan.CentralAccepted || *accepted.Review.AcceptedCentral != 5500000 || accepted.Review.Version != review.Review.Version+1 || accepted.Review.ReviewToken != "" || accepted.Decision.AcceptedBy != "center@test.invalid" {
		t.Fatal("accepted", accepted)
	}
	retry := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", review, "", 200))
	if retry.Changed || f.financeCommits != beforeCommits+1 || retry.Review.Version != accepted.Review.Version {
		t.Fatal("duplicate commit")
	}
	// Lock only the accepted income. Local expense remains independent.
	huriaPost(t, h, a, "report", accepted.Review.Version, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows()), 409)
	v = huriaOK(t, h, a, "report", accepted.Review.Version, huriaReport("2023-01-08", keuangan.Expense, "create", huriaRows()))
	pusatCmd(t, h, p, "reopen", accepted, "Stale", 409)
	accepted = pusatDetail(t, h, p, "H1", "2023-01")
	reopened := pusatDecodeDetail(t, pusatCmd(t, h, p, "reopen", accepted, "Koreksi uji", 200))
	if !reopened.Changed || reopened.CanReopen || reopened.Review.Status != keuangan.CentralReopened || reopened.Review.AcceptedCentral != nil || reopened.Decision.ReopenReason != "Koreksi uji" {
		t.Fatal("reopened", reopened)
	}
	if total, e := f.finances["H1"].RecognizedCentral(*now); e != nil || total != 0 {
		t.Fatal("reopened receipt", total, e)
	}
	pusatCmd(t, h, p, "reopen", reopened, "Duplicate", 409)
	v = huriaOK(t, h, a, "report", reopened.Review.Version, huriaReport("2023-01-01", keuangan.Income, "update", huriaRows(keuangan.Input{ID: "I-1A", Amount: 12000000, Checked: true}, keuangan.Input{ID: "F-SEWA-GEDUNG", Amount: 2000000, Checked: true})))
	review2 := pusatDetail(t, h, p, "H1", "2023-01")
	reaccepted := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", review2, "", 200))
	if *reaccepted.Review.AcceptedCentral != 6600000 || reaccepted.Review.Sequence != 3 || reaccepted.Review.Version != v.Finance.Version+1 {
		t.Fatal("reaccept", reaccepted)
	}
	if total, e := f.finances["H1"].RecognizedCentral(*now); e != nil || total != 6600000 {
		t.Fatal("double count", total, e)
	}
	status := huriaCheck(t, h, "GET", finalHuriaBase+"/acceptance?month=2023-01", "", a, 200)
	for _, k := range []string{"reviewToken", "acceptedBy", "reopenReason", "weeks", "total"} {
		if strings.Contains(status, `"`+k+`"`) {
			t.Fatal("owner leaked", k)
		}
	}
	if !strings.Contains(status, `"status":"ACCEPTED"`) || !reflect.DeepEqual(other, huriaRead(t, h, b)) {
		t.Fatal("acceptance/other owner")
	}
}
func TestFinalPusatReportingZeroAndCurrentMonth(t *testing.T) {
	_, _, now, h, _, b, p := newHuriaFixture(t)
	v := huriaRead(t, h, b)
	for _, w := range keuangan.Weeks("2023-02") {
		v = huriaOK(t, h, b, "report", v.Finance.Version, huriaReport(w.ID, keuangan.Income, "create", huriaRows()))
	}
	review := pusatDetail(t, h, p, "H2", "2023-02")
	if review.Review.ReportedCentral == nil || *review.Review.ReportedCentral != 0 || !review.Review.CanApprove {
		t.Fatal("zero not recognized", review)
	}
	accepted := pusatDecodeDetail(t, pusatCmd(t, h, p, "approve", review, "", 200))
	if accepted.Review.AcceptedCentral == nil || *accepted.Review.AcceptedCentral != 0 {
		t.Fatal("zero missing", accepted)
	}
	v = huriaOK(t, h, b, "report", accepted.Review.Version, huriaReport("2026-12-06", keuangan.Income, "create", huriaRows()))
	current := pusatDetail(t, h, p, "H2", keuangan.Day(*now)[:7])
	if current.Review.CanApprove || current.Review.Status != keuangan.CentralPending {
		t.Fatal("current month approval", current)
	}
}
func TestFinalPusatReportingInvalidCommandsAndStorage(t *testing.T) {
	f, _, _, h, a, _, p := newHuriaFixture(t)
	good := `{"huriaId":"H1","month":"2023-01","version":1,"reviewToken":"` + strings.Repeat("a", 64) + `"}`
	for _, body := range []string{"{}", good + " {}", strings.Replace(good, `"version":1`, `"version":null`, 1), strings.Replace(good, `"version":1`, `"version":1,"Version":1`, 1), strings.TrimSuffix(good, "}") + `,"total":0}`, strings.Replace(good, `"H1"`, `"H1/other"`, 1), strings.Replace(good, `"2023-01"`, `"2027-01"`, 1), strings.Replace(good, strings.Repeat("a", 64), "invalid", 1)} {
		huriaCheck(t, h, "POST", finalPusatReportingBase+"/approve", body, p, 400)
	}
	for _, reason := range []string{"", strings.Repeat("x", 501)} {
		raw, _ := json.Marshal(map[string]any{"huriaId": "H1", "month": "2023-01", "version": 1, "reason": reason})
		huriaCheck(t, h, "POST", finalPusatReportingBase+"/reopen", string(raw), p, 400)
	}
	if f.financeReads != 0 || f.financeCommits != 0 {
		t.Fatal("invalid mutation touched store")
	}
	huriaCheck(t, h, "POST", finalPusatReportingBase+"/approve", strings.Replace(good, `"H1"`, `"H3"`, 1), p, 404)
	v := huriaRead(t, h, a)
	for _, w := range keuangan.Weeks("2023-01") {
		v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport(w.ID, keuangan.Income, "create", huriaRows()))
	}
	review := pusatDetail(t, h, p, "H1", "2023-01")
	before := f.financeCommits
	for _, tc := range []struct {
		err    error
		status int
	}{{store.ErrConflict, 409}, {errors.New("PRIVATE DRIVER DETAIL"), 503}} {
		f.commitError = tc.err
		raw := pusatCmd(t, h, p, "approve", review, "", tc.status)
		if strings.Contains(raw, "PRIVATE") || f.financeCommits != before {
			t.Fatal("storage error leaked or mutation committed")
		}
	}
	f.commitError = nil
	if v := pusatDetail(t, h, p, "H1", "2023-01"); v.Review.Status != keuangan.CentralReady || v.Review.Version != review.Review.Version {
		t.Fatal("state changed")
	}
}
func TestFinalPusatReportingConcurrentApproval(t *testing.T) {
	f, _, _, h, a, _, p := newHuriaFixture(t)
	v := huriaRead(t, h, a)
	for _, w := range keuangan.Weeks("2023-01") {
		v = huriaOK(t, h, a, "report", v.Finance.Version, huriaReport(w.ID, keuangan.Income, "create", huriaRows()))
	}
	review := pusatDetail(t, h, p, "H1", "2023-01")
	before := f.financeCommits
	body, _ := json.Marshal(map[string]any{"huriaId": "H1", "month": "2023-01", "version": review.Review.Version, "reviewToken": review.Review.ReviewToken})
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- finalRequest(h, "POST", finalPusatReportingBase+"/approve", string(body), p).Code
		}()
	}
	wg.Wait()
	close(results)
	for code := range results {
		if code != 200 && code != 409 {
			t.Fatal("unexpected", code)
		}
	}
	if f.financeCommits != before+1 || pusatDetail(t, h, p, "H1", "2023-01").Review.Status != keuangan.CentralAccepted {
		t.Fatal("concurrent double count")
	}
}
