package check

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/classify"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// intentRow is one DesignIntent.nets row resolved against this design: its net, or nil, and how it
// was found or why it was not.
type intentRow struct {
	net *ir.Net
	why string
}

// IntentNet implements Model.IntentNet.
func (m *irModel) IntentNet(key string) (*ir.Net, string) {
	r, ok := m.intentRows[key]
	if !ok {
		return m.netByName[key], "the row names the net " + strconv.Quote(key)
	}
	return r.net, r.why
}

// stampIntent resolves each intent row to its net and stamps its declarations as declared claims
// (agni 2416). A row with a nominal claims volts and a row with a domain claims domain, each with
// producer "intent:<key>". It runs after the datasheet tier, which restamps the properties, so
// nothing replaces these claims.
func (m *irModel) stampIntent() {
	// A second model over the same design must not stamp the rows twice, and a model with no
	// datasheet tier keeps the read's properties, so the last model's intent claims go first.
	for _, n := range m.d.GetNets() {
		n.Properties = slices.DeleteFunc(n.Properties, func(p *ir.Property) bool {
			return strings.HasPrefix(p.GetSource().GetProducer(), classify.ProducerIntent)
		})
	}
	rows := m.intent.GetNets()
	if len(rows) == 0 {
		return
	}
	keys := make([]string, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	m.intentRows = map[string]intentRow{}
	for _, key := range keys {
		row := rows[key]
		r := m.resolveIntentRow(key, row)
		m.intentRows[key] = r
		if r.net == nil {
			continue
		}
		src := func() *ir.PropertySource {
			return &ir.PropertySource{
				Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED, Origin: classify.OriginIntent,
				Producer: classify.ProducerIntent + key, Rule: "the design's intent row " + key + ", " + r.why,
			}
		}
		if p := intentVolts(row); p != nil {
			p.Source = src()
			r.net.Properties = append(r.net.Properties, p)
		}
		if d := strings.TrimSpace(row.GetDomain()); d != "" {
			r.net.Properties = append(r.net.Properties, &ir.Property{Key: classify.PropDomain, Value: d, Source: src()})
		}
	}
}

// resolveIntentRow finds a row's net: by its selector when it has one, and by its key otherwise.
func (m *irModel) resolveIntentRow(key string, row *configpb.NetIntent) intentRow {
	sel := row.GetSelect()
	if sel == nil {
		if n := m.netByName[key]; n != nil {
			return intentRow{n, "the row names the net " + strconv.Quote(key)}
		}
		return intentRow{nil, "the design carries no net named " + strconv.Quote(key)}
	}
	return m.selectNet(sel)
}

// selectNet finds the net a selector names. A pin selector "U4.VDDIO" reads the pin by its name in
// the part type, or by its designator, and finds the one net the pin connects to. Several pins of
// that name on different nets select nothing, since the selector cannot say which.
func (m *irModel) selectNet(sel *configpb.NetSelector) intentRow {
	spec := sel.GetPin()
	ref, pin, ok := strings.Cut(spec, ".")
	if !ok || ref == "" || pin == "" {
		return intentRow{nil, fmt.Sprintf("the selector pin %q is not REF.PIN", spec)}
	}
	desigs := m.pinNamed[ref+"\x00"+strings.ToUpper(pin)]
	if len(desigs) == 0 && m.PinNetName(ref, pin) != "" {
		desigs = []string{pin}
	}
	nets := map[string]bool{}
	for _, d := range desigs {
		if n := m.PinNetName(ref, d); n != "" {
			nets[n] = true
		}
	}
	switch len(nets) {
	case 0:
		return intentRow{nil, fmt.Sprintf("no net is on %s's pin %s", ref, pin)}
	case 1:
		for n := range nets {
			return intentRow{m.netByName[n], fmt.Sprintf("the net on %s's pin %s", ref, pin)}
		}
	}
	names := make([]string, 0, len(nets))
	for n := range nets {
		names = append(names, n)
	}
	sort.Strings(names)
	return intentRow{nil, fmt.Sprintf("%s's pins named %s are on %d nets, %s", ref, pin, len(nets), strings.Join(names, ", "))}
}

// intentVolts is a row's declared volts claim, or nil when the row declares no voltage (agni 2413). A
// nominal is the point, widened by the row's tolerance when it gives one. Bounds give the range, and
// with no nominal the point is their middle, or the one bound given.
func intentVolts(row *configpb.NetIntent) *ir.Property {
	lo, hi := row.Min, row.Max
	var num float64
	switch {
	case row.Nominal != nil:
		num = row.GetNominal()
		if row.Tolerance != nil {
			l, h := classify.WidenBy(num, row.GetTolerance())
			lo, hi = &l, &h
		}
	case lo != nil && hi != nil:
		num = (*lo + *hi) / 2
	case lo != nil:
		num = *lo
	case hi != nil:
		num = *hi
	default:
		return nil
	}
	return &ir.Property{Key: classify.PropVolts, Value: strconv.FormatFloat(num, 'g', -1, 64), Num: &num, Unit: "V", Min: lo, Max: hi}
}
