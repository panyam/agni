package main

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	rpt "github.com/panyam/agni/core/report"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// paramsCmd prints one part's whole datasheet record.
//
// The query relations hold the parts of a datasheet that a query can BIND, which are join keys,
// comparable scalars, and closed vocabularies. Everything else in the record is read rather than
// queried, and this command reads it outside the browser (agni issue 547; DECISIONS.md, "The
// datasheet tier is normalized into narrow relations, never flattened into a wider tuple").
//
// It takes NO DESIGN. A spec library is not a design, and the datasheet relations already answer
// against a seeded corpus with none loaded (query.NewSpecLibBase). --design exists only so a design's
// PROJECT can supply its corpus, layered over --datasheets per MPN as Overlay.SpecsOver states.
func paramsCmd() *cobra.Command {
	var sheets []string
	var designPath, format string
	c := &cobra.Command{
		Use:   "params <mpn>",
		Short: "Print one part's datasheet record: every parameter with its conditions, pins, citations, and verification state",
		Long: `Print the seeded PartSpec for one manufacturer part number: its source documents, every
parameter with its limit kind, bounds, test conditions and citation, the pins the datasheet declares,
and any constraints between them.

This is the record behind a query answer. The datalog relations carry what a query can bind (param,
param.range, param.typ, param.pin, ...); the conditions a value is valid under, the pin bindings, the
full provenance and the verification state live here.

It needs no design. Name a datasheet service with --datasheets, or name a design with --design so
the project that design belongs to supplies its own datasheets. With both, the project's spec
answers for a part it seeds and --datasheets for any other, and a note on stderr says which
answered.

A verified parameter's row says whether the verification still holds. The row reads stale when the
corpus holds a later revision of the document than the one checked, and it names both revisions.
The row reads unknown when the corpus records no revision to compare.

agnids serves a corpus and prepares its listing (agnids params serve, agnids params listing). agni
reads datasheet facts only as its client, through --datasheets.

  agni params LM1117 --datasheets seed/
  agni params LM1117 --datasheets http://127.0.0.1:8090
  agni params LM1117 --design boards/gateway/gateway.kicad_sch
  agni params LM1117 --datasheets seed/ --format json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch format {
			case "text", "json":
			default:
				return fmt.Errorf("unknown --format %q: want text or json", format)
			}
			specs, corpus, err := paramsCorpus(cmd.Context(), sheets, designPath)
			if err != nil {
				return err
			}
			if specs == nil {
				return fmt.Errorf("no datasheet corpus: name a datasheet service with --datasheets, or --design <path> for a design whose project declares one")
			}
			if p, ok := specs.(param.Prefetcher); ok {
				if err := p.Prefetch(cmd.Context(), []string{args[0]}); err != nil {
					return err
				}
			}
			spec := specs.Lookup(args[0])
			if spec != nil && len(sheets) > 0 && designPath != "" {
				if n, ok := specs.(param.CorpusNamer); ok {
					fmt.Fprintf(cmd.ErrOrStderr(), "note: answered from the %s corpus\n", n.CorpusOf(spec))
				}
			}
			if spec == nil {
				// Never an empty record. A part nobody has transcribed and a part with no parameters
				// are different answers, and printing an empty spec for the first says the second.
				// The match is case-insensitive but never fuzzy (param.ParamSet.Lookup), because a
				// near-miss MPN is a different part until a human says otherwise.
				return fmt.Errorf("no seeded spec for mpn %q in %s", args[0], corpus)
			}
			if format == "json" {
				return writeSpecJSON(cmd.OutOrStdout(), spec)
			}
			return writeSpecText(cmd.OutOrStdout(), spec)
		},
	}
	c.Flags().StringArrayVar(&sheets, "datasheets", nil, datasheetsFlagHelp)
	c.Flags().StringVar(&designPath, "design", "", "a design whose PROJECT supplies the corpus, for a part seeded in a project rather than a loose directory")
	c.Flags().StringVar(&format, "format", "text", "output format: text or json (json emits the PartSpec itself, the contract type)")
	return c
}

// paramsCorpus resolves the corpus to read and a name for it, from the two routes in.
//
// The project's corpus is layered over the flag's per MPN (Overlay.SpecsOver), so the project decides
// every part it seeds. Reading the tier from the flag alone left intake's datasheet-gap section absent
// rather than empty inside a project (agni issue 474).
func paramsCorpus(ctx context.Context, sheets []string, designPath string) (param.ParamProvider, string, error) {
	flagSpecs, _, err := flagDatasheets(ctx, sheets)
	if err != nil {
		return nil, "", err
	}
	named := strings.Join(sheets, ", ")
	if designPath == "" {
		return flagSpecs, named, nil
	}
	_, ov, err := readDesignWithConfig(designPath)
	if err != nil {
		return nil, "", err
	}
	switch {
	case ov.Specs != nil && flagSpecs != nil:
		return ov.SpecsOver(flagSpecs), "the project's datasheets or " + named, nil
	case ov.Specs != nil:
		return ov.Specs, "the project's datasheets", nil
	}
	return flagSpecs, named, nil
}

// writeSpecJSON emits the BARE PartSpec in protojson (C31). No rpc serves this, so it emits the
// contract type rather than a wrapper invented for one consumer. A script binding to it binds to the
// same message as the workbench and the params panel.
func writeSpecJSON(w io.Writer, spec *parampb.PartSpec) error {
	b, err := protojson.MarshalOptions{Multiline: true, Indent: "  ", EmitUnpopulated: true}.Marshal(spec)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(b))
	return err
}

// writeSpecText renders the record as a sequence of report.Table sections.
//
// It goes through report.Table rather than a private printer so it cannot drift from the other
// renderers (agni issue 380). A section is omitted when the spec carries nothing for it, so a minimal
// seeded part prints two short tables instead of five empty ones.
func writeSpecText(w io.Writer, spec *parampb.PartSpec) error {
	fmt.Fprintf(w, "%s\n", specHeading(spec))
	for _, s := range specSections(spec) {
		fmt.Fprintf(w, "\n%s\n", s.heading)
		if err := rpt.TableText(w, s.table); err != nil {
			return err
		}
	}
	return nil
}

// specHeading is the part's identity line, the MPN with its manufacturer and device class.
func specHeading(spec *parampb.PartSpec) string {
	var qual []string
	if m := spec.GetManufacturer(); m != "" {
		qual = append(qual, m)
	}
	if c := spec.GetDeviceClass(); c != "" {
		qual = append(qual, c)
	}
	if len(qual) == 0 {
		return spec.GetMpn()
	}
	return fmt.Sprintf("%s  (%s)", spec.GetMpn(), strings.Join(qual, ", "))
}

// specSection is one titled table of the record.
type specSection struct {
	heading string
	table   rpt.Table
}

// specSections builds the tables in reading order: what the values were read FROM, then the values,
// then the terminals they bind to, then the constraints between those.
func specSections(spec *parampb.PartSpec) []specSection {
	var out []specSection
	if t, ok := docsTable(spec); ok {
		out = append(out, specSection{"Documents", t})
	}
	if t, ok := parametersTable(spec); ok {
		out = append(out, specSection{"Parameters", t})
	}
	if t, ok := packagesTable(spec); ok {
		out = append(out, specSection{"Packages", t})
	}
	if t, ok := pinsTable(spec); ok {
		out = append(out, specSection{"Pins", t})
	}
	if t, ok := relationsTable(spec); ok {
		out = append(out, specSection{"Pin relations", t})
	}
	return out
}

// docsTable lists the source documents, each with its content hash, which decides staleness. The
// locator goes in the provenance column, since it says where this corpus keeps the file.
func docsTable(spec *parampb.PartSpec) (rpt.Table, bool) {
	t := rpt.Table{Columns: []string{"id", "title", "vendor", "content hash"}}
	for _, d := range spec.GetDocs() {
		t.Rows = append(t.Rows, rpt.TableRow{
			Cells: []string{d.GetId(), d.GetTitle(), d.GetVendor(), d.GetContentHash()},
			Cites: nonEmpty(d.GetLocator()),
		})
	}
	return t, len(t.Rows) > 0
}

// parametersTable lists every value with its limit kind, the conditions it holds under, the pins it
// binds to, and its verification state.
func parametersTable(spec *parampb.PartSpec) (rpt.Table, bool) {
	t := rpt.Table{Columns: []string{"symbol", "name", "kind", "min", "typ", "max", "unit", "conditions", "variant", "pins", "verification"}}
	for _, p := range spec.GetParameters() {
		v := p.GetValue()
		t.Rows = append(t.Rows, rpt.TableRow{
			Cells: []string{
				p.GetSymbol(),
				p.GetName(),
				param.LimitKindToken(p.GetLimitKind()),
				optNum(v.GetMin, v != nil && v.Min != nil),
				optNum(v.GetTyp, v != nil && v.Typ != nil),
				optNum(v.GetMax, v != nil && v.Max != nil),
				p.GetUnit(),
				conditionsCell(p.GetConditions()),
				p.GetAppliesTo(),
				strings.Join(p.GetPinRefs(), " "),
				verificationCell(spec, p),
			},
			Cites: nonEmpty(check.Citation(spec, p)),
		})
	}
	return t, len(t.Rows) > 0
}

// packagesTable lists the package bodies in this document. A pin NUMBER has a meaning only within a
// body.
func packagesTable(spec *parampb.PartSpec) (rpt.Table, bool) {
	t := rpt.Table{Columns: []string{"id", "name", "mpn suffix"}}
	for _, p := range spec.GetPackages() {
		t.Rows = append(t.Rows, rpt.TableRow{Cells: []string{p.GetId(), p.GetName(), p.GetMpnSuffix()}})
	}
	return t, len(t.Rows) > 0
}

// pinsTable lists the declared terminals. The numbers column is package-qualified, because a pin
// number belongs to a BODY rather than the die, and the same silicon in another package numbers
// differently.
func pinsTable(spec *parampb.PartSpec) (rpt.Table, bool) {
	t := rpt.Table{Columns: []string{"id", "name", "function", "numbers", "description"}}
	for _, p := range spec.GetPins() {
		nums := make([]string, 0, len(p.GetNumbers()))
		for _, n := range p.GetNumbers() {
			nums = append(nums, n.GetPackageRef()+":"+n.GetNumber())
		}
		t.Rows = append(t.Rows, rpt.TableRow{
			Cells: []string{p.GetId(), p.GetName(), param.PinFunctionToken(p.GetFunction()), strings.Join(nums, " "), p.GetDescription()},
			Cites: nonEmpty(check.PinCitation(spec, p)),
		})
	}
	return t, len(t.Rows) > 0
}

// relationsTable lists the constraints between two terminals. The bound is on subject MINUS
// reference, so the column order is the requirement and swapping it inverts the meaning.
func relationsTable(spec *parampb.PartSpec) (rpt.Table, bool) {
	t := rpt.Table{Columns: []string{"subject", "reference", "modality", "min", "max", "unit", "conditions", "as printed"}}
	for _, r := range spec.GetRelations() {
		d := r.GetDifference()
		t.Rows = append(t.Rows, rpt.TableRow{
			Cells: []string{
				r.GetSubjectPinRef(),
				r.GetReferencePinRef(),
				param.ModalityToken(r.GetModality()),
				optNum(d.GetMin, d != nil && d.Min != nil),
				optNum(d.GetMax, d != nil && d.Max != nil),
				r.GetUnit(),
				conditionsCell(r.GetConditions()),
				r.GetRaw(),
			},
			Cites: nonEmpty(check.RelationCitation(spec, r)),
		})
	}
	return t, len(t.Rows) > 0
}

// verificationCell reports whether anyone has stood behind a value, and what to do when the document
// has moved on.
//
// Verification snapshots a printed identity beside the hash, and STALE NAMES BOTH REVISIONS from it.
// "Verified against Rev K, corpus now holds Rev L" is a task someone can pick up, and two content
// hashes are not (DECISIONS.md, "A document revision is recorded for the reader, and never
// compared"). The state comes from param.VerificationOfIn, so staleness is decided on the hash as it
// is everywhere else, and never on these strings.
func verificationCell(spec *parampb.PartSpec, p *parampb.Parameter) string {
	state := param.VerificationOfIn(spec, p)
	v := p.GetVerification()
	switch state {
	case param.Stale:
		now := check.DocTitle(spec, p.GetProv().GetDocRef())
		return fmt.Sprintf("stale (%s checked %q, corpus holds %q)", by(v), v.GetDocRevision(), now)
	case param.Verified:
		return fmt.Sprintf("verified (%s, %s)", by(v), v.GetAt())
	case param.Unknown:
		return fmt.Sprintf("unknown (%s checked %q; this corpus records no revision to compare)", by(v), v.GetDocRevision())
	default:
		return string(param.Unverified)
	}
}

// by names the verifier, or says so when the record does not.
func by(v *parampb.Verification) string {
	if s := v.GetBy(); s != "" {
		return s
	}
	return "someone"
}

// conditionsCell renders the conditions on a value, preferring the vendor's own words. The raw text
// is always populated for a captured condition, and a reviewer matches it against the page.
func conditionsCell(cs []*parampb.Condition) string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		if r := c.GetRaw(); r != "" {
			out = append(out, r)
			continue
		}
		out = append(out, c.GetSymbol())
	}
	return strings.Join(out, "; ")
}

// optNum renders an optional bound, empty when absent. Absence is a real state (a max-only row), so
// it must not arrive as a zero.
func optNum(get func() float64, present bool) string {
	if !present {
		return ""
	}
	return strconv.FormatFloat(get(), 'g', -1, 64)
}

// nonEmpty wraps a citation for the provenance column, dropping an empty one so a row with no
// recorded source shows a blank cell rather than a stray separator.
func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}
