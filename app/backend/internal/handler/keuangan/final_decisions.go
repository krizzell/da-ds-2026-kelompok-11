package keuanganhttp

import (
	store "HKBP/internal/repository/keuangan"
	"net/http"
	"strconv"
)

// All response fields are central-only projections, even for historical versions.
func (s FinalServer) decisionHistory(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q := r.URL.Query()
	id := q.Get("huriaId")
	_, f, ok := s.managedReportingFinance(w, r, id)
	if !ok {
		return
	}
	before := int64(0)
	var err error
	if cursor := q.Get("beforeVersion"); cursor != "" {
		before, err = strconv.ParseInt(cursor, 10, 64)
		if err != nil || before < 1 {
			finalError(w, 400, "Cursor tidak valid")
			return
		}
	}
	page, err := s.data.historyPage(r.Context(), id, f.Version, before, 100)
	if err != nil {
		finalReadError(w, err)
		return
	}
	type event struct {
		Version   int64  `json:"version"`
		Action    string `json:"action"`
		Reference string `json:"reference"`
		At        string `json:"at"`
		Reason    string `json:"reason"`
		Actor     string `json:"actor"`
	}
	rows := []event{}
	for _, e := range page.Events {
		c := e.Change
		if c.Action == store.FinalActionApprove || c.Action == store.FinalActionReopen || c.Action == store.FinalActionTarget {
			rows = append(rows, event{e.Version, c.Action, c.Before, c.At, c.Reason, c.Actor})
		}
	}
	finalJSON(w, 200, map[string]any{"version": f.Version, "events": rows, "nextBeforeVersion": page.NextBeforeVersion, "oldestVersion": page.OldestVersion})
}
func (s FinalServer) cycles(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	_, f, ok := s.managedReportingFinance(w, r, r.URL.Query().Get("huriaId"))
	if !ok {
		return
	}
	rows := []map[string]any{}
	for _, t := range f.Targets {
		p, err := f.TargetProgress(t.EndYear, s.now())
		if err != nil {
			finalReadError(w, err)
			return
		}
		rows = append(rows, map[string]any{"endYear": t.EndYear, "amount": t.Amount, "actual": p.Actual.Total, "gap": p.Gap, "achievement": p.AchievementPercent, "sequence": t.Sequence, "growth": t.Basis.GrowthPercent, "delta": t.Basis.Delta})
	}
	finalJSON(w, 200, map[string]any{"cycles": rows, "version": f.Version})
}

func (s FinalServer) decisionRevision(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q := r.URL.Query()
	id := q.Get("huriaId")
	_, f, ok := s.managedReportingFinance(w, r, id)
	if !ok {
		return
	}
	v, err := strconv.ParseInt(q.Get("version"), 10, 64)
	if err != nil || v < 2 || v > f.Version {
		finalError(w, 400, "Versi keputusan tidak valid")
		return
	}
	page, err := s.data.historyPage(r.Context(), id, f.Version, v+1, 1)
	if err != nil {
		finalReadError(w, err)
		return
	}
	if len(page.Events) != 1 || page.Events[0].Version != v {
		finalError(w, 404, "Keputusan tidak tersedia")
		return
	}
	c := page.Events[0].Change
	if c.Action != store.FinalActionTarget && c.Action != store.FinalActionApprove && c.Action != store.FinalActionReopen {
		finalError(w, 404, "Keputusan tidak tersedia")
		return
	}
	saved, _, err := s.data.historyVersion(r.Context(), id, f.Version, v)
	if err != nil {
		finalReadError(w, err)
		return
	}
	if c.Action == store.FinalActionTarget {
		for _, t := range saved.Targets {
			if strconv.Itoa(t.EndYear) == c.Before {
				finalJSON(w, 200, map[string]any{"version": v, "status": "TARGET", "amount": t.Amount, "sequence": t.Sequence, "reason": t.Reason, "basisA": t.Basis.A.Total, "basisB": t.Basis.B.Total, "suggested": t.Basis.Suggested})
				return
			}
		}
	} else {
		for _, a := range saved.Approvals {
			if a.Month == c.Before {
				finalJSON(w, 200, map[string]any{"version": v, "status": a.State, "amount": a.Total, "sequence": a.Sequence, "reason": c.Reason})
				return
			}
		}
	}
	finalError(w, 404, "Snapshot keputusan tidak tersedia")
}
