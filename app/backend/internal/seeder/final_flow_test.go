package seeder

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type seedFake struct {
	state, fail string
	calls       []string
}

func (f *seedFake) op(s string) error {
	f.calls = append(f.calls, s)
	if f.fail == s {
		return errors.New("fixture failure")
	}
	return nil
}
func (f *seedFake) inspect(context.Context) (string, error) { return f.state, f.op("inspect") }
func (f *seedFake) claim(context.Context) error {
	e := f.op("claim")
	if e == nil {
		f.state = SeedInitializing
	}
	return e
}
func (f *seedFake) stage(context.Context) error  { return f.op("stage") }
func (f *seedFake) verify(context.Context) error { return f.op("verify") }
func (f *seedFake) ready(context.Context) error {
	e := f.op("ready")
	if e == nil {
		f.state = SeedReady
	}
	return e
}
func TestFinalSeedFlow(t *testing.T) {
	c := context.Background()
	f := &seedFake{state: "EMPTY"}
	created, e := runFinalSeed(c, f, false)
	if e != nil || !created || f.state != SeedReady || !reflect.DeepEqual(f.calls, []string{"inspect", "claim", "stage", "verify", "ready"}) {
		t.Fatal(f, e)
	}
	f.calls = nil
	created, e = runFinalSeed(c, f, false)
	if e != nil || created || !reflect.DeepEqual(f.calls, []string{"inspect", "verify"}) {
		t.Fatal("retry writes", f, e)
	}
}
func TestFinalSeedFailureGate(t *testing.T) {
	for _, op := range []string{"inspect", "claim", "stage", "verify", "ready"} {
		t.Run(op, func(t *testing.T) {
			f := &seedFake{state: "EMPTY", fail: op}
			created, e := runFinalSeed(context.Background(), f, false)
			if e == nil || created || f.state == SeedReady {
				t.Fatal(f, e)
			}
			if f.state == SeedInitializing {
				f.fail = ""
				f.calls = nil
				if _, e = runFinalSeed(context.Background(), f, false); e == nil || !reflect.DeepEqual(f.calls, []string{"inspect"}) {
					t.Fatal("partial overwritten", f, e)
				}
			}
		})
	}
}
func TestFinalSeedCheckOnly(t *testing.T) {
	for _, state := range []string{"EMPTY", "NONEMPTY", SeedInitializing, SeedReady} {
		f := &seedFake{state: state}
		created, e := runFinalSeed(context.Background(), f, true)
		if created || (e == nil) != (state == SeedReady) {
			t.Fatal(state, e)
		}
		for _, s := range f.calls {
			if s != "inspect" && s != "verify" {
				t.Fatal("check writes")
			}
		}
	}
}
