package classify

import ir "github.com/panyam/agni/gen/go/agni/v1/ir"

// StampClassesFromSpecs is the DATASHEET evidence tier of the device-class stamp. For every
// component whose MPN joins a seeded spec carrying a device_class, it adds that class and its family
// tag to ir.Component.device_classes, attributed to CLASS_SOURCE_DATASHEET.
//
// It is its own pass and runs after Stamp and StampMPN. Stamp REPLACES the class set, and StampMPN
// fills the MPN this pass joins on. The pass also needs a params corpus, so a read without one skips
// it (C9's evidence-tier variant; agni issue 280 named the case, 710 closed it). The ordering is in
// docsite/content/architecture/ingestion-and-ir.md#derived-fields-and-the-tiers-that-fill-them.
//
// Only this tier can subtype a clock source (tokenClasses says why the keyword path refuses) or reach
// ideal_diode_controller, since no netlist labels a FET plus a bias network as one.
//
// ADDITIVE AND IDEMPOTENT. It never removes or downgrades a convention-tier class, and a second run
// changes nothing. Both matter because two callers run it. The Loader runs it when the read has a
// corpus, and check.Model runs it when the model is given a corpus the read did not have.
//
// deviceClassFor answers the vendor's device_class string for an MPN from the maker the part names,
// or "" for a part with no spec or no class on it (agni issue 2503). It is a function rather than the
// param provider so classify does not import the datasheet layer.
func StampClassesFromSpecs(d *ir.Design, deviceClassFor func(mpn, maker string) string) {
	StampClassesFromSpecsOf(d, func(c *ir.Component) (string, string) { return c.GetMpn(), c.GetManufacturer() }, deviceClassFor)
}

// StampClassesFromSpecsOf is StampClassesFromSpecs with each part's number and maker read by partOf,
// so a model stamps from the number its checks join on: the approved list's, then the BOM's, then
// the schematic's (agni issue 2503).
func StampClassesFromSpecsOf(d *ir.Design, partOf func(*ir.Component) (mpn, maker string), deviceClassFor func(mpn, maker string) string) {
	if deviceClassFor == nil {
		return
	}
	for _, c := range d.GetComponents() {
		mpn, maker := partOf(c)
		if mpn == "" {
			continue
		}
		// The vendor string is free-form ("SPXO", "ceramic resonator"), so it is normalized before it
		// is expanded. A spelling variant then gets the same family tag as the keyword path. An
		// unrecognised value passes through as itself and sorts behind the keyword-derived class.
		cl := NormalizeDeviceClass(deviceClassFor(mpn, maker))
		for _, name := range ClassesOf(cl) {
			AddClassTag(c, name, ir.ClassSource_CLASS_SOURCE_DATASHEET)
		}
	}
}
