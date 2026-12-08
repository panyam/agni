package render

// Style is the render layer's color palette and default font. The SVG backend and the WebGL
// path both resolve colors from one Style, and a caller overrides the defaults (theming, dark
// mode, accessibility) with WithStyle. Colors are "#rrggbb" and Font is a CSS/SVG font-family.
type Style struct {
	// Geometry line/stroke colors.
	Wire   string // wire polylines
	Bus    string // bus trunks / entries (WS7-042), drawn thicker than a wire
	Symbol string // symbol graphics stroke (and dots)
	Pin    string // pin connect dots
	Frame  string // worksheet frame + zone-ruler tick lines
	Free   string // sheet-level free graphics (junction dots, no-connects, notes)
	DNP    string // the cross over a do-not-populate part (agni 1344)

	// Text colors.
	Field      string // ref-des / value / custom placement fields
	Label      string // sheet labels (net labels, page text)
	Annotation string // symbol annotations and title-block field text
	Ruler      string // zone-ruler numbers/letters and pin numbers
	PinName    string // pin names

	// Fill colors.
	ShapeFill      string // default fill for a filled symbol shape
	Page           string // page background
	TitleBlockFill string // title-block box fill

	// Board colors (WS7-034). Copper takes the colours of KiCad's default theme, read off kicad-cli's
	// export. InN.Cu takes CopperInners[N-1], as KiCad colours an inner layer by its number, so a
	// board's In5 draws in In5's colour whichever inner layers it uses. An inner layer of another
	// name takes the colour of its place among the inner layers (agni issue 1401). CopperInner
	// colours a layer past the packed group limit, and an inner layer whose entry is blank. Via
	// colors the barrel ring and through-hole pad lands, and a drill hole is drawn in Page.
	// CopperInners is an array rather than a slice, so a Style still compares with ==.
	BoardOutline string     // Edge.Cuts outline
	CopperFront  string     // F.Cu segments, SMD pads on the front
	CopperBack   string     // B.Cu
	CopperInner  string     // an inner layer with no colour of its own
	CopperInners [30]string // In1.Cu to In30.Cu
	Via          string     // via rings + through-hole pad lands
	// Each side's silkscreen, fab and courtyard layers take their own colour, as KiCad's do, so the
	// back's legend reads apart from the front's. Both styles use the colours of KiCad's default
	// theme. DefaultStyle darkens the few that fall under 1.5:1 on its light page to 2:1, in the same
	// hue, since KiCad's pale front silk all but vanishes there.
	SilkFront      string // F.SilkS graphics and text, and a graphics layer of no known kind
	SilkBack       string // B.SilkS
	FabFront       string // F.Fab, such as body outlines and values (agni issue 1366)
	FabBack        string // B.Fab
	CourtyardFront string // F.CrtYd
	CourtyardBack  string // B.CrtYd
	// MaskFront and the rest colour a pad's solder mask and paste openings (agni issue 2226), in
	// KiCad's colours for F.Mask, B.Mask, F.Paste and B.Paste.
	MaskFront  string
	MaskBack   string
	PasteFront string
	PasteBack  string
	// A board view drawn as its exploded stack fills each dielectric and solder mask as a translucent
	// slab in these (agni 1593). They travel as BoardStackRow.color.
	Dielectric string // a core or prepreg
	SolderMask string // a solder mask
	// A part stands on its side's face of the stack view as a solid in PartBody (agni 1352). A part
	// whose file states no height draws at a default height in PartBodyDefault, so it reads apart.
	PartBody        string
	PartBodyDefault string
	// A part's body takes its class's colour where PartClass gives one, so part types read apart in
	// the stack view (agni 1653). A part with no coloured class keeps PartBody.
	PartClass PartClassColors
	// The stack view's board look draws the board as it is made, in these (agni 1653). BoardMask is
	// the opaque solder mask, MaskOverCopper is outer copper seen through it, PadFinish is exposed
	// copper such as a pad, and BoardSilk is the silkscreen. They travel as BoardStackView.board_look.
	BoardMask      string
	MaskOverCopper string
	PadFinish      string
	BoardSilk      string

	// Font is the default font-family for all text, a CSS family list rather than one face
	// (see SchematicFontStack). There is no per-element font.
	Font string

	// PinDots draws a dot at every pin connect-point in the Pin color, a verification aid for
	// the pin-on-wire eyeball check. Off by default because Eeschema draws no such dots and a
	// hardware engineer reads them as noise (WS7-017). Real junction dots are sheet Shapes and
	// draw regardless.
	PinDots bool
	// PickTargets emits an invisible, keyed circle at every pin so a viewer can CLICK a pin,
	// plus a wide invisible companion stroke per wire. Off by default because a pin has no drawn
	// element of its own, so the targets are ADDED elements, one per pin, and on a large sheet
	// they are the biggest single contributor to document size. Only the served viewer asks for
	// them. On a board it keys every pad, track, via, zone and footprint graphic, and adds one
	// invisible rect per footprint (BoardSVG). See docsite/content/architecture/web-picking.md.
	PickTargets bool
	// netIDs names a board net's schematic net id (WithNetIDs). It is a pointer so Style stays
	// comparable, and nil leaves a board's nets keyed by name alone.
	netIDs *NetIDFunc
	// partClasses lists a placed part's classes, most specific first (WithPartClasses). nil gives
	// every part no class.
	partClasses *PartClassFunc
	// tiled receives each copper shape that packing cut into cells (WithTiled). nil reports none.
	tiled *TiledFunc
}

// GroupColor returns the geometry color for a schematic primitive group (groupSymbol through
// groupFrame, and groupBus). The SVG backend picks per shape and the packer sends the set to
// WebGL as PackedSheet.group_colors. Unknown groups, including the board strata, fall back to
// Symbol; boards use boardGroupColors.
func (s Style) GroupColor(group uint8) string {
	switch group {
	case groupWire:
		return s.Wire
	case groupBus:
		return s.Bus
	case groupDNP:
		return s.DNP
	case groupPin:
		return s.Pin
	case groupFree:
		return s.Free
	case groupFrame:
		return s.Frame
	default:
		return s.Symbol
	}
}

// SchematicFontStack is the default font-family for schematic text, a CSS fallback chain the
// viewer resolves locally. This engine reads files from authoring tools that print in Arial, so
// Arial leads.
// Liberation Sans is metric-compatible with Arial, so a machine without Arial lays text out at
// identical advance widths. See
// docsite/content/architecture/geometry-and-rendering.md#the-font-is-a-name-never-a-file.
//
// Family names are SINGLE-quoted because svg.Attr writes its value verbatim inside double
// quotes, so a double-quoted name would emit invalid XML on the SVG root element.
const SchematicFontStack = "Arial, 'Liberation Sans', Helvetica, sans-serif"

// DefaultStyle is the built-in palette and font. Override per render call with WithStyle.
var DefaultStyle = Style{
	Wire:         "#0a7d2c",
	Bus:          "#1a4de0",
	Symbol:       "#222222",
	Pin:          "#dd1111",
	Frame:        "#8a6d3b",
	Field:        "#1560bd",
	Label:        "#555555",
	Annotation:   "#333333",
	Ruler:        "#8a6d3b",
	PinName:      "#2a7d5a",
	Free:         "#333333",
	DNP:          "#d42020",
	ShapeFill:    "#fdf6d0",
	Page:         "#fdfdfb",
	BoardOutline: "#8a6d3b",
	CopperFront:  "#c83434",
	CopperBack:   "#4d7fc4",
	CopperInner:  "#8a8a8a",
	CopperInners: [30]string{
		"#7fc87f", "#ce7d2c", "#4fcbcb", "#db628b", "#a7a5c6", "#28ccd9", "#e8b2a7", "#c1b61b",
		"#8dcb81", "#ed7c33", "#5bc3eb", "#f76f8e", "#a7a5c6", "#28ccd9", "#e8b2a7", "#c1b61b",
		"#ed7c33", "#5bc3eb", "#f76f8e", "#a7a5c6", "#28ccd9", "#e8b2a7", "#c1b61b", "#ed7c33",
		"#5bc3eb", "#f76f8e", "#a7a5c6", "#28ccd9", "#e8b2a7", "#c1b61b",
	},
	Via:             "#9aa0a6",
	SilkFront:       "#c1b61b",
	SilkBack:        "#e8b2a7",
	FabFront:        "#afafaf",
	FabBack:         "#585d84",
	CourtyardFront:  "#ff26e2",
	CourtyardBack:   "#00c7de",
	MaskFront:       "#d864ff",
	MaskBack:        "#02c2bb",
	PasteFront:      "#b4a0a0",
	PasteBack:       "#00a2a2",
	Dielectric:      "#b59a5b",
	SolderMask:      "#2f7d3b",
	PartBody:        "#4a4f57",
	PartBodyDefault: "#a7adb5",
	PartClass:       partClassColors,
	BoardMask:       "#1f5131",
	MaskOverCopper:  "#3b7d4e",
	PadFinish:       "#d4af4c",
	BoardSilk:       "#f2f2ee",
	TitleBlockFill:  "#fffef8",
	Font:            SchematicFontStack,
}

// DarkStyle is a dark-background preset. A WithStyle override recolors every surface (SVG,
// WebGL geometry and the text overlay) from one palette.
var DarkStyle = Style{
	Wire:         "#4ade80",
	Bus:          "#60a5fa",
	Symbol:       "#e5e5e5",
	Pin:          "#f87171",
	Frame:        "#b0895a",
	Free:         "#bbbbbb",
	DNP:          "#f87171",
	Field:        "#7aa2f7",
	Label:        "#aaaaaa",
	Annotation:   "#dddddd",
	Ruler:        "#b0895a",
	PinName:      "#5eead4",
	ShapeFill:    "#1a1a1a",
	Page:         "#111111",
	BoardOutline: "#b0895a",
	CopperFront:  "#c83434",
	CopperBack:   "#4d7fc4",
	CopperInner:  "#9aa0a6",
	CopperInners: [30]string{
		"#7fc87f", "#ce7d2c", "#4fcbcb", "#db628b", "#a7a5c6", "#28ccd9", "#e8b2a7", "#f2eda1",
		"#8dcb81", "#ed7c33", "#5bc3eb", "#f76f8e", "#a7a5c6", "#28ccd9", "#e8b2a7", "#f2eda1",
		"#ed7c33", "#5bc3eb", "#f76f8e", "#a7a5c6", "#28ccd9", "#e8b2a7", "#f2eda1", "#ed7c33",
		"#5bc3eb", "#f76f8e", "#a7a5c6", "#28ccd9", "#e8b2a7", "#f2eda1",
	},
	Via:             "#c0c6cc",
	SilkFront:       "#f2eda1",
	SilkBack:        "#e8b2a7",
	FabFront:        "#afafaf",
	FabBack:         "#585d84",
	CourtyardFront:  "#ff26e2",
	CourtyardBack:   "#26e9ff",
	MaskFront:       "#d864ff",
	MaskBack:        "#02ffee",
	PasteFront:      "#b4a0a0",
	PasteBack:       "#00c2c2",
	Dielectric:      "#c9ae6e",
	SolderMask:      "#3f9a4c",
	PartBody:        "#5b616b",
	PartBodyDefault: "#8b919a",
	PartClass:       partClassColors,
	BoardMask:       "#1f5131",
	MaskOverCopper:  "#3b7d4e",
	PadFinish:       "#d4af4c",
	BoardSilk:       "#f2f2ee",
	TitleBlockFill:  "#1a1a1a",
	Font:            SchematicFontStack,
}

// PartClassColors is the colour of a part's body by its class (agni 1653). Each field is one class
// family, and a class id outside them has no colour. It is a struct rather than a map so Style stays
// comparable and prints the same way every time, which the packed board's cache key relies on.
type PartClassColors struct {
	Resistor, Capacitor, Inductor, Diode, LED, IC, Connector, Transistor, Clock, TestPoint, Fuse string
}

// partClassColors leans on how each part looks on a real board: black ICs and resistors, tan
// ceramic capacitors, ivory connectors, gold test points. Each family still differs enough to read
// apart.
var partClassColors = PartClassColors{
	Resistor:   "#55565c",
	Capacitor:  "#c9a46a",
	Inductor:   "#7a6248",
	Diode:      "#3b4466",
	LED:        "#e3eef7",
	IC:         "#202024",
	Connector:  "#d9d2bd",
	Transistor: "#3a3a40",
	Clock:      "#b8bcc2",
	TestPoint:  "#d4a537",
	Fuse:       "#9a7b5b",
}

// of is the colour of a class id, or "" for a class with none. A subclass takes its family's
// colour where it has none of its own, such as a ferrite the inductor's and a crystal the clock's.
func (p PartClassColors) of(class string) string {
	switch class {
	case "resistor", "thermistor":
		return p.Resistor
	case "capacitor":
		return p.Capacitor
	case "inductor", "ferrite":
		return p.Inductor
	case "diode", "tvs", "zener":
		return p.Diode
	case "led":
		return p.LED
	case "ic", "ideal_diode_controller", "current_limit_switch", "efuse":
		return p.IC
	case "connector", "test_connector":
		return p.Connector
	case "transistor":
		return p.Transistor
	case "clock", "oscillator", "crystal", "ceramic_resonator":
		return p.Clock
	case "test_point":
		return p.TestPoint
	case "fuse":
		return p.Fuse
	}
	return ""
}

// Themes maps a theme name to its Style, for the `agni serve --theme` knob.
var Themes = map[string]Style{"default": DefaultStyle, "dark": DarkStyle}

// Option configures one render call. With no options a render uses DefaultStyle.
type Option func(*Style)

// WithStyle overrides the palette and font for one render call. It keeps the switches an earlier
// option turned on (PinDots, PickTargets, the net-id lookup), so options combine in any order
// (agni issue 765). Before, it replaced the whole Style and erased them.
func WithStyle(s Style) Option {
	return func(dst *Style) {
		kept := *dst
		*dst = s
		dst.PinDots = dst.PinDots || kept.PinDots
		dst.PickTargets = dst.PickTargets || kept.PickTargets
		if dst.netIDs == nil {
			dst.netIDs = kept.netIDs
		}
		if dst.tiled == nil {
			dst.tiled = kept.tiled
		}
	}
}

// WithPinDots turns the per-pin verification dots on for one render call (see Style.PinDots).
func WithPinDots() Option { return func(dst *Style) { dst.PinDots = true } }

// WithPickTargets emits the invisible per-pin pick targets (see Style.PickTargets). The served
// viewer asks for them; a render destined for a file or a report does not.
func WithPickTargets() Option { return func(dst *Style) { dst.PickTargets = true } }

// WithNetIDs has a board render ask f for each net's schematic net id, and key the net's copper and
// pads with it (see NetIDFunc).
func WithNetIDs(f NetIDFunc) Option { return func(dst *Style) { dst.netIDs = &f } }

// PartClassFunc answers a placed part's classes by its ref-des, most specific first, as
// classify.BySpecificity orders a component's device_classes. It answers nil for a part the design
// does not classify.
type PartClassFunc func(ref string) []string

// WithPartClasses has the stack view colour each part's body by its classes (agni 1653).
func WithPartClasses(f PartClassFunc) Option { return func(dst *Style) { dst.partClasses = &f } }

// resolveStyle applies the options over a copy of DefaultStyle.
func resolveStyle(opts []Option) Style {
	s := DefaultStyle
	for _, o := range opts {
		o(&s)
	}
	return s
}

// DefaultHighlightColor is the color of a highlight spec that names none. It is a saturated
// magenta that stands out against the schematic palette. It lives here so every drawable color
// is in one file (C12), and the web mirror is DEFAULT_HIGHLIGHT_COLOR in web/src/highlights.ts.
const DefaultHighlightColor = "#ed1cb8"
