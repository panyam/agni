package corpus

import (
	"bytes"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/yamlpb"
)

// Promotion turns a workbench DRAFT into a seeded corpus file (agni issues 747, 749).
//
// The workbench saves a draft in the corpus store at DraftFile's path, `drafts/<MPN>.draft.json`. A
// draft is unvalidated on purpose, so a half-finished transcription can always be saved. LoadSet
// never reads a draft, so an incoherent draft cannot reach a check by sitting on disk. Only promotion
// moves a draft into the corpus, and promotion enforces Validate. Promotion belongs to the datasheet
// service, which owns the corpus and its index. The engine only reads specs.

// Promoted holds what a successful promotion produced: the spec, its seeded text, the
// corpus-relative file name to write it to, and the index to write after it. Replaces is true when
// that file already holds the same MPN. That happens when a draft is promoted again after an edit.
type Promoted struct {
	Spec     *parampb.PartSpec
	Text     []byte
	File     string
	Replaces bool
	Index    *Index
}

// PromoteError is a refusal. Problems carries every validation finding when the draft itself is not
// fit for the corpus, so a caller can list them all rather than one at a time.
type PromoteError struct {
	Reason   string
	Problems []param.Problem
}

func (e *PromoteError) Error() string {
	if len(e.Problems) == 0 {
		return e.Reason
	}
	var b strings.Builder
	b.WriteString(e.Reason)
	for _, p := range e.Problems {
		fmt.Fprintf(&b, "\n  [%s] %s", p.Kind, p.Message)
	}
	return b.String()
}

// Promote checks a draft against the corpus it is headed for. The draft is protojson, as the
// workbench writes it. Promote returns what to write, the spec's file and then the index. It writes
// nothing, and the caller owns the filesystem.
//
// The corpus is walked and validated whole, as LoadSet does, rather than trusted from prev.
// Promotion is rare and human-paced. Walking the corpus means a hand edit since the last index cannot
// slip a duplicate past the rule. prev is the index currently written, or nil. The new index advances
// its generation from prev.
//
// Promote refuses five things with a *PromoteError: a draft that does not parse, a draft that
// Validate rejects (with every problem listed), a draft naming no manufacturer (agni issue 2633), a
// corpus that does not load as it stands, and an MPN another corpus file already seeds. A corpus file may already hold the SAME MPN under the promoted
// file's name. Promote replaces that file rather than refusing it.
func Promote(draft []byte, corpus fs.FS, prev *Index) (*Promoted, error) {
	spec := &parampb.PartSpec{}
	if err := protojson.Unmarshal(draft, spec); err != nil {
		return nil, &PromoteError{Reason: fmt.Sprintf("the draft is not a PartSpec: %v", err)}
	}
	return PromoteSpec(spec, corpus, prev)
}

// PromoteSpec is Promote for a draft already parsed, as a store holding drafts as messages has it.
func PromoteSpec(spec *parampb.PartSpec, corpus fs.FS, prev *Index) (*Promoted, error) {
	if err := ready(spec, "the draft"); err != nil {
		return nil, err
	}
	// A part takes facts only from a spec naming its maker (agni issue 2503), so a spec naming none
	// would answer for no part (agni issue 2633).
	if strings.TrimSpace(spec.GetManufacturer()) == "" {
		return nil, &PromoteError{Reason: fmt.Sprintf("the draft for %q names no manufacturer, and a part takes facts only from a spec naming its maker, so no part would read it; set its Manufacturer and publish again", spec.GetMpn())}
	}
	ix, err := Build(corpus)
	if err != nil {
		return nil, &PromoteError{Reason: fmt.Sprintf("the corpus does not load as it stands, so nothing is promoted into it: %v", err)}
	}
	file, seeded, err := specFileFor(spec, ix)
	if err != nil {
		return nil, err
	}
	return promoted(spec, file, seeded, ix, prev)
}

// LoadPinMux reads a pin-mux reference from YAML (agni issue 1200). A reference is a PartSpec holding
// only pins and the docs and packages they name. A host usually writes one from its team's
// spreadsheet, so the format is the contract. Keys are PartSpec's proto field names and nothing else.
// An unknown key fails with its line, and param.CheckPinMux's refusals apply.
func LoadPinMux(b []byte) (*parampb.PartSpec, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("pin mux: invalid YAML: %w", err)
	}
	mux := &parampb.PartSpec{}
	if err := yamlpb.Decode(&doc, mux); err != nil {
		return nil, fmt.Errorf("pin mux: %w", err)
	}
	if err := param.CheckPinMux(mux); err != nil {
		return nil, err
	}
	return mux, nil
}

// MergeMux merges a pin-mux reference in LoadPinMux's YAML into the corpus's published spec for its
// MPN. It returns what to write, as Promote does. The merged spec replaces the file that already
// seeds the MPN, whatever its name, so a corpus keeps one file per MPN. An MPN the corpus does not
// seed yet gets SpecFileName's file, and the reference must then be a complete spec on its own.
// param.MergePinMux defines the merge rules and what opts changes.
//
// MergeMux refuses four things with a *PromoteError: a reference that does not load, a merge that
// MergePinMux refuses, a corpus that does not load as it stands, and a merged spec that Validate
// rejects (with every problem listed).
func MergeMux(mux []byte, opts param.PinMuxMerge, corpus fs.FS, prev *Index) (*Promoted, error) {
	ref, err := LoadPinMux(mux)
	if err != nil {
		return nil, &PromoteError{Reason: err.Error()}
	}
	ix, err := Build(corpus)
	if err != nil {
		return nil, &PromoteError{Reason: fmt.Sprintf("the corpus does not load as it stands, so nothing is merged into it: %v", err)}
	}
	var base *parampb.PartSpec
	file := SpecFileName(ref.Mpn)
	entry, seeded := ix.Lookup(ref.Mpn)
	if seeded {
		file = entry.File
		data, err := fs.ReadFile(corpus, file)
		if err != nil {
			return nil, err
		}
		if base, err = param.Load(bytes.NewReader(data)); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	spec, err := param.MergePinMux(base, ref, opts)
	if err != nil {
		return nil, &PromoteError{Reason: err.Error()}
	}
	if err := ready(spec, "the merged spec"); err != nil {
		return nil, err
	}
	return promoted(spec, file, seeded, ix, prev)
}

// ready refuses a spec Validate would reject, listing every problem.
func ready(spec *parampb.PartSpec, what string) error {
	probs := param.Problems(spec)
	if len(probs) == 0 {
		return nil
	}
	if spec.GetMpn() == "" {
		what += " (it names no mpn)"
	} else {
		what += fmt.Sprintf(" for %q", spec.GetMpn())
	}
	return &PromoteError{Reason: what + " is not ready for the corpus:", Problems: probs}
}

// promoted renders a validated spec for file and records it in ix.
func promoted(spec *parampb.PartSpec, file string, seeded bool, ix, prev *Index) (*Promoted, error) {
	text, err := param.MarshalSpecText(spec)
	if err != nil {
		return nil, err
	}
	ix.upsert(Entry{MPN: spec.GetMpn(), File: file, Hash: hashOf(text), Manufacturer: spec.GetManufacturer()})
	ix.Generation = prev.next()
	return &Promoted{Spec: spec, Text: text, File: file, Replaces: seeded, Index: ix}, nil
}

// upsert replaces the entry in e's file, or adds it, keeping the entries sorted.
func (ix *Index) upsert(e Entry) {
	// An entry is its file, since each maker's entry for a part number has one (agni issue 2503).
	for i := range ix.Entries {
		if ix.Entries[i].File == e.File {
			ix.Entries[i] = e
			return
		}
	}
	ix.Entries = append(ix.Entries, e)
	ix.sort()
}

// unsafeFileChars is anything outside a conservative portable file-name set. An MPN routinely carries
// a slash ("LM1117-3.3/NOPB"), which would otherwise turn a name into a directory.
var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

// specFileFor is where a promoted spec goes (agni issue 2503). A part number no entry seeds goes in
// its plain file, and a new maker's entry for a seeded part number in a file named for the part number
// and the maker. An entry from the spec's own maker is replaced when it is in one of those two files.
// One in a file a person named is refused, as before, so promotion never overwrites a hand-kept file.
// A spec naming no maker cannot be told from several makers' entries, so it is refused.
func specFileFor(spec *parampb.PartSpec, ix *Index) (string, bool, error) {
	mpn, maker := spec.GetMpn(), spec.GetManufacturer()
	plain := SpecFileName(mpn)
	own := plain
	if k := param.MakerKey(maker); k != "" {
		own = strings.TrimSuffix(plain, ".textproto") + "." + SpecFileName(k)
	}
	entries := ix.All(mpn)
	if maker == "" && len(entries) > 1 {
		return "", false, &PromoteError{Reason: fmt.Sprintf("the corpus seeds %q from more than one maker, and the draft names none; name the draft's manufacturer", mpn)}
	}
	for _, e := range entries {
		if e.Manufacturer != "" && maker != "" && !param.SameMaker(e.Manufacturer, maker) {
			continue
		}
		if e.File != plain && e.File != own {
			return "", false, &PromoteError{Reason: fmt.Sprintf("the corpus already seeds %q in %s; promoting would add %s, and one MPN in two files fails every load. Edit or remove %s first", mpn, e.File, plain, e.File)}
		}
		return e.File, true, nil
	}
	if len(entries) == 0 {
		return plain, false, nil
	}
	return own, false, nil
}

// SpecFileName is the corpus file a promoted spec is written to. The name is for people. LoadSet keys
// a spec by the MPN inside the file, never by its name.
func SpecFileName(mpn string) string {
	return unsafeFileChars.ReplaceAllString(mpn, "_") + ".textproto"
}
