package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/encoding/protojson"
)

// TestTheUnresolvedGateCoversEveryVerdictALostLibraryChanges is agni issue 88's acceptance oracle.
// The full read of Glasgow supplies the right answers independently. Each case deletes one symbol
// from the schematics' embedded library, so its parts lose their pins, and checks the board again.
// Every verdict that differs from the full read must be inconclusive, so the gate never turns a
// lost pin into a confident answer. The count of verdicts kept measures how much the per-subject
// gate keeps over the design-wide one, which kept none.
//
// Only the rules the gate covers are compared, meaning those that read connectivity, less
// symbol-unresolved, which reports the loss itself.
//
// A verdict the lossy read no longer states is sorted by what the loss did to its subject (agni
// issue 1944). KiCad names a net after one of its pins, so a lost pin can rename a net, and the
// verdict comes back inconclusive under the new name. A net can lose every pin, a pin can belong to
// a lost part the read cannot name, and a net the gate reaches can fall out of a rule's selection.
// The case fails on a verdict that vanishes for none of these reasons, and on one whose net the
// reader left out of nets_missing_pins (agni issue 1978). A net rule that declares a LostSelection
// restates a net a lost pin may have brought into its selection (agni issue 1981). It fails on a
// spurious inconclusive too, one on a subject the full read never judged, so a selection that
// restates too much shows here. A net that falls out of a rule's selection and that no declaration
// restates is still a drop nothing reports, and the log lists each one.
func TestTheUnresolvedGateCoversEveryVerdictALostLibraryChanges(t *testing.T) {
	t.Parallel()
	src := auditBoards[0].dir
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("%s missing (run `make samples-oracle`): %v", src, err)
	}
	full := oracleVerdicts(t, src)
	if len(full) < auditBoards[0].minVerdicts {
		t.Fatalf("the full read stated %d verdicts, want at least %d", len(full), auditBoards[0].minVerdicts)
	}
	gatedRule := map[string]bool{}
	for _, r := range check.BuiltinRules() {
		for _, fact := range r.Reads {
			if check.TierOf(fact) == check.TierConnectivity && r.Name != "symbol-unresolved" {
				gatedRule[r.Name] = true
			}
		}
	}
	if len(gatedRule) < 20 {
		t.Fatalf("%d rules read connectivity, want at least 20", len(gatedRule))
	}
	victims := oracleVictims(t, src)
	if len(victims) < 6 {
		t.Fatalf("picked %d symbols to remove, want at least 6", len(victims))
	}
	for _, sym := range victims {
		t.Run(sym, func(t *testing.T) {
			dir := copyBoardWithout(t, src, sym)
			lost, undecided := oracleRun(t, dir)
			lc := lossClasses(t, src, dir)
			kept, gated, renamed, goneNet, lostPin, droppedNet, named, missed := 0, 0, 0, 0, 0, 0, 0, 0
			var vanished []string
			for id, want := range full {
				if !gatedRule[ruleOfID(id)] {
					continue
				}
				got, ok := lost[id]
				if !ok {
					switch subj := subjectOfID(id); {
					case lc.wholly[subj]:
						goneNet++
					case lc.lostPin(subj):
						lostPin++
					case lc.renamed(id, lost):
						renamed++
					case undecided[ruleOfID(id)][subj] || undecided[ruleOfID(id)][lc.renames[subj]]:
						named++
					case lc.reached[subj] || lc.reached[lc.renames[subj]]:
						droppedNet++
						t.Errorf("dropped: %s, %s on the full read, and the gate's finding does not name it as undecided", id, want)
					case lc.touched[subj]:
						missed++
						t.Errorf("%s: the reader left its net out of nets_missing_pins, so the gate never reached it", id)
					default:
						vanished = append(vanished, id)
					}
					continue
				}
				switch {
				case got == "inconclusive" && want != "inconclusive":
					gated++
				case got != want:
					t.Errorf("%s: the full read says %s, and with %s lost the check says %s", id, want, sym, got)
				default:
					kept++
				}
			}
			restated, spurious := 0, 0
			for id, got := range lost {
				if _, ok := full[id]; ok || !gatedRule[ruleOfID(id)] {
					continue
				}
				if got != "inconclusive" {
					t.Errorf("%s: a subject only the lossy read has says %s, want inconclusive", id, got)
				}
				subj := subjectOfID(id)
				switch {
				case strings.HasPrefix(subj, "component:") && lc.lostRef[strings.TrimPrefix(subj, "component:")]:
					restated++
				case !lc.judgedOnFull(id, full):
					spurious++
					t.Errorf("spurious: %s, which the full read never judged, says inconclusive", id)
				}
			}
			if gated == 0 {
				t.Errorf("removing %s gated no verdict, so the case proves nothing", sym)
			}
			sort.Strings(vanished)
			for _, id := range vanished {
				t.Errorf("%s: the full read states it, and with %s lost the check says nothing, though no lost pin reaches it", id, sym)
			}
			t.Logf("%s lost: %d verdicts kept, %d gated, %d on a renamed net and gated, %d on a net that lost every pin, %d on a pin of a lost part, %d named undecided on the gate's finding (of %d nets it names), %d on a net the gate reaches that a rule stopped stating, %d on a net the reader missed; %d lost parts stated inconclusive, %d spurious inconclusives", sym, kept, gated, renamed, goneNet, lostPin, named, listed(undecided), droppedNet, missed, restated, spurious)
		})
	}
}

// lossClass sorts the verdicts a lossy read no longer states by what the loss did to their subject.
type lossClass struct {
	lostRef map[string]bool   // parts that lost their pins
	wholly  map[string]bool   // net subjects, as a verdict id spells them, whose every pin was lost
	renames map[string]string // pin-named net subjects renamed by the loss, old to new
	reached map[string]bool   // net subjects the gate reaches on the lossy read
	touched map[string]bool   // net subjects within reach of a lost part's pin on the full read
}

// lossClasses reads the board in src and its lossy copy in dir. It pairs each net the full read named
// after a pin with the lossy net that holds the same connections, less those of the lost parts, since
// a lost pin can rename such a net.
func lossClasses(t *testing.T, src, dir string) lossClass {
	t.Helper()
	full, err := readDesign(src)
	if err != nil {
		t.Fatal(err)
	}
	lossy, err := readDesign(dir)
	if err != nil {
		t.Fatal(err)
	}
	lc := lossClass{lostRef: map[string]bool{}, wholly: map[string]bool{}, renames: map[string]string{}, reached: map[string]bool{}, touched: map[string]bool{}}
	for _, u := range lossy.GetInputDiagnostics().GetUnresolvedSymbols() {
		for _, r := range u.GetRefDes() {
			lc.lostRef[r] = true
		}
	}
	key := func(n *ir.Net) string {
		var cs []string
		for _, c := range n.GetConnections() {
			if !lc.lostRef[c.GetComponentRef()] {
				cs = append(cs, c.GetComponentRef()+"."+c.GetPinRef())
			}
		}
		sort.Strings(cs)
		return strings.Join(cs, " ")
	}
	// spell writes a net subject the way a verdict id does, kind and percent-escapes included.
	spell := func(name string) string {
		return subjectOfID(check.VerdictID(check.Verdict{Subjects: []check.Entity{check.NetNameEntity(name)}}))
	}
	byKey := map[string]string{}
	for _, n := range lossy.GetNets() {
		byKey[key(n)] = n.GetName()
	}
	for _, n := range full.GetNets() {
		k := key(n)
		if k == "" {
			lc.wholly[spell(n.GetName())] = true
			continue
		}
		name := n.GetName()
		if !strings.HasPrefix(name, "Net-(") && !strings.HasPrefix(name, "unconnected-(") {
			continue
		}
		if alt, ok := byKey[k]; ok && alt != name {
			lc.renames[spell(name)] = spell(alt)
		}
	}
	fm := check.NewModel(full)
	for _, n := range fm.Nets() {
		for _, c := range n.GetConnections() {
			if lc.lostRef[c.GetComponentRef()] {
				for _, rn := range fm.PowerReach(n, check.PinLossReachHops).Nets {
					lc.touched[spell(rn.GetName())] = true
				}
				break
			}
		}
	}
	m := check.NewModel(lossy)
	byName := map[string]*ir.Net{}
	for _, n := range m.Nets() {
		byName[n.GetName()] = n
	}
	for _, name := range m.NetsMissingPins() {
		if n := byName[name]; n != nil {
			for _, rn := range m.PowerReach(n, check.PinLossReachHops).Nets {
				lc.reached[spell(rn.GetName())] = true
			}
		}
	}
	return lc
}

// judgedOnFull reports whether the full read has a verdict from the same rule on the subject a lossy
// verdict id names, reading a renamed net under its old name.
func (lc lossClass) judgedOnFull(id string, full map[string]string) bool {
	if _, ok := full[id]; ok {
		return true
	}
	for old, alt := range lc.renames {
		for _, end := range []string{")", ","} {
			if strings.Contains(id, alt+end) {
				if _, ok := full[strings.ReplaceAll(id, alt+end, old+end)]; ok {
					return true
				}
			}
		}
	}
	return false
}

// lostPin reports whether a subject is a pin of a part that lost its pins. The lossy read cannot name
// such a pin, and symbol-unresolved names the part.
func (lc lossClass) lostPin(subj string) bool {
	rest, ok := strings.CutPrefix(subj, "pin:")
	if !ok {
		return false
	}
	ref, _, _ := strings.Cut(rest, ".")
	return lc.lostRef[ref]
}

// renamed reports whether a verdict id names a net the loss renamed, and the lossy read states it
// inconclusive under the new name.
func (lc lossClass) renamed(id string, lost map[string]string) bool {
	out, changed := id, false
	for old, alt := range lc.renames {
		for _, end := range []string{")", ","} {
			if strings.Contains(out, old+end) {
				out = strings.ReplaceAll(out, old+end, alt+end)
				changed = true
			}
		}
	}
	return changed && lost[out] == "inconclusive"
}

// subjectOfID returns the subject tuple a verdict id names, without the parentheses.
func subjectOfID(id string) string {
	_, rest, _ := strings.Cut(id, ":(")
	return strings.TrimSuffix(rest, ")")
}

// ruleOfID returns the rule name a verdict id starts with.
func ruleOfID(id string) string {
	rule, _, _ := strings.Cut(id, ":(")
	return rule
}

// oracleVerdicts checks the board in dir and returns each verdict's outcome by id.
func oracleVerdicts(t *testing.T, dir string) map[string]string {
	t.Helper()
	out, _ := oracleRun(t, dir)
	return out
}

// listed counts the undecided nets the gate's findings name, over every rule.
func listed(undecided map[string]map[string]bool) int {
	n := 0
	for _, nets := range undecided {
		n += len(nets)
	}
	return n
}

// oracleRun checks the board in dir and returns its verdicts by id, and for each rule the net
// subjects the gate's finding names as undecided (agni issue 1984), spelled as a verdict id spells
// them.
func oracleRun(t *testing.T, dir string) (map[string]string, map[string]map[string]bool) {
	t.Helper()
	var resp webapi.CheckDesignResponse
	if err := protojson.Unmarshal([]byte(runCheck(t, "--verdicts", "--format", "json", dir)), &resp); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, v := range resp.GetVerdicts() {
		out[v.GetId()] = auditOutcome(v.GetOutcome())
	}
	undecided := map[string]map[string]bool{}
	for _, f := range resp.GetFindings() {
		for _, c := range f.GetContext() {
			if c.GetRole() != check.UndecidedRole || c.GetSubject().GetKind() != check.KindNet {
				continue
			}
			if undecided[f.GetRule()] == nil {
				undecided[f.GetRule()] = map[string]bool{}
			}
			undecided[f.GetRule()][subjectOfID(check.VerdictID(check.Verdict{Subjects: []check.Entity{check.NetNameEntity(c.GetSubject().GetRef())}}))] = true
		}
	}
	return out, undecided
}

// oracleVictims picks every fifth placed symbol from Glasgow's embedded library, so the cases spread
// across connectors, ICs and passives without depending on any one part's name. Power and graphic
// symbols are left out, since losing a logo loses no pin.
func oracleVictims(t *testing.T, dir string) []string {
	t.Helper()
	placed := map[string]bool{}
	for _, f := range schematics(t, dir) {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, chunk := range strings.Split(string(b), `(lib_id "`)[1:] {
			if name, _, ok := strings.Cut(chunk, `"`); ok && !strings.HasPrefix(name, "power:") && !strings.HasPrefix(name, "Graphic:") {
				placed[name] = true
			}
		}
	}
	names := make([]string, 0, len(placed))
	for n := range placed {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []string
	for i := 0; i < len(names); i += 5 {
		out = append(out, names[i])
	}
	return out
}

func schematics(t *testing.T, dir string) []string {
	t.Helper()
	fs, err := filepath.Glob(filepath.Join(dir, "*.kicad_sch"))
	if err != nil || len(fs) == 0 {
		t.Fatalf("no schematics in %s: %v", dir, err)
	}
	return fs
}

// copyBoardWithout copies the board into a temporary folder with sym deleted from every
// schematic's embedded library.
func copyBoardWithout(t *testing.T, src, sym string) string {
	t.Helper()
	dir := t.TempDir()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	removed := false
	for _, e := range entries {
		if e.IsDir() {
			if err := os.CopyFS(filepath.Join(dir, e.Name()), os.DirFS(filepath.Join(src, e.Name()))); err != nil {
				t.Fatal(err)
			}
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(e.Name(), ".kicad_sch") {
			var cut bool
			b, cut = withoutLibSymbol(b, sym)
			removed = removed || cut
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !removed {
		t.Fatalf("%s is in no schematic's embedded library", sym)
	}
	return dir
}

// withoutLibSymbol deletes the top-level (symbol "name" ...) form inside a schematic's lib_symbols.
func withoutLibSymbol(b []byte, name string) ([]byte, bool) {
	s := string(b)
	lib := strings.Index(s, "(lib_symbols")
	if lib < 0 {
		return b, false
	}
	head := `(symbol "` + name + `"`
	for i := lib + 1; i < len(s); {
		j := strings.Index(s[i:], head)
		if j < 0 {
			return b, false
		}
		start := i + j
		if depthAt(s, lib, start) != 1 {
			i = start + 1
			continue
		}
		end := formEnd(s, start)
		return []byte(s[:start] + s[end:]), true
	}
	return b, false
}

// depthAt counts the forms open between from and at, so 1 means a direct child of the form at from.
func depthAt(s string, from, at int) int {
	depth, inStr := 0, false
	for i := from; i < at; i++ {
		switch c := s[i]; {
		case inStr && c == '\\':
			i++
		case c == '"':
			inStr = !inStr
		case !inStr && c == '(':
			depth++
		case !inStr && c == ')':
			depth--
		}
	}
	return depth
}

// formEnd returns the index just past the form opening at start.
func formEnd(s string, start int) int {
	depth, inStr := 0, false
	for i := start; i < len(s); i++ {
		switch c := s[i]; {
		case inStr && c == '\\':
			i++
		case c == '"':
			inStr = !inStr
		case !inStr && c == '(':
			depth++
		case !inStr && c == ')':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}
