---
title: "Relations catalog"
description: "Every query relation the fact base exposes, grouped by kind."
---

The relations a datalog query joins over. Each documented relation links to its full reference: the hardware it describes, its Go projector, and example queries. See the [querying guide](../../guide/querying/) for how to compose them. This page is generated from the shipped fact base.

## netlist

| Relation | Summary |
|---|---|
| [`bom.line(line, ref_des)`](bom.line/) | a designator a line of the design's bill of materials orders; one row per designator (agni issue 373) |
| [`bom.mpn(line, mpn)`](bom.mpn/) | the manufacturer part number a bill of materials line orders (agni issue 373) |
| [`bom.quantity(line, quantity)`](bom.quantity/) | the quantity a bill of materials line states; no row when the BOM states none (agni issue 373) |
| [`bus(label, kind)`](bus/) | a reader-detected bus not yet expanded into member nets (WS1-034) |
| [`component.attr(ref_des, key, value)`](component.attr/) | a component-level attribute (e.g. interface, MPN) |
| [`component.cell_mpn(ref_des, mpn)`](component.cell_mpn/) | the part number the component's library cell states for itself |
| [`component.class(ref_des, class)`](component.class/) | a device class the part is in (a family tag too, e.g. a TVS is both tvs and diode) |
| [`component.dnp(ref_des)`](component.dnp/) | the part is marked do-not-populate: it stays in the netlist but is not fitted, so nothing should credit it with a role |
| [`component.exposed_connector(ref_des)`](component.exposed_connector/) | a connector the design intent does not declare internal, so the board exposes it to a cable or a hand |
| [`component.mpn(ref_des, mpn)`](component.mpn/) | the design-side part identity (manufacturer part number) |
| [`component.net(ref_des, net)`](component.net/) | a component sits on a net |
| [`component.net_count(ref_des, count)`](component.net_count/) | the number of distinct nets a component touches (0 for a part wired to nothing) |
| [`component.pin(ref_des, pin)`](component.pin/) | a part-type pin of a placed component |
| [`component.property(ref_des, key, value, source, producer)`](component.property/) | a property stamped on a component at ingestion (class), with the kind of claim that set it (name, declared, datasheet) and its producer |
| [`component.value(ref_des, value)`](component.value/) | a part's value as a number in its SI base unit (farads, ohms, henries), read from its value field or its part name |
| [`design.has_named_rails(present)`](design.has_named_rails/) | one row when any net carries a named-rail mark (the named_rails capability) |
| [`design.has_nc_channel(present)`](design.has_nc_channel/) | one row when the design can express intentional no-connect |
| [`design.has_netclass(present)`](design.has_netclass/) | one row when the design assigns net classes at all (absent it, a netclass-scoped rule selects nothing and reads clean) |
| [`design.has_netclass_defs(present)`](design.has_netclass_defs/) | one row when the design declares net-class definitions at all (absent it, a declared-vs-actual rule has no limit to compare against and reads clean) |
| [`design.types_power_out(present)`](design.types_power_out/) | one row when the source format classifies power-output pins (EDIF/IPC do not, so a driver-absence check is unsound there) |
| [`entity(name, kind)`](entity/) | a thing exists in the design under this name, with kind one of component/net/bus. The relation to start a name search from, since every other one ranges over an association and so misses whatever it does not reach (a part with no connections, a net with nothing on it) |
| [`net.ac_coupled(net)`](net.ac_coupled/) | a SERIES capacitor carries the net (a decoupling cap to ground/rail does not count) |
| [`net.attr(net, key, value)`](net.attr/) | a net-level attribute DECLARED by the source file (external, global, power_driven), the twin of component.attr; a role the engine derived is net.role |
| [`net.bias(net, level)`](net.bias/) | a bias resistor holds the net at a rail (high) or ground (low); absent when unbiased or held by a divider |
| [`net.bus_like(net)`](net.bus_like/) | a shared-distribution net (ground plane, global rail, or rail-scale fan-out), the series-reach walk's stop predicate |
| [`net.conflicting_property(net, key, value, producer, conflicts_with)`](net.conflicting_property/) | a name claim on a net that another assignment's claim contradicts, where neither beats the other, with the producer of each |
| [`net.connector_signal(net)`](net.connector_signal/) | a connector-facing signal net (not a rail, ground, no-connect, or power path), the scope the ESD rules share |
| [`net.declared_track_width(net, mm)`](net.declared_track_width/) | the track width a net SHOULD route at, cascaded across its classes by priority (join this, not the per-class rows) |
| [`net.declared_via_drill(net, mm)`](net.declared_via_drill/) | the via drill a net SHOULD route at, cascaded across its classes by priority (join this, not the per-class rows) |
| [`net.external(net)`](net.external/) | the net may extend onto an unread sheet (read-gap marker) |
| [`net.feedback(net)`](net.feedback/) | the net is a regulator feedback / sense node (must not be probed) |
| [`net.ground(net)`](net.ground/) | the net is a ground rail (name-derived) |
| [`net.group(group, kind, net)`](net.group/) | a differential pair (diff_pair) or match group (match_group) the design declares, one row per member net (Allegro boards) |
| [`net.max_voltage(net, volts)`](net.max_voltage/) | a net's declared rail voltage |
| [`net.named_rail(net)`](net.named_rail/) | the source marks the net a rail, by a power symbol, power port, power flag, declared role or a global label on a rail name |
| [`net.netclass(net, class)`](net.netclass/) | the tool-assigned net class a net belongs to (KiCad net_settings; not the derived semantic role) |
| [`net.no_connect(net)`](net.no_connect/) | the net is one pin the design marks unconnected on purpose, such as a KiCad pin under a no-connect X |
| [`net.nominal_voltage(net, volts)`](net.nominal_voltage/) | a RAIL's nominal voltage derived from its net name (3V3 -> 3.3). Rails only; a non-rail net's name-derived level is net.signal_level, and a regulator internal (_FB, _SW, _BOOT) is on neither because the number in its name is another net's voltage |
| [`net.overridden_property(net, key, value, producer, overridden_by)`](net.overridden_property/) | a claim on a net that another assignment's overrides beat, with the producer of each |
| [`net.pin_count(net, count)`](net.pin_count/) | the number of connections on a net |
| [`net.property(net, key, value, source, producer)`](net.property/) | a property stamped on a net at ingestion (role, volts), with the kind of claim that set it (name, declared, datasheet) and its producer |
| [`net.rail(net)`](net.rail/) | the net is a power or ground rail |
| [`net.reading(net, key, reading, value, num, producer)`](net.reading/) | one key of a net read from its counting claims as effective, max or min, with the producer of the claim it used |
| [`net.role(net, role)`](net.role/) | a role the net carries, derived from its name by the lexicon (rail, ground, feedback, switching, control, gate_drive); one row per role, the net-side twin of component.class |
| [`net.signal_level(net, volts)`](net.signal_level/) | the signalling level a NON-RAIL net's name declares, the other half of net.nominal_voltage. A house convention that encodes a level into a signal net's name lands here rather than being read as a rail nominal; a regulator internal is on neither relation |
| [`net.supply_rail(net)`](net.supply_rail/) | a power rail that is no regulator internal (no feedback tap, switch node or enable), the rails the Go rules judge |
| [`net.switching(net)`](net.switching/) | the net is a regulator power-stage node, the switch node or its bootstrap (must not be probed); the twin of feedback |
| [`netclass.clearance(class, mm)`](netclass.clearance/) | the clearance a net class declares its nets should route at (metres, shown in mm) |
| [`netclass.track_width(class, mm)`](netclass.track_width/) | the track width a net class declares its nets should route at (metres, shown in mm) |
| [`netclass.via_diameter(class, mm)`](netclass.via_diameter/) | the via diameter a net class declares (metres, shown in mm) |
| [`netclass.via_drill(class, mm)`](netclass.via_drill/) | the via drill a net class declares (metres, shown in mm) |
| [`pin.name(ref_des, pin, name)`](pin.name/) | the part type's functional name for a pin ("SDA", "PTC11"), the spelling a datasheet and a firmware header use, against the package designator every other pin relation is keyed on; absent when the part type declares none |
| [`pin.net(ref_des, pin, net)`](pin.net/) | the net a pin is on (absent if unconnected) |
| [`pin.property(ref_des, pin, key, value, source, producer)`](pin.property/) | a property stamped on a pin of a placed component at ingestion (role), with the kind of claim that set it (name, declared, datasheet) and its producer |
| [`pin.role(ref_des, pin, role)`](pin.role/) | a pin's derived role (power/ground/anode/cathode) |
| [`pin.type(ref_des, pin, etype)`](pin.type/) | a pin's electrical type (power_in, input, output, ...) |
| [`reader.pin_net_conflict(ref_des, pin, net)`](reader.pin_net_conflict/) | a pin the read placed on more than one net; one row per net (reader integrity diagnostic) |
| [`reader.ref_des_collision(ref_des)`](reader.ref_des_collision/) | a reference designator used by more than one part (reader integrity diagnostic) |
| [`reader.supplies(capability)`](reader.supplies/) | a capability the reader declared it computed, such as dnp, ref_des_collisions or junction_taps, so an absent row means the reader never looked rather than found nothing (agni issue 1964) |
| [`reader.unresolved_symbol(ref_des, symref)`](reader.unresolved_symbol/) | a placement whose symbol did not resolve, so it carries no pins (WS1-052) |

## drawing

| Relation | Summary |
|---|---|
| [`component.sheet(ref_des, sheet)`](component.sheet/) | a schematic sheet draws one of the part's units |
| [`net.sheet(net, sheet)`](net.sheet/) | a schematic sheet draws the net, by a wire, a label or a power symbol |
| [`pin.sheet(ref_des, pin, sheet)`](pin.sheet/) | a schematic sheet draws the unit the pin belongs to |

## board

| Relation | Summary |
|---|---|
| [`board.copper(net, layer, kind)`](board.copper/) | a net has copper of a kind (track, via or pour) on a board layer, as etched |
| [`board.layer(net, layer)`](board.layer/) | a net appears on a board copper layer |
| [`board.length(net, mm)`](board.length/) | a net's routed copper length along its tracks (metres, shown in mm) |
| [`board.mount_layer(ref_des, layer)`](board.mount_layer/) | the copper layer a part's body is mounted on, which names its side in board.layer's layer names |
| [`board.part_layer(ref_des, layer)`](board.part_layer/) | a copper layer one of the part's pads touches; a through-hole pad touches every copper layer |
| [`board.pin_layer(ref_des, pin, layer)`](board.pin_layer/) | a copper layer the pin's pad touches; a through-hole pad touches every copper layer |
| [`board.track_width(net, mm)`](board.track_width/) | a copper track's width on a net (metres, shown in mm) |
| [`board.via_count(net, n)`](board.via_count/) | how many vias a net's copper uses |
| [`board.via_drill(net, mm)`](board.via_drill/) | a via's drill diameter on a net (metres, shown in mm) |
| [`board.zone(net, layer)`](board.zone/) | the designer drew a zone to be filled with a net on a board layer; intent, not copper |

## datasheet

| Relation | Summary |
|---|---|
| [`component.device_class(ref_des, class)`](component.device_class/) | the device class the part's datasheet declares (authoritative over the ref-des/keyword class; needs datasheet parameters) |
| [`component.esd_rated(ref_des)`](component.esd_rated/) | the part carries a datasheet ESD rating at or above the credit floor (needs datasheet parameters) |
| [`param.max(mpn, symbol, max)`](param.max/) | a datasheet parameter's max value for a part, in its SI base unit (needs datasheet parameters) |
| [`param.pin(mpn, pin, name, function)`](param.pin/) | a pin the part's datasheet declares, keyed by its spec-local id, with the printed name and its function (power_input / ground / bidirectional / no_connect / ...; needs datasheet parameters) |
| [`param.pin_range(mpn, pin, symbol, kind, min, max)`](param.pin_range/) | a datasheet limit bound to ONE pin, both bounds in the SI base unit, the per-terminal counterpart to param.range, so a part with several supply pins answers per pin instead of once (needs datasheet parameters) |
| [`param.pin_relation(mpn, subject_pin, reference_pin, modality, min, max)`](param.pin_relation/) | a datasheet constraint BETWEEN two pins of one part: bounds on (subject - reference) in the SI base unit, with the vendor's modality (required/recommended). The pin order matters, so swapping the two inverts the requirement (needs datasheet parameters) |
| [`param.prov(mpn, symbol, doc, page, section)`](param.prov/) | the citation of a datasheet parameter: the SourceDoc title, page, and table/figure it was read from. The page is a locator and binds as a string, not a number (needs datasheet parameters) |
| [`param.range(mpn, symbol, kind, min, max)`](param.range/) | a datasheet parameter's two-sided limit with its kind, both bounds in the SI base unit (absolute_max / recommended_operating / characteristic; needs datasheet parameters) |
| [`param.typ(mpn, symbol, typ)`](param.typ/) | a datasheet parameter's TYPICAL value in the SI base unit, the third member of the min/typ/max triple. A typical value is what the part usually does, never a guaranteed limit, so it is its own relation rather than a column on param.range (needs datasheet parameters) |
| [`param.unit(mpn, symbol, unit)`](param.unit/) | the unit a datasheet parameter is PRINTED in; param and param.range carry their numbers in SI base units, so join this to see the vendor's own spelling (needs datasheet parameters) |
| [`part.audience(mpn, who)`](part.audience/) | a team/license entitled to see a part's datasheet data (record-only, needs datasheet parameters) |

## derived

Defined in Datalog over the relations above rather than projected from the design, in the shipped library under `stdlib/lib`. A query calls them the same way. [Adding a library member](../../build/library-member/) explains how they are built.

| Relation | Summary |
|---|---|
| [`component.probed_both(r)`](component.probed_both/) | A two-terminal part with a test point on both of its nets, so it can be measured in circuit. |
| [`component.probed_one(r, probed, unprobed)`](component.probed_one/) | A two-terminal part with a test point on exactly one of its nets, naming the probed net and then the other, which is where a missing test point would go. |
| [`component.two_terminal(r, a, b)`](component.two_terminal/) | A part on exactly two nets, with the nets in name order (?a < ?b) so each part answers once. The parts an in-circuit test measures across two nodes: resistors, capacitors, inductors, diodes. |
| [`net.connector_fitted(n)`](net.connector_fitted/) | A net carrying an exposed connector the assembled board fits, so a cable can reach it. |
| [`net.connectors_unfitted(n, j)`](net.connectors_unfitted/) | An exposed connector on a net whose exposed connectors are all marked do-not-populate, one row per connector. The assembled board has no way in through any of them, so an ESD rule steps down. |
| [`net.has_test_point(n)`](net.has_test_point/) | A net at least one test point sits on, so a probe can land on it during bring-up or in-circuit test. |
| [`net.joined(n, arg1)`](net.joined/) | A net and every net joined to it through zero-ohm links, the net itself included. |
| [`net.nothing_to_protect(n)`](net.nothing_to_protect/) | A net where a discharge reaches no part it could damage: only passives, clamps, its one connector and the rails beyond them. An ESD rule steps down on it (agni issues 1913, 1956). |
| [`net.protect_connector(p)`](net.protect_connector/) | A fitted connector a cable or a probe reaches, which the walk allows once. |
| [`net.protect_crossing(p)`](net.protect_crossing/) | A part a discharge walk crosses: a fitted part on two nets that is a passive other than a test point, or a net tie. A series capacitor counts, since it passes a fast edge. |
| [`net.protect_damageable(p)`](net.protect_damageable/) | A fitted part a discharge could damage: anything else, an IC, an LED or a part with no class. |
| [`net.protect_harmed(n)`](net.protect_harmed/) | A net whose reach holds a part a discharge could damage, or a second connector, which carries the discharge on to whatever mates with it. |
| [`net.protect_harmless(p)`](net.protect_harmless/) | A part a discharge cannot harm: a passive, a TVS or a Zener clamp. |
| [`net.protect_passive(p)`](net.protect_passive/) | A passive part by any of its classes: a resistor, capacitor, inductor, ferrite, fuse, thermistor or test point. |
| [`net.protect_reach(n, arg1)`](net.protect_reach/) | The nets a discharge into a net reaches: the net itself and up to two crossings out. |
| [`net.protect_step(a, b)`](net.protect_step/) | One step of the walk, across a crossing part to a net that is neither a supply rail nor bus-like. |
| [`net.pullup_internal_connector(n, j)`](net.pullup_internal_connector/) | A connector on the line that the design declares internal, such as a module socket. The module across it may carry the pull-up, so a pull-up rule steps down (agni issues 1911, 1956). |
| [`net.pullup_lone_part(n, p)`](net.pullup_lone_part/) | The one part on a line that only test points share, such as a multiplexer's unused channel. No second device uses the bus, so nothing on it needs a pull-up (agni issues 1911, 1956). |
| [`net.pullup_part(n, p)`](net.pullup_part/) | A fitted part on a net or on a net joined to it, leaving out virtual parts, the zero-ohm links themselves and test points. |
| [`net.test_point_count(n, c)`](net.test_point_count/) | How many test points sit on each net, 0 for a net with none, so every net answers one row. |
| [`net.unfitted_pull(n, r, arg2)`](net.unfitted_pull/) | An unfitted resistor from the net to a supply rail (up) or to ground (down), one half of a strap. |
| [`net.unfitted_strap_pair(n, up, down)`](net.unfitted_strap_pair/) | A net with both strap positions drawn and neither fitted, naming the resistor up and the one down. Floating is then a position the designer chose, and only the part's datasheet says it is valid. |
| [`net.zero_link_step(a, b)`](net.zero_link_step/) | One step across a zero-ohm link on two nets, never into a ground. |
| [`net.zero_ohm_link(r)`](net.zero_ohm_link/) | A fitted zero-ohm resistor. The netlist splits a net at it, and the circuit does not. |

## predicate

| Relation | Summary |
|---|---|
| [`absent(value)`](absent/) | reports whether the field carried no value at all, which is different from an empty string and from zero; `not absent(?x)` reads "this field is stated" |
| [`board.footprint_size(part, length_mm, width_mm, height_mm?)`](board.footprint_size/) | how big `part`'s footprint is on the board, along its own axes: the length and width of the box around its pads' copper, the longer side first, shown in mm and compared with a unit (`?w <= 1mm`); the optional fourth argument binds the part's height off the board, and a part the board gives no height then yields no row. `part` must be bound |
| [`board.part_distance(from, part, centre_mm, copper_mm, courtyard_mm?)`](board.part_distance/) | how far `part` sits from `from` on the board: the distance between their centres and the gap between their nearest pads' copper, shown in mm and compared with a unit (`?g <= 2mm`); the optional fifth argument binds the gap between their courtyards, and a pair where either part has no courtyard then yields no row. `from` must be bound |
| [`coalesce(value, fallback, result)`](coalesce/) | binds the value, or the fallback when the value is absent |
| [`list.at(list, index, value)`](list.at/) | binds the value at an index from 0, a negative one counting from the end (-1 is the last) |
| [`list.length(list, length)`](list.length/) | binds how many values the list holds |
| [`list.member(list, index, value)`](list.member/) | binds each value of the list with its index from 0; given a value, binds where it is |
| [`net.reaches(from, net, hops?)`](net.reaches/) | transitive reachability through series pass elements (R/L/ferrite/fuse); the optional third argument binds the EXACT number of crossings, so a radius is written `net.reaches(?a,?b,?h), ?h <= 2` and not `net.reaches(?a,?b,2)`, which means exactly two |
| [`net.route(from, net, path)`](net.route/) | the same walk as `net.reaches`, with the route it found bound as a readable value (`VBUS -> [R5] -> VBUS_F -> [L1] -> VDD_3V3`), so a connectivity answer carries the evidence for itself; one route per pair, and a route never ends on a rail because the walk refuses one |
| [`num.add(a, b, c)`](num.add/) | c = a + b, run from any two of the three; units follow the vocabulary's table |
| [`num.div(a, b, c)`](num.div/) | c = a / b, run from any two of the three; units follow the vocabulary's table |
| [`num.mul(a, b, c)`](num.mul/) | c = a * b, run from any two of the three; units follow the vocabulary's table |
| [`num.neg(a, b)`](num.neg/) | b = -a, run from either; the unit carries over |
| [`num.sub(a, b, c)`](num.sub/) | c = a - b, run from any two of the three; units follow the vocabulary's table |
| [`num.unit(number, unit)`](num.unit/) | binds the number's unit ("V", "A"), or absent for a number without one; the number must be bound |
| [`num.value(number, value)`](num.value/) | binds the number without its unit, so 5 V and 5 A both bind 5; the number must be bound |
| [`path.edge(path, index, edge)`](path.edge/) | binds each edge of a path over a relation of three arguments, index from 0 |
| [`path.edges(path, edges)`](path.edges/) | binds the path's edges as a list |
| [`path.length(path, steps)`](path.length/) | binds how many steps the path takes |
| [`path.node(path, index, node)`](path.node/) | binds each node of the path, index from 0 |
| [`path.nodes(path, nodes)`](path.nodes/) | binds the path's nodes as a list |
| [`path.step(path, index, from, to)`](path.step/) | binds each step of the path, index from 0 |
| [`str.capitalize(string, capitalized)`](str.capitalize/) | binds the string with its first character in upper case and the rest as written |
| [`str.concat(head, tail, text)`](str.concat/) | text is head followed by tail, run from any two of the three; cutting a head or tail off holds for none when text lacks it |
| [`str.contains(string, substring)`](str.contains/) | reports whether a string contains a substring |
| [`str.distance(string, other, distance)`](str.distance/) | binds the edit (Levenshtein) distance between two strings, in characters; both strings must be bound |
| [`str.find(string, regex, index, match)`](str.find/) | binds each non-empty match of an unanchored regular expression with its index from 0; given an index, binds that match alone, a negative index counting from the end |
| [`str.glob(string, pattern)`](str.glob/) | reports whether the whole string matches a SQLite-style glob (`*` any run, `?` one character, `[a-z]` or `[^a-z]` one of a class, `[[]` a literal `[`) |
| [`str.lower(string, lower)`](str.lower/) | binds the string in lower case |
| [`str.match(string, regex)`](str.match/) | reports whether the string matches an unanchored regular expression |
| [`str.prefix(string, prefix)`](str.prefix/) | reports whether a string starts with a prefix |
| [`str.replace(string, old, new, result)`](str.replace/) | binds the string with every occurrence of old replaced by new |
| [`str.split(string, separator, index, part)`](str.split/) | binds each part of the string between separators with its index from 0; given an index, binds that part alone, a negative index counting from the end (-1 is the last part) |
| [`str.suffix(string, suffix)`](str.suffix/) | reports whether a string ends with a suffix |
| [`str.upper(string, upper)`](str.upper/) | binds the string in upper case |

