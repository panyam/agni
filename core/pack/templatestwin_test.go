package pack

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// The rule set page's assert form shows each template's parameters from the same fixture, so a
// template added or changed here fails until the page's copy moves with it (agni issue 2647).
func TestTemplatesTwin(t *testing.T) {
	b, err := os.ReadFile("testdata/templates_twin.json")
	if err != nil {
		t.Fatal(err)
	}
	var twin struct {
		Templates map[string][]string `json:"templates"`
	}
	if err := json.Unmarshal(b, &twin); err != nil {
		t.Fatal(err)
	}
	if len(twin.Templates) != len(Templates) || len(Templates) < 7 {
		t.Fatalf("the twin has %d templates and Templates %d; want the same, at least 7", len(twin.Templates), len(Templates))
	}
	for name, params := range Templates {
		if !reflect.DeepEqual(append([]string{}, twin.Templates[name]...), append([]string{}, params...)) {
			t.Errorf("template %s reads %v, the twin says %v", name, params, twin.Templates[name])
		}
	}
}
