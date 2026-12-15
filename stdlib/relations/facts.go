package relations

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/facts"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/netgraph"
)

// The design fact base (WS3-004) is a set of named, typed, provenanced relations over the IR and
// its datasheet joins. Rules and ad-hoc queries read the same vocabulary. Facts derives the tuples.
// core/query evaluates queries, and nothing here does.
//
// The relations are a DERIVED PROJECTION of the Model, regenerated on demand and never a second
// authoritative schema (C8). Every fact cites an IR site or a datasheet page, so a reader can check
// an answer built from it. Names are neutral IR/param concepts, not format specifics (C9). Each
// relation's full contract is its page under facts/docs/.
const (
	RelNetMaxVoltage  = "net.max_voltage" // net.max_voltage(net, volts): a net's declared rail voltage. doc: facts/docs/net.max_voltage.md
	RelComponentMPN   = "component.mpn"   // component.mpn(ref_des, mpn): the design-side part identity. doc: facts/docs/component.mpn.md
	RelParam          = "param.max"       // param.max(mpn, symbol, value, conditions): a datasheet parameter. doc: facts/docs/param.max.md
	RelPartAudience   = "part.audience"   // part.audience(mpn, who): a team/license entitled to see a part's datasheet data. doc: facts/docs/part.audience.md
	RelComponentOnNet = "component.net"   // component.net(ref_des, net): a component sits on a net. doc: facts/docs/component.net.md

	// net.nominal_voltage is the nominal a RAIL's name declares (3V3 -> 3.3). Distinct from
	// net.max_voltage, which prefers an explicit max_voltage attribute over the name (WS3-082).
	RelNetNominalVoltage = "net.nominal_voltage" // net.nominal_voltage(net, volts): name-derived rail nominal. doc: facts/docs/net.nominal_voltage.md

	// net.signal_level is the same name-derived number on a net that is NOT a rail, split from
	// net.nominal_voltage so a rule says which set it means (issue 194).
	RelNetSignalLevel = "net.signal_level" // net.signal_level(net, volts): name-derived level on a non-rail net. doc: facts/docs/net.signal_level.md

	// param.range adds a lower bound and a limit kind to what param.max(mpn, symbol, max) has, so
	// absolute-max and recommended-operating rows on one symbol remain separate rows (WS3-082).
	RelParamRange = "param.range" // param.range(mpn, symbol, kind, min, max): a two-sided datasheet limit. doc: facts/docs/param.range.md

	// A TYP IS NOT A BOUND, so param.typ is its own relation rather than a column on param.range.
	// Comparing a rail against a typ as though it were a limit gives a confident wrong answer (agni
	// issue 545).
	RelParamTyp = "param.typ" // param.typ(mpn, symbol, typ): a parameter's typical value. doc: facts/docs/param.typ.md

	// param.prov names the source of a datasheet value, so a datalog rule can copy the citation onto
	// its findings (WS10-012). doc is the resolved SourceDoc title, not the doc_ref id; method and
	// confidence come from check.DatasheetProvFor. THE PAGE BINDS AS A STRING, since a unitless
	// number would unify with a voltage (agni issue 545).
	RelParamProv = "param.prov" // param.prov(mpn, symbol, doc, page, section): a datasheet value's Citation. doc: facts/docs/param.prov.md

	// param.unit names the unit the datasheet PRINTS a parameter in. param and param.range publish
	// SI base units (agni issue 165), so this relation keeps the printed unit queryable. It is
	// string-valued, so no ordering comparison binds it.
	RelParamUnit = "param.unit" // param.unit(mpn, symbol, unit): the unit a parameter is printed in. doc: facts/docs/param.unit.md

	// The PIN tier of the datasheet relations (agni issue 189) states limits per TERMINAL rather
	// than per (mpn, symbol). It is keyed by the spec-local Pin.id, since a printed name is not
	// unique. param.ResolvePin maps a DESIGN pin onto an id. A datalog join cannot, because
	// resolution can refuse.
	RelParamPin      = "param.pin"       // param.pin(mpn, pin, name, function): a declared pin of a part. doc: facts/docs/param.pin.md
	RelParamPinRange = "param.pin_range" // param.pin_range(mpn, pin, symbol, kind, min, max): a limit bound to one pin. doc: facts/docs/param.pin_range.md

	// param.pin_relation bounds the DIFFERENCE between two pins of one part. Subject and reference
	// are ordered, since the bound is on subject minus reference.
	RelParamPinRelation = "param.pin_relation" // param.pin_relation(mpn, subject_pin, reference_pin, modality, min, max): a pin-to-pin bound. doc: facts/docs/param.pin_relation.md

	// Board-tier relations (WS1-006) publish derived per-net lengths in metres, shown in mm. They
	// publish no raw geometry.
	RelBoardTrackWidth = "board.track_width" // board.track_width(net, mm): the net's MINIMUM copper width. doc: facts/docs/board.track_width.md
	RelBoardViaDrill   = "board.via_drill"   // board.via_drill(net, mm): the net's MINIMUM via drill. doc: facts/docs/board.via_drill.md
	RelBoardLength     = "board.length"      // board.length(net, mm): the net's routed copper length. doc: facts/docs/board.length.md
	RelBoardViaCount   = "board.via_count"   // board.via_count(net, n): how many vias the net uses. doc: facts/docs/board.via_count.md
	RelBoardLayer      = "board.layer"       // board.layer(net, layer): a layer the net's copper occupies. doc: facts/docs/board.layer.md
	RelBoardCopper     = "board.copper"      // board.copper(net, layer, kind): the net has copper of a kind (track, via, pour) on a layer. doc: facts/docs/board.copper.md
	RelBoardZone       = "board.zone"        // board.zone(net, layer): a zone the designer drew for the net on a layer. doc: facts/docs/board.zone.md
	// board.mount_layer is the side a part sits on, named as the copper layer its placement names,
	// so the board relations share board.layer's layer names (agni issue 2591).
	RelBoardMountLayer = "board.mount_layer" // board.mount_layer(ref_des, layer): the copper layer a part is mounted on. doc: facts/docs/board.mount_layer.md
	// board.part_layer and board.pin_layer are the copper layers a part's or a pin's pads touch, in
	// the same layer names. A through-hole pad touches every copper layer (agni issue 2598).
	RelBoardPartLayer = "board.part_layer" // board.part_layer(ref_des, layer): a copper layer one of the part's pads touches. doc: facts/docs/board.part_layer.md
	RelBoardPinLayer  = "board.pin_layer"  // board.pin_layer(ref_des, pin, layer): a copper layer the pin's pad touches. doc: facts/docs/board.pin_layer.md

	// Drawing-tier relations (agni issue 2591) name the schematic sheets that draw an entity, by the
	// id a viewer opens the sheet with. They answer from the host's check.Drawing, so a query places
	// an entity where its finding badges it, and they are empty on a model without one.
	RelComponentSheet = "component.sheet" // component.sheet(ref_des, sheet): a sheet draws one of the part's units. doc: facts/docs/component.sheet.md
	RelNetSheet       = "net.sheet"       // net.sheet(net, sheet): a sheet draws the net. doc: facts/docs/net.sheet.md
	RelPinSheet       = "pin.sheet"       // pin.sheet(ref_des, pin, sheet): a sheet draws the pin's unit. doc: facts/docs/pin.sheet.md

	// Pin-level and per-net netlist relations (WS3-038), each a projection of an existing Model
	// method. pin.net is absent for an unconnected pin, so `not pin.net(?r,?p,?_)` reads as
	// "unconnected".
	RelPin               = "component.pin"          // component.pin(ref_des, pin): a part-type pin of a placed component. doc: facts/docs/component.pin.md
	RelPinRole           = "pin.role"               // pin.role(ref_des, pin, role): derived power/ground/anode/cathode. doc: facts/docs/pin.role.md
	RelPinType           = "pin.type"               // pin.type(ref_des, pin, etype): electrical type (power_in, input, ...). doc: facts/docs/pin.type.md
	RelPinNet            = "pin.net"                // pin.net(ref_des, pin, net): the net a pin is on (absent if none). doc: facts/docs/pin.net.md
	RelPinName           = "pin.name"               // pin.name(ref_des, pin, name): the part type's functional name for the pin (absent if unnamed). doc: facts/docs/pin.name.md
	RelNetPinCount       = "net.pin_count"          // net.pin_count(net, count): connections on a net. doc: facts/docs/net.pin_count.md
	RelComponentNetCount = "component.net_count"    // component.net_count(ref_des, count): distinct nets a component touches. doc: facts/docs/component.net_count.md
	RelHasNCChannel      = "design.has_nc_channel"  // design.has_nc_channel(present): one row when the design can express no-connect. doc: facts/docs/design.has_nc_channel.md
	RelTypesPowerOut     = "design.types_power_out" // design.types_power_out(present): one row when the source format types power-output pins (WS3-072). doc: facts/docs/design.types_power_out.md
	RelRail              = "net.rail"               // net.rail(net): the net is a power/ground rail (Model.IsPowerRail). doc: facts/docs/net.rail.md
	RelFeedback          = "net.feedback"           // net.feedback(net): the net is a regulator feedback/sense node (naming lexicon). doc: facts/docs/net.feedback.md
	RelSwitching         = "net.switching"          // net.switching(net): the net is a regulator power-stage node (naming lexicon). doc: facts/docs/net.switching.md
	RelNetRole           = "net.role"               // net.role(net, role): a role the net carries, one row per role. doc: facts/docs/net.role.md
	RelNetProperty       = "net.property"           // net.property(net, key, value, source, producer): a stamped property of a net. doc: facts/docs/net.property.md
	RelComponentProperty = "component.property"     // component.property(ref_des, key, value, source, producer): a stamped property of a component. doc: facts/docs/component.property.md
	RelPinProperty       = "pin.property"           // pin.property(ref_des, pin, key, value, source, producer): a stamped property of a pin. doc: facts/docs/pin.property.md
	RelNetAttr           = "net.attr"               // net.attr(net, key, value): a net-level attribute. doc: facts/docs/net.attr.md
	RelComponentAttr     = "component.attr"         // component.attr(ref_des, key, value): a component-level attribute. doc: facts/docs/component.attr.md

	// RelNetOverridden lists a claim another assignment's overrides beat (agni 2414). net.property
	// lists the claims that count. doc: facts/docs/net.overridden_property.md
	RelNetOverridden = "net.overridden_property"
	// RelNetConflicting lists a name claim that another assignment's claim contradicts, where neither
	// beats the other (agni 2415). Neither counts. doc: facts/docs/net.conflicting_property.md
	RelNetConflicting = "net.conflicting_property"
	// RelNetReading is one key read from a net's counting claims the way a rule states it:
	// effective, max or min, with the producer of the claim it used (agni 2418). doc:
	// facts/docs/net.reading.md
	RelNetReading = "net.reading"

	// Device-class and net-attribute relations (WS3-074). component.class has one row per tag in the
	// device_classes SET (WS3-071), so a family tag answers too. net.ground isolates the ground half
	// of net.rail, which covers both.
	RelComponentClass = "component.class"        // component.class(ref_des, class): a device class the part is in. doc: facts/docs/component.class.md
	RelNetGround      = "net.ground"             // net.ground(net): the net is a ground rail (name-derived). doc: facts/docs/net.ground.md
	RelNetExternal    = "net.external"           // net.external(net): the net may extend onto an unread sheet. doc: facts/docs/net.external.md
	RelNetNoConnect   = "net.no_connect"         // net.no_connect(net): one pin the design marks unconnected on purpose. doc: facts/docs/net.no_connect.md
	RelNetNamedRail   = "net.named_rail"         // net.named_rail(net): the source marks the net a rail (check.MarksNamedRail). doc: facts/docs/net.named_rail.md
	RelHasNamedRails  = "design.has_named_rails" // design.has_named_rails(present): one row when any net carries a named-rail mark. doc: facts/docs/design.has_named_rails.md

	// component.esd_rated holds the esd-protection Go rule's credit. Both read the same
	// EsdRatingLimits extractor. It is keyed by ref_des (WS3-076) and empty without --params.
	RelEsdRated = "component.esd_rated" // component.esd_rated(ref_des): part carries a floor-clearing ESD rating. doc: facts/docs/component.esd_rated.md

	// component.device_class holds the class from the part's DATASHEET (PartSpec.device_class),
	// joined by MPN (WS10-013). It is empty without --params. WithParamProvider also merges it into
	// component.class's set, so HasClass answers from it too.
	RelComponentDNP         = "component.dnp"          // component.dnp(ref_des): the part is marked do-not-populate. doc: facts/docs/component.dnp.md
	RelComponentDeviceClass = "component.device_class" // component.device_class(ref_des, class): the datasheet-declared device class. doc: facts/docs/component.device_class.md

	// bus(label, kind) is a reader-detected bus construct not yet expanded (WS1-034 Phase 1). label
	// is empty for an anonymous wire.
	RelBus = "bus" // doc: facts/docs/bus.md

	// entity(name, kind) is the ENUMERATION relation, and a search starts from it. Every other
	// relation misses whatever it does not reach, such as a part with no connections. kind uses the
	// check.Kind* vocabulary of a finding subject. Pins are absent because their identity is two
	// fields; component.pin(ref_des, pin) enumerates them.
	RelEntity = "entity" // entity(name, kind): a component, net or bus exists under this name. doc: facts/docs/entity.md
	// RelUnresolvedSymbol is keyed by ref_des, NOT by the symbol reference. A query can then ask
	// which KIND of parts lost their pins to a missing library (WS1-052).
	RelUnresolvedSymbol = "reader.unresolved_symbol" // doc: facts/docs/reader.unresolved_symbol.md

	// Reader-diagnostic relations (WS3-081). A diagnostic gets a query relation only when it has an
	// entity key to join on. A point-geometry diagnostic, such as a dangling endpoint, is visible to
	// rules alone.
	// The BOM tier (ir.Design.bom, agni issue 373), one id per BOM line: its file and line, or its
	// position when the reader recorded no line.
	RelBomLine         = "bom.line"                 // bom.line(line, ref_des): a designator a BOM line orders. doc: facts/docs/bom.line.md
	RelBomMPN          = "bom.mpn"                  // bom.mpn(line, mpn): the part number a BOM line orders. doc: facts/docs/bom.mpn.md
	RelBomQuantity     = "bom.quantity"             // bom.quantity(line, quantity): the quantity a BOM line states. doc: facts/docs/bom.quantity.md
	RelRefDesCollision = "reader.ref_des_collision" // reader.ref_des_collision(ref_des): a designator shared by >1 part. doc: facts/docs/reader.ref_des_collision.md
	RelPinNetConflict  = "reader.pin_net_conflict"  // reader.pin_net_conflict(ref_des, pin, net): the read put a pin on >1 net. doc: facts/docs/reader.pin_net_conflict.md
	// RelReaderSupplies has one row per capability the reader declared in InputDiagnostics.supplied
	// (agni issue 1964). An absent row means the reader never looked, so a query can tell "none
	// found" from "not read", such as reader.supplies("dnp") before trusting not component.dnp(?c).
	RelReaderSupplies = "reader.supplies" // reader.supplies(capability). doc: facts/docs/reader.supplies.md

	// net.bus_like is a shared-distribution net. The series-reach walk stops at one (WS3-080). It
	// differs from bus(label, kind), which is an unmodeled bus LABEL.
	RelNetBusLike = "net.bus_like" // doc: facts/docs/net.bus_like.md

	// net.connector_signal is the SCOPE of the ESD rules (WS3-061). It reads net attributes and the
	// no-connect channel, and no relation exposes those, so datalog cannot rebuild it. Dropping one
	// of its guards gives a false FAIL on a rail or an unconnected pad.
	RelExternalSignalNet = "net.connector_signal" // net.connector_signal(net): connector-facing signal net, the ESD scope. doc: facts/docs/net.connector_signal.md

	// component.exposed_connector and net.supply_rail project two Model answers a circuit shape in
	// stdlib/lib reads, so the shape and its Go twin decide alike (agni issue 1956).
	RelExposedConnector = "component.exposed_connector" // component.exposed_connector(ref_des): a connector the intent does not declare internal. doc: facts/docs/component.exposed_connector.md
	RelComponentValue   = "component.value"             // component.value(ref_des, value): the part's value as a number in its SI base unit. doc: facts/docs/component.value.md
	RelNetSupplyRail    = "net.supply_rail"             // net.supply_rail(net): a rail that is no regulator internal (Model.IsRailNet). doc: facts/docs/net.supply_rail.md

	// Derived net properties (WS3-088) say what the DESIGN does, for comparing against an intent
	// declaration.
	RelNetBias      = "net.bias"       // net.bias(net, level): a bias resistor holds the net high or low. doc: facts/docs/net.bias.md
	RelNetACCoupled = "net.ac_coupled" // net.ac_coupled(net): a SERIES capacitor carries the net. doc: facts/docs/net.ac_coupled.md

	// Net-class relations (WS3-105) hold the TOOL-assigned class string. They are NOT named
	// net.class, because that name reads as the derived role space and invites a join that matches
	// nothing. design.has_netclass separates "no net in this class" from "this design has no
	// classes". Only KiCad supplies classes.
	RelNetNetClass = "net.netclass"        // net.netclass(net, class): the tool-assigned net class. doc: facts/docs/net.netclass.md
	RelNetGroup    = "net.group"           // net.group(group, kind, net): a pair or match group the design declares. doc: facts/docs/net.group.md
	RelHasNetClass = "design.has_netclass" // design.has_netclass(present): one row when the design assigns net classes at all. doc: facts/docs/design.has_netclass.md

	// Net-class DEFINITIONS (WS3-111), keyed by CLASS, in metres like the board tier. These are
	// the raw per-class rows; the cascaded per-NET values are below.
	RelNetClassClearance   = "netclass.clearance"       // netclass.clearance(class, mm). doc: facts/docs/netclass.clearance.md
	RelNetClassTrackWidth  = "netclass.track_width"     // netclass.track_width(class, mm). doc: facts/docs/netclass.track_width.md
	RelNetClassViaDiameter = "netclass.via_diameter"    // netclass.via_diameter(class, mm). doc: facts/docs/netclass.via_diameter.md
	RelNetClassViaDrill    = "netclass.via_drill"       // netclass.via_drill(class, mm). doc: facts/docs/netclass.via_drill.md
	RelHasNetClassDefs     = "design.has_netclass_defs" // design.has_netclass_defs(present). doc: facts/docs/design.has_netclass_defs.md

	// The CASCADED per-net values. A declared-vs-actual rule joins THESE, never the per-class rows,
	// because a net in two classes matches two per-class rows. Only two quantities have a board-tier
	// counterpart, and only those two are derived.
	RelNetDeclaredTrackWidth = "net.declared_track_width" // net.declared_track_width(net, mm). doc: facts/docs/net.declared_track_width.md
	RelNetDeclaredViaDrill   = "net.declared_via_drill"   // net.declared_via_drill(net, mm). doc: facts/docs/net.declared_via_drill.md
)

// unitVolt and unitMetre are the BASE units of the numeric relations. One dimension has ONE
// spelling across every relation.
//
// A length is published in METRES, the SI base, although every board format draws in millimetres.
// This layer used to publish mm, so a bare `?w < 0.2` read as millimetres. The engine folds a query
// literal to its SI base, so a typed `0.2mm` is 0.0002 m and was refused against a column declared
// mm (agni issue 1035, from jaala v0.1.59). So a length is metres here, a query writes its threshold
// with a unit (`?w < 0.2mm`), and query.Display shows the cell in mm.
//
// Counts have NO base unit. An empty base unit is polymorphic, so `?c < 5` works; a new count
// must be listed in dimensionlessNumericRelations (facts_test.go).
const (
	unitVolt  = "V"
	unitMetre = "m"
)

// metres converts a length from millimetres, the unit a board draws in, to metres, the unit a
// length is published in.
func metres(mm float64) *float64 {
	m := mm / 1000
	return &m
}

// Facts projects the Model into the fact base, sorted so two calls on one Model are equal. A
// relation is empty when the Model lacks its tier (no --params means no param rows); Facts never
// fabricates.
func Facts(ctx context.Context, m check.Model) ([]facts.Row, error) {
	var out []facts.Row
	for _, t := range modelTiers {
		for _, project := range t.projectors {
			rows, err := project(ctx, m)
			if err != nil {
				return nil, err
			}
			out = append(out, rows...)
		}
	}
	sortFacts(out)
	return out, nil
}

// ModelTier projects the relations whose catalog Kind is kind, and nothing else. It is the
// registry's facts.BuiltinFacts.ModelTier, so a query over netlist relations never reads the board
// or the datasheet tier (agni issue 739). TestModelTiersMatchTheCatalog holds every row to its
// tier.
func ModelTier(ctx context.Context, m check.Model, kind string) ([]facts.Row, error) {
	// Each projector's rows are gathered first and copied once into a slice of the exact size.
	// Appending them in turn regrew the slice, about 25 MB on Jetson's check run (agni issue 2138).
	var parts [][]facts.Row
	n := 0
	for _, t := range modelTiers {
		if t.kind != kind {
			continue
		}
		for _, project := range t.projectors {
			rows, err := project(ctx, m)
			if err != nil {
				return nil, err
			}
			parts = append(parts, rows)
			n += len(rows)
		}
	}
	out := make([]facts.Row, 0, n)
	for _, rows := range parts {
		out = append(out, rows...)
	}
	sortFacts(out)
	return out, nil
}

// plain lets projectors that cannot fail sit in a tier beside ones that can.
func plain(ps ...facts.Projector) []facts.TierProjector {
	out := make([]facts.TierProjector, len(ps))
	for i, p := range ps {
		out[i] = func(_ context.Context, m check.Model) ([]facts.Row, error) { return p(m), nil }
	}
	return out
}

// modelTiers lists each projector under the catalog Kind of the relations it emits.
var modelTiers = []struct {
	kind       string
	projectors []facts.TierProjector
}{
	{facts.KindNetlist, plain(
		netMaxVoltageFacts,
		netNominalVoltageFacts,
		netSignalLevelFacts,
		componentMPNFacts,
		componentCellMPNFacts,
		entityFacts,
		componentOnNetFacts,
		pinFacts,
		netPinCountFacts,
		componentNetCountFacts,
		ncChannelFacts,
		typesPowerOutFacts,
		railFacts,
		feedbackFacts,
		switchingFacts,
		netRoleFacts,
		propertyFacts,
		readingFacts,
		netAttrFacts,
		componentAttrFacts,
		componentClassFacts,
		componentDNPFacts,
		componentValueFacts,
		netGroundFacts,
		netExternalFacts,
		netNoConnectFacts,
		namedRailFacts,
		busFacts,
		unresolvedSymbolFacts,
		refDesCollisionFacts,
		bomFacts,
		pinNetConflictFacts,
		readerSuppliesFacts,
		netBusLikeFacts,
		externalSignalNetFacts,
		exposedConnectorFacts,
		netSupplyRailFacts,
		netBiasFacts,
		netACCoupledFacts,
		netNetClassFacts,
		netGroupFacts,
		hasNetClassFacts,
		netClassDefFacts,
		hasNetClassDefsFacts,
		netDeclaredFacts,
	)},
	{facts.KindDatasheet, plain(
		paramFacts,
		paramRangeFacts,
		paramTypFacts,
		paramUnitFacts,
		paramProvFacts,
		paramPinFacts,
		paramPinRangeFacts,
		paramPinRelationFacts,
		audienceFacts,
		esdRatedFacts,
		componentDeviceClassFacts,
	)},
	{facts.KindBoard, []facts.TierProjector{
		boardFacts,
		mountLayerFacts,
		padLayerFacts,
	}},
	{facts.KindDrawing, plain(
		drawingFacts,
	)},
}

// sortFacts orders fact rows by (relation, subject, object), for both Facts and SpecLibFacts.
func sortFacts(out []facts.Row) {
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Relation != out[j].Relation {
			return out[i].Relation < out[j].Relation
		}
		if out[i].Subject != out[j].Subject {
			return out[i].Subject < out[j].Subject
		}
		return out[i].Object < out[j].Object
	})
}

func netMaxVoltageFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if v, ok := m.RailMaxVoltage(n); ok {
			vv := v
			out = append(out, facts.Row{Relation: RelNetMaxVoltage, Subject: n.Name, Value: fmt.Sprintf("%gV", v), Num: &vv, BaseUnit: unitVolt, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netNominalVoltageFacts emits the name-derived nominal of each RAIL (3V3 -> 3.3). It reads the
// name's volts claim that counts (Model.NameVoltage), never the max_voltage attribute, and a name
// with no such claim yields no row. It is a view over the net's properties (agni 2414).
//
// The relation gates on rails (agni issue 194). NominalVoltage token-scans the whole name, so
// without the gate a signal net like `U3_12_U7_4_3V3` projected 3.3 as a rail nominal. That level
// goes to net.signal_level instead.
//
// The gate is on the RELATION, not on Model.NominalVoltage, which is a pure string
// function. A Go rule holding a net must gate for itself (Model.IsRailNet), as rule_pin_tracking
// does.
func netNominalVoltageFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if !m.IsRailNet(n) {
			continue
		}
		if v, ok := m.NameVoltage(n); ok {
			vv := v
			out = append(out, facts.Row{Relation: RelNetNominalVoltage, Subject: n.Name, Value: fmt.Sprintf("%gV", v), Num: &vv, BaseUnit: unitVolt, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netSignalLevelFacts emits the voltage written in a NON-RAIL net's name. It is the other half of
// the issue-194 split.
//
// The two relations are DISJOINT but not exhaustive (agni 679). A regulator internal such as
// "12V_FB" gets NO row in either, because the number in its name is a DIFFERENT net's voltage (the
// tap sits near the internal reference, typically 0.6V to 0.8V). Moving those nets to this relation
// would state the same wrong number under a new name. The default pack's feedback assignment beats
// the name's voltage claim, so Model.NameVoltage states none (agni 2414). Ground is a rail role, so
// a ground net gets its row in net.nominal_voltage.
func netSignalLevelFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if m.IsRailNet(n) {
			continue
		}
		if v, ok := m.NameVoltage(n); ok {
			vv := v
			out = append(out, facts.Row{Relation: RelNetSignalLevel, Subject: n.Name, Value: fmt.Sprintf("%gV", v), Num: &vv, BaseUnit: unitVolt, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// componentMPNFacts emits component.mpn(ref, mpn). A row cites the BOM line that supplied the part
// number, as `bom.csv:4`, when a BOM line orders the part under that number (agni issue 2106).
// Otherwise it cites the component in the design file. The last BOM line naming a designator wins,
// as it does in Model.ComponentMPN.
func componentMPNFacts(m check.Model) []facts.Row {
	fromBom := map[string]string{}
	bomMPN := map[string]string{}
	for i, l := range m.BomLines() {
		if l.GetMpn() == "" {
			continue
		}
		for _, ref := range l.GetRefDes() {
			fromBom[ref], bomMPN[ref] = BomLineID(l, i), l.GetMpn()
		}
	}
	var out []facts.Row
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		where := irCite(c.Prov)
		if bomMPN[c.RefDes] == mpn {
			where = fromBom[c.RefDes]
		}
		out = append(out, facts.Row{Relation: RelComponentMPN, Subject: c.RefDes, Value: mpn, Cites: cite(where)})
	}
	return out
}

// RelComponentCellMPN is component.cell_mpn(ref_des, mpn), the part number the component's library cell
// states for itself (agni issue 2584). doc: facts/docs/component.cell_mpn.md
const RelComponentCellMPN = "component.cell_mpn"

// componentCellMPNFacts emits component.cell_mpn(ref, mpn), the part number each placement's library
// cell states for itself (agni issue 2584). A row cites the placement. A placement whose cell states
// none has no row.
func componentCellMPNFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		if mpn := m.CellMPN(c.RefDes); mpn != "" {
			out = append(out, facts.Row{Relation: RelComponentCellMPN, Subject: c.RefDes, Value: mpn, Cites: cite(irCite(c.Prov))})
		}
	}
	return out
}

// paramFacts emits every parameter of each JOINED datasheet spec, including parameters no rule
// reads. Rows are keyed by mpn and deduped by it.
func paramFacts(m check.Model) []facts.Row {
	var out []facts.Row
	// Every maker's entry the part is judged against, each once (agni issue 2503).
	seen := map[*parampb.PartSpec]bool{}
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		for _, spec := range check.PartSpecs(m, c.RefDes) {
			if seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, specParamRows(mpn, spec)...)
		}
	}
	return out
}

// EVERY NUMBER A PARAMETER RELATION EMITS IS IN ITS SI BASE UNIT, reduced through
// param.InBaseUnit (agni issue 165, C24). A row has no unit slot, so a spec seeded 4600 mV would
// otherwise compare as 4600 against a 5.0 V threshold.
//
// A row whose unit has no known scale keeps its symbol, kind, conditions and citation with its
// NUMERIC slots empty rather than being dropped. That is safe only because the evaluator refuses to
// ORDER an absent number against a present one. See facts/docs/param.unit.md.

// specParamRows projects the `param.max` rows of one PartSpec, the upper bound in its SI base unit.
// Shared by paramFacts and SpecLibFacts so the two emit identical rows.
func specParamRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	out := make([]facts.Row, 0, len(spec.Parameters))
	for _, p := range spec.Parameters {
		q, ok := param.InBaseUnit(p)
		if !ok {
			// The unit has no known scale, so there is no number to publish. The row still appears
			// with its symbol, conditions and citation, and its numeric slot is EMPTY. An
			// unmeasurable value must not be orderable, and evalCompare refuses to order an absent
			// number against a present one.
			out = append(out, facts.Row{Relation: RelParam, Subject: mpn, Object: p.GetSymbol(), Conditions: conditionsText(p.GetConditions()), Cites: cite(check.Citation(spec, p))})
			continue
		}
		f := facts.Row{Relation: RelParam, Subject: mpn, Object: q.Symbol, Value: rangeText(q.Value), BaseUnit: q.Unit, Conditions: conditionsText(q.Conditions), Cites: cite(check.Citation(spec, p))}
		if q.Value != nil && q.Value.Max != nil {
			v := *q.Value.Max
			f.Num = &v
		}
		out = append(out, f)
	}
	return out
}

// specParamPinRows projects the `param.pin` rows of one PartSpec: the spec-local id (Object), the
// printed name (Value) and the function (Qualifier). The ID IS THE JOIN KEY, since a part often
// prints one name on several terminals. Empty for a spec seeded before pin binding.
func specParamPinRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	out := make([]facts.Row, 0, len(spec.GetPins()))
	for _, pin := range spec.GetPins() {
		out = append(out, facts.Row{
			Relation: RelParamPin, Subject: mpn, Object: pin.GetId(),
			Value: pin.GetName(), Qualifier: param.PinFunctionToken(pin.GetFunction()),
			Cites: cite(check.PinCitation(spec, pin)),
		})
	}
	return out
}

// specParamPinRangeRows projects the `param.pin_range` rows of one PartSpec: one per (parameter,
// bound pin), holding the symbol (Value), the limit kind (Qualifier) and both bounds in SI base
// units (Min/Num). A parameter bound to four pins emits FOUR rows.
//
// PART-WIDE ROWS ARE ABSENT. A parameter with no pin_refs is about the die, and emitting it per pin
// would read as each terminal having that limit; those rows live on `param.range`. An
// unconvertible unit keeps the row with both numeric slots empty, as specParamRangeRows does.
func specParamPinRangeRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	var out []facts.Row
	for _, p := range spec.GetParameters() {
		// Redundant with the empty loop below; it states the exclusion and skips a unit conversion.
		if len(p.GetPinRefs()) == 0 {
			continue
		}
		q, ok := param.InBaseUnit(p)
		for _, ref := range p.GetPinRefs() {
			f := facts.Row{
				Relation: RelParamPinRange, Subject: mpn, Object: ref,
				Value: p.GetSymbol(), Qualifier: param.LimitKindToken(p.GetLimitKind()),
				Conditions: conditionsText(p.GetConditions()), Cites: cite(check.Citation(spec, p)),
			}
			if ok {
				f.Value, f.Qualifier = q.Symbol, param.LimitKindToken(q.LimitKind)
				f.BaseUnit, f.Conditions = q.Unit, conditionsText(q.Conditions)
				if q.Value != nil {
					// BOTH bounds reduce together, as in specParamRangeRows.
					if q.Value.Min != nil {
						v := *q.Value.Min
						f.Min = &v
					}
					if q.Value.Max != nil {
						v := *q.Value.Max
						f.Num = &v
					}
				}
			}
			out = append(out, f)
		}
	}
	return out
}

// paramPinFacts emits the declared pins of each joined part, deduped by MPN and empty without
// --params.
func paramPinFacts(m check.Model) []facts.Row {
	return perJoinedSpec(m, specParamPinRows)
}

// paramPinRangeFacts emits the pin-bound limits of each joined part, deduped by MPN and empty
// without --params.
func paramPinRangeFacts(m check.Model) []facts.Row {
	return perJoinedSpec(m, specParamPinRangeRows)
}

// specParamPinRelationRows projects the `param.pin_relation` rows of one PartSpec: the two pin ids
// in SUBTRACTION ORDER (Object is the subject, Value the reference), the modality (Qualifier) and
// the bound on their difference in SI base units (Min/Num). Swapping the ids inverts the
// requirement.
//
// TRACKING ONLY, since PinRelationKind has one member. This projection has no column for the kind,
// so a second kind must revisit it. An unconvertible unit keeps the row with both numeric slots
// empty.
func specParamPinRelationRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	var out []facts.Row
	for _, r := range spec.GetRelations() {
		if r.GetKind() != parampb.PinRelationKind_PIN_RELATION_KIND_TRACKING {
			continue
		}
		f := facts.Row{
			Relation: RelParamPinRelation, Subject: mpn,
			Object: r.GetSubjectPinRef(), Value: r.GetReferencePinRef(),
			Qualifier:  param.ModalityToken(r.GetModality()),
			Conditions: conditionsText(r.GetConditions()),
			Cites:      cite(check.RelationCitation(spec, r)),
		}
		if base, scale, ok := param.BaseUnit(r.GetUnit()); ok {
			f.BaseUnit = base
			// BOTH bounds reduce together, as in specParamRangeRows.
			if d := r.GetDifference(); d != nil {
				if d.Min != nil {
					v := scale.Apply(d.GetMin())
					f.Min = &v
				}
				if d.Max != nil {
					v := scale.Apply(d.GetMax())
					f.Num = &v
				}
			}
		}
		out = append(out, f)
	}
	return out
}

// paramPinRelationFacts emits the pin-to-pin constraints of each joined part, deduped by MPN and
// empty without --params.
func paramPinRelationFacts(m check.Model) []facts.Row {
	return perJoinedSpec(m, specParamPinRelationRows)
}

// perJoinedSpec runs one per-spec projector once per MPN over the joined specs. A PartSpec
// describes the TYPE, so emitting per component would multiply every row by its placement count.
func perJoinedSpec(m check.Model, rows func(string, *parampb.PartSpec) []facts.Row) []facts.Row {
	var out []facts.Row
	// Every maker's entry the part is judged against, each once (agni issue 2503).
	seen := map[*parampb.PartSpec]bool{}
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		for _, spec := range check.PartSpecs(m, c.RefDes) {
			if seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, rows(mpn, spec)...)
		}
	}
	return out
}

// specParamUnitRows projects the `param.unit` rows of one PartSpec: the unit each parameter is
// PRINTED in. EVERY parameter is emitted, including one whose unit has no known scale.
func specParamUnitRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	out := make([]facts.Row, 0, len(spec.Parameters))
	for _, p := range spec.Parameters {
		out = append(out, facts.Row{
			Relation: RelParamUnit, Subject: mpn, Object: p.GetSymbol(), Value: p.GetUnit(),
			Cites: cite(check.Citation(spec, p)),
		})
	}
	return out
}

// paramUnitFacts emits the printed unit of each joined datasheet parameter, deduped by MPN and empty
// without --params.
func paramUnitFacts(m check.Model) []facts.Row {
	var out []facts.Row
	// Every maker's entry the part is judged against, each once (agni issue 2503).
	seen := map[*parampb.PartSpec]bool{}
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		for _, spec := range check.PartSpecs(m, c.RefDes) {
			if seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, specParamUnitRows(mpn, spec)...)
		}
	}
	return out
}

// specParamRangeRows projects the `param.range` rows of one PartSpec: the kind token (Value), the
// lower bound (Min) and the upper bound (Num). Shared by paramRangeFacts and SpecLibFacts.
func specParamRangeRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	out := make([]facts.Row, 0, len(spec.Parameters))
	for _, p := range spec.Parameters {
		q, ok := param.InBaseUnit(p)
		if !ok {
			// As in specParamRows, the row is kept with both numeric slots empty.
			out = append(out, facts.Row{Relation: RelParamRange, Subject: mpn, Object: p.GetSymbol(), Value: param.LimitKindToken(p.GetLimitKind()), Conditions: conditionsText(p.GetConditions()), Cites: cite(check.Citation(spec, p))})
			continue
		}
		f := facts.Row{Relation: RelParamRange, Subject: mpn, Object: q.Symbol, Value: param.LimitKindToken(q.LimitKind), BaseUnit: q.Unit, Conditions: conditionsText(q.Conditions), Cites: cite(check.Citation(spec, p))}
		if q.Value != nil {
			// BOTH bounds are reduced. Converting only the max would leave a "3000..3.6" row that
			// fires the opposite finding.
			if q.Value.Min != nil {
				v := *q.Value.Min
				f.Min = &v
			}
			if q.Value.Max != nil {
				v := *q.Value.Max
				f.Num = &v
			}
		}
		out = append(out, f)
	}
	return out
}

// specParamTypRows projects the `param.typ` rows of one PartSpec, one per parameter that states a
// typ. An absent typ emits no row rather than a zero. An unconvertible unit keeps the row with no
// number.
func specParamTypRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	out := make([]facts.Row, 0, len(spec.Parameters))
	for _, p := range spec.Parameters {
		if p.GetValue() == nil || p.GetValue().Typ == nil {
			continue
		}
		f := facts.Row{Relation: RelParamTyp, Subject: mpn, Object: p.GetSymbol(), Conditions: conditionsText(p.GetConditions()), Cites: cite(check.Citation(spec, p))}
		q, ok := param.InBaseUnit(p)
		if !ok {
			out = append(out, f)
			continue
		}
		f.Object, f.BaseUnit, f.Conditions = q.Symbol, q.Unit, conditionsText(q.Conditions)
		v := *q.Value.Typ
		f.Num = &v
		out = append(out, f)
	}
	return out
}

// paramTypFacts emits the typical value of each joined datasheet parameter, deduped by MPN and empty
// without --params.
func paramTypFacts(m check.Model) []facts.Row {
	return perJoinedSpec(m, specParamTypRows)
}

// paramRangeFacts emits `param.range` over the joined specs, as paramFacts does. Rows are deduped
// by MPN and empty without --params.
func paramRangeFacts(m check.Model) []facts.Row {
	var out []facts.Row
	// Every maker's entry the part is judged against, each once (agni issue 2503).
	seen := map[*parampb.PartSpec]bool{}
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		for _, spec := range check.PartSpecs(m, c.RefDes) {
			if seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, specParamRangeRows(mpn, spec)...)
		}
	}
	return out
}

// specParamProvRows projects the `param.prov` rows of one PartSpec: the resolved SourceDoc title
// (Value), the page as a string (Qualifier, agni issue 545) and the table or figure (Conditions).
// Shared by paramProvFacts and SpecLibFacts.
func specParamProvRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	out := make([]facts.Row, 0, len(spec.Parameters))
	for _, p := range spec.Parameters {
		out = append(out, facts.Row{
			Relation: RelParamProv,
			Subject:  mpn,
			Object:   p.Symbol,
			Value:    check.DocTitle(spec, p.GetProv().GetDocRef()),
			// The page is a locator, so it binds as a string (agni issue 545).
			Qualifier:  strconv.Itoa(int(p.GetProv().GetPage())),
			Conditions: p.GetProv().GetTableOrFigure(),
			Cites:      cite(check.Citation(spec, p)),
		})
	}
	return out
}

// paramProvFacts emits where each joined datasheet parameter was read from, deduped by MPN and
// empty without --params.
func paramProvFacts(m check.Model) []facts.Row {
	var out []facts.Row
	// Every maker's entry the part is judged against, each once (agni issue 2503).
	seen := map[*parampb.PartSpec]bool{}
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		for _, spec := range check.PartSpecs(m, c.RefDes) {
			if seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, specParamProvRows(mpn, spec)...)
		}
	}
	return out
}

// audienceFacts projects `part.audience` over the joined specs, one row per entitled team or
// license (param.Audience, WS10-010). Record-only; nothing enforces it (WS10-011).
func audienceFacts(m check.Model) []facts.Row {
	var out []facts.Row
	// Every maker's entry the part is judged against, each once (agni issue 2503).
	seen := map[*parampb.PartSpec]bool{}
	for _, c := range m.Components() {
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		for _, spec := range check.PartSpecs(m, c.RefDes) {
			if seen[spec] {
				continue
			}
			seen[spec] = true
			out = append(out, audienceRows(mpn, spec)...)
		}
	}
	return out
}

// audienceRows projects one part's `part.audience` rows, shared by Facts and SpecLibFacts. A part
// with no audience annotation emits nothing.
func audienceRows(mpn string, spec *parampb.PartSpec) []facts.Row {
	var out []facts.Row
	for _, who := range param.Audience(spec) {
		out = append(out, facts.Row{Relation: RelPartAudience, Subject: mpn, Object: who})
	}
	return out
}

// SpecLibFacts projects the per-spec datasheet relations of a whole seeded corpus with NO design
// join (WS10-010). `agni query --speclib` searches these rows. The three pin relations are not
// included. Rows are sorted as Facts sorts them.
func SpecLibFacts(specs []*parampb.PartSpec) []facts.Row {
	var out []facts.Row
	for _, spec := range specs {
		if spec.GetMpn() == "" {
			continue
		}
		out = append(out, specParamRows(spec.GetMpn(), spec)...)
		out = append(out, specParamRangeRows(spec.GetMpn(), spec)...)
		out = append(out, specParamTypRows(spec.GetMpn(), spec)...)
		out = append(out, specParamUnitRows(spec.GetMpn(), spec)...)
		out = append(out, specParamProvRows(spec.GetMpn(), spec)...)
		out = append(out, audienceRows(spec.GetMpn(), spec)...)
	}
	sortFacts(out)
	return out
}

// entityFacts emits one row per named component, net and unmodeled bus, citing its own IR site. An
// unnamed net or anonymous bus wire emits nothing, since an empty name answers no search.
func entityFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		if c.RefDes == "" {
			continue
		}
		out = append(out, facts.Row{Relation: RelEntity, Subject: c.RefDes, Value: check.KindComponent, Cites: cite(irCite(c.Prov))})
	}
	for _, n := range m.Nets() {
		if n.Name == "" {
			continue
		}
		out = append(out, facts.Row{Relation: RelEntity, Subject: n.Name, Value: check.KindNet, Cites: cite(irCite(n.Prov))})
	}
	for _, b := range m.UnmodeledBuses() {
		if b.GetLabel() == "" {
			continue
		}
		out = append(out, facts.Row{Relation: RelEntity, Subject: b.GetLabel(), Value: check.KindBus, Cites: cite(irCite(b.GetProv()))})
	}
	return out
}

func componentOnNetFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		for _, conn := range n.Connections {
			out = append(out, facts.Row{Relation: RelComponentOnNet, Subject: conn.ComponentRef, Object: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// pinFacts projects every part-type pin of every placed component: pin, pin.role, pin.type, pin.net
// and pin.name. check.RoleUnknown emits no pin.role row, and an unconnected pin no pin.net row.
// Empty on a bare netlist with no part-pin data.
func pinFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, p := range m.Pins() {
		ref, des := p.Component.RefDes, p.Designator
		// One slice shared by the pin's rows, which is safe because rows are read-only downstream.
		cites := cite(irCite(p.Component.Prov))
		out = append(out, facts.Row{Relation: RelPin, Subject: ref, Object: des, Cites: cites})
		if role := m.PinRole(ref, des); role != check.RoleUnknown {
			out = append(out, facts.Row{Relation: RelPinRole, Subject: ref, Object: des, Value: string(role), Cites: cites})
		}
		// Imagine a part from a cell the file never defines (agni issue 975). No part type declares
		// its pins, so they have no direction to state. "unspecified" is a direction a library
		// declares, so it would be wrong here.
		if m.PinDeclared(ref, des) {
			out = append(out, facts.Row{Relation: RelPinType, Subject: ref, Object: des, Value: check.DirString(m.PinDir(ref, des)), Cites: cites})
		}
		if net := m.PinNetName(ref, des); net != "" {
			out = append(out, facts.Row{Relation: RelPinNet, Subject: ref, Object: des, Value: net, Cites: cites})
		}
		// The FUNCTIONAL name. The other rows key on the designator (agni issue 517).
		// Emitted only when declared. KiCad's "~" means "no name" and reaches the IR verbatim, so
		// it reads as absent, as in classifyPinRole and resolveEndpoint.
		if name := m.PinName(ref, des); name != "" && name != "~" {
			out = append(out, facts.Row{Relation: RelPinName, Subject: ref, Object: des, Value: name, Cites: cites})
		}
	}
	return out
}

// netPinCountFacts emits each net's connection count, which tells a single-pin stub from a real
// net.
func netPinCountFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		c := float64(len(n.Connections))
		out = append(out, facts.Row{Relation: RelNetPinCount, Subject: n.Name, Num: &c, Cites: cite(irCite(n.Prov))})
	}
	return out
}

// componentNetCountFacts emits how many DISTINCT nets each component touches. It reads connections,
// not part-type pins, so it answers on a bare netlist and agrees with component.net. Every
// component gets a row (0 when unwired), and a ref seen only in a connection gets one citing
// nothing (agni issue 727).
func componentNetCountFacts(m check.Model) []facts.Row {
	nets := map[string]map[string]bool{}
	var order []string
	touch := func(ref string) {
		if nets[ref] == nil {
			nets[ref] = map[string]bool{}
			order = append(order, ref)
		}
	}
	prov := map[string]*ir.Provenance{}
	for _, c := range m.Components() {
		touch(c.RefDes)
		prov[c.RefDes] = c.Prov
	}
	for _, n := range m.Nets() {
		for _, conn := range n.Connections {
			touch(conn.ComponentRef)
			nets[conn.ComponentRef][n.Name] = true
		}
	}
	out := make([]facts.Row, 0, len(order))
	for _, ref := range order {
		c := float64(len(nets[ref]))
		out = append(out, facts.Row{Relation: RelComponentNetCount, Subject: ref, Num: &c, Cites: cite(irCite(prov[ref]))})
	}
	return out
}

// ncChannelFacts emits one row when the design can express intentional no-connect, and none
// otherwise. A design can express it with a NO_CONNECT-typed pin, a no-connect-flagged net, or an
// NC_ name. A `design.has_nc_channel(?_)` gate therefore fails closed.
func ncChannelFacts(m check.Model) []facts.Row {
	if m.HasNoConnectChannel() {
		return []facts.Row{{Relation: RelHasNCChannel, Subject: "true", Cites: cite("design")}}
	}
	return nil
}

// namedRailFacts emits net.named_rail(net) for each net check.MarksNamedRail holds for, and one
// design.has_named_rails row when any net does, the twin of the named_rails capability (agni issue
// 1958). A datalog rule then gates on design.has_named_rails(?_) the way bulk-cap gates on
// CapNamedRails, and fails closed on a netlist that names no rail.
func namedRailFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.MarksNamedRail(m, n) {
			out = append(out, facts.Row{Relation: RelNetNamedRail, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	if len(out) > 0 {
		out = append(out, facts.Row{Relation: RelHasNamedRails, Subject: "true", Cites: cite("design")})
	}
	return out
}

// typesPowerOutFacts emits one row when the source format types power-OUTPUT pins. KiCad and gEDA
// do, and EDIF and IPC do not (see Model.FormatTypesPowerOut). power-input-not-driven gates on a
// spec fact, and this relation is its queryable twin.
func typesPowerOutFacts(m check.Model) []facts.Row {
	if m.FormatTypesPowerOut() {
		return []facts.Row{{Relation: RelTypesPowerOut, Subject: "true", Cites: cite("design")}}
	}
	return nil
}

// railFacts emits one row per net Model.IsPowerRail accepts (power-driven, global, ground or the
// rail role), so a profile's pull-up check can write `net.reaches(?sig, ?r), net.rail(?r)`.
func railFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if m.IsPowerRail(n.Name) {
			out = append(out, facts.Row{Relation: RelRail, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// feedbackFacts emits one row per net the naming lexicon reads as a regulator feedback or sense
// node (WS3-069/067), so a rule can write `net.rail(?n), not net.feedback(?n)`.
func feedbackFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.NetHasRole(n, ir.Role_ROLE_FEEDBACK, m.IsFeedbackName) {
			out = append(out, facts.Row{Relation: RelFeedback, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// switchingFacts emits one row per net the naming lexicon reads as a regulator power-stage node
// (switch node, bootstrap node, or a vendor spelling of either; agni 680). A coverage rule
// subtracts this relation and net.feedback from net.rail.
func switchingFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.NetHasRole(n, ir.Role_ROLE_SWITCHING, m.IsSwitchingName) {
			out = append(out, facts.Row{Relation: RelSwitching, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netRoleFacts emits one row per ROLE a net has, the net-side twin of component.class (agni
// 691). It iterates classify.AllNetRoles rather than the stamped set, so an unstamped net still
// answers through the name fallback.
//
// net.rail(?n) is NOT net.role(?n, "rail"). net.rail is Model.IsPowerRail, a CONCLUSION over several
// signals, while net.role is what was STAMPED. net.feedback and net.switching are exact shorthands.
func netRoleFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		for _, role := range classify.AllNetRoles() {
			if m.HasAnyRole(n, role) {
				out = append(out, facts.Row{Relation: RelNetRole, Subject: n.Name, Value: classify.RoleToken(role), Cites: cite(irCite(n.Prov))})
			}
		}
	}
	return out
}

// netAttrFacts emits each net-level attribute as net.attr(net, key, value), the twin of
// component.attr. The source file DECLARES attributes and the engine DERIVES roles, so net.attr
// and net.role are separate relations.
func netAttrFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		for k, v := range n.GetAttributes() {
			out = append(out, facts.Row{Relation: RelNetAttr, Subject: n.Name, Object: k, Value: v, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// propertyFacts emits every stamped property of every net, component and pin, with its source kind
// (agni 2411). It reads the properties the ingestion pass stamped and derives nothing, so an IR built
// by hand without that pass has no rows.
func propertyFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		for _, p := range n.GetProperties() {
			if by := p.GetOverriddenBy(); by != "" {
				out = append(out, facts.Row{Relation: RelNetOverridden, Subject: n.GetName(), Object: p.GetKey(), Value: p.GetValue(),
					Tag: p.GetSource().GetProducer(), Qualifier: by, Cites: cite(irCite(n.Prov))})
				continue
			}
			if with := p.GetConflictsWith(); with != "" {
				out = append(out, facts.Row{Relation: RelNetConflicting, Subject: n.GetName(), Object: p.GetKey(), Value: p.GetValue(),
					Tag: p.GetSource().GetProducer(), Qualifier: with, Cites: cite(irCite(n.Prov))})
				continue
			}
			out = append(out, facts.Row{Relation: RelNetProperty, Subject: n.GetName(), Object: p.GetKey(), Value: p.GetValue(),
				Qualifier: classify.SourceKindToken(p.GetSource().GetKind()), Tag: p.GetSource().GetProducer(), Cites: cite(irCite(n.Prov))})
		}
	}
	for _, c := range m.Components() {
		cites := cite(irCite(c.Prov))
		for _, p := range c.GetProperties() {
			out = append(out, facts.Row{Relation: RelComponentProperty, Subject: c.GetRefDes(), Object: p.GetKey(), Value: p.GetValue(),
				Qualifier: classify.SourceKindToken(p.GetSource().GetKind()), Tag: p.GetSource().GetProducer(), Cites: cites})
		}
		for _, pp := range c.GetPinProperties() {
			for _, p := range pp.GetProperties() {
				out = append(out, facts.Row{Relation: RelPinProperty, Subject: c.GetRefDes(), Object: pp.GetDesignator(), Qualifier: p.GetKey(),
					Value: p.GetValue(), Conditions: classify.SourceKindToken(p.GetSource().GetKind()), Tag: p.GetSource().GetProducer(), Cites: cites})
			}
		}
	}
	return out
}

// readingFacts emits net.reading for each key a net has a counting claim for: effective always, and
// max and min when the key is a number. num is the reading as a number, absent for a key that is not
// one, so a query can compare it. A net with no stamped properties reads its name's claims.
func readingFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		claims := m.NetClaims(n)
		var keys []string
		for _, p := range claims {
			if classify.Counts(p) && !slices.Contains(keys, p.GetKey()) {
				keys = append(keys, p.GetKey())
			}
		}
		for _, k := range keys {
			for _, how := range classify.Readings {
				r, ok := classify.ReadProperty(claims, k, how)
				if !ok {
					continue
				}
				row := facts.Row{Relation: RelNetReading, Subject: n.GetName(), Object: k, Qualifier: string(how),
					Value: r.Text, Tag: r.Claim.GetSource().GetProducer(), Cites: cite(irCite(n.Prov))}
				if _, _, numeric := classify.ClaimRange(r.Claim); numeric {
					v := r.Value
					row.Num, row.BaseUnit = &v, r.Claim.GetUnit()
				}
				out = append(out, row)
			}
		}
	}
	return out
}

// componentAttrFacts emits each component-level attribute as component.attr(ref, key, value). An
// interface profile binds its host this way, e.g. component.attr(?ref, "interface", "SPI_NOR").
func componentAttrFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		for k, v := range c.Attributes {
			out = append(out, facts.Row{Relation: RelComponentAttr, Subject: c.RefDes, Object: k, Value: v, Cites: cite(irCite(c.Prov))})
		}
	}
	return out
}

// componentClassFacts emits component.class(ref, class) once per tag in the device_classes set
// (WS3-071), so a TVS answers both "tvs" and "diode". The class is the canonical lowercase name.
// An unclassified component emits nothing.
func componentClassFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		for _, cl := range m.Classes(c.RefDes) {
			out = append(out, facts.Row{Relation: RelComponentClass, Subject: c.RefDes, Value: string(cl), Cites: cite(irCite(c.Prov))})
		}
	}
	return out
}

// componentDNPFacts emits component.dnp(ref) for each component the design marks do-not-populate
// (agni issue 961). The part is still in the netlist, so its class, pins and nets are all still
// facts. A query negates component.dnp to stop crediting the part with a role on the assembled
// board. The Go rules ask Model.IsFitted for the same purpose.
func componentDNPFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		if !m.IsFitted(c.RefDes) {
			out = append(out, facts.Row{Relation: RelComponentDNP, Subject: c.RefDes, Cites: cite(irCite(c.Prov))})
		}
	}
	return out
}

// esdRatedFacts emits component.esd_rated(ref) for each component whose joined spec has an ESD
// rating at or above the credit floor (check.EsdRatingLimits). It cites the datasheet ESD rows, not
// the component's IR site. Empty without --params.
func esdRatedFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		// A part judged against several makers' entries is rated only when every one rates it, as a
		// check passes it only when every one passes (agni issue 2503).
		specs := check.PartSpecs(m, c.RefDes)
		var cites []string
		rated := len(specs) > 0
		for _, spec := range specs {
			limits := check.EsdRatingLimits(spec)
			if len(limits) == 0 {
				rated = false
				break
			}
			// EVERY qualifying rating, not limits[0], since IEC 61000-4-2 air and contact discharge
			// are printed separately (agni issue 546).
			for _, l := range limits {
				if s := check.Citation(spec, l); s != "" {
					cites = append(cites, s)
				}
			}
		}
		if rated {
			out = append(out, facts.Row{Relation: RelEsdRated, Subject: c.RefDes, Cites: cites})
		}
	}
	return out
}

// componentDeviceClassFacts emits component.device_class(ref, class) for each component whose
// joined spec declares a device_class (WS10-013), citing the spec's source document. Empty without
// --params.
//
// The value goes through classify.NormalizeDeviceClass (WS3-044), the same fold
// classify.StampClassesFromSpecs applies, so this relation and component.class agree on the key.
func componentDeviceClassFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		// The class the part's candidate entries agree on, as the read's class stamp takes it (agni
		// issue 2503). The citation is the first entry that states it.
		specs := check.PartSpecs(m, c.RefDes)
		class := param.AgreedClass(specs)
		if class == "" {
			continue
		}
		var from *parampb.PartSpec
		for _, s := range specs {
			if s.GetDeviceClass() != "" {
				from = s
				break
			}
		}
		cl := string(classify.NormalizeDeviceClass(class))
		out = append(out, facts.Row{Relation: RelComponentDeviceClass, Subject: c.RefDes, Value: cl, Cites: cite(specDocCite(from))})
	}
	return out
}

// specDocCite cites the first source document's title for a PartSpec-level fact with no
// per-parameter provenance. A missing title renders "unknown source", as check.Citation does.
func specDocCite(spec *parampb.PartSpec) string {
	doc := "unknown source"
	if docs := spec.GetDocs(); len(docs) > 0 && docs[0].GetTitle() != "" {
		doc = docs[0].GetTitle()
	}
	return fmt.Sprintf("datasheet %q", doc)
}

// netGroundFacts emits net.ground(net) for each ground net (Model.IsGroundNet). net.rail covers both
// power and ground, so a supply rail is `net.rail(?r), not net.ground(?r)`.
func netGroundFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if m.IsGroundNet(n) {
			out = append(out, facts.Row{Relation: RelNetGround, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netNoConnectFacts emits net.no_connect(net) for each net check.DeliberatelyOpen holds for, one pin
// the design marks unconnected on purpose (agni issue 1953). A datalog rule then skips it as the Go
// rules do (agni issue 1244).
func netNoConnectFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.DeliberatelyOpen(m, n) {
			out = append(out, facts.Row{Relation: RelNetNoConnect, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netExternalFacts emits net.external(net) for each net the read flagged as possibly extending onto
// an unread sheet (netgraph.AttrExternal), so a datalog rule can skip it as the Go rules do.
func netExternalFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if n.GetAttributes()[netgraph.AttrExternal] == "true" {
			out = append(out, facts.Row{Relation: RelNetExternal, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// busFacts emits bus(label, kind) for each reader-detected unmodeled bus (WS1-034 Phase 1). label
// is empty for an anonymous bus wire.
func busFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, b := range m.UnmodeledBuses() {
		out = append(out, facts.Row{Relation: RelBus, Subject: b.GetLabel(), Value: b.GetKind(), Cites: cite(irCite(b.GetProv()))})
	}
	return out
}

// unresolvedSymbolFacts emits reader.unresolved_symbol(ref_des, symref) once per PLACEMENT that lost its
// pins (WS1-052), keyed by ref_des so it joins the netlist relations.
func unresolvedSymbolFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, u := range m.UnresolvedSymbols() {
		for _, ref := range u.GetRefDes() {
			out = append(out, facts.Row{Relation: RelUnresolvedSymbol, Subject: ref, Value: u.GetSymref(), Cites: cite(irCite(u.GetProv()))})
		}
	}
	return out
}

// refDesCollisionFacts emits reader.ref_des_collision(ref) for each designator used by more than
// one part (WS3-081). EVERY colliding instance is cited, since the finding is where the duplicates
// are (agni issue 546).
func refDesCollisionFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.RefDesCollisions() {
		cites := make([]string, 0, len(c.Instances))
		for _, inst := range c.Instances {
			if s := irCite(inst); s != "" {
				cites = append(cites, s)
			}
		}
		out = append(out, facts.Row{Relation: RelRefDesCollision, Subject: c.GetRefDes(), Cites: cites})
	}
	return out
}

// BomLineID names a BOM line for the bom.* relations and the bom-* rules' messages: its file and
// line, such as `bom.csv:4`, or `bom line 3` when the reader recorded no line, as IPC-2581's does.
func BomLineID(l *ir.BomLine, i int) string {
	if p := l.GetProv(); p.GetSourceFile() != "" && p.GetSpan().GetLine() > 0 {
		return fmt.Sprintf("%s:%d", p.GetSourceFile(), p.GetSpan().GetLine())
	}
	return fmt.Sprintf("bom line %d", i+1)
}

// bomFacts emits the BOM tier (agni issue 373): bom.line(line, ref_des) once per designator a line
// orders, bom.mpn(line, mpn) for a line with a part number, and bom.quantity(line, quantity) for a
// line that states one. A quantity of 0 means the BOM states none, so it emits no row.
func bomFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for i, l := range m.BomLines() {
		id := BomLineID(l, i)
		cite := cite(irCite(l.GetProv()))
		for _, ref := range l.GetRefDes() {
			out = append(out, facts.Row{Relation: RelBomLine, Subject: id, Value: ref, Cites: cite})
		}
		if l.GetMpn() != "" {
			out = append(out, facts.Row{Relation: RelBomMPN, Subject: id, Value: l.GetMpn(), Cites: cite})
		}
		if l.GetQuantity() > 0 {
			out = append(out, facts.Row{Relation: RelBomQuantity, Subject: id, Value: fmt.Sprint(l.GetQuantity()), Cites: cite})
		}
	}
	return out
}

// readerSuppliesFacts emits reader.supplies(capability) once per name the reader declared in
// InputDiagnostics.supplied (agni issue 1964).
func readerSuppliesFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Supplied() {
		out = append(out, facts.Row{Relation: RelReaderSupplies, Subject: c, Cites: cite("design")})
	}
	return out
}

// pinNetConflictFacts emits reader.pin_net_conflict(ref, pin, net) once PER net when the read put
// one pin on more than one net (WS3-081).
func pinNetConflictFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, pc := range m.PinNetConflicts() {
		for _, net := range pc.Nets {
			out = append(out, facts.Row{Relation: RelPinNetConflict, Subject: pc.RefDes, Object: pc.Pin, Value: net, Cites: cite(irCite(pc.Prov))})
		}
	}
	return out
}

// netBusLikeFacts emits net.bus_like(net) for each net check.IsBusLike accepts. The series-reach
// walk stops at those nets (WS3-080).
func netBusLikeFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.IsBusLike(m, n) {
			out = append(out, facts.Row{Relation: RelNetBusLike, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// componentValueFacts emits component.value(ref, value) for each part whose value ingestion read as
// a number, in its unit's SI base, so a 22uF capacitor's value is 2.2e-05 F (agni issue 1713). It
// reads the same ir.Quantity check.ComponentValue does. A bare number with no unit is left out,
// since nothing says what it measures.
func componentValueFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		q := c.GetValue()
		if q == nil || q.Value == nil || q.GetUnit() == "" {
			continue
		}
		v, unit := q.GetValue(), q.GetUnit()
		vv := v
		out = append(out, facts.Row{Relation: RelComponentValue, Subject: c.RefDes, Value: fmt.Sprintf("%g%s", v, unit), Num: &vv, BaseUnit: unit, Cites: cite(irCite(c.Prov))})
	}
	return out
}

// exposedConnectorFacts emits component.exposed_connector(ref) for each part Model.ExposedConnector
// accepts, a connector the design intent does not declare internal. A discharge enters the board
// through one, so the ESD shapes read it.
func exposedConnectorFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.Components() {
		if m.ExposedConnector(c.RefDes) {
			out = append(out, facts.Row{Relation: RelExposedConnector, Subject: c.RefDes, Cites: cite(irCite(c.Prov))})
		}
	}
	return out
}

// netSupplyRailFacts emits net.supply_rail(net) for each net Model.IsRailNet accepts. net.rail is
// wider, since it also holds grounds, global nets and power-driven nets, and it keeps a regulator's
// feedback tap. A shape asking whether a resistor pulls a net up to a supply reads this one.
func netSupplyRailFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if m.IsRailNet(n) {
			out = append(out, facts.Row{Relation: RelNetSupplyRail, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// externalSignalNetFacts emits net.connector_signal(net) for each net check.ExternalSignalNet
// accepts. The ESD rules share that scope. It is empty on a design with no connectors.
func externalSignalNetFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.ExternalSignalNet(m, n) {
			out = append(out, facts.Row{Relation: RelExternalSignalNet, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netBiasFacts emits net.bias(net, "high"|"low") for each net a bias resistor holds at a rail. A net
// with no bias yields no row, so `not net.bias(?n,?_)` reads as "unbiased".
func netBiasFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		up, down := check.NetBias(m, n)
		level := ""
		switch {
		case up:
			level = "high"
		case down:
			level = "low"
		default:
			continue
		}
		out = append(out, facts.Row{Relation: RelNetBias, Subject: n.Name, Value: level, Cites: cite(irCite(n.Prov))})
	}
	return out
}

// netACCoupledFacts emits net.ac_coupled(net) for each net a SERIES capacitor carries. A decoupling
// cap (far side on ground or a rail) does not count.
func netACCoupledFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		if check.ACCoupled(m, n) {
			out = append(out, facts.Row{Relation: RelNetACCoupled, Subject: n.Name, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netNetClassFacts emits net.netclass(net, class), the tool's class string verbatim, ONE ROW PER
// (net, class) PAIR (WS1-050). A net in the implicit default class yields no row. Empty for every
// source but a KiCad project; see hasNetClassFacts.
func netNetClassFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, n := range m.Nets() {
		for _, c := range n.NetClasses {
			out = append(out, facts.Row{Relation: RelNetNetClass, Subject: n.Name, Value: c, Cites: cite(irCite(n.Prov))})
		}
	}
	return out
}

// netGroupFacts emits net.group(group, kind, net), one row per member net of each differential pair
// and match group the design declares (Model.NetGroups, agni issue 1360). kind is diff_pair or
// match_group. Empty for a format that declares no groups, which is every one but Allegro today.
func netGroupFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, g := range m.NetGroups() {
		var kind string
		switch g.GetKind() {
		case ir.NetGroupKind_NET_GROUP_KIND_DIFF_PAIR:
			kind = "diff_pair"
		case ir.NetGroupKind_NET_GROUP_KIND_MATCH_GROUP:
			kind = "match_group"
		default:
			continue
		}
		for _, n := range g.GetNets() {
			out = append(out, facts.Row{Relation: RelNetGroup, Subject: g.GetName(), Object: kind, Value: n, Cites: cite(irCite(g.GetProv()))})
		}
	}
	return out
}

// hasNetClassFacts emits one design.has_netclass row when the design assigns net classes at all, the
// queryable twin of check.CapNetClass. Without it "no net is in class HV" and "no classes" read the
// same.
func hasNetClassFacts(m check.Model) []facts.Row {
	if m.HasNetClasses() {
		return []facts.Row{{Relation: RelHasNetClass, Subject: "true", Cites: cite("design")}}
	}
	return nil
}

// drawingFacts projects the drawing tier (agni issue 2591). It asks the model's check.Drawing which
// sheets draw each component, net and part-type pin, so its rows are what a finding's sheet badges
// say. A pin answers its own unit's sheets. A net answers every sheet that draws it, a power symbol
// included, and two nets sharing a name answer their sheets together. It is empty without a drawing.
func drawingFacts(m check.Model) []facts.Row {
	d := check.DrawingOf(m)
	if d == nil {
		return nil
	}
	var out []facts.Row
	seen := map[[4]string]bool{}
	add := func(rel, subject, object, value string) {
		k := [4]string{rel, subject, object, value}
		if seen[k] {
			return
		}
		seen[k] = true
		out = append(out, facts.Row{Relation: rel, Subject: subject, Object: object, Value: value, Cites: cite("sheet " + value)})
	}
	for _, c := range m.Components() {
		for _, s := range d.SheetsOf(check.ComponentEntity(c.GetRefDes())) {
			add(RelComponentSheet, c.GetRefDes(), "", s)
		}
	}
	for _, n := range m.Nets() {
		for _, s := range d.SheetsOf(check.NetEntity(n)) {
			add(RelNetSheet, n.GetName(), "", s)
		}
	}
	for _, p := range m.Pins() {
		ref := p.Component.GetRefDes()
		for _, s := range d.SheetsOf(check.PinEntity(ref, p.Designator)) {
			add(RelPinSheet, ref, p.Designator, s)
		}
	}
	return out
}

// boardFacts projects the board tier (WS1-006). Per net it emits the MINIMUM track width and via
// drill, in metres with mm text, and the layers its copper occupies. It is empty without a board
// tier. The cite names the board net, since a derived BoardNet has no file span. A board it cannot
// read fails the projection, so a query tells no copper from copper it could not read (agni 2302).
func boardFacts(ctx context.Context, m check.Model) ([]facts.Row, error) {
	b := m.Board()
	bns, err := b.Nets(ctx)
	if err != nil {
		return nil, err
	}
	zones, err := b.Zones(ctx)
	if err != nil {
		return nil, err
	}
	var out []facts.Row
	for _, bn := range bns {
		cites := cite("board net " + bn.Net)
		if w, ok := minSegmentWidthNm(bn.Segments); ok {
			mm := nmToMM(w)
			out = append(out, facts.Row{Relation: RelBoardTrackWidth, Subject: bn.Net, Value: mmStr(mm), Num: metres(mm), BaseUnit: unitMetre, Cites: cites})
		}
		if d, ok := minViaDrillNm(bn.Vias); ok {
			mm := nmToMM(d)
			out = append(out, facts.Row{Relation: RelBoardViaDrill, Subject: bn.Net, Value: mmStr(mm), Num: metres(mm), BaseUnit: unitMetre, Cites: cites})
		}
		if total, _ := check.RoutedLength(bn); total > 0 {
			mm := total / 1e6
			out = append(out, facts.Row{Relation: RelBoardLength, Subject: bn.Net, Value: mmStr(math.Round(mm*1000) / 1000), Num: metres(mm), BaseUnit: unitMetre, Cites: cites})
		}
		if len(bn.Vias) > 0 {
			n := float64(len(bn.Vias))
			out = append(out, facts.Row{Relation: RelBoardViaCount, Subject: bn.Net, Value: strconv.Itoa(len(bn.Vias)), Num: &n, Cites: cites})
		}
		for _, layer := range netLayers(bn.Segments) {
			out = append(out, facts.Row{Relation: RelBoardLayer, Subject: bn.Net, Object: layer, Cites: cites})
		}
		for _, c := range netCopper(bn) {
			out = append(out, facts.Row{Relation: RelBoardCopper, Subject: bn.Net, Object: c[0], Value: c[1], Cites: cites})
		}
	}
	seen := map[[2]string]bool{}
	for _, z := range zones {
		k := [2]string{z.Net, z.Layer}
		if z.Layer == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, facts.Row{Relation: RelBoardZone, Subject: z.Net, Object: z.Layer, Cites: cite("board zone " + z.Net + " on " + z.Layer)})
	}
	return out, nil
}

// mountLayerFacts projects board.mount_layer, the copper layer each placed part sits on (agni issue
// 2591). It is the layer LocateSubjects answers for a part on the board, which reads the same
// placement layer. A placement that names no layer gets no row. A through-hole part's pads span
// every copper layer, so its mount layer is the one fact that says its side.
func mountLayerFacts(ctx context.Context, m check.Model) ([]facts.Row, error) {
	placed, err := m.Board().Placements(ctx)
	if err != nil {
		return nil, err
	}
	var out []facts.Row
	seen := map[string]bool{}
	for _, pl := range placed {
		ref, layer := pl.GetRefDes(), pl.GetLayer()
		if ref == "" || layer == "" || seen[ref] {
			continue
		}
		seen[ref] = true
		out = append(out, facts.Row{Relation: RelBoardMountLayer, Subject: ref, Object: layer, Cites: cite("board placement " + ref)})
	}
	return out, nil
}

// padLayerFacts projects board.part_layer and board.pin_layer from check.BoardPadLayers, the copper
// layers each placed pad touches (agni issue 2598). A part gets one row per layer any of its pads
// touches, and a pin one row per layer its pad touches, each once. A pad with no number is no pin,
// such as a mounting hole, and counts for its part alone.
func padLayerFacts(ctx context.Context, m check.Model) ([]facts.Row, error) {
	pads, err := check.BoardPadLayers(ctx, m.Board())
	if err != nil {
		return nil, err
	}
	var out []facts.Row
	seen := map[[3]string]bool{}
	for _, p := range pads {
		if p.Ref == "" {
			continue
		}
		for _, layer := range p.Layers {
			if k := [3]string{p.Ref, "", layer}; !seen[k] {
				seen[k] = true
				out = append(out, facts.Row{Relation: RelBoardPartLayer, Subject: p.Ref, Object: layer, Cites: cite("board placement " + p.Ref)})
			}
			if p.Pad == "" {
				continue
			}
			if k := [3]string{p.Ref, p.Pad, layer}; !seen[k] {
				seen[k] = true
				out = append(out, facts.Row{Relation: RelBoardPinLayer, Subject: p.Ref, Object: p.Pad, Value: layer, Cites: cite("board pad " + p.Ref + "." + p.Pad)})
			}
		}
	}
	return out, nil
}

// netCopper lists the (layer, kind) pairs a net's copper occupies, once each, in a stable order:
// track and pour by the layer they lie on, and a via on the two layers it joins (agni 1410).
func netCopper(bn check.BoardNet) [][2]string {
	seen := map[[2]string]bool{}
	var out [][2]string
	add := func(layer, kind string) {
		k := [2]string{layer, kind}
		if layer != "" && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for _, s := range bn.Segments {
		add(s.Layer, "track")
	}
	for _, v := range bn.Vias {
		add(v.LayerFrom, "via")
		add(v.LayerTo, "via")
	}
	for _, s := range bn.Shapes {
		add(s.Layer, "pour")
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] != out[j][0] {
			return out[i][0] < out[j][0]
		}
		return out[i][1] < out[j][1]
	})
	return out
}

func minSegmentWidthNm(segs []check.BoardSeg) (int64, bool) {
	found := false
	var min int64
	for _, s := range segs {
		if !found || s.Width < min {
			min, found = s.Width, true
		}
	}
	return min, found
}

func minViaDrillNm(vias []check.BoardVia) (int64, bool) {
	found := false
	var min int64
	for _, v := range vias {
		if !found || v.Drill < min {
			min, found = v.Drill, true
		}
	}
	return min, found
}

func netLayers(segs []check.BoardSeg) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range segs {
		if s.Layer != "" && !seen[s.Layer] {
			seen[s.Layer] = true
			out = append(out, s.Layer)
		}
	}
	sort.Strings(out)
	return out
}

// netClassDefParams is the ir.Constraint param key for each declared scalar, paired with the
// relation that projects it.
var netClassDefParams = []struct {
	param string
	rel   string
}{
	{"clearance", RelNetClassClearance},
	{"track_width", RelNetClassTrackWidth},
	{"via_diameter", RelNetClassViaDiameter},
	{"via_drill", RelNetClassViaDrill},
}

// netClassDefFacts emits the RAW per-class declarations, one row per (class, quantity) the project
// stated. An unstated field yields no row, since it cascades to a lower-priority class rather than
// being zero.
func netClassDefFacts(m check.Model) []facts.Row {
	var out []facts.Row
	for _, c := range m.NetClassDefs() {
		for _, p := range netClassDefParams {
			mm, ok := parseMM(c.GetParams()[p.param])
			if !ok {
				continue
			}
			out = append(out, facts.Row{Relation: p.rel, Subject: c.GetName(), Value: mmStr(mm), Num: metres(mm), BaseUnit: unitMetre, Cites: cite("net_settings")})
		}
	}
	return out
}

// hasNetClassDefsFacts is the design-level marker for class DEFINITIONS, independent of
// design.has_netclass because a project can assign nets to classes it never defines. A
// declared-vs-actual rule gates on it so "no definitions" does not read as clean.
func hasNetClassDefsFacts(m check.Model) []facts.Row {
	if len(m.NetClassDefs()) == 0 {
		return nil
	}
	return []facts.Row{{Relation: RelHasNetClassDefs, Subject: "true", Cites: cite("design")}}
}

// netDeclaredFacts emits each net's EFFECTIVE declared value per quantity, resolved through
// check.NetClassCascade.
//
// KiCad composes the effective netclass PER FIELD, not per class. Classes sort by priority (Default
// last) and each field comes from the first class stating it. There is no single winning class. A
// quantity no class states yields no row.
func netDeclaredFacts(m check.Model) []facts.Row {
	defs := m.NetClassDefs()
	if len(defs) == 0 {
		return nil
	}
	cascade := check.NewNetClassCascade(defs)
	var out []facts.Row
	for _, n := range m.Nets() {
		for _, q := range []struct {
			param string
			rel   string
		}{
			{"track_width", RelNetDeclaredTrackWidth},
			{"via_drill", RelNetDeclaredViaDrill},
		} {
			v, cls, ok := cascade.Declared(n.GetNetClasses(), q.param)
			if !ok {
				continue
			}
			out = append(out, facts.Row{
				Relation: q.rel, Subject: n.GetName(), Value: mmStr(v), Num: metres(v), BaseUnit: unitMetre,
				Cites: cite("net_settings:" + cls),
			})
		}
	}
	return out
}

// parseMM reads a declared millimetre scalar. Absent and unparseable both read as "not stated", so
// an unreadable value never becomes a limit.
func parseMM(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// nmToMM converts a board dimension from nanometres to millimetres. The board relations print
// millimetres in their text and publish metres as the number.
func nmToMM(nm int64) float64 { return float64(nm) / 1e6 }

func mmStr(mm float64) string { return fmt.Sprintf("%gmm", mm) }

// cite wraps one rendered citation as a facts.Row Cites slice. A fact with SEVERAL sources builds
// the slice itself (refDesCollisionFacts, esdRatedFacts). An empty string yields no citation, so a
// failed resolution "cites nothing". TestEveryFactCitesSomething catches that.
func cite(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// irCite renders an IR provenance as a one-line citation, the source file narrowed by the reader's
// native id when present. A nil provenance renders "".
func irCite(p *ir.Provenance) string {
	if p == nil {
		return ""
	}
	src := p.SourceFile
	if src == "" {
		src = "(unknown source)"
	}
	if p.NativeId != "" {
		src += ":" + p.NativeId
	}
	return src
}

// rangeText renders a parameter's range as min..max / <=max / >=min / =typ.
func rangeText(v *parampb.RangeValue) string {
	if v == nil {
		return ""
	}
	switch {
	case v.Min != nil && v.Max != nil:
		return fmt.Sprintf("%g..%g", *v.Min, *v.Max)
	case v.Max != nil:
		return fmt.Sprintf("<=%g", *v.Max)
	case v.Min != nil:
		return fmt.Sprintf(">=%g", *v.Min)
	case v.Typ != nil:
		return fmt.Sprintf("=%g", *v.Typ)
	}
	return ""
}

// conditionsText renders a parameter's test conditions, preferring the source's own raw text
// and falling back to "symbol op value unit" when raw is absent.
func conditionsText(cs []*parampb.Condition) string {
	if len(cs) == 0 {
		return ""
	}
	var parts []string
	for _, c := range cs {
		switch {
		case c.Raw != "":
			parts = append(parts, c.Raw)
		case c.Eq != nil:
			parts = append(parts, fmt.Sprintf("%s=%g%s", c.Symbol, *c.Eq, c.Unit))
		case c.Min != nil && c.Max != nil:
			parts = append(parts, fmt.Sprintf("%s=%g..%g%s", c.Symbol, *c.Min, *c.Max, c.Unit))
		default:
			parts = append(parts, c.Symbol)
		}
	}
	return strings.Join(parts, "; ")
}
