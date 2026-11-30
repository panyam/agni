package check

import (
	"context"
	"errors"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// withoutDerivedReader runs f in a binary state with no query engine installed, as an embedder
// that leaves out core/query would be.
func withoutDerivedReader(t *testing.T, f func()) {
	t.Helper()
	derivedMu.Lock()
	saved := derivedReader
	derivedReader = nil
	derivedMu.Unlock()
	defer func() {
		derivedMu.Lock()
		derivedReader = saved
		derivedMu.Unlock()
	}()
	f()
}

// A shape asked for with no engine installed must say so. An empty answer would let a Go rule judge
// as though no net matched the shape, on a design nobody evaluated it over.
func TestAShapeWithNoEngineInstalledFailsLoudly(t *testing.T) {
	n := &ir.Net{Name: "J1_SIG", Connections: []*ir.Connection{{ComponentRef: "J1", PinRef: "1"}}}
	m := NewModel(&ir.Design{Nets: []*ir.Net{n}})
	withoutDerivedReader(t, func() {
		if DerivedReaderInstalled() {
			t.Fatal("the reader is still installed")
		}
		if _, err := DerivedRows(context.Background(), m, MemberConnectorsUnfitted); !errors.Is(err, ErrNoDerivedReader) {
			t.Errorf("DerivedRows = %v, want ErrNoDerivedReader", err)
		}
		if _, err := UnfittedConnectors(context.Background(), NewModel(&ir.Design{Nets: []*ir.Net{n}}), n); !errors.Is(err, ErrNoDerivedReader) {
			t.Errorf("UnfittedConnectors = %v, want ErrNoDerivedReader", err)
		}
		if _, err := UnfittedStrapPair(context.Background(), NewModel(&ir.Design{Nets: []*ir.Net{n}}), n); !errors.Is(err, ErrNoDerivedReader) {
			t.Errorf("UnfittedStrapPair = %v, want ErrNoDerivedReader", err)
		}
	})
}

func TestRegisterDerivedReaderRefusesASecondEngine(t *testing.T) {
	withoutDerivedReader(t, func() {
		RegisterDerivedReader(stubReader{})
		defer func() {
			if recover() == nil {
				t.Error("a second RegisterDerivedReader did not panic")
			}
		}()
		RegisterDerivedReader(stubReader{})
	})
}

type stubReader struct{}

func (stubReader) DerivedRows(context.Context, Model, string) ([][]string, error) { return nil, nil }
