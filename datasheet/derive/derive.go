// Package derive is the deterministic extraction stage of the datasheet pipeline. It
// computes PartSpec = f(document, toolchain, recipes, patches). It consumes a doc-IR
// (agni.v1.doc), classifies tables through declarative recipes, and tokenizes rows into
// parameter-IR rows. It applies pinned human patches LAST so a verified fix cannot
// regress. It emits the PartSpec with a RunManifest, and the manifest pins the inputs
// and lists every gap the run saw and did not extract. The package is pure data-in
// data-out with no I/O (CONSTRAINTS C1), and its loaders take fs.FS.
//
// The stages and the trust posture are in
// docsite/content/architecture/datasheet-layer.md#how-a-partspec-is-derived-from-a-document.
package derive

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/num"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/doc"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	docpb "github.com/panyam/agni/datasheet/gen/go/agni/v1/doc"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Version is the derive stage's toolchain pin, recorded in every RunManifest. Bump
// it on any behavior change; the golden agreement tests are the regression gate.
const Version = "derive/v2"

// Confidence is stamped on every derived parameter. It is below 1 because only a human
// verification (param.MarkVerified) sets 1.0.
const Confidence = 0.9

// Identity is the part identity the operator supplies for a derivation, because the
// doc-IR does not know what part it describes.
type Identity struct {
	MPN          string
	Manufacturer string
	DeviceClass  string
	// Locator is where this corpus keeps the document, for SourceDoc.locator. Run
	// takes a decoded Document and not a path, so it cannot know. Empty means the
	// corpus records no location.
	Locator string
	// Title is the document's literature number and revision, for SourceDoc.title, as
	// param.DocumentTitle makes it from the corpus listing's row (agni issue 290). Empty
	// means the corpus records no revision, and the run says so as a gap.
	Title string
}

// Run derives a PartSpec from a doc-IR. It attaches titles to untitled tables,
// classifies them through the recipes matching the document, applies patches,
// tokenizes rows, validates, and emits spec + manifest. The error return is for
// structural failures, such as an invalid recipe regex or a spec that fails
// param.Validate (a derive bug). Data-level shortfalls are never errors. They are
// manifest gaps.
func Run(d *docpb.Document, recipes []*derivepb.Recipe, patches []*derivepb.Patch, id Identity) (*parampb.PartSpec, *derivepb.RunManifest, error) {
	if id.MPN == "" {
		return nil, nil, errors.New("derive: identity.MPN is required (the join key of the emitted spec)")
	}
	work := proto.Clone(d).(*docpb.Document)

	manifest := &derivepb.RunManifest{
		DocContentHash: work.ContentHash,
		DocProducer:    work.Producer,
		DeriveVersion:  Version,
		Mpn:            id.MPN,
		Manufacturer:   id.Manufacturer,
	}
	spec := &parampb.PartSpec{
		Mpn:          id.MPN,
		Manufacturer: id.Manufacturer,
		DeviceClass:  id.DeviceClass,
		Docs: []*parampb.SourceDoc{{
			Id: "src",
			// Title is NOT filled from the doc-IR. SourceDoc.title is the vendor's document
			// number and revision as printed, while producers fill Document.title with the PART
			// number, so copying it gave a citation that could not name its revision (agni issue
			// 290). It comes from the corpus listing through Identity, and is otherwise left
			// empty, with gapUnidentifiedDocument recording why.
			Title:  id.Title,
			Vendor: id.Manufacturer,
			// The revision this spec describes. param.VerificationOfIn compares a verification's
			// pinned hash against this one, so leaving it empty makes staleness "unknown" forever
			// (#285).
			ContentHash: work.ContentHash,
			Locator:     id.Locator,
		}},
	}
	if id.Title == "" {
		gapUnidentifiedDocument(work, manifest)
	}

	// matchRecipes reads the doc-IR title. That is the RIGHT use of it, because a recipe
	// selects documents by the part they describe and not by revision.
	rules, pinRules, muxRules, err := matchRecipes(work.Title, recipes, manifest)
	if err != nil {
		return nil, nil, err
	}
	applied, err := applyPatches(work, patches, manifest)
	if err != nil {
		return nil, nil, err
	}
	_ = applied

	mux := &muxState{}
	for _, pg := range work.Pages {
		for _, t := range pg.Tables {
			kind := parampb.LimitKind_LIMIT_KIND_UNSPECIFIED
			var symbols []compiledSymbol
			candidates := candidateTitles(pg, t)
			for _, title := range candidates {
				if r, ok := classify(title, rules); ok {
					kind, symbols, t.Title = r.kind, r.symbols, title
					break
				}
			}
			// A pin function table carries terminals, not values, so it is offered to
			// the pin rules only after no parameter rule claimed it.
			pinTable := false
			if kind == parampb.LimitKind_LIMIT_KIND_UNSPECIFIED {
				for _, title := range candidates {
					if axis, ok := classifyPin(title, pinRules); ok {
						t.Title, pinTable = title, true
						extractPinTable(spec, manifest, pg, t, axis)
						break
					}
				}
			}
			if pinTable {
				continue
			}
			// A pin-mux table is offered last, after neither a parameter nor a pin-function rule
			// claimed it, so a recipe that names the same title for both reads it as the pin table.
			if kind == parampb.LimitKind_LIMIT_KIND_UNSPECIFIED {
				matched := false
				for _, title := range candidates {
					if r, ok := classifyMux(title, muxRules); ok {
						t.Title, matched = title, true
						extractMuxTable(spec, manifest, mux, pg, t, r)
						break
					}
				}
				if matched {
					continue
				}
			}
			if kind == parampb.LimitKind_LIMIT_KIND_UNSPECIFIED {
				near := ""
				if len(candidates) > 0 {
					near = candidates[0]
				}
				manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
					Kind: "unclassified-table", Region: t.Id,
					Detail: fmt.Sprintf("no recipe rule matched any candidate title (nearest: %q)", near),
				})
				continue
			}
			extractTable(spec, manifest, pg, t, kind, symbols)
		}
	}
	manifest.ParametersEmitted = num.Int32(len(spec.Parameters))
	manifest.PinsEmitted = num.Int32(len(spec.Pins))
	manifest.PackagesEmitted = num.Int32(len(spec.Packages))
	if err := param.Validate(spec); err != nil {
		return nil, nil, fmt.Errorf("derive: emitted spec fails validation (a derive bug, not a data gap): %w", err)
	}
	return spec, manifest, nil
}

// candidateTitles returns the plausible titles for a table, best first. The
// producer-attached title comes first. Band cells come next. They are wide merged
// header cells in the top rows, since real parsers fold a section band INTO the
// table. Short text blocks within 72pt above the table come last, nearest first.
// Classification takes the FIRST candidate a recipe rule matches. So a note line
// between heading and table ("TA = 25C unless otherwise noted") is a candidate that
// never matches.
func candidateTitles(pg *docpb.Page, t *docpb.Table) []string {
	var out []string
	if t.Title != "" {
		out = append(out, t.Title)
	}
	out = append(out, bandCells(t)...)
	if t.Bbox != nil {
		type cand struct {
			gap  float64
			text string
		}
		var above []cand
		for _, tb := range pg.TextBlocks {
			if tb.Bbox == nil || strings.TrimSpace(tb.Text) == "" || len(tb.Text) > 80 {
				continue
			}
			gap := t.Bbox.Y - (tb.Bbox.Y + tb.Bbox.Height)
			// Small negative tolerance, since real detected boxes touch or overlap by a
			// point or two (the BSS138 abs-max heading overlaps its table by 0.12pt).
			if gap < -6 || gap > 72 {
				continue
			}
			above = append(above, cand{gap, tb.Text})
		}
		sort.Slice(above, func(i, j int) bool { return above[i].gap < above[j].gap })
		for _, c := range above {
			out = append(out, c.text)
		}
	}
	return out
}

// bandCells returns the texts of band cells, the cells above the header row that
// span more than one column (a folded-in section band). Their non-title texts are
// table-level conditions (see extractTable).
func bandCells(t *docpb.Table) []string {
	header := findHeaderRow(t)
	var out []string
	for _, c := range t.Cells {
		if c.Row < header && c.ColSpan > 1 && strings.TrimSpace(c.Text) != "" {
			out = append(out, strings.TrimSpace(c.Text))
		}
	}
	return out
}

// findHeaderRow locates the column-header row, the first of the top four rows whose
// cells match at least two recognized column names. Real parsers put band rows
// above it and hand fixtures have it at row 0. Returns 0 when nothing matches, and
// the detectColumns miss then puts the table in gaps.
func findHeaderRow(t *docpb.Table) int32 {
	for row := int32(0); row < min(t.Rows, 4); row++ {
		hits := 0
		for _, c := range t.Cells {
			if c.Row != row {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(c.Text)) {
			case "symbol", "parameter", "characteristic", "test conditions", "conditions",
				"min", "min.", "minimum", "typ", "typ.", "typical", "max", "max.", "maximum",
				"units", "unit", "ratings", "rating":
				hits++
			}
		}
		if hits >= 2 {
			return row
		}
	}
	return 0
}

// compiledRule is one recipe table rule with its pattern compiled and its limit-kind
// name resolved.
type compiledRule struct {
	re      *regexp.Regexp
	kind    parampb.LimitKind
	symbols []compiledSymbol
}

// compiledSymbol is a SymbolRule with its pattern compiled.
type compiledSymbol struct {
	re     *regexp.Regexp
	symbol string
}

// compileTableRule compiles a TableRule's patterns and resolves its limit kind.
func compileTableRule(tr *derivepb.TableRule) (compiledRule, error) {
	re, err := regexp.Compile(tr.TitlePattern)
	if err != nil {
		return compiledRule{}, fmt.Errorf("title_pattern %q: %w", tr.TitlePattern, err)
	}
	kind, ok := parampb.LimitKind_value[tr.LimitKind]
	if !ok || kind == 0 {
		return compiledRule{}, fmt.Errorf("unknown limit_kind %q", tr.LimitKind)
	}
	c := compiledRule{re: re, kind: parampb.LimitKind(kind)}
	for _, sr := range tr.Symbols {
		if sr.Symbol == "" {
			return compiledRule{}, fmt.Errorf("symbol rule %q names no symbol", sr.NamePattern)
		}
		sre, err := regexp.Compile(sr.NamePattern)
		if err != nil {
			return compiledRule{}, fmt.Errorf("symbol name_pattern %q: %w", sr.NamePattern, err)
		}
		c.symbols = append(c.symbols, compiledSymbol{sre, sr.Symbol})
	}
	return c, nil
}

// symbolFor returns the symbol the first rule whose pattern matches name gives, or "".
func symbolFor(name string, rules []compiledSymbol) string {
	for _, r := range rules {
		if r.re.MatchString(name) {
			return r.symbol
		}
	}
	return ""
}

func matchRecipes(title string, recipes []*derivepb.Recipe, manifest *derivepb.RunManifest) ([]compiledRule, []compiledPinRule, []compiledMuxRule, error) {
	var rules []compiledRule
	var pinRules []compiledPinRule
	var muxRules []compiledMuxRule
	for _, r := range recipes {
		if r.DocTitlePattern == "" {
			continue
		}
		docRe, err := regexp.Compile(r.DocTitlePattern)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("derive: recipe %s: doc_title_pattern: %w", r.Name, err)
		}
		if !docRe.MatchString(title) {
			continue
		}
		manifest.Recipes = append(manifest.Recipes, r.Name)
		for _, tr := range r.Tables {
			c, err := compileTableRule(tr)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("derive: recipe %s: %w", r.Name, err)
			}
			rules = append(rules, c)
		}
		for _, pr := range r.PinTables {
			re, err := regexp.Compile(pr.TitlePattern)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("derive: recipe %s: pin title_pattern %q: %w", r.Name, pr.TitlePattern, err)
			}
			pinRules = append(pinRules, compiledPinRule{re, pr.ColumnAxis})
		}
		for _, mr := range r.MuxTables {
			c, err := compileMuxRule(mr)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("derive: recipe %s: %w", r.Name, err)
			}
			muxRules = append(muxRules, c)
		}
	}
	if len(rules) == 0 && len(pinRules) == 0 && len(muxRules) == 0 {
		manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
			Kind: "no-recipe", Detail: fmt.Sprintf("no recipe matched document title %q", title),
		})
	}
	return rules, pinRules, muxRules, nil
}

// classifyPin reports whether a title names a pin function table, and what the recipe
// says its designator columns mean. The bool reports the match. An axis of UNSPECIFIED is
// a legitimate answer ("this is a pin table, do not read its columns as packages"), so it
// cannot double as the not-matched signal the way LimitKind's zero value does.
func classifyPin(title string, rules []compiledPinRule) (derivepb.PinColumnAxis, bool) {
	for _, r := range rules {
		if r.re.MatchString(title) {
			return r.axis, true
		}
	}
	return derivepb.PinColumnAxis_PIN_COLUMN_AXIS_UNSPECIFIED, false
}

// classify returns the first table rule whose pattern matches title.
func classify(title string, rules []compiledRule) (compiledRule, bool) {
	for _, r := range rules {
		if r.re.MatchString(title) {
			return r, true
		}
	}
	return compiledRule{}, false
}

// applyPatches overwrites cell text for every patch whose (doc hash, pre-patch table
// content hash) key matches. A patch can match the document but no table, when a
// revision or re-detection invalidated it. Those are recorded as "patch-unapplied" gaps.
func applyPatches(d *docpb.Document, patches []*derivepb.Patch, manifest *derivepb.RunManifest) (int, error) {
	applied := 0
	for _, p := range patches {
		if p.DocContentHash != d.ContentHash {
			continue
		}
		done := false
		for _, pg := range d.Pages {
			for _, t := range pg.Tables {
				if t.ContentHash != p.TableContentHash {
					continue
				}
				for _, c := range t.Cells {
					if c.Row == p.Row && c.Col == p.Col {
						c.Text = p.Text
						done = true
					}
				}
				if !done && p.Row >= 0 && p.Col >= 0 && p.Row < t.Rows && p.Col < t.Cols {
					// Insert if absent. A producer that mis-placed a value leaves the
					// correct position empty, so the correction pair is a clear plus an
					// insert (the real LM1117 abs-max case).
					t.Cells = append(t.Cells, &docpb.Cell{Row: p.Row, Col: p.Col, Text: p.Text})
					done = true
				}
			}
		}
		if done {
			manifest.PatchesApplied = append(manifest.PatchesApplied, p.Name)
			applied++
		} else {
			manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
				Kind: "patch-unapplied", Detail: fmt.Sprintf("patch %s: no table with content hash %s", p.Name, p.TableContentHash),
			})
		}
	}
	sort.Strings(manifest.PatchesApplied)
	return applied, nil
}

// columns maps header names to column indexes for one table. Recognized headers are
// generic vendor conventions, with no recipe-level override.
type columns struct {
	symbol, name, cond, min, typ, max, unit, ratings int
}

func detectColumns(t *docpb.Table, headerRow int32) columns {
	c := columns{symbol: -1, name: -1, cond: -1, min: -1, typ: -1, max: -1, unit: -1, ratings: -1}
	for _, cell := range t.Cells {
		if cell.Row != headerRow {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(cell.Text)) {
		case "symbol":
			c.symbol = int(cell.Col)
		case "parameter", "characteristic":
			c.name = int(cell.Col)
		case "test conditions", "conditions":
			c.cond = int(cell.Col)
		case "min", "min.", "minimum":
			c.min = int(cell.Col)
		case "typ", "typ.", "typical":
			c.typ = int(cell.Col)
		case "max", "max.", "maximum":
			c.max = int(cell.Col)
		case "units", "unit":
			c.unit = int(cell.Col)
		case "ratings", "rating", "value":
			c.ratings = int(cell.Col)
		}
	}
	return c
}

// valueRegion locates the cell a row's value was read from: the ratings column, else the max, the
// min or the typ, whichever the value states first. A merged cell is cited where it starts, since
// that is the cell the doc-IR holds (agni issue 261).
func valueRegion(pg *docpb.Page, t *docpb.Table, row int32, cols columns, val *parampb.RangeValue, cellAt func(int32, int) *docpb.Cell) *derivepb.ParameterRegion {
	col := cols.ratings
	switch {
	case col >= 0:
	case val.Max != nil:
		col = cols.max
	case val.Min != nil:
		col = cols.min
	default:
		col = cols.typ
	}
	r := &derivepb.ParameterRegion{Page: pg.Number, TableId: t.Id, Row: row, Col: num.Int32(col)}
	if c := cellAt(row, col); c != nil {
		r.Row, r.Col = c.Row, c.Col
	}
	return r
}

// extractTable turns one classified table's rows into parameters. A merged cell is
// copied down through its span, such as a symbol spanning its condition-set rows.
// Rows that yield no value bound go into gaps, never as empty parameters.
func extractTable(spec *parampb.PartSpec, manifest *derivepb.RunManifest, pg *docpb.Page, t *docpb.Table, kind parampb.LimitKind, symbols []compiledSymbol) {
	headerRow := findHeaderRow(t)
	cols := detectColumns(t, headerRow)
	// Band texts other than the chosen title are table-level conditions ("TA = 25C
	// unless otherwise noted"). Every row inherits them, raw when they do not parse.
	// Raw conditions keep such rows machine-incomparable until verified.
	var tableConds []*parampb.Condition
	for _, band := range bandCells(t) {
		if band == t.Title {
			continue
		}
		tableConds = append(tableConds, parseCondition(band))
	}
	if cols.symbol < 0 && cols.name < 0 {
		// TI-shaped tables label rows in an unlabeled column 0 ("Maximum input
		// voltage (VIN to GND) | MIN | MAX | UNIT"), so fall back to column 0 as the
		// name column when no value column claims it. Symbol is left empty.
		if cols.ratings != 0 && cols.min != 0 && cols.typ != 0 && cols.max != 0 && cols.unit != 0 && cols.cond != 0 {
			cols.name = 0
		}
	}
	if (cols.symbol < 0 && cols.name < 0) || (cols.ratings < 0 && cols.min < 0 && cols.typ < 0 && cols.max < 0) {
		manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
			Kind: "unparsed-row", Region: t.Id,
			Detail: "header row lacks a symbol/name column or any value column",
		})
		return
	}
	cellAt := func(row int32, col int) *docpb.Cell {
		if col < 0 {
			return nil
		}
		// Exact hit first, else a merged cell whose span covers this row.
		if c := doc.CellAt(t, row, num.Int32(col)); c != nil {
			return c
		}
		for _, c := range t.Cells {
			rs := max(c.RowSpan, 1)
			if c.Col == num.Int32(col) && c.Row < row && c.Row+rs > row {
				return c
			}
		}
		return nil
	}
	text := func(row int32, col int) string {
		if c := cellAt(row, col); c != nil {
			return strings.TrimSpace(c.Text)
		}
		return ""
	}

	for row := headerRow + 1; row < t.Rows; row++ {
		symbol := normalizeSymbol(text(row, cols.symbol))
		name := text(row, cols.name)
		if symbol == "" && name != "" {
			symbol = symbolFor(name, symbols)
		}
		if symbol == "" && name == "" {
			continue
		}
		p := &parampb.Parameter{
			Name:      name,
			Symbol:    symbol,
			LimitKind: kind,
			Unit:      text(row, cols.unit),
			Prov: &parampb.ParamProvenance{
				DocRef: "src", Page: pg.Number, TableOrFigure: t.Title,
				Method: Version, Confidence: Confidence,
			},
		}
		val := &parampb.RangeValue{}
		if cols.ratings >= 0 {
			min, max, ok := parseRatings(text(row, cols.ratings))
			if !ok {
				manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
					Kind: "unparsed-row", Region: t.Id,
					Detail: fmt.Sprintf("row %d (%s): ratings cell %q did not parse", row, symbol, text(row, cols.ratings)),
				})
				continue
			}
			val.Min, val.Max = min, max
		} else {
			val.Min = parseNumberCell(text(row, cols.min))
			val.Typ = parseNumberCell(text(row, cols.typ))
			val.Max = parseNumberCell(text(row, cols.max))
		}
		if val.Min == nil && val.Typ == nil && val.Max == nil {
			manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
				Kind: "unparsed-row", Region: t.Id,
				Detail: fmt.Sprintf("row %d (%s): no value bound parsed", row, symbol),
			})
			continue
		}
		p.Value = val

		p.Conditions = append(p.Conditions, tableConds...)
		if cols.cond >= 0 {
			for part := range strings.SplitSeq(text(row, cols.cond), ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				c := parseCondition(part)
				if c.Eq == nil && c.Min == nil && c.Max == nil {
					manifest.Gaps = append(manifest.Gaps, &derivepb.Gap{
						Kind: "raw-condition", Region: t.Id,
						Detail: fmt.Sprintf("row %d (%s): condition kept as text: %q", row, symbol, part),
					})
				}
				p.Conditions = append(p.Conditions, c)
			}
		}
		if cols.cond >= 0 || len(tableConds) > 0 {
			// The condition channels present (column and/or band) were captured in
			// full, structured or raw, so the list is asserted complete. Raw-only
			// members still make the row machine-incomparable.
			p.ConditionCoverage = parampb.ConditionCoverage_CONDITION_COVERAGE_COMPLETE
		}
		// With no conditions channel, coverage is UNSPECIFIED and never
		// UNCONDITIONAL. Header defaults may qualify every row, and this stage cannot
		// prove it captured them (datasheet-layer.md#trust-defaults).

		spec.Parameters = append(spec.Parameters, p)
		manifest.ParameterRegions = append(manifest.ParameterRegions, valueRegion(pg, t, row, cols, val, cellAt))
	}
}
