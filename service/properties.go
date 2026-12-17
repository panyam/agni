package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/ident"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"google.golang.org/protobuf/proto"
)

// PropertyService answers what a snapshot's entities are claimed to be, and why (agni issue 2420).
// Like LexiconService it is built from the CheckService of the same host, since comparing two reads
// runs that service's catalog over the same loader, corpus and projects.
type PropertyService struct {
	webapiconnect.UnimplementedPropertyServiceHandler
	checks *CheckService
}

// NewPropertyService returns the property questions over checks' loader, catalog and projects.
func NewPropertyService(checks *CheckService) *PropertyService {
	return &PropertyService{checks: checks}
}

// claimModel reads a snapshot's model as a rule reads it, so a claim backed by a datasheet shows that
// evidence. No claim reads the copper, so the board is not read.
func (s *PropertyService) claimModel(ctx context.Context, name string) (Snap, check.Model, error) {
	ctx, snap, err := s.checks.projects.Snapshot(ctx, name)
	if err != nil {
		return Snap{}, nil, err
	}
	b, err := buildModelEntry(ctx, LoaderOr(snap, s.checks.loader), snap.Netlist, snap.Board, snap.Overlay, s.checks.specs, SkipBoard, nil)
	if err != nil {
		return Snap{}, nil, err
	}
	return snap, b.model, nil
}

// ExplainEntity returns one entity's claims with their layers, and the agreement between its claims
// of different kinds. A net also gets its roles.
func (s *PropertyService) ExplainEntity(ctx context.Context, req *webapi.ExplainEntityRequest) (*webapi.ExplainEntityResponse, error) {
	sub := req.GetSubject()
	if sub.GetRef() == "" {
		return nil, fmt.Errorf("%w: ExplainEntity needs a subject with a ref", ErrInvalidArgument)
	}
	switch sub.GetKind() {
	case "net", "pin", "component":
	default:
		return nil, fmt.Errorf("%w: ExplainEntity explains a net, a pin or a component, not %q", ErrInvalidArgument, sub.GetKind())
	}
	if sub.GetKind() == "pin" && sub.GetPin() == "" {
		return nil, fmt.Errorf("%w: a pin subject needs its pin", ErrInvalidArgument)
	}
	snap, m, err := s.claimModel(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	layers := newLayerReader(snap)
	resp := &webapi.ExplainEntityResponse{}
	var props []*ir.Property
	switch sub.GetKind() {
	case "net":
		n, err := findNet(m.Nets(), sub.GetRef())
		if err != nil {
			return nil, err
		}
		resp.Subject = &checkspb.Subject{Kind: "net", Ref: n.GetName(), NetId: n.GetId()}
		for _, r := range n.GetRoles() {
			resp.Roles = append(resp.Roles, proto.Clone(r).(*ir.NetRole))
		}
		props = m.NetClaims(n)
	case "component":
		c, err := findComponent(m, sub.GetRef())
		if err != nil {
			return nil, err
		}
		resp.Subject = &checkspb.Subject{Kind: "component", Ref: c.GetRefDes()}
		props = c.GetProperties()
	case "pin":
		c, err := findComponent(m, sub.GetRef())
		if err != nil {
			return nil, err
		}
		des, err := findPin(m, c.GetRefDes(), sub.GetPin())
		if err != nil {
			return nil, err
		}
		resp.Subject = &checkspb.Subject{Kind: "pin", Ref: c.GetRefDes(), Pin: des}
		props = pinClaims(c, des)
	}
	resp.Claims = layers.claims(props)
	resp.Agreements = agreements(props)
	return resp, nil
}

// findComponent resolves a ref_des. A ref_des the design lacks is NOT_FOUND.
func findComponent(m check.Model, ref string) (*ir.Component, error) {
	for _, c := range m.Components() {
		if c.GetRefDes() == ref {
			return c, nil
		}
	}
	for _, c := range m.Components() {
		if strings.EqualFold(c.GetRefDes(), ref) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%w: no component %q", ErrNotFound, ref)
}

// findPin resolves a pin by its designator or its datasheet name through check.LookupPin, as trace
// and the IO-map rules do. A spelling that names several pins is INVALID_ARGUMENT, with them.
func findPin(m check.Model, ref, spelled string) (string, error) {
	l := check.LookupPin(m, ref, spelled)
	switch l.Kind {
	case check.PinFound:
		return l.Designator, nil
	case check.PinAmbiguous:
		return "", fmt.Errorf("%w: %s pin %q names %d pins: %s", ErrInvalidArgument, ref, spelled, len(l.Candidates), strings.Join(l.Candidates, ", "))
	case check.PinNoPinList:
		return "", fmt.Errorf("%w: the read gave %s no pins", ErrNotFound, ref)
	}
	return "", fmt.Errorf("%w: %s has no pin %q", ErrNotFound, ref, spelled)
}

// pinClaims are a pin's claims as its component holds them.
func pinClaims(c *ir.Component, designator string) []*ir.Property {
	for _, pp := range c.GetPinProperties() {
		if pp.GetDesignator() == designator {
			return pp.GetProperties()
		}
	}
	return nil
}

// agreements compares each compared key among props, in classify.ComparedKeys order.
func agreements(props []*ir.Property) []*webapi.ClaimAgreement {
	var out []*webapi.ClaimAgreement
	for _, key := range classify.ComparedKeys {
		ag, ok := classify.Agree(props, key)
		if !ok {
			continue
		}
		a := &webapi.ClaimAgreement{Key: key, Agrees: ag.Agrees(), Kinds: int32(ag.Kinds)} // #nosec G115 -- three claim kinds at most
		for _, p := range ag.Claims {
			a.Producers = append(a.Producers, p.GetSource().GetProducer())
		}
		if !ag.Agrees() {
			a.First, a.Second = ag.A.GetSource().GetProducer(), ag.B.GetSource().GetProducer()
			a.Statement = classify.DescribeClaim(ag.A) + ", and " + classify.DescribeClaim(ag.B)
		}
		out = append(out, a)
	}
	return out
}

// layerReader names the layer of each claim of one snapshot. A claim's origin says builtin,
// conventions, intent, datasheet or a format. One convention wins for a read, so "conventions" means
// the tier that convention came from.
type layerReader struct {
	convention string
	tier       webapi.ClaimLayer
}

func newLayerReader(snap Snap) layerReader {
	conv, src := conventionOf(snap)
	return layerReader{convention: conv.GetName(), tier: conventionLayer(src)}
}

// conventionLayer maps the tier a convention came from onto a claim layer.
func conventionLayer(src webapi.LexiconSource) webapi.ClaimLayer {
	switch src {
	case webapi.LexiconSource_LEXICON_SOURCE_SERVER:
		return webapi.ClaimLayer_CLAIM_LAYER_SERVER
	case webapi.LexiconSource_LEXICON_SOURCE_LEXICON:
		return webapi.ClaimLayer_CLAIM_LAYER_LEXICON
	case webapi.LexiconSource_LEXICON_SOURCE_PROJECT:
		return webapi.ClaimLayer_CLAIM_LAYER_PROJECT
	case webapi.LexiconSource_LEXICON_SOURCE_DESIGN:
		return webapi.ClaimLayer_CLAIM_LAYER_DESIGN
	case webapi.LexiconSource_LEXICON_SOURCE_REQUEST:
		return webapi.ClaimLayer_CLAIM_LAYER_REQUEST
	}
	return webapi.ClaimLayer_CLAIM_LAYER_UNSPECIFIED
}

// layer names the layer that made p, and the layer's document where it has one.
func (l layerReader) layer(p *ir.Property) (webapi.ClaimLayer, string) {
	src := p.GetSource()
	if strings.HasPrefix(src.GetProducer(), "infer:") {
		return webapi.ClaimLayer_CLAIM_LAYER_INFERRED, ""
	}
	switch src.GetOrigin() {
	case classify.OriginBuiltin, "":
		return webapi.ClaimLayer_CLAIM_LAYER_BUILTIN, ""
	case classify.OriginConventions:
		return l.tier, l.convention
	case classify.OriginIntent:
		return webapi.ClaimLayer_CLAIM_LAYER_INTENT, ""
	case classify.OriginDatasheet:
		return webapi.ClaimLayer_CLAIM_LAYER_DATASHEET, strings.TrimPrefix(src.GetProducer(), "datasheet:")
	}
	return webapi.ClaimLayer_CLAIM_LAYER_FORMAT, src.GetOrigin()
}

func (l layerReader) claims(props []*ir.Property) []*webapi.Claim {
	out := make([]*webapi.Claim, 0, len(props))
	for _, p := range props {
		layer, name := l.layer(p)
		out = append(out, &webapi.Claim{Property: proto.Clone(p).(*ir.Property), Layer: layer, LayerName: name, Counts: classify.Counts(p),
			Assignment: assignmentOf(p)})
	}
	return out
}

// ListClaims pages through every claim of the snapshot, nets first in design order, then each
// component and its pins, filtered by an AIP-160 expression (compileClaimFilter has the grammar).
func (s *PropertyService) ListClaims(ctx context.Context, req *webapi.ListClaimsRequest) (*webapi.ListClaimsResponse, error) {
	pred, err := compileClaimFilter(req.GetFilter())
	if err != nil {
		return nil, err
	}
	start, err := claimPageStart(req)
	if err != nil {
		return nil, err
	}
	snap, m, err := s.claimModel(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	size := int(req.GetPageSize())
	switch {
	case size <= 0:
		size = 500
	case size > 5000:
		size = 5000
	}
	layers := newLayerReader(snap)
	table := &webapi.Table{Name: "claims"}
	for _, c := range claimColumns {
		table.Columns = append(table.Columns, &webapi.TableColumn{Name: c.name, Type: c.typ})
	}
	matched := 0
	emit := func(kind, ref, pin string, props []*ir.Property) {
		verdict := map[string]string{}
		for _, a := range agreements(props) {
			verdict[a.GetKey()] = map[bool]string{true: "agrees", false: "disagrees"}[a.GetAgrees()]
		}
		for _, c := range layers.claims(props) {
			row := claimRowFor(kind, ref, pin, c, verdict[c.GetProperty().GetKey()])
			if !pred(row) {
				continue
			}
			if matched >= start && matched < start+size {
				table.Rows = append(table.Rows, claimTableRow(kind, row, c))
			}
			matched++
		}
	}
	for _, n := range m.Nets() {
		emit("net", n.GetName(), "", m.NetClaims(n))
	}
	for _, c := range m.Components() {
		emit("component", c.GetRefDes(), "", c.GetProperties())
		for _, pp := range c.GetPinProperties() {
			emit("pin", c.GetRefDes(), pp.GetDesignator(), pp.GetProperties())
		}
	}
	resp := &webapi.ListClaimsResponse{Claims: table, TotalSize: int32(matched)}
	if start+size < matched {
		resp.NextPageToken = claimPageToken(req, start+size)
	}
	return resp, nil
}

var claimColumns = []struct {
	name string
	typ  webapi.ColumnType
}{
	{"subject_kind", webapi.ColumnType_COLUMN_TYPE_TEXT}, {"subject", webapi.ColumnType_COLUMN_TYPE_NAME},
	{"pin", webapi.ColumnType_COLUMN_TYPE_NAME}, {"key", webapi.ColumnType_COLUMN_TYPE_TEXT},
	{"value", webapi.ColumnType_COLUMN_TYPE_TEXT}, {"num", webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{"min", webapi.ColumnType_COLUMN_TYPE_NUMBER}, {"max", webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{"source", webapi.ColumnType_COLUMN_TYPE_TEXT}, {"producer", webapi.ColumnType_COLUMN_TYPE_TEXT},
	{"layer", webapi.ColumnType_COLUMN_TYPE_TEXT}, {"layer_name", webapi.ColumnType_COLUMN_TYPE_TEXT},
	{"counts", webapi.ColumnType_COLUMN_TYPE_TEXT}, {"overridden_by", webapi.ColumnType_COLUMN_TYPE_TEXT},
	{"conflicts_with", webapi.ColumnType_COLUMN_TYPE_TEXT}, {"agreement", webapi.ColumnType_COLUMN_TYPE_TEXT},
}

// LayerWord is a claim layer as a filter and a table spell it, such as "project".
func LayerWord(l webapi.ClaimLayer) string {
	if l == webapi.ClaimLayer_CLAIM_LAYER_UNSPECIFIED {
		return ""
	}
	return strings.ToLower(strings.TrimPrefix(l.String(), "CLAIM_LAYER_"))
}

func claimRowFor(kind, ref, pin string, c *webapi.Claim, agreement string) claimRow {
	p := c.GetProperty()
	r := claimRow{
		text: map[string]string{"subject_kind": kind, "subject": ref, "pin": pin, "key": p.GetKey(), "value": p.GetValue(),
			"source": classify.SourceKindToken(classify.ClaimKind(p)), "producer": p.GetSource().GetProducer(),
			"layer": LayerWord(c.GetLayer()), "agreement": agreement},
		flags: map[string]bool{"counts": c.GetCounts(), "overridden": p.GetOverriddenBy() != "",
			"conflicting": p.GetConflictsWith() != "", "disagrees": agreement == "disagrees"},
	}
	if p.Num != nil {
		v := p.GetNum()
		r.num = &v
	}
	return r
}

func claimTableRow(kind string, r claimRow, c *webapi.Claim) *webapi.TableRow {
	p := c.GetProperty()
	optNum := func(f *float64) string {
		if f == nil {
			return ""
		}
		return strconv.FormatFloat(*f, 'g', -1, 64)
	}
	cells := []string{kind, r.text["subject"], r.text["pin"], r.text["key"], r.text["value"], optNum(p.Num), optNum(p.Min), optNum(p.Max),
		r.text["source"], r.text["producer"], r.text["layer"], c.GetLayerName(), strconv.FormatBool(c.GetCounts()),
		p.GetOverriddenBy(), p.GetConflictsWith(), r.text["agreement"]}
	row := &webapi.TableRow{Cells: cells}
	// The subject column names a net on one row and a part on the next, so each cell says which.
	row.CellKinds = make([]string, len(cells))
	row.CellKinds[1] = kind
	return row
}

// claimPageToken and claimPageStart carry the next row's offset, bound to the snapshot and the
// filter, so a token sent with another is refused rather than read as a different list's offset.
func claimPageToken(req *webapi.ListClaimsRequest, offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%d|%s", offset, claimListKey(req))))
}

func claimPageStart(req *webapi.ListClaimsRequest) (int, error) {
	if req.GetPageToken() == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(req.GetPageToken())
	off, key, ok := strings.Cut(string(b), "|")
	n, nerr := strconv.Atoi(off)
	if err != nil || !ok || nerr != nil || n < 0 || key != claimListKey(req) {
		return 0, fmt.Errorf("%w: page_token belongs to another snapshot or filter", ErrInvalidArgument)
	}
	return n, nil
}

func claimListKey(req *webapi.ListClaimsRequest) string {
	sum := sha256.Sum256([]byte(req.GetSnapshot() + "\x00" + req.GetFilter()))
	return hex.EncodeToString(sum[:8])
}

// CompareAssignments reads each snapshot again with the operations applied to the assignments of the
// convention it reads with, runs the catalog over both reads, and returns what changes, each row under
// its snapshot. Nothing is stored.
func (s *PropertyService) CompareAssignments(ctx context.Context, req *webapi.CompareAssignmentsRequest) (*webapi.CompareAssignmentsResponse, error) {
	if len(req.GetSnapshots()) == 0 || len(req.GetOperations()) == 0 {
		return nil, fmt.Errorf("%w: CompareAssignments needs a snapshot and an operation", ErrInvalidArgument)
	}
	var out [3]*webapi.Table
	for _, name := range req.GetSnapshots() {
		sctx, snap, err := s.checks.projects.Snapshot(ctx, name)
		if err != nil {
			return nil, err
		}
		conv, _ := conventionOf(snap)
		cand, err := applyAssignmentOps(conv, req.GetOperations())
		if err != nil {
			return nil, err
		}
		cmp, err := compareUnder(sctx, s.checks, snap, cand)
		if err != nil {
			return nil, err
		}
		for i, t := range []*webapi.Table{cmp.claims, cmp.roles, cmp.findings} {
			out[i] = underSnapshot(out[i], t, name)
		}
	}
	return &webapi.CompareAssignmentsResponse{Tables: out[:]}, nil
}

// applyAssignmentOps returns conv with its assignments changed by ops. The default pack's
// assignments are not the convention's, so an operation naming one is INVALID_ARGUMENT: a convention
// changes those through their vocabulary, or beats them with overrides and yields_to.
func applyAssignmentOps(conv *configpb.NamingConvention, ops []*webapi.AssignmentOperation) (*configpb.NamingConvention, error) {
	cand := &configpb.NamingConvention{Name: "candidate"}
	if conv != nil {
		cand = proto.Clone(conv).(*configpb.NamingConvention)
	}
	if cand.Lexicon == nil {
		cand.Lexicon = &configpb.NamingLexicon{}
	}
	pack := map[string]bool{}
	for _, a := range classify.DefaultPack().GetAssign() {
		pack[a.GetName()] = true
	}
	find := func(name string) int {
		for i, a := range cand.Lexicon.Assign {
			if a.GetName() == name {
				return i
			}
		}
		return -1
	}
	for _, op := range ops {
		name := op.GetPut().GetName()
		if op.GetPut() == nil {
			name = op.GetRemove()
		}
		switch {
		case name == "":
			return nil, fmt.Errorf("%w: an assignment operation names no assignment", ErrInvalidArgument)
		case pack[name]:
			return nil, fmt.Errorf("%w: %s is the default pack's assignment; change its vocabulary, or beat it with overrides or yields_to", ErrInvalidArgument, name)
		}
		i := find(name)
		switch {
		case op.GetPut() != nil && i >= 0:
			cand.Lexicon.Assign[i] = op.GetPut()
		case op.GetPut() != nil:
			cand.Lexicon.Assign = append(cand.Lexicon.Assign, op.GetPut())
		case i < 0:
			return nil, fmt.Errorf("%w: no assignment %s to remove", ErrInvalidArgument, name)
		default:
			cand.Lexicon.Assign = append(cand.Lexicon.Assign[:i:i], cand.Lexicon.Assign[i+1:]...)
		}
	}
	return cand, nil
}

// readComparison is what changes between a snapshot's read and its read under a candidate
// convention.
type readComparison struct{ claims, roles, findings *webapi.Table }

// compareUnder reads snap twice, as it is and with cand in place of its convention, runs the catalog
// over each, and diffs the claims, the roles and the findings. CompareLexicons and CompareAssignments
// both answer through it.
func compareUnder(ctx context.Context, checks *CheckService, snap Snap, cand *configpb.NamingConvention) (readComparison, error) {
	cfg := &webapi.OverlayConfig{}
	if snap.Config != nil {
		cfg = proto.Clone(snap.Config).(*webapi.OverlayConfig)
	}
	if cfg.Config == nil {
		cfg.Config = &webapi.AnalysisConfig{}
	}
	cfg.Config.Conventions = cand
	// The libraries and rule sets the snapshot read under layer again, so the second read differs
	// from the first in its convention alone (agni issue 2638).
	after, err := snap.ProjectsOr(checks.projects).OverlayUnder(ctx, snap.Design, snap.Packs, cfg, checks.baseConvention)
	if err != nil {
		return readComparison{}, err
	}
	after = after.WithFlattenHierarchy(snap.Overlay.FlattenHierarchy)
	m0, f0, err := runCatalog(ctx, checks, snap, snap.Overlay)
	if err != nil {
		return readComparison{}, err
	}
	// Taken before the second read, which may stamp roles and claims onto the same nets.
	r0, c0 := rolesByNet(m0), claimsOf(m0)
	m1, f1, err := runCatalog(ctx, checks, snap, after)
	if err != nil {
		return readComparison{}, err
	}
	return readComparison{claims: claimChanges(c0, claimsOf(m1)), roles: roleChanges(r0, rolesByNet(m1)), findings: findingChanges(f0, f1)}, nil
}

// runCatalog builds snap's model under ov and runs every rule of ov's catalog that model can answer,
// as CheckDesign does for a request naming no rules.
func runCatalog(ctx context.Context, checks *CheckService, snap Snap, ov Overlay) (check.Model, []check.Finding, error) {
	b, err := buildModelEntry(ctx, LoaderOr(snap, checks.loader), snap.Netlist, snap.Board, ov, checks.specs, ReadBoard, boardPartsFor(checks.boardParts, snap))
	if err != nil {
		return nil, nil, err
	}
	cat, err := ov.Catalog(checks.catalog)
	if err != nil {
		return nil, nil, err
	}
	runnable, _ := partitionAvailable(cat.Filter(check.Facets{}), b.model)
	findings, _, err := b.runKept(ctx, checks.catalog, runnable)
	if err != nil {
		return nil, nil, err
	}
	return b.model, findings, nil
}

// claimKey is one claim as a comparison of two reads sees it.
type claimKey struct{ kind, subject, pin, key, value, producer string }

// claimsOf maps every claim of m to its standing: "counts", "beaten" by an override, or
// "conflicting" in an unresolved overlap.
func claimsOf(m check.Model) map[claimKey]string {
	out := map[claimKey]string{}
	add := func(kind, ref, pin string, props []*ir.Property) {
		for _, p := range props {
			k := claimKey{kind, ref, pin, p.GetKey(), p.GetValue(), p.GetSource().GetProducer()}
			st := "counts"
			switch {
			case p.GetOverriddenBy() != "":
				st = "beaten"
			case p.GetConflictsWith() != "":
				st = "conflicting"
			}
			if out[k] != "counts" {
				out[k] = st
			}
		}
	}
	for _, n := range m.Nets() {
		add("net", n.GetName(), "", m.NetClaims(n))
	}
	for _, c := range m.Components() {
		add("component", c.GetRefDes(), "", c.GetProperties())
		for _, pp := range c.GetPinProperties() {
			add("pin", c.GetRefDes(), pp.GetDesignator(), pp.GetProperties())
		}
	}
	return out
}

// claimChanges is one row per claim in one read and not the other, or whose standing changed, by
// entity kind, subject, pin, key and producer. A changed standing is named by the new one.
func claimChanges(was, now map[claimKey]string) *webapi.Table {
	t := &webapi.Table{Name: "claim_changes", Columns: []*webapi.TableColumn{
		{Name: "change"}, {Name: "subject_kind"}, {Name: "subject", Type: webapi.ColumnType_COLUMN_TYPE_NAME},
		{Name: "pin", Type: webapi.ColumnType_COLUMN_TYPE_NAME}, {Name: "key"}, {Name: "value"}, {Name: "producer"},
	}}
	type row struct {
		change string
		k      claimKey
	}
	var rows []row
	for k, st := range was {
		switch c, ok := now[k]; {
		case !ok:
			rows = append(rows, row{"gone", k})
		case c != st:
			rows = append(rows, row{c, k})
		}
	}
	for k := range now {
		if _, ok := was[k]; !ok {
			rows = append(rows, row{"appeared", k})
		}
	}
	rank := map[string]int{"net": 0, "component": 1, "pin": 2}
	sort.Slice(rows, func(i, j int) bool {
		x, y := rows[i].k, rows[j].k
		if x.kind != y.kind {
			return rank[x.kind] < rank[y.kind]
		}
		if c := ident.CompareNatural(x.subject, y.subject); c != 0 {
			return c < 0
		}
		if c := ident.CompareNatural(x.pin, y.pin); c != 0 {
			return c < 0
		}
		if x.key != y.key {
			return x.key < y.key
		}
		if x.producer != y.producer {
			return x.producer < y.producer
		}
		return x.value < y.value
	})
	for _, r := range rows {
		cells := []string{r.change, r.k.kind, r.k.subject, r.k.pin, r.k.key, r.k.value, r.k.producer}
		t.Rows = append(t.Rows, &webapi.TableRow{Cells: cells, CellKinds: subjectKinds(len(cells), 2, r.k.kind)})
	}
	return t
}

// underSnapshot appends t's rows to acc under a snapshot column, making acc from t's columns the
// first time.
func underSnapshot(acc, t *webapi.Table, snapshot string) *webapi.Table {
	if acc == nil {
		acc = &webapi.Table{Name: t.GetName(), Columns: append([]*webapi.TableColumn{{Name: "snapshot"}}, t.GetColumns()...)}
	}
	for _, r := range t.GetRows() {
		row := &webapi.TableRow{Cells: append([]string{snapshot}, r.GetCells()...)}
		if len(r.GetCellWhy()) > 0 {
			row.CellWhy = append([]string{""}, r.GetCellWhy()...)
		}
		if len(r.GetCellKinds()) > 0 {
			row.CellKinds = append([]string{""}, r.GetCellKinds()...)
		}
		acc.Rows = append(acc.Rows, row)
	}
	return acc
}

// assignmentOf names the assignment that made a claim, from its producer "assign:<name>", or "" for a
// claim no assignment made.
func assignmentOf(p *ir.Property) string {
	name, _ := strings.CutPrefix(p.GetSource().GetProducer(), classify.ProducerAssign)
	if name == p.GetSource().GetProducer() {
		return ""
	}
	return name
}

// effectiveAssignments lists the snapshot's assignments with the layer each is defined in.
func (s *PropertyService) effectiveAssignments(ctx context.Context, name string) ([]*webapi.EffectiveAssignment, error) {
	_, snap, err := s.checks.projects.Snapshot(ctx, name)
	if err != nil {
		return nil, err
	}
	conv, _ := conventionOf(snap)
	layers := newLayerReader(snap)
	lexicon := ""
	if layers.tier == webapi.ClaimLayer_CLAIM_LAYER_LEXICON {
		lexicon = conventionLexicon(snap)
	}
	var out []*webapi.EffectiveAssignment
	for _, v := range classify.AssignmentViews(conv.GetLexicon()) {
		e := &webapi.EffectiveAssignment{Assignment: v.Assignment, Layer: webapi.ClaimLayer_CLAIM_LAYER_BUILTIN}
		if !v.Builtin {
			e.Layer, e.LayerName, e.Lexicon = layers.tier, layers.convention, lexicon
		}
		for i, pat := range v.Assignment.GetMatch() {
			p := &webapi.AssignmentPattern{Pattern: pat, Layer: webapi.ClaimLayer_CLAIM_LAYER_BUILTIN}
			if v.FromConvention[i] {
				p.Layer = layers.tier
			}
			e.Patterns = append(e.Patterns, p)
		}
		out = append(out, e)
	}
	return out, nil
}

// conventionLexicon is the stored lexicon snap's convention came from, "lexicons/{lexicon}" without its
// version, or "" when no stored lexicon supplied one (agni issue 2692).
func conventionLexicon(snap Snap) string {
	name := ""
	for _, p := range snap.Packs {
		base, _ := SplitVersion(p.GetName())
		if hasKind(lexiconsKind.keptKind, base) && p.GetConfig().GetConventions().GetLexicon() != nil {
			name = base
		}
	}
	return name
}

// GetAssignment returns one assignment in effect on the snapshot.
func (s *PropertyService) GetAssignment(ctx context.Context, req *webapi.GetAssignmentRequest) (*webapi.EffectiveAssignment, error) {
	all, err := s.effectiveAssignments(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	for _, e := range all {
		if e.GetAssignment().GetName() == req.GetAssignment() {
			return e, nil
		}
	}
	return nil, fmt.Errorf("%w: %s has no assignment %q", ErrNotFound, req.GetSnapshot(), req.GetAssignment())
}

// ListAssignments returns every assignment in effect on the snapshot, the default pack's first.
func (s *PropertyService) ListAssignments(ctx context.Context, req *webapi.ListAssignmentsRequest) (*webapi.ListAssignmentsResponse, error) {
	all, err := s.effectiveAssignments(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	return &webapi.ListAssignmentsResponse{Assignments: all}, nil
}

// lensKey reports whether the colour-by lens offers key under the snapshot's convention: a voltage or
// a current is not offered, since a lens colours by a closed set of values (agni issue 2425).
func lensKey(snap Snap, key string) bool {
	conv, _ := conventionOf(snap)
	return !classify.Measured(classify.KeyType(conv.GetLexicon(), key))
}

// netDisagrees reports whether a net's counting claims of different kinds disagree on any compared
// key, as volts-agreement reports.
func netDisagrees(claims []*ir.Property) bool {
	for _, key := range classify.ComparedKeys {
		if a, ok := classify.Agree(claims, key); ok && !a.Agrees() {
			return true
		}
	}
	return false
}

// ListLensKeys returns the keys the lens offers on the snapshot, in name order.
func (s *PropertyService) ListLensKeys(ctx context.Context, req *webapi.ListLensKeysRequest) (*webapi.ListLensKeysResponse, error) {
	snap, m, err := s.claimModel(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	byKey := map[string][]*ir.Property{}
	nets := map[string]int{}
	values := map[string]map[string]bool{}
	for _, n := range m.Nets() {
		claims := m.NetClaims(n)
		seen := map[string]bool{}
		for _, p := range claims {
			if !classify.Counts(p) {
				continue
			}
			byKey[p.GetKey()] = append(byKey[p.GetKey()], p)
			if seen[p.GetKey()] {
				continue
			}
			seen[p.GetKey()] = true
			nets[p.GetKey()]++
			if r, ok := classify.ReadProperty(claims, p.GetKey(), classify.ReadEffective); ok {
				if values[p.GetKey()] == nil {
					values[p.GetKey()] = map[string]bool{}
				}
				values[p.GetKey()][r.Text] = true
			}
		}
	}
	out := &webapi.ListLensKeysResponse{}
	for _, key := range slices.Sorted(maps.Keys(byKey)) {
		if !lensKey(snap, key) {
			continue
		}
		out.Keys = append(out.Keys, &webapi.LensKey{Key: key, Nets: clamp32(nets[key]), Values: clamp32(len(values[key]))})
	}
	return out, nil
}

// ListKeyValues returns every net with its effective value of the key and whether its claims
// disagree.
func (s *PropertyService) ListKeyValues(ctx context.Context, req *webapi.ListKeyValuesRequest) (*webapi.ListKeyValuesResponse, error) {
	key := req.GetKey()
	if key == "" {
		return nil, fmt.Errorf("%w: ListKeyValues needs a key", ErrInvalidArgument)
	}
	snap, m, err := s.claimModel(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	if !lensKey(snap, key) {
		return nil, fmt.Errorf("%w: %s is a voltage or a current, and the lens colours by a key with a closed set of values", ErrInvalidArgument, key)
	}
	out := &webapi.ListKeyValuesResponse{}
	for _, n := range m.Nets() {
		claims := m.NetClaims(n)
		v := &webapi.NetValue{Net: n.GetName(), Disagrees: netDisagrees(claims)}
		if r, ok := classify.ReadProperty(claims, key, classify.ReadEffective); ok {
			v.Value = r.Text
		}
		out.Nets = append(out.Nets, v)
	}
	return out, nil
}

// clamp32 is n as an int32, capped.
func clamp32(n int) int32 {
	return int32(min(n, math.MaxInt32)) // #nosec G115 -- clamped
}
