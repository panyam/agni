// Command kicadrevise makes a fixture's next revision from a KiCad project folder, by removing
// parts, renaming nets and changing values (agni issue 1612).
//
//	go run ./tools/kicadrevise -src <project dir> -out <dir> \
//	    -drop R124 -rename UART3_DEBUG.TX=UART3_DEBUG_TXD -value C38=C_220n_0402
//
// A dropped part loses its schematic symbol and its footprint. The wires and copper that reached
// it stay, as they would after a delete in KiCad. A renamed net changes its label text in the
// schematic and its name on the board, keeping the sheet path the board puts in front. A changed
// value is set on the symbol and on the footprint.
//
// Like kicadcut, it works on the text, so everything it leaves alone is byte-for-byte what KiCad
// wrote. It fails when an edit matches nothing, so a revision never quietly differs in fewer ways
// than asked.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// pairs is a repeatable old=new flag.
type pairs map[string]string

func (p pairs) String() string { return fmt.Sprint(map[string]string(p)) }

func (p pairs) Set(v string) error {
	k, val, ok := strings.Cut(v, "=")
	if !ok || k == "" || val == "" {
		return fmt.Errorf("want old=new, got %q", v)
	}
	p[k] = val
	return nil
}

// list is a repeatable flag.
type list []string

func (l *list) String() string { return strings.Join(*l, ",") }

func (l *list) Set(v string) error { *l = append(*l, v); return nil }

// edits is what one revision changes.
type edits struct {
	drop   map[string]bool
	rename pairs
	value  pairs
}

func main() {
	src := flag.String("src", "", "the KiCad project folder to revise")
	out := flag.String("out", "", "the folder to write the revision into")
	var drop list
	rename, value := pairs{}, pairs{}
	flag.Var(&drop, "drop", "a ref-des to remove, repeatable")
	flag.Var(rename, "rename", "a net label to rename, old=new, repeatable")
	flag.Var(value, "value", "a part's new value, ref=value, repeatable")
	flag.Parse()
	if *src == "" || *out == "" || len(drop)+len(rename)+len(value) == 0 {
		flag.Usage()
		os.Exit(2)
	}
	e := edits{drop: map[string]bool{}, rename: rename, value: value}
	for _, r := range drop {
		e.drop[r] = true
	}
	if err := run(*src, *out, e); err != nil {
		fmt.Fprintln(os.Stderr, "kicadrevise:", err)
		os.Exit(1)
	}
}

func run(src, out string, e edits) error {
	files, err := filepath.Glob(filepath.Join(src, "*.kicad_*"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("%s holds no KiCad files", src)
	}
	if err := os.MkdirAll(out, 0o750); err != nil {
		return err
	}
	hits := map[string]int{}
	for _, f := range files {
		raw, err := os.ReadFile(f) // #nosec G304 -- a developer tool reading the folder its own -src flag names
		if err != nil {
			return err
		}
		text := string(raw)
		switch filepath.Ext(f) {
		case ".kicad_sch":
			text = reviseSheet(text, e, hits)
		case ".kicad_pcb":
			text = reviseBoard(text, e, hits)
		}
		if err := os.WriteFile(filepath.Join(out, filepath.Base(f)), []byte(text), 0o600); err != nil { // #nosec G703 -- writes into the folder its own -out flag names
			return err
		}
	}
	var missed []string
	for r := range e.drop {
		missed = append(missed, check(hits, "drop sch "+r, "drop pcb "+r)...)
	}
	for r := range e.value {
		missed = append(missed, check(hits, "value sch "+r, "value pcb "+r)...)
	}
	for n := range e.rename {
		missed = append(missed, check(hits, "rename sch "+n, "rename pcb "+n)...)
	}
	if len(missed) > 0 {
		sort.Strings(missed)
		return fmt.Errorf("these edits matched nothing: %s", strings.Join(missed, ", "))
	}
	return nil
}

func check(hits map[string]int, keys ...string) []string {
	var out []string
	for _, k := range keys {
		if hits[k] == 0 {
			out = append(out, k)
		}
	}
	return out
}

// span is one top-level list of a file, by its byte offsets.
type span struct{ a, b int }

// topItems lists the direct children of the file's root list, skipping quoted strings, as
// kicadcut does.
func topItems(s string) []span {
	var out []span
	depth, start := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			for i++; i < len(s) && s[i] != '"'; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		case '(':
			depth++
			if depth == 2 {
				start = i
			}
		case ')':
			if depth == 2 {
				out = append(out, span{start, i + 1})
			}
			depth--
		}
	}
	return out
}

var (
	headRe  = regexp.MustCompile(`^\(\s*([^\s()]+)`)
	refRe   = regexp.MustCompile(`\(property "Reference" "([^"]+)"`)
	labelRe = regexp.MustCompile(`^\((?:label|global_label|hierarchical_label) "([^"]+)"`)
)

func head(t string) string {
	if m := headRe.FindStringSubmatch(t); m != nil {
		return m[1]
	}
	return ""
}

// rewrite rebuilds s with each top-level item passed through f. f returns the item's new text, or
// "" to drop it along with the whitespace that led up to it.
func rewrite(s string, f func(item string) string) string {
	var b strings.Builder
	last := 0
	for _, sp := range topItems(s) {
		lead := s[last:sp.a]
		item := f(s[sp.a:sp.b])
		if item != "" {
			b.WriteString(lead)
			b.WriteString(item)
		}
		last = sp.b
	}
	b.WriteString(s[last:])
	return b.String()
}

func setValue(item, v string) (string, bool) {
	re := regexp.MustCompile(`\(property "Value" "[^"]*"`)
	loc := re.FindStringIndex(item)
	if loc == nil {
		return item, false
	}
	return item[:loc[0]] + `(property "Value" "` + v + `"` + item[loc[1]:], true
}

func reviseSheet(s string, e edits, hits map[string]int) string {
	return rewrite(s, func(item string) string {
		switch head(item) {
		case "symbol":
			m := refRe.FindStringSubmatch(item)
			if m == nil {
				return item
			}
			if e.drop[m[1]] {
				hits["drop sch "+m[1]]++
				return ""
			}
			if v, ok := e.value[m[1]]; ok {
				out, done := setValue(item, v)
				if done {
					hits["value sch "+m[1]]++
				}
				return out
			}
		case "label", "global_label", "hierarchical_label":
			m := labelRe.FindStringSubmatch(item)
			if m == nil {
				return item
			}
			if n, ok := e.rename[m[1]]; ok {
				hits["rename sch "+m[1]]++
				return strings.Replace(item, `"`+m[1]+`"`, `"`+n+`"`, 1)
			}
		}
		return item
	})
}

func reviseBoard(s string, e edits, hits map[string]int) string {
	s = rewrite(s, func(item string) string {
		if head(item) != "footprint" {
			return item
		}
		m := refRe.FindStringSubmatch(item)
		if m == nil {
			return item
		}
		if e.drop[m[1]] {
			hits["drop pcb "+m[1]]++
			return ""
		}
		if v, ok := e.value[m[1]]; ok {
			out, done := setValue(item, v)
			if done {
				hits["value pcb "+m[1]]++
			}
			return out
		}
		return item
	})
	// A board names a net by its sheet path and label, "/USB Debug, PD/UART3_DEBUG.TX", both where
	// the net is declared and on every pad and track it reaches.
	for old, n := range e.rename {
		re := regexp.MustCompile(`(\(net \d+ "(?:[^"]*/)?)` + regexp.QuoteMeta(old) + `"`)
		hits["rename pcb "+old] += len(re.FindAllStringIndex(s, -1))
		s = re.ReplaceAllString(s, "${1}"+n+`"`)
	}
	return s
}
