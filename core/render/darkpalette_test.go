package render

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// darkPaletteFile holds each DefaultStyle colour that DarkStyle draws differently, for the viewer to
// draw a sheet the server rendered in DefaultStyle as DarkStyle would (agni issue 2179). The viewer
// keeps the same map in web/src/darkpalette.ts, and darkpalette.test.ts holds it to this file.
const darkPaletteFile = "testdata/darkpalette.json"

// textFields are the Style colours a <text> or a WebGL label carries. A text colour maps through
// the text map first, since Annotation and Free share #333333 in DefaultStyle and part in DarkStyle.
var textFields = map[string]bool{"Field": true, "Label": true, "Annotation": true, "Ruler": true, "PinName": true}

type darkPalette struct {
	Geometry map[string]string `json:"geometry"`
	Text     map[string]string `json:"text"`
}

// paletteOf pairs every colour of light with the colour dark gives the same field, split into the
// text fields and the rest. It fails when one light colour takes two dark colours within a map.
func paletteOf(t *testing.T, light, dark Style) darkPalette {
	p := darkPalette{Geometry: map[string]string{}, Text: map[string]string{}}
	var walk func(name string, l, d reflect.Value)
	walk = func(name string, l, d reflect.Value) {
		switch l.Kind() {
		case reflect.String:
			from, to := strings.ToLower(l.String()), strings.ToLower(d.String())
			if !strings.HasPrefix(from, "#") || !strings.HasPrefix(to, "#") || from == to {
				return
			}
			m := p.Geometry
			if textFields[name] {
				m = p.Text
			}
			if prev, ok := m[from]; ok && prev != to {
				t.Errorf("%s: %s maps to %s and to %s", name, from, prev, to)
			}
			m[from] = to
		case reflect.Array:
			for i := 0; i < l.Len(); i++ {
				walk(name, l.Index(i), d.Index(i))
			}
		case reflect.Struct:
			for i := 0; i < l.NumField(); i++ {
				if f := l.Type().Field(i); f.IsExported() {
					walk(f.Name, l.Field(i), d.Field(i))
				}
			}
		}
	}
	walk("", reflect.ValueOf(light), reflect.ValueOf(dark))
	return p
}

func TestDarkPaletteFile(t *testing.T) {
	p := paletteOf(t, DefaultStyle, DarkStyle)
	if len(p.Geometry) < 10 || len(p.Text) < 3 {
		t.Fatalf("the palette pairs too few colours: %d geometry, %d text", len(p.Geometry), len(p.Text))
	}
	want, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	path := filepath.FromSlash(darkPaletteFile)
	if *update {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (go test ./core/render -run TestDarkPaletteFile -update writes it)", err)
	}
	if string(got) != string(want) {
		t.Errorf("%s is out of date with DefaultStyle and DarkStyle: go test ./core/render -run TestDarkPaletteFile -update, then copy it into web/src/darkpalette.ts", darkPaletteFile)
	}
}

// The text map takes the one colour the two maps disagree on.
func TestDarkPaletteSplitsAnnotationFromFree(t *testing.T) {
	p := paletteOf(t, DefaultStyle, DarkStyle)
	if p.Text[DefaultStyle.Annotation] != strings.ToLower(DarkStyle.Annotation) || p.Geometry[DefaultStyle.Free] != strings.ToLower(DarkStyle.Free) {
		t.Errorf("annotation %s→%s, free %s→%s", DefaultStyle.Annotation, p.Text[DefaultStyle.Annotation], DefaultStyle.Free, p.Geometry[DefaultStyle.Free])
	}
}
