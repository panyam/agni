// Package relations is the standard EDB relation catalog. Its built-in projectors turn a
// check.Model, and a seeded datasheet library, into the query engine's netlist, board and datasheet
// facts. They register through the public facts registration (facts.RegisterBuiltinFacts, issue
// 10). An extension registers the same way, and so do the built-in rules from stdlib/rules/builtin.
// The core engine owns no relations, so a binary that omits the blank import runs the query engine
// with only extension relations.
package relations

import (
	"sort"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/facts"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// propertySources are the values a property relation's source column takes.
var propertySources = []string{"name", "declared", "datasheet"}

// init installs the built-in relations by import side effect, the way an overlay calls
// facts.RegisterRelation. It runs before an importing package's own var initializers, so the
// relations are registered before anything builds a Base.
func init() {
	facts.RegisterBuiltinFacts(facts.BuiltinFacts{
		Schema:    builtinSchema,
		Catalog:   builtinCatalog,
		Model:     Facts,
		ModelTier: ModelTier,
		SpecLib:   SpecLibFacts,
		Doc:       RelationDoc,
	})
}

// builtinSchema is each built-in relation's positional argument layout over facts.Row, so a flat tuple
// is queried as reln(arg0, arg1, ...). It lives here to keep the relation shapes beside the
// projectors that fill them. The evaluator computes some relations rather than looking them up,
// such as reaches, and those are NOT here.
var builtinSchema = map[string][]facts.Field{
	RelNetMaxVoltage:     {facts.FieldSubject, facts.FieldNum},                                                                   // net.max_voltage(net, volts)
	RelNetNominalVoltage: {facts.FieldSubject, facts.FieldNum},                                                                   // net.nominal_voltage(net, volts)
	RelNetSignalLevel:    {facts.FieldSubject, facts.FieldNum},                                                                   // net.signal_level(net, volts)
	RelComponentMPN:      {facts.FieldSubject, facts.FieldValue},                                                                 // component.mpn(ref, mpn)
	RelComponentCellMPN:  {facts.FieldSubject, facts.FieldValue},                                                                 // component.cell_mpn(ref, mpn)
	RelParam:             {facts.FieldSubject, facts.FieldObject, facts.FieldNum},                                                // param.max(mpn, symbol, max)
	RelParamRange:        {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldMin, facts.FieldNum},              // param.range(mpn, symbol, kind, min, max)
	RelParamTyp:          {facts.FieldSubject, facts.FieldObject, facts.FieldNum},                                                // param.typ(mpn, symbol, typ)
	RelParamProv:         {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldQualifier, facts.FieldConditions}, // param.prov(mpn, symbol, doc, page, section). page is a STRING slot, see RelParamProv
	RelParamUnit:         {facts.FieldSubject, facts.FieldObject, facts.FieldValue},                                              // param.unit(mpn, symbol, unit)
	RelParamPin:          {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldQualifier},                        // param.pin(mpn, pin, name, function)
	// param.pin_range is the widest relation. mpn, pin and symbol fill Subject, Object and Value,
	// and then the limit kind has no field. FieldQualifier was added for it. Conditions is NOT
	// reused. Every param relation keeps its test conditions there as unbound metadata, and a
	// pin-rating rule needs that context on the rows it compares.
	RelParamPinRange: {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldQualifier, facts.FieldMin, facts.FieldNum}, // param.pin_range(mpn, pin, symbol, kind, min, max)
	// param.pin_relation uses pin_range's shape for a different fact. Object and Value are the two
	// PIN ids rather than a pin and a symbol. Min/Num bound the difference between them rather than
	// one terminal's own quantity.
	RelParamPinRelation: {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldQualifier, facts.FieldMin, facts.FieldNum}, // param.pin_relation(mpn, subject_pin, reference_pin, modality, min, max)
	RelPartAudience:     {facts.FieldSubject, facts.FieldObject},                                                                         // part.audience(mpn, who)
	RelComponentOnNet:   {facts.FieldSubject, facts.FieldObject},                                                                         // component.net(ref, net)
	RelComponentSheet:   {facts.FieldSubject, facts.FieldValue},                                                                          // component.sheet(ref, sheet)
	RelNetSheet:         {facts.FieldSubject, facts.FieldValue},                                                                          // net.sheet(net, sheet)
	RelPinSheet:         {facts.FieldSubject, facts.FieldObject, facts.FieldValue},                                                       // pin.sheet(ref, pin, sheet)
	// Pin tier (WS3-038), pin-granular relations queryable with no evaluator change.
	RelPin:               {facts.FieldSubject, facts.FieldObject},                   // component.pin(ref, pin)
	RelPinRole:           {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // pin.role(ref, pin, role)
	RelPinType:           {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // pin.type(ref, pin, etype)
	RelPinNet:            {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // pin.net(ref, pin, net)
	RelPinName:           {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // pin.name(ref, pin, name)
	RelNetPinCount:       {facts.FieldSubject, facts.FieldNum},                      // net.pin_count(net, count)
	RelComponentNetCount: {facts.FieldSubject, facts.FieldNum},                      // component.net_count(ref, count)
	RelHasNCChannel:      {facts.FieldSubject},                                      // design.has_nc_channel(present)
	RelTypesPowerOut:     {facts.FieldSubject},                                      // design.types_power_out(present)
	RelRail:              {facts.FieldSubject},                                      // net.rail(net)
	RelFeedback:          {facts.FieldSubject},
	RelSwitching:         {facts.FieldSubject},
	RelNetRole:           {facts.FieldSubject, facts.FieldValue},

	// The stamped properties (agni 2411). pin.property spends Object on the pin, so its key and source
	// take the spare string slots, as param.prov's do.
	RelNetProperty:       {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldQualifier, facts.FieldTag},                        // net.property(net, key, value, source, producer)
	RelNetOverridden:     {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldTag, facts.FieldQualifier},                        // net.overridden_property(net, key, value, producer, overridden_by)
	RelNetConflicting:    {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldTag, facts.FieldQualifier},                        // net.conflicting_property(net, key, value, producer, conflicts_with)
	RelNetReading:        {facts.FieldSubject, facts.FieldObject, facts.FieldQualifier, facts.FieldValue, facts.FieldNum, facts.FieldTag},        // net.reading(net, key, reading, value, num, producer)
	RelComponentProperty: {facts.FieldSubject, facts.FieldObject, facts.FieldValue, facts.FieldQualifier, facts.FieldTag},                        // component.property(ref, key, value, source, producer)
	RelPinProperty:       {facts.FieldSubject, facts.FieldObject, facts.FieldQualifier, facts.FieldValue, facts.FieldConditions, facts.FieldTag}, // pin.property(ref, pin, key, value, source, producer)

	RelNetAttr:       {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // net.attr(net, key, value)
	RelComponentAttr: {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // component.attr(ref, key, value)
	// Device-class and net-attribute relations (WS3-074). component.class emits one row per class
	// tag in the device_classes SET (WS3-071), so a family tag answers too.
	RelComponentClass:        {facts.FieldSubject, facts.FieldValue},                    // component.class(ref, class)
	RelNetGround:             {facts.FieldSubject},                                      // net.ground(net)
	RelNetExternal:           {facts.FieldSubject},                                      // net.external(net)
	RelNetNoConnect:          {facts.FieldSubject},                                      // net.no_connect(net), agni 1953
	RelNetNamedRail:          {facts.FieldSubject},                                      // net.named_rail(net), agni 1958
	RelHasNamedRails:         {facts.FieldSubject},                                      // design.has_named_rails(present), agni 1958
	RelEsdRated:              {facts.FieldSubject},                                      // component.esd_rated(ref), WS3-076, datasheet tier
	RelComponentDNP:          {facts.FieldSubject},                                      // component.dnp(ref), agni 961
	RelComponentDeviceClass:  {facts.FieldSubject, facts.FieldValue},                    // component.device_class(ref, class), WS10-013, datasheet tier
	RelBus:                   {facts.FieldSubject, facts.FieldValue},                    // bus(label, kind), reader-detected unmodeled bus (WS1-034)
	RelEntity:                {facts.FieldSubject, facts.FieldValue},                    // entity(name, kind), the enumeration relation, what a name search ranges over
	RelUnresolvedSymbol:      {facts.FieldSubject, facts.FieldValue},                    // reader.unresolved_symbol(ref_des, symref), a placement that lost its pins (WS1-052)
	RelRefDesCollision:       {facts.FieldSubject},                                      // reader.ref_des_collision(ref_des), WS3-081
	RelBomLine:               {facts.FieldSubject, facts.FieldValue},                    // bom.line(line, ref_des), agni 373
	RelBomMPN:                {facts.FieldSubject, facts.FieldValue},                    // bom.mpn(line, mpn), agni 373
	RelBomQuantity:           {facts.FieldSubject, facts.FieldValue},                    // bom.quantity(line, quantity), agni 373
	RelPinNetConflict:        {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // reader.pin_net_conflict(ref_des, pin, net), WS3-081
	RelReaderSupplies:        {facts.FieldSubject},                                      // reader.supplies(capability), agni 1964
	RelNetBusLike:            {facts.FieldSubject},                                      // net.bus_like(net), WS3-080
	RelExternalSignalNet:     {facts.FieldSubject},                                      // net.connector_signal(net), WS3-061
	RelExposedConnector:      {facts.FieldSubject},                                      // component.exposed_connector(ref_des), agni 1956
	RelNetSupplyRail:         {facts.FieldSubject},                                      // net.supply_rail(net), agni 1956
	RelComponentValue:        {facts.FieldSubject, facts.FieldNum},                      // component.value(ref_des, value), agni 1713
	RelNetBias:               {facts.FieldSubject, facts.FieldValue},                    // net.bias(net, level), WS3-088
	RelNetACCoupled:          {facts.FieldSubject},                                      // net.ac_coupled(net), WS3-088
	RelNetNetClass:           {facts.FieldSubject, facts.FieldValue},                    // net.netclass(net, class), WS3-105
	RelNetGroup:              {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // net.group(group, kind, net), agni 1360
	RelHasNetClass:           {facts.FieldSubject},                                      // design.has_netclass(present), WS3-105
	RelNetClassClearance:     {facts.FieldSubject, facts.FieldNum},                      // netclass.clearance(class, mm), WS3-111
	RelNetClassTrackWidth:    {facts.FieldSubject, facts.FieldNum},                      // netclass.track_width(class, mm), WS3-111
	RelNetClassViaDiameter:   {facts.FieldSubject, facts.FieldNum},                      // netclass.via_diameter(class, mm), WS3-111
	RelNetClassViaDrill:      {facts.FieldSubject, facts.FieldNum},                      // netclass.via_drill(class, mm), WS3-111
	RelHasNetClassDefs:       {facts.FieldSubject},                                      // design.has_netclass_defs(present), WS3-111
	RelNetDeclaredTrackWidth: {facts.FieldSubject, facts.FieldNum},                      // net.declared_track_width(net, mm), WS3-111
	RelNetDeclaredViaDrill:   {facts.FieldSubject, facts.FieldNum},                      // net.declared_via_drill(net, mm), WS3-111
	// Board tier, queryable with no evaluator change (tier-generality).
	RelBoardTrackWidth: {facts.FieldSubject, facts.FieldNum},                      // board.track_width(net, mm)
	RelBoardViaDrill:   {facts.FieldSubject, facts.FieldNum},                      // board.via_drill(net, mm)
	RelBoardLength:     {facts.FieldSubject, facts.FieldNum},                      // board.length(net, mm)
	RelBoardViaCount:   {facts.FieldSubject, facts.FieldNum},                      // board.via_count(net, n)
	RelBoardLayer:      {facts.FieldSubject, facts.FieldObject},                   // board.layer(net, layer)
	RelBoardCopper:     {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // board.copper(net, layer, kind)
	RelBoardZone:       {facts.FieldSubject, facts.FieldObject},                   // board.zone(net, layer)
	RelBoardMountLayer: {facts.FieldSubject, facts.FieldObject},                   // board.mount_layer(ref, layer)
	RelBoardPartLayer:  {facts.FieldSubject, facts.FieldObject},                   // board.part_layer(ref, layer)
	RelBoardPinLayer:   {facts.FieldSubject, facts.FieldObject, facts.FieldValue}, // board.pin_layer(ref, pin, layer)
}

// builtinCatalog is the human-facing metadata for the built-in relations: the picker's name, arg
// labels, one-line summary and kind. TestCatalogMatchesSchema fails on a schema relation with no
// catalog entry or a mismatched arity. The computed predicates register elsewhere, net.reaches and
// net.route in walk.go and the str.* string tests with the vocabulary itself.
var builtinCatalog = []facts.RelationInfo{
	{Name: "component.mpn", Args: []string{"ref_des", "mpn"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the design-side part identity (manufacturer part number)", Kind: facts.KindNetlist},
	{Name: "component.cell_mpn", Args: []string{"ref_des", "mpn"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the part number the component's library cell states for itself", Kind: facts.KindNetlist},
	{Name: "component.sheet", Args: []string{"ref_des", "sheet"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a schematic sheet draws one of the part's units", Kind: facts.KindDrawing},
	{Name: "net.sheet", Args: []string{"net", "sheet"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a schematic sheet draws the net, by a wire, a label or a power symbol", Kind: facts.KindDrawing},
	{Name: "pin.sheet", Args: []string{"ref_des", "pin", "sheet"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}}, Summary: "a schematic sheet draws the unit the pin belongs to", Kind: facts.KindDrawing},
	{Name: "component.net", Args: []string{"ref_des", "net"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "net": {Entity: check.KindNet}}, Summary: "a component sits on a net", Kind: facts.KindNetlist},
	{Name: "entity", Args: []string{"name", "kind"}, ArgKinds: map[string]facts.ArgKind{"name": {KindArg: "kind"}, "kind": {ValidOptions: []string{check.KindComponent, check.KindNet, check.KindBus}}}, Summary: "a thing exists in the design under this name, with kind one of component/net/bus. The relation to start a name search from, since every other one ranges over an association and so misses whatever it does not reach (a part with no connections, a net with nothing on it)", Kind: facts.KindNetlist},
	{Name: "net.max_voltage", Args: []string{"net", "volts"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "volts": {Unit: unitVolt}}, Summary: "a net's declared rail voltage", Kind: facts.KindNetlist},
	{Name: "net.nominal_voltage", Args: []string{"net", "volts"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "volts": {Unit: unitVolt}}, Summary: "a RAIL's nominal voltage derived from its net name (3V3 -> 3.3). Rails only; a non-rail net's name-derived level is net.signal_level, and a regulator internal (_FB, _SW, _BOOT) is on neither because the number in its name is another net's voltage", Kind: facts.KindNetlist},
	{Name: "net.signal_level", Args: []string{"net", "volts"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "volts": {Unit: unitVolt}}, Summary: "the signalling level a NON-RAIL net's name declares, the other half of net.nominal_voltage. A house convention that encodes a level into a signal net's name lands here rather than being read as a rail nominal; a regulator internal is on neither relation", Kind: facts.KindNetlist},
	{Name: "board.layer", Args: []string{"net", "layer"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a net appears on a board copper layer", Kind: facts.KindBoard},
	{Name: "board.copper", Args: []string{"net", "layer", "kind"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "kind": {ValidOptions: []string{"track", "via", "pour"}}}, Summary: "a net has copper of a kind (track, via or pour) on a board layer, as etched", Kind: facts.KindBoard},
	{Name: "board.mount_layer", Args: []string{"ref_des", "layer"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the copper layer a part's body is mounted on, which names its side in board.layer's layer names", Kind: facts.KindBoard},
	{Name: "board.part_layer", Args: []string{"ref_des", "layer"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a copper layer one of the part's pads touches; a through-hole pad touches every copper layer", Kind: facts.KindBoard},
	{Name: "board.pin_layer", Args: []string{"ref_des", "pin", "layer"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}}, Summary: "a copper layer the pin's pad touches; a through-hole pad touches every copper layer", Kind: facts.KindBoard},
	{Name: "board.zone", Args: []string{"net", "layer"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the designer drew a zone to be filled with a net on a board layer; intent, not copper", Kind: facts.KindBoard},
	{Name: "board.track_width", Args: []string{"net", "mm"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "mm": {Unit: unitMetre}}, Summary: "a copper track's width on a net (metres, shown in mm)", Kind: facts.KindBoard},
	{Name: "board.via_drill", Args: []string{"net", "mm"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "mm": {Unit: unitMetre}}, Summary: "a via's drill diameter on a net (metres, shown in mm)", Kind: facts.KindBoard},
	{Name: "board.length", Args: []string{"net", "mm"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "mm": {Unit: unitMetre}}, Summary: "a net's routed copper length along its tracks (metres, shown in mm)", Kind: facts.KindBoard},
	{Name: "board.via_count", Args: []string{"net", "n"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "how many vias a net's copper uses", Kind: facts.KindBoard},
	{Name: "component.pin", Args: []string{"ref_des", "pin"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}}, Summary: "a part-type pin of a placed component", Kind: facts.KindNetlist},
	{Name: "pin.role", Args: []string{"ref_des", "pin", "role"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}}, Summary: "a pin's derived role (power/ground/anode/cathode)", Kind: facts.KindNetlist},
	{Name: "pin.type", Args: []string{"ref_des", "pin", "etype"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}, "etype": {ValidOptions: pinTypeValues()}}, Summary: "a pin's electrical type (power_in, input, output, ...)", Kind: facts.KindNetlist},
	{Name: "pin.name", Args: []string{"ref_des", "pin", "name"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}}, Summary: "the part type's functional name for a pin (\"SDA\", \"PTC11\"), the spelling a datasheet and a firmware header use, against the package designator every other pin relation is keyed on; absent when the part type declares none", Kind: facts.KindNetlist},
	{Name: "pin.net", Args: []string{"ref_des", "pin", "net"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}, "net": {Entity: check.KindNet}}, Summary: "the net a pin is on (absent if unconnected)", Kind: facts.KindNetlist},
	{Name: "net.pin_count", Args: []string{"net", "count"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the number of connections on a net", Kind: facts.KindNetlist},
	{Name: "component.net_count", Args: []string{"ref_des", "count"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the number of distinct nets a component touches (0 for a part wired to nothing)", Kind: facts.KindNetlist},
	{Name: "design.has_nc_channel", Args: []string{"present"}, Summary: "one row when the design can express intentional no-connect", Kind: facts.KindNetlist},
	{Name: "design.types_power_out", Args: []string{"present"}, Summary: "one row when the source format classifies power-output pins (EDIF/IPC do not, so a driver-absence check is unsound there)", Kind: facts.KindNetlist},
	{Name: "net.rail", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the net is a power or ground rail", Kind: facts.KindNetlist},
	{Name: "net.feedback", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the net is a regulator feedback / sense node (must not be probed)", Kind: facts.KindNetlist},
	{Name: "net.switching", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the net is a regulator power-stage node, the switch node or its bootstrap (must not be probed); the twin of feedback", Kind: facts.KindNetlist},
	{Name: "net.role", Args: []string{"net", "role"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "role": {ValidOptions: roleValues()}}, Summary: "a role the net carries, derived from its name by the lexicon (rail, ground, feedback, switching, control, gate_drive); one row per role, the net-side twin of component.class", Kind: facts.KindNetlist},
	{Name: "net.overridden_property", Args: []string{"net", "key", "value", "producer", "overridden_by"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a claim on a net that another assignment's overrides beat, with the producer of each", Kind: facts.KindNetlist},
	{Name: "net.conflicting_property", Args: []string{"net", "key", "value", "producer", "conflicts_with"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a name claim on a net that another assignment's claim contradicts, where neither beats the other, with the producer of each", Kind: facts.KindNetlist},
	{Name: "net.reading", Args: []string{"net", "key", "reading", "value", "num", "producer"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "one key of a net read from its counting claims as effective, max or min, with the producer of the claim it used", Kind: facts.KindNetlist},
	{Name: "net.property", Args: []string{"net", "key", "value", "source", "producer"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "source": {ValidOptions: propertySources}}, Summary: "a property stamped on a net at ingestion (role, volts), with the kind of claim that set it (name, declared, datasheet) and its producer", Kind: facts.KindNetlist},
	{Name: "component.property", Args: []string{"ref_des", "key", "value", "source", "producer"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "source": {ValidOptions: propertySources}}, Summary: "a property stamped on a component at ingestion (class), with the kind of claim that set it (name, declared, datasheet) and its producer", Kind: facts.KindNetlist},
	{Name: "pin.property", Args: []string{"ref_des", "pin", "key", "value", "source", "producer"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}, "source": {ValidOptions: propertySources}}, Summary: "a property stamped on a pin of a placed component at ingestion (role), with the kind of claim that set it (name, declared, datasheet) and its producer", Kind: facts.KindNetlist},
	{Name: "net.attr", Args: []string{"net", "key", "value"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a net-level attribute DECLARED by the source file (external, global, power_driven), the twin of component.attr; a role the engine derived is net.role", Kind: facts.KindNetlist},
	{Name: "component.attr", Args: []string{"ref_des", "key", "value"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a component-level attribute (e.g. interface, MPN)", Kind: facts.KindNetlist},
	{Name: "component.class", Args: []string{"ref_des", "class"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a device class the part is in (a family tag too, e.g. a TVS is both tvs and diode)", Kind: facts.KindNetlist},
	{Name: "component.dnp", Args: []string{"ref_des"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the part is marked do-not-populate: it stays in the netlist but is not fitted, so nothing should credit it with a role", Kind: facts.KindNetlist},
	{Name: "component.esd_rated", Args: []string{"ref_des"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the part carries a datasheet ESD rating at or above the credit floor (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "component.device_class", Args: []string{"ref_des", "class"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "the device class the part's datasheet declares (authoritative over the ref-des/keyword class; needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "net.ground", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the net is a ground rail (name-derived)", Kind: facts.KindNetlist},
	{Name: "net.external", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the net may extend onto an unread sheet (read-gap marker)", Kind: facts.KindNetlist},
	{Name: "net.no_connect", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the net is one pin the design marks unconnected on purpose, such as a KiCad pin under a no-connect X", Kind: facts.KindNetlist},
	{Name: "net.named_rail", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the source marks the net a rail, by a power symbol, power port, power flag, declared role or a global label on a rail name", Kind: facts.KindNetlist},
	{Name: "design.has_named_rails", Args: []string{"present"}, Summary: "one row when any net carries a named-rail mark (the named_rails capability)", Kind: facts.KindNetlist},
	{Name: "bus", Args: []string{"label", "kind"}, Summary: "a reader-detected bus not yet expanded into member nets (WS1-034)", Kind: facts.KindNetlist},
	{Name: "reader.unresolved_symbol", Args: []string{"ref_des", "symref"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a placement whose symbol did not resolve, so it carries no pins (WS1-052)", Kind: facts.KindNetlist},
	{Name: "reader.ref_des_collision", Args: []string{"ref_des"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a reference designator used by more than one part (reader integrity diagnostic)", Kind: facts.KindNetlist},
	{Name: "reader.pin_net_conflict", Args: []string{"ref_des", "pin", "net"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}, "pin": {Entity: check.KindPin, OwnerArg: "ref_des"}, "net": {Entity: check.KindNet}}, Summary: "a pin the read placed on more than one net; one row per net (reader integrity diagnostic)", Kind: facts.KindNetlist},
	{Name: "bom.line", Args: []string{"line", "ref_des"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a designator a line of the design's bill of materials orders; one row per designator (agni issue 373)", Kind: facts.KindNetlist},
	{Name: "bom.mpn", Args: []string{"line", "mpn"}, Summary: "the manufacturer part number a bill of materials line orders (agni issue 373)", Kind: facts.KindNetlist},
	{Name: "bom.quantity", Args: []string{"line", "quantity"}, Summary: "the quantity a bill of materials line states; no row when the BOM states none (agni issue 373)", Kind: facts.KindNetlist},
	{Name: "reader.supplies", Args: []string{"capability"}, Summary: "a capability the reader declared it computed, such as dnp, ref_des_collisions or junction_taps, so an absent row means the reader never looked rather than found nothing (agni issue 1964)", Kind: facts.KindNetlist},
	{Name: "net.bus_like", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a shared-distribution net (ground plane, global rail, or rail-scale fan-out), the series-reach walk's stop predicate", Kind: facts.KindNetlist},
	{Name: "component.exposed_connector", Args: []string{"ref_des"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a connector the design intent does not declare internal, so the board exposes it to a cable or a hand", Kind: facts.KindNetlist},
	{Name: "component.value", Args: []string{"ref_des", "value"}, ArgKinds: map[string]facts.ArgKind{"ref_des": {Entity: check.KindComponent}}, Summary: "a part's value as a number in its SI base unit (farads, ohms, henries), read from its value field or its part name", Kind: facts.KindNetlist},
	{Name: "net.supply_rail", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a power rail that is no regulator internal (no feedback tap, switch node or enable), the rails the Go rules judge", Kind: facts.KindNetlist},
	{Name: "net.connector_signal", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a connector-facing signal net (not a rail, ground, no-connect, or power path), the scope the ESD rules share", Kind: facts.KindNetlist},
	{Name: "net.bias", Args: []string{"net", "level"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a bias resistor holds the net at a rail (high) or ground (low); absent when unbiased or held by a divider", Kind: facts.KindNetlist},
	{Name: "net.ac_coupled", Args: []string{"net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a SERIES capacitor carries the net (a decoupling cap to ground/rail does not count)", Kind: facts.KindNetlist},
	{Name: "net.netclass", Args: []string{"net", "class"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "the tool-assigned net class a net belongs to (KiCad net_settings; not the derived semantic role)", Kind: facts.KindNetlist},
	{Name: "net.group", Args: []string{"group", "kind", "net"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}}, Summary: "a differential pair (diff_pair) or match group (match_group) the design declares, one row per member net (Allegro boards)", Kind: facts.KindNetlist},
	{Name: "design.has_netclass", Args: []string{"present"}, Summary: "one row when the design assigns net classes at all (absent it, a netclass-scoped rule selects nothing and reads clean)", Kind: facts.KindNetlist},
	{Name: "netclass.clearance", Args: []string{"class", "mm"}, ArgKinds: map[string]facts.ArgKind{"mm": {Unit: unitMetre}}, Summary: "the clearance a net class declares its nets should route at (metres, shown in mm)", Kind: facts.KindNetlist},
	{Name: "netclass.track_width", Args: []string{"class", "mm"}, ArgKinds: map[string]facts.ArgKind{"mm": {Unit: unitMetre}}, Summary: "the track width a net class declares its nets should route at (metres, shown in mm)", Kind: facts.KindNetlist},
	{Name: "netclass.via_diameter", Args: []string{"class", "mm"}, ArgKinds: map[string]facts.ArgKind{"mm": {Unit: unitMetre}}, Summary: "the via diameter a net class declares (metres, shown in mm)", Kind: facts.KindNetlist},
	{Name: "netclass.via_drill", Args: []string{"class", "mm"}, ArgKinds: map[string]facts.ArgKind{"mm": {Unit: unitMetre}}, Summary: "the via drill a net class declares (metres, shown in mm)", Kind: facts.KindNetlist},
	{Name: "design.has_netclass_defs", Args: []string{"present"}, Summary: "one row when the design declares net-class definitions at all (absent it, a declared-vs-actual rule has no limit to compare against and reads clean)", Kind: facts.KindNetlist},
	{Name: "net.declared_track_width", Args: []string{"net", "mm"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "mm": {Unit: unitMetre}}, Summary: "the track width a net SHOULD route at, cascaded across its classes by priority (join this, not the per-class rows)", Kind: facts.KindNetlist},
	{Name: "net.declared_via_drill", Args: []string{"net", "mm"}, ArgKinds: map[string]facts.ArgKind{"net": {Entity: check.KindNet}, "mm": {Unit: unitMetre}}, Summary: "the via drill a net SHOULD route at, cascaded across its classes by priority (join this, not the per-class rows)", Kind: facts.KindNetlist},
	{Name: "param.max", Args: []string{"mpn", "symbol", "max"}, Summary: "a datasheet parameter's max value for a part, in its SI base unit (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.range", Args: []string{"mpn", "symbol", "kind", "min", "max"}, Summary: "a datasheet parameter's two-sided limit with its kind, both bounds in the SI base unit (absolute_max / recommended_operating / characteristic; needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.typ", Args: []string{"mpn", "symbol", "typ"}, Summary: "a datasheet parameter's TYPICAL value in the SI base unit, the third member of the min/typ/max triple. A typical value is what the part usually does, never a guaranteed limit, so it is its own relation rather than a column on param.range (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.prov", Args: []string{"mpn", "symbol", "doc", "page", "section"}, Summary: "the citation of a datasheet parameter: the SourceDoc title, page, and table/figure it was read from. The page is a locator and binds as a string, not a number (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.unit", Args: []string{"mpn", "symbol", "unit"}, Summary: "the unit a datasheet parameter is PRINTED in; param and param.range carry their numbers in SI base units, so join this to see the vendor's own spelling (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.pin", Args: []string{"mpn", "pin", "name", "function"}, Summary: "a pin the part's datasheet declares, keyed by its spec-local id, with the printed name and its function (power_input / ground / bidirectional / no_connect / ...; needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.pin_range", Args: []string{"mpn", "pin", "symbol", "kind", "min", "max"}, Summary: "a datasheet limit bound to ONE pin, both bounds in the SI base unit, the per-terminal counterpart to param.range, so a part with several supply pins answers per pin instead of once (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "param.pin_relation", Args: []string{"mpn", "subject_pin", "reference_pin", "modality", "min", "max"}, Summary: "a datasheet constraint BETWEEN two pins of one part: bounds on (subject - reference) in the SI base unit, with the vendor's modality (required/recommended). The pin order matters, so swapping the two inverts the requirement (needs datasheet parameters)", Kind: facts.KindDatasheet},
	{Name: "part.audience", Args: []string{"mpn", "who"}, Summary: "a team/license entitled to see a part's datasheet data (record-only, needs datasheet parameters)", Kind: facts.KindDatasheet},
}

// roleValues and pinTypeValues return the CLOSED value sets their columns may hold, so a query
// naming a constant outside one is rejected rather than answered with no rows (agni 696). Both are
// COMPUTED from the enum that owns the vocabulary, since a literal list is a second copy that goes
// stale (agni 692).
func roleValues() []string {
	out := make([]string, 0, len(classify.AllNetRoles()))
	for _, r := range classify.AllNetRoles() {
		out = append(out, classify.RoleToken(r))
	}
	return out
}

func pinTypeValues() []string {
	seen := map[string]bool{}
	var out []string
	for i := range ir.PinDirection_name {
		t := check.DirString(ir.PinDirection(i))
		if t != "" && !seen[t] {
			seen[t] = true
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}
