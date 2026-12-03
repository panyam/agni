package sexpr

import (
	"strings"
	"testing"
)

// KiCad 9.0 writes a pad's teardrops with filter_ratio missing its '(', and KiCad reads it as a list
// the next ')' closes. Under Implicit the parse does the same, inside the named list alone, and the
// rest of the file keeps its shape (agni issue 681).
func TestImplicitOpensAListAtABareKeyword(t *testing.T) {
	const src = `(pcb (pad 1 (teardrops (best_length_ratio 0.5) (curved_edges no)filter_ratio 0.9)
		(enabled yes)) (net 1)) (fp_text reference "R1" (at 0 0) hide (effects)))`
	if _, err := Parse(strings.NewReader(src), KiCadStrings); err == nil || !strings.Contains(err.Error(), "outside the top-level expression") {
		t.Fatalf("without Implicit the parse should stop at the stray ')', got %v", err)
	}
	var opened []string
	root, err := ParseWith(strings.NewReader(src), KiCadStrings, Skips{
		Implicit: []string{"teardrops"},
		Opened:   func(parent, keyword string) { opened = append(opened, parent+"/"+keyword) },
	})
	if err != nil {
		t.Fatal(err)
	}
	td := root.Child("pad").Child("teardrops")
	if td == nil {
		t.Fatal("no teardrops under the pad")
	}
	if got := td.Child("filter_ratio").Arg(1).Text(); got != "0.9" {
		t.Errorf("filter_ratio reads %q, want 0.9", got)
	}
	if got := td.Child("enabled").Arg(1).Text(); got != "yes" {
		t.Errorf("enabled reads %q inside teardrops, want yes", got)
	}
	if got := root.Child("pad").Child("net").Arg(1).Text(); got != "1" {
		t.Errorf("the pad's net reads %q, want 1, so the pad closed early", got)
	}
	if strings.Join(opened, ",") != "teardrops/filter_ratio" {
		t.Errorf("Opened heard %v, want [teardrops/filter_ratio]", opened)
	}
	// A bare flag outside a named list stays an atom.
	fp := root.Child("fp_text")
	if fp == nil || fp.Child("hide") != nil || fp.Arg(4).Text() != "hide" {
		t.Errorf("fp_text's bare hide should stay an atom, got %v", fp)
	}
}
