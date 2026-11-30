package lib_test

import (
	"context"
	"errors"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A Go rule reads a library member through check.DerivedRows (agni issue 739). A name the library
// does not define is an error, and so is a base relation, since a Go rule reads those from the
// Model directly.
func TestDerivedRowsReadsOnlyLibraryMembers(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "TP1"}},
		Nets:       []*ir.Net{{Name: "SIG", Connections: []*ir.Connection{{ComponentRef: "TP1", PinRef: "1"}}}},
	}
	m := check.NewModel(d)
	rows, err := check.DerivedRows(context.Background(), m, "net.has_test_point")
	if err != nil || len(rows) != 1 || len(rows[0]) != 1 || rows[0][0] != "SIG" {
		t.Errorf("net.has_test_point = %v, %v, want [[SIG]]", rows, err)
	}
	for _, rel := range []string{"net.no_such_member", "component.net"} {
		if _, err := check.DerivedRows(context.Background(), m, rel); !errors.Is(err, check.ErrUnknownDerived) {
			t.Errorf("%s: err = %v, want ErrUnknownDerived", rel, err)
		}
	}
}
