# internal/sexpr

This file covers the s-expression parser that the KiCad and EDIF readers share.

- **The parser shares every identical atom between nodes** (agni 945). The sharing holds a large board in under 4 times its file size.
- **Never assign a parsed node's `Atom`.** Every node holding that atom would change. Put a new node in its parent's `Kids` instead, as EDIF's `canonicalize` does.
- **`ParseSkipping` leaves named lists out of the tree.** The KiCad board reads skip `filled_polygon` (agni 946). The census parses unskipped.
- **`ParseWith` also skips a list by one child's value** (`SkipWhen`). It reads ahead without building the list. A board read drops footprint graphics on undrawn layers at parse this way (agni 1005).
- **A board keeps footprint graphics on the silkscreen, fab and courtyard layers alone** (`footprintLayerDrawn`, agni 946). One vendor library's user-layer artwork made up nearly all of Jetson's footprint lines.
- **A reader that does not lend is read 64 KiB at a time** (agni 2253). A refill keeps the input from the token being scanned, or from a `SkipWhen` lookahead's start, and two buffers take turns. So a token's text is valid until the second refill after it. Clone any string kept longer, as `implicitList`'s keyword is. Keep refilling out of `scan` and `scanAtom`: a call per byte or per atom slowed Jetson's board read by 40%.
- **A reader that lends its bytes (`Lender`, `Borrow`) is tokenized in place, with no copy** (agni 2132). Nothing may write the bytes during the parse. `SkipWhen.Drop` and `Skips.Opened` see strings over them, valid only during the call. Zero-copy depends on every atom being cloned, and `TestTheTreeKeepsNoPartOfALentInput` holds that. `fshost.MemFS` and goutils memfs files lend.
- **`Skips.Implicit` reads a bare keyword as a list the next `)` closes, inside the named lists alone** (agni 681). KiCad 9.0 writes `(curved_edges no)filter_ratio 0.9)` in every pad's teardrops, and KiCad reads it. A broader rule would misread KiCad's bare flags, such as `hide` in an older `fp_text`.
- **`Skips.Take` hands each named list to `Took` as it closes, and `Took` says whether the list stays** (agni 2338). The path gives each open ancestor's node and its children so far, valid only during the call. `TakeFold` ignores case for EDIF. EDIF's schematic read takes each page this way, and KiCad's board read each top-level item.
- **A list `Took` drops is cleared once the call returns, so `Took` must keep no part of it.** Atoms come from slabs of their own, and while `Took` is set each atom table starts again at 16384 atoms, so two equal atoms need not share a node. Without both, a slab one kept list held reached every dropped list, and dropping every EDIF page freed nothing. `TestDroppedListsAreFreed` holds it.
