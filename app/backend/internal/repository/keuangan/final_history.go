package keuanganstore

import (
	"context"
	"errors"

	"HKBP/internal/domain/keuangan"
)

// Bound request work even if an aggregate has a long history. Older revisions
// remain immutable and retained. This is a UI access window, not a retention rule.
const FinalHistoryWindow = int64(1000)
const FinalHistoryPageSize = 100

var ErrHistoryRange = errors.New("Versi atau halaman di luar jendela histori")

type FinalHistoryEvent struct {
	Version int64
	Change  keuangan.Audit
}
type FinalHistoryPage struct {
	Version           int64
	OldestVersion     int64
	NextBeforeVersion *int64
	Events            []FinalHistoryEvent
}

func historyOldest(version int64) int64 {
	if version > FinalHistoryWindow+1 {
		return version - FinalHistoryWindow
	}
	return 1
}
func (s finalStore) historyHead(ctx context.Context, hid string, expected int64) (Head, error) {
	h, e := s.head(ctx, hid)
	if e != nil {
		return h, e
	}
	if h.Version > keuangan.MaxAnnualMoney {
		return Head{}, errors.New("Versi head tidak valid")
	}
	if expected != 0 && expected != h.Version {
		return Head{}, ErrConflict
	}
	return h, nil
}

// One published head pins the entire traversal. Never query audit by logical
// version directly: staging may contain orphan audit records with that version.
// before is exclusive, 0 means latest. Only lightweight events are retained.
func (s finalStore) HistoryPage(ctx context.Context, hid string, expected, before int64, limit int) (FinalHistoryPage, error) {
	var out FinalHistoryPage
	if expected < 0 || before < 0 || limit < 1 || limit > FinalHistoryPageSize {
		return out, ErrHistoryRange
	}
	h, e := s.historyHead(ctx, hid, expected)
	if e != nil {
		return out, e
	}
	oldest := historyOldest(h.Version)
	upper := h.Version
	if before != 0 {
		upper = before - 1
	}
	if upper < oldest || upper > h.Version {
		return out, ErrHistoryRange
	}
	out = FinalHistoryPage{Version: h.Version, OldestVersion: oldest, Events: []FinalHistoryEvent{}}
	for h.Version > upper {
		if e := ctx.Err(); e != nil {
			return FinalHistoryPage{}, e
		}
		r, e := s.auditStep(ctx, h)
		if e != nil {
			return FinalHistoryPage{}, e
		}
		h = r.Before
	}
	for h.Version > oldest && len(out.Events) < limit {
		if e := ctx.Err(); e != nil {
			return FinalHistoryPage{}, e
		}
		r, e := s.auditStep(ctx, h)
		if e != nil {
			return FinalHistoryPage{}, e
		}
		out.Events = append(out.Events, FinalHistoryEvent{r.Version, r.Change})
		h = r.Before
	}
	if h.Version > oldest {
		next := h.Version + 1
		out.NextBeforeVersion = &next
	}
	return out, nil
}

// Read the chosen historical aggregate from the same pinned head. Only the
// HTTP allow-list may cross the boundary; Finance contains private decisions.
func (s finalStore) HistoryVersion(ctx context.Context, hid string, expected, version int64) (keuangan.Finance, int64, error) {
	h, e := s.historyHead(ctx, hid, expected)
	if e != nil {
		return keuangan.Finance{}, 0, e
	}
	current := h.Version
	if expected < 0 || version < historyOldest(current) || version > current {
		return keuangan.Finance{}, 0, ErrHistoryRange
	}
	for h.Version > version {
		if e := ctx.Err(); e != nil {
			return keuangan.Finance{}, 0, e
		}
		r, e := s.auditStep(ctx, h)
		if e != nil {
			return keuangan.Finance{}, 0, e
		}
		h = r.Before
	}
	p, e := s.readHead(ctx, h)
	if e != nil {
		return keuangan.Finance{}, 0, e
	}
	return p.finance, current, nil
}
