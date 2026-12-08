package feedback

import (
	"reflect"
	"slices"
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
		reflect.TypeFor[CacheKind]():  true,
		reflect.TypeFor[LayerLabel](): true,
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

// A cache kind or a layer's kind outside the fixed lists reads as "other", so a design's own text
// never reaches a report through them (agni issue 2198).
func TestCacheKindsAndLayerLabelsComeFromFixedLists(t *testing.T) {
	if got := CacheKindOf("board"); got != "board" {
		t.Errorf(`CacheKindOf("board") = %q`, got)
	}
	if got := CacheKindOf("VDD_3V3"); got != CacheOther {
		t.Errorf(`CacheKindOf("VDD_3V3") = %q, want %q`, got, CacheOther)
	}
	got := BoardLayerLabels(
		[]string{"copper", "copper", "silk", "silk", "graphic", "graphic", "F.Cu"},
		[]string{"front", "back", "front", "back", "front", "front", "My Layer"},
	)
	want := []LayerLabel{"copper 1", "copper 2", "silk front", "silk back", "graphic front", "graphic front 2", "other"}
	if !slices.Equal(got, want) {
		t.Errorf("labels = %q, want %q", got, want)
	}
}

func TestSpreadOf(t *testing.T) {
	samples := make([]int64, 0, 100)
	for i := range 100 {
		samples = append(samples, int64(100-i))
	}
	if got, want := SpreadOf(samples), (Spread{Median: 51, P95: 96, Max: 100}); got != want {
		t.Errorf("SpreadOf(1..100) = %+v, want %+v", got, want)
	}
	if got := SpreadOf(nil); got != (Spread{}) {
		t.Errorf("SpreadOf(nil) = %+v, want zero", got)
	}
}
