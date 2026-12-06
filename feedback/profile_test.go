package feedback

import (
	"reflect"
	"testing"
)

// TestAProfileHoldsNoFreeText holds Profile to the package's guarantee by its type (agni issue 2123).
// Every string it can hold is one of this package's vocabularies, so no design's text can get in
// however the profile is filled.
func TestAProfileHoldsNoFreeText(t *testing.T) {
	// The walk must reach the profile's fields, or a guard that saw nothing would pass.
	holdsNoFreeText(t, reflect.TypeFor[Profile](), 25)
}

// TestADiagnosticsLineHoldsNoFreeText holds the lines `agni serve --diagnostics` writes to the same
// guarantee (agni issue 2123).
func TestADiagnosticsLineHoldsNoFreeText(t *testing.T) {
	holdsNoFreeText(t, reflect.TypeFor[IntervalLine](), 12)
	holdsNoFreeText(t, reflect.TypeFor[DesignLine](), 25)
}

// holdsNoFreeText walks root's fields and fails on any string outside this package's vocabularies,
// and when it reaches fewer than min fields.
func holdsNoFreeText(t *testing.T, root reflect.Type, min int) {
	t.Helper()
	vocab := map[reflect.Type]bool{
		reflect.TypeFor[Status]():     true,
		reflect.TypeFor[ErrorKind]():  true,
		reflect.TypeFor[ViewerStep](): true,
		reflect.TypeFor[Warmth]():     true,
		reflect.TypeFor[DiagKind]():   true,
	}
	seen := map[reflect.Type]bool{}
	fields := 0
	var walk func(path string, typ reflect.Type)
	walk = func(path string, typ reflect.Type) {
		switch typ.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array:
			walk(path, typ.Elem())
		case reflect.Map:
			walk(path+"[key]", typ.Key())
			walk(path, typ.Elem())
		case reflect.Struct:
			if seen[typ] {
				return
			}
			seen[typ] = true
			for i := range typ.NumField() {
				f := typ.Field(i)
				fields++
				walk(path+"."+f.Name, f.Type)
			}
		case reflect.String:
			if !vocab[typ] {
				t.Errorf("%s is a %s, which can hold any text; use a type from this package's vocabularies", path, typ)
			}
		case reflect.Interface:
			t.Errorf("%s is an interface, which can hold any text", path)
		}
	}
	walk(root.Name(), root)
	if fields < min {
		t.Fatalf("walked %d fields of %s, too few to have reached all of it", fields, root.Name())
	}
}
