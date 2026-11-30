package check

import "testing"

// A rename rewrites the net element of an id and nothing else. A net name holding the tuple's own
// characters is matched in its escaped spelling, so "A,B" never matches a tuple of A and B.
func TestRenameNetInID(t *testing.T) {
	for _, tc := range []struct{ id, old, new, want string }{
		{"i2c-pull-up:(net:XTAL_IN)", "XTAL_IN", "CLK_IN", "i2c-pull-up:(net:CLK_IN)"},
		{"copper-clearance:(net:GND,net:XTAL_OUT)", "XTAL_OUT", "CLK_OUT", "copper-clearance:(net:GND,net:CLK_OUT)"},
		{"r:(component:XTAL_IN,net:XTAL_IN)", "XTAL_IN", "CLK", "r:(component:XTAL_IN,net:CLK)"},
		{"r:(net:XTAL_IN_B)", "XTAL_IN", "CLK", "r:(net:XTAL_IN_B)"},
		{"r:(net:A%2CB)", "A,B", "C", "r:(net:C)"},
		{"r:(net:A,net:B)", "A,B", "C", "r:(net:A,net:B)"},
		{"r:(net:X)", "X", "Y(1)", "r:(net:Y%281%29)"},
	} {
		if got := RenameNetInID(tc.id, tc.old, tc.new); got != tc.want {
			t.Errorf("RenameNetInID(%q, %q, %q) = %q, want %q", tc.id, tc.old, tc.new, got, tc.want)
		}
	}
	// The rewritten id is the id VerdictID gives the renamed verdict.
	v := Verdict{Rule: "copper-clearance", Subjects: []Entity{{Kind: KindNet, Ref: "GND"}, {Kind: KindNet, Ref: "XTAL_OUT"}}}
	before := VerdictID(v)
	v.Subjects[1].Ref = "CLK_OUT"
	if got, want := RenameNetInID(before, "XTAL_OUT", "CLK_OUT"), VerdictID(v); got != want {
		t.Errorf("rewritten id %q differs from the renamed verdict's id %q", got, want)
	}
}

// Two ids with the same rule and the same elements in another order share a key, and an id with
// different elements does not.
func TestUnorderedIDKey(t *testing.T) {
	if a, b := UnorderedIDKey("copper-clearance:(net:GND,net:CLK_OUT)"), UnorderedIDKey("copper-clearance:(net:CLK_OUT,net:GND)"); a != b {
		t.Errorf("reordered elements gave keys %q and %q", a, b)
	}
	if a, b := UnorderedIDKey("r:(net:A,net:B)"), UnorderedIDKey("r:(net:A,net:C)"); a == b {
		t.Errorf("different elements shared the key %q", a)
	}
	if a, b := UnorderedIDKey("r:(net:A,net:B)"), UnorderedIDKey("s:(net:B,net:A)"); a == b {
		t.Errorf("different rules shared the key %q", a)
	}
}
