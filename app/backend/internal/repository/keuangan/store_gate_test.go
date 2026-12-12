package keuanganstore

import (
	"HKBP/internal/domain/keuangan"
	"context"
	"strings"
	"testing"
)

// Does not need MongoDB: the compatibility gate must reject before accessing DB.
func TestFinalRulesetCannotUseLegacyStore(t *testing.T) {
	f, err := keuangan.NewFinalFinance("TEST", "2026-11-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	s := Store{}
	if err = s.Create(context.Background(), f); err == nil || !strings.Contains(err.Error(), "S1A-2") {
		t.Fatalf("unexpected create result: %v", err)
	}
	next := keuangan.Clone(f)
	next.Version++
	if err = s.Commit(context.Background(), f, next, keuangan.Audit{}); err == nil || !strings.Contains(err.Error(), "S1A-2") {
		t.Fatalf("unexpected commit result: %v", err)
	}
}

// A missing ruleset must not allow a caller to silently discard new state.
func TestCentralStateCannotUseLegacyStore(t *testing.T) {
	for _, f := range []keuangan.Finance{
		{ID: "TEST", Version: 1, Approvals: []keuangan.MonthlyApproval{{Month: "2026-11", Sequence: 1, State: keuangan.CentralAccepted}}},
		{ID: "TEST", Version: 1, Targets: []keuangan.AnnualTarget{{EndYear: 2027, Sequence: 1, Amount: 100}}},
	} {
		s := Store{}
		if err := s.Create(context.Background(), f); err == nil || !strings.Contains(err.Error(), "S1A-2") {
			t.Fatalf("unexpected create result: %v", err)
		}
		before := keuangan.Finance{ID: f.ID, Version: 1}
		next := keuangan.Clone(f)
		next.Version = 2
		if err := s.Commit(context.Background(), before, next, keuangan.Audit{}); err == nil || !strings.Contains(err.Error(), "S1A-2") {
			t.Fatalf("unexpected commit result: %v", err)
		}
	}
}

func TestFinalFieldsCannotUseLegacyStore(t *testing.T) {
	f, err := keuangan.NewFinalFinance("TEST", "2026-11-01", 0)
	if err != nil {
		t.Fatal(err)
	}
	f.Ruleset = ""
	if err = (Store{}).Create(context.Background(), f); err == nil || !strings.Contains(err.Error(), "S1A-2") {
		t.Fatalf("unexpected result: %v", err)
	}
}
