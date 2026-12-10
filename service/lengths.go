package service

import (
	"context"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/num"
	rpt "github.com/panyam/agni/core/report"
	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// MeasureNetLengths measures each net the request's patterns name (agni issue 2028). It builds the
// same model a check run does, so board.length and this answer read one length. The design's
// datasheet tier plays no part, so the model reads none.
func (s *DesignViewService) MeasureNetLengths(ctx context.Context, req *webapi.MeasureNetLengthsRequest) (*webapi.MeasureNetLengthsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	loader := LoaderOr(snap, s.loader)
	m, _, err := buildModelCachedTier(ctx, loader, snap.Netlist, snap.Board, snap.Overlay, nil, ReadBoard, boardPartsFor(s, snap))
	if err != nil {
		return nil, err
	}
	resp := &webapi.MeasureNetLengthsResponse{HasBoard: m.HasBoard()}
	names, unmatched, err := MatchNetNames(ctx, m, req.GetNets())
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	resp.Unmatched = unmatched
	if req.GetAddPartners() {
		names, resp.Unpaired = withPartners(m, names)
	}
	ref := req.GetReference()
	if ref != "" && !slices.Contains(names, ref) {
		// A reference compares without case, as a pattern does, when that names one measured net.
		var hits []string
		for _, n := range names {
			if strings.EqualFold(n, ref) {
				hits = append(hits, n)
			}
		}
		ref = ""
		if len(hits) == 1 {
			ref = hits[0]
		}
		resp.ReferenceMissing = ref == ""
	}
	var order []string
	if m.HasBoard() {
		bg, _, err := readOnlyBoard(ctx, loader, snap.BoardRead())
		if err != nil {
			return nil, ClassifyLoadErr(err)
		}
		for _, l := range bg.GetStackup().GetLayers() {
			if l.GetKind() == "copper" {
				order = append(order, l.GetLayer())
			}
		}
		rows, err := check.NetLengths(ctx, m, bg.GetStackup(), names, ref)
		if err != nil {
			return nil, ClassifyLoadErr(err)
		}
		for _, r := range rows {
			resp.Rows = append(resp.Rows, netLengthProto(r, order))
		}
		return resp, nil
	}
	rows, err := check.NetLengths(ctx, m, nil, names, ref)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	for _, r := range rows {
		resp.Rows = append(resp.Rows, netLengthProto(r, nil))
	}
	return resp, nil
}

// MatchNetNames resolves net patterns to the design's net names, in name order and each once. It
// reads the netlist's nets and the board's, since a net with copper and no pad is on the board alone.
// A pattern matches a whole name without case, where * matches any run and ? one character. The
// second result lists the patterns that matched nothing.
func MatchNetNames(ctx context.Context, m check.Model, patterns []string) (names, unmatched []string, err error) {
	var all []string
	for _, n := range m.Nets() {
		all = append(all, n.GetName())
	}
	board, err := m.Board().NetNames(ctx)
	if err != nil {
		return nil, nil, err
	}
	all = append(all, board...)
	seen := map[string]bool{}
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		re := globRegexp(p)
		hit := false
		for _, n := range all {
			if re.MatchString(n) {
				hit = true
				if !seen[n] {
					seen[n] = true
					names = append(names, n)
				}
			}
		}
		if !hit {
			unmatched = append(unmatched, p)
		}
	}
	sort.Strings(names)
	return names, unmatched, nil
}

// withPartners adds each net's differential-pair partner to names, in name order and each once
// (agni issue 2061). check.DiffPartner reads the pair. unpaired lists the nets with no partner.
func withPartners(m check.Model, names []string) (all, unpaired []string) {
	seen := map[string]bool{}
	for _, n := range names {
		seen[n] = true
	}
	all = append(all, names...)
	for _, n := range names {
		p, ok := check.DiffPartner(m, n)
		if !ok {
			unpaired = append(unpaired, n)
			continue
		}
		if !seen[p] {
			seen[p] = true
			all = append(all, p)
		}
	}
	sort.Strings(all)
	return all, unpaired
}

// globRegexp compiles a net pattern to an anchored, case-blind regular expression.
func globRegexp(p string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString("(?i)^")
	for _, r := range p {
		switch r {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		default:
			b.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// netLengthProto is one row on the wire. order lists the copper layers top to bottom, and a layer
// it lacks follows them in name order.
func netLengthProto(r check.NetLength, order []string) *webapi.NetLengthRow {
	row := &webapi.NetLengthRow{
		Net: r.Net, LengthMm: r.Length, Vias: num.Int32(r.Vias), Chain: r.Chain, Through: r.Through,
		ChainLengthMm: r.ChainLength, ChainVias: num.Int32(r.ChainVias), SkewMm: r.Skew, DelayPs: r.DelayPs,
		BarrelMm: r.Barrel, ChainBarrelMm: r.ChainBarrel,
	}
	rank := map[string]int{}
	for i, l := range order {
		rank[l] = i
	}
	layers := make([]string, 0, len(r.ByLayer))
	for l := range r.ByLayer {
		layers = append(layers, l)
	}
	sort.Slice(layers, func(i, j int) bool {
		ri, iok := rank[layers[i]]
		rj, jok := rank[layers[j]]
		switch {
		case iok && jok:
			return ri < rj
		case iok != jok:
			return iok
		}
		return layers[i] < layers[j]
	})
	for _, l := range layers {
		row.Layers = append(row.Layers, &webapi.LayerLength{Layer: l, LengthMm: r.ByLayer[l]})
	}
	return row
}

// LengthsColumns is the lengths table's header (agni issue 2028). Lengths are millimetres to three
// places and delay picoseconds to one. layers reads "F.Cu 12.345|In1.Cu 4.000". skew, delay and the
// two barrels are empty where the answer has none. The barrel columns follow the rest, so a script
// that read the columns by position before agni issue 2061 reads the same ones.
var LengthsColumns = []webapi.TableColumn{
	{Name: "net", Type: webapi.ColumnType_COLUMN_TYPE_NAME},
	{Name: "length_mm", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "vias", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "layers"},
	{Name: "through", Type: webapi.ColumnType_COLUMN_TYPE_NAME},
	{Name: "chain", Type: webapi.ColumnType_COLUMN_TYPE_NAME},
	{Name: "chain_length_mm", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "chain_vias", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "skew_mm", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "delay_ps", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "barrel_mm", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
	{Name: "chain_barrel_mm", Type: webapi.ColumnType_COLUMN_TYPE_NUMBER},
}

// LengthsTable is the "lengths" table, one row per measured net in the answer's order.
func LengthsTable(a *webapi.MeasureNetLengthsResponse) *webapi.Table {
	t := &webapi.Table{Name: "lengths", Columns: columns(LengthsColumns)}
	mm := func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }
	for _, r := range a.GetRows() {
		var layers []string
		for _, l := range r.GetLayers() {
			layers = append(layers, l.GetLayer()+" "+mm(l.GetLengthMm()))
		}
		skew, delay := "", ""
		if r.SkewMm != nil {
			skew = mm(r.GetSkewMm())
		}
		if r.DelayPs != nil {
			delay = strconv.FormatFloat(r.GetDelayPs(), 'f', 1, 64)
		}
		opt := func(v *float64) string {
			if v == nil {
				return ""
			}
			return mm(*v)
		}
		kinds := make([]string, len(LengthsColumns))
		kinds[0] = check.KindNet
		t.Rows = append(t.Rows, &webapi.TableRow{
			Cells: []string{r.GetNet(), mm(r.GetLengthMm()), strconv.Itoa(int(r.GetVias())), strings.Join(layers, rpt.MultiValueSep),
				strings.Join(r.GetThrough(), rpt.MultiValueSep), strings.Join(r.GetChain(), rpt.MultiValueSep), mm(r.GetChainLengthMm()),
				strconv.Itoa(int(r.GetChainVias())), skew, delay, opt(r.BarrelMm), opt(r.ChainBarrelMm)},
			CellKinds: kinds,
		})
	}
	return t
}
