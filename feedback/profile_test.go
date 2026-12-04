package feedback

import (
	"reflect"
	"testing"
)

// TestAProfileHoldsNoFreeText holds Profile to the package's guarantee by its type (agni issue 2123).
// Every string it can hold is one of this package's vocabularies, so no design's text can get in
// however the profile is filled.
func TestAProfileHoldsNoFreeText(t *testing.T) {
	vocab := map[reflect.Type]bool{
		reflect.TypeFor[Status]():     true,
		reflect.TypeFor[ErrorKind]():  true,
		reflect.TypeFor[ViewerStep](): true,
		reflect.TypeFor[Warmth]():     true,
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
	walk("Profile", reflect.TypeFor[Profile]())
	// The walk must reach the profile's fields, or a guard that saw nothing would pass.
	if fields < 25 {
		t.Fatalf("walked %d fields, too few to have reached the whole profile", fields)
	}
}
