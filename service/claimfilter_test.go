package service

import (
	"errors"
	"testing"
)

func claimRowOf(key, value, producer string, num float64, disagrees bool) claimRow {
	return claimRow{text: map[string]string{"key": key, "value": value, "producer": producer, "subject_kind": "net", "layer": "project"},
		num: &num, flags: map[string]bool{"counts": true, "disagrees": disagrees}}
}

// Each filter runs over three rows of a net that disagrees about its voltage, and says which rows
// pass (agni issue 2420). A dotted number, a quoted producer, a prefix wildcard, NOT and OR all
// reach the rows they name.
func TestClaimFilterSelectsTheRowsItNames(t *testing.T) {
	rows := []claimRow{
		claimRowOf("volts", "1.8", "intent:io_rail", 1.8, true),
		claimRowOf("volts", "3", "datasheet:SYN-LDO-3V0", 3, true),
		claimRowOf("domain", "io", "intent:io_rail", 0, false),
	}
	rows[2].num = nil
	for _, c := range []struct {
		filter string
		want   string
	}{
		{``, "111"},
		{`key = "volts" AND disagrees`, "110"},
		{`key = volts disagrees`, "110"},
		{`KEY_IS_NOT_A_FIELD_BUT` + ` = x OR key = domain`, ""},
		{`num > 2.9`, "010"},
		{`num <= 1.8`, "100"},
		{`producer = "intent:*"`, "101"},
		{`producer : "ldo"`, "010"},
		{`NOT disagrees`, "001"},
		{`-disagrees`, "001"},
		{`key = domain OR num = 3`, "011"},
		{`(key = domain OR num = 3) AND layer = PROJECT`, "011"},
		{`disagrees = false`, "001"},
	} {
		p, err := compileClaimFilter(c.filter)
		if c.want == "" {
			if !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("%s: err = %v; want INVALID_ARGUMENT", c.filter, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.filter, err)
			continue
		}
		got := ""
		for _, r := range rows {
			if p(r) {
				got += "1"
			} else {
				got += "0"
			}
		}
		if got != c.want {
			t.Errorf("%s passes rows %s; want %s", c.filter, got, c.want)
		}
	}
	for _, bad := range []string{`volts`, `num : 3`, `num > high`, `counts > true`, `regex(key, "v")`, `key < "v"`, `key = `} {
		if _, err := compileClaimFilter(bad); !errors.Is(err, ErrInvalidArgument) {
			t.Errorf("%s: err = %v; want INVALID_ARGUMENT", bad, err)
		}
	}
}
