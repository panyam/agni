package query

import (
	"testing"

	"github.com/panyam/agni/core/facts"
)

func TestASortedTierIsFiledInPlace(t *testing.T) {
	rows := []facts.Row{{Relation: "a", Subject: "1"}, {Relation: "a", Subject: "2"}, {Relation: "b", Subject: "3"}}
	into := map[string][]facts.Row{}
	fileRows(into, rows)
	if len(into["a"]) != 2 || len(into["b"]) != 1 {
		t.Fatalf("filed a=%v b=%v, want two and one", into["a"], into["b"])
	}
	if &into["a"][0] != &rows[0] || &into["b"][0] != &rows[2] {
		t.Error("a sorted tier's runs were copied, want them filed in place")
	}
	if cap(into["a"]) != 2 {
		t.Errorf("relation a has capacity %d, want 2 so an append cannot write over b's rows", cap(into["a"]))
	}
}

func TestUnsortedRowsAreFiledByRelation(t *testing.T) {
	rows := []facts.Row{{Relation: "b", Subject: "1"}, {Relation: "a", Subject: "2"}, {Relation: "b", Subject: "3"}}
	into := map[string][]facts.Row{"a": {{Relation: "a", Subject: "0"}}}
	fileRows(into, rows)
	if len(into["a"]) != 2 || len(into["b"]) != 2 || into["b"][1].Subject != "3" {
		t.Errorf("filed a=%v b=%v, want a's earlier row kept and both b rows in order", into["a"], into["b"])
	}
}
