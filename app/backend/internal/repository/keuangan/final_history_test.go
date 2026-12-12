package keuanganstore

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"HKBP/internal/domain/keuangan"
)

func TestFinalHistoryPageAndSnapshot(t *testing.T) {
	s, m := engineFixture(t, "2023-01-01")
	ctx := context.Background()
	p, e := s.HistoryPage(ctx, "TEST-H", 1, 0, 10)
	check(t, e)
	if p.Version != 1 || p.OldestVersion != 1 || len(p.Events) != 0 || p.NextBeforeVersion != nil {
		t.Fatal(p)
	}
	fillMonth(t, s, "2023-01", 200)
	current := readFixture(t, s)
	// An unreachable audit with the same logical version must not be selected.
	m.mu.Lock()
	h := m.docs[Heads][current.ID].(Head)
	orphan := m.docs[Audit][h.LastAudit].(AuditRecord)
	orphan.ID = "ffffffffffffffffffffffffffffffff"
	orphan.Change.Action = "forged-orphan"
	m.docs[Audit][orphan.ID] = orphan
	m.mu.Unlock()
	count := m.count(Audit)
	p, e = s.HistoryPage(ctx, current.ID, current.Version, 0, 2)
	check(t, e)
	if len(p.Events) != 2 || p.Events[0].Version != current.Version || p.Events[1].Version != current.Version-1 || p.Events[0].Change.Action != "report" || p.NextBeforeVersion == nil || *p.NextBeforeVersion != p.Events[1].Version {
		t.Fatal(p)
	}
	p2, e := s.HistoryPage(ctx, current.ID, p.Version, *p.NextBeforeVersion, 100)
	check(t, e)
	if len(p2.Events) != int(current.Version)-3 || p2.Events[0].Version != current.Version-2 || p2.Events[len(p2.Events)-1].Version != 2 || p2.NextBeforeVersion != nil {
		t.Fatal(p2)
	}
	old, v, e := s.HistoryVersion(ctx, current.ID, current.Version, 2)
	check(t, e)
	if v != current.Version || old.Version != 2 || len(old.Reports) != 1 || old.ID != current.ID || old.Balance().Cash != current.Opening+90 {
		t.Fatal(old, v)
	}
	if m.count(Audit) != count || !reflect.DeepEqual(current, readFixture(t, s)) {
		t.Fatal("history wrote state")
	}
	if _, e = s.HistoryPage(ctx, current.ID, current.Version-1, 0, 1); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, _, e = s.HistoryVersion(ctx, current.ID, current.Version-1, 1); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, e = s.HistoryPage(ctx, current.ID, 0, current.Version+2, 1); !errors.Is(e, ErrHistoryRange) {
		t.Fatal(e)
	}
	if _, e = s.HistoryPage(ctx, current.ID, 0, 0, 101); !errors.Is(e, ErrHistoryRange) {
		t.Fatal(e)
	}
	if _, _, e = s.HistoryVersion(ctx, current.ID, 0, 0); !errors.Is(e, ErrHistoryRange) {
		t.Fatal(e)
	}
	if _, _, e = s.HistoryVersion(ctx, "FOREIGN", 0, 1); e == nil {
		t.Fatal("foreign history")
	}
}
func TestFinalHistoryWindowAndCorruptChain(t *testing.T) {
	s, m := engineFixture(t, "2023-01-01")
	ctx := context.Background()
	mutateFixture(t, s, fixedDate("2023-01-02"), "report", "", func(f *keuangan.Finance) error {
		return f.SaveReport("2023-01-01", keuangan.Income, nil, fixedDate("2023-01-02"))
	})
	h := m.docs[Heads]["TEST-H"].(Head)
	h.Version = FinalHistoryWindow + 8
	m.docs[Heads][h.ID] = h
	if _, _, e := s.HistoryVersion(ctx, h.ID, 0, 7); !errors.Is(e, ErrHistoryRange) {
		t.Fatal(e)
	}
	if _, e := s.HistoryPage(ctx, h.ID, 0, 8, 10); !errors.Is(e, ErrHistoryRange) {
		t.Fatal(e)
	}
	h.Version = 2
	m.docs[Heads][h.ID] = h
	r := m.docs[Audit][h.LastAudit].(AuditRecord)
	r.HuriaID = "FOREIGN"
	m.docs[Audit][h.LastAudit] = r
	if _, e := s.HistoryPage(ctx, h.ID, 2, 0, 10); e == nil {
		t.Fatal("foreign audit accepted")
	}
	if _, _, e := s.HistoryVersion(ctx, h.ID, 2, 1); e == nil {
		t.Fatal("corrupt chain accepted")
	}
}
