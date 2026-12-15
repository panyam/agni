---
title: "Cross-probing a schematic and its board"
description: "Open a design's board beside its schematic, click a part in one and find it in the other."
---

Say you are chasing a fault with the schematic on one side of the screen and the board on the
other. You click a decoupling capacitor on the schematic, and the board view finds its footprint.
The capacitor sits on the bottom of the board, so the board view turns over to show the bottom.

## Open the board beside the schematic

Open the design in the viewer with `agni open <design>` or from the server's file browser. The
canvas shows a schematic sheet. Press **Sheets** on the rail down the page's left edge, and open the
Board tile beside the canvas. The board now sits in a view of its own, and you can dock or float it
anywhere. **Checks** and **Review** stand on the rail down the right edge, and each opens a drawer
of its own. A tab's ⋯ menu moves a panel into another drawer or into a new one, and a new drawer adds
its own button to the rail.

A board opens showing the side in view: its outer copper and silkscreen, the edge, the drills, the
pours and the zones. The inner copper, the other side, and the side's mask, paste and courtyard
start hidden, and each comes over the network only when you show it. Turn a board view over and it
shows the other side too. A part you select on a hidden side shows with that side's copper and
silkscreen, on the canvas and in each board view. Press **L** over a board to list its layers, and
turn on any row there. The list's **Open boards with every layer** checkbox opens every board with
all its layers from the next open. Adding `?layers=all` to the page's address does the same for that
page.

## Keys for the board

Say you want to hide the silkscreen to read the pads under it. Move the pointer over the board and
press **L**. The board's layers open beside the pointer (agni issues 2178 and 2184). Type `silk` and
the list keeps the two silkscreen rows. The arrow keys move along the rows, and **Space** shows or
hides the row you are on. **Escape** closes the list.

To walk a board a layer at a time, press **Enter** on a row. The board then shows that layer alone,
with its edge, and the arrow keys step to the next layer and the one before. On Jetson, **L**,
**Enter**, then the down arrow walks the copper from F.Cu to B.Cu. **Enter** again shows the layers
you had before.

Say you want to see where the solder mask opens over a part's pads. Press **L**, type `mask`, and
show F.Mask. Each pad on the front draws its mask window, the pad grown by its mask margin, and a
paste window shows on F.Paste the same way, shrunk by its paste margin (agni issue 2226). A window
with no copper under it, such as the four paste windows over Glasgow's U1, draws at its own size.
The mask and paste rows open hidden, even with every layer shown, since a window covers each pad.
agni reads these windows from KiCad, ODB++ and IPC-2581 boards. A via the mask leaves open draws
its window on F.Mask or B.Mask too, and a tented via draws none (agni issue 2231).

Say you show F.Fab on a dense board to see each part's outline. Every part also carries fab text:
its value, its designator again, and often the author and licence lines its footprint library
stamps, thousands of them across the board. The **Text** section at the foot of the layer list sets
each kind of text apart from its layer: Designators, Values, Notes (a footprint's own text, such as
those licence lines) and Board text (a title or a revision). Each is **On**, **Off** or **Smart**
(agni issue 2251). Off hides that kind everywhere. Smart draws a kind's labels as room allows: a
label drops when it would overlap one already drawn or when it is too small to read at this zoom,
designators win over values, and a value or a note under the cursor draws ahead of the rest. So
zoomed out you see the designators that fit, and zooming in brings in the rest. Designators and
values start Smart, notes Off and board text On. The choice is yours, kept in the browser for every
board.

Turn a board view over and each layer on the side now in view takes the state of its partner on the
side you left. Silkscreen you hid on the front stays hidden on the back, and so do the mask and paste.
The view keeps its layers with its turn, so a reload brings both back.

**M** turns Measure on and off, and **N** draws net names on the copper. Both act on the board under
the pointer, the canvas or a board view. Press **?**, or the **?** button in the canvas's bar, to
list every key. A row in that list runs its key when you click it, so a reader with no keyboard
reaches each one too.

The status bar under the canvas names the sheet on show and how many shapes it draws, and holds the
agreement control. A note that says something once about the design, such as that the export renamed
placements or that the read left blocks out, opens as a note at the canvas's top right. Its **×**
closes it for that design until you close the tab, and **Notes** in the status bar shows it again
(agni issue 2608).

The board view draws in WebGL, and its **WebGL** checkbox switches it to SVG. The browser draws an SVG
board in one go and answers no clicks until it finishes. On a board of more than 150,000 shapes, a
board view asks before it switches to SVG and keeps WebGL until you press **Switch to SVG**.

To jump to a part, a net or a pin by name, press **Find** in the canvas's bar, or press **/**.
Type part of the name, and Enter goes to the first match. When no name holds what you typed, its
letters in order find a name too, so `usbc4dp` finds `/USB Hub/USBC4_D+`. There a `p` or an `n`
stands for a pair's `+` or `-`. A match at
the start of a name, or of a net's last segment, lists first.

A pattern such as `RGMII*TXD*` lights every match on the sheet on show. If that sheet draws none, the
canvas opens the first sheet that does. The box then says how many matches lie on other sheets, and
the canvas's sheet steps go to them. The box folds back into its button once you leave it empty.

A click on a part, a pin or a net in either view selects it in both. The other view opens a sheet
that draws it and centres on it. A view whose link is `off` lights the selection where it is and
does not move.

## The board turns to what you select

The board view's bar has a **Follow side** checkbox, on by default. While it is on, each selection
made elsewhere on the page changes the board view in two ways.

- **It turns to the selection's side.** A part on the bottom turns the board over, so you see it from
  underneath. A part on the top turns it back. A selection on both sides keeps the side you have. So
  does a part whose board does not say which side it is on, and so does a net.
- **It shows the copper layers the selection uses.** A part shows its side's copper and silkscreen.
  A net shows every copper layer its tracks, pours and single-layer pads run on, inner layers
  included. Vias and through-hole pads add no layer, since each runs through the whole stack and
  the Through row draws it.

A selection only turns layers on. A layer you hid by hand stays hidden until a selection uses it.
When the view turns over for a selection, the side now in view takes your choices from the side it
left, as a flip by hand does ([keys for the board](#keys-for-the-board)).
A side you turned to by hand, with the flip buttons, holds until the next selection.

Clear **Follow side** to keep the side and the layers you chose. The board view then behaves as
it did before the checkbox existed. Every board view shares the choice, and the browser keeps it
across reloads.

The sides and layers come from the engine. `LocateSubjects` reads the board and answers the
selection's side and the layers to show along with the sheets that draw it (agni issues 1587 and
1635).

## Read how thick each layer is

Say a net runs on In2.Cu and you want to know how far under the surface it sits. Press **L** over
the board view. Each row the board's stack names states its thickness, such as "0.035 mm",
or "thickness unknown" when the stack gives none. Copper, mask and silkscreen rows have one, and Edge,
Through and the fab rows have none. Under the
rows, a **Stack** table lists the whole board from the top down, the dielectrics between the copper
included. Its last line says whether the layers add up to the board thickness the file states. On
Jetson it reads "1.711 mm, as the file states". It turns red when the two differ by more than 10%.
The Board tile in the Sheets panel shows the same list for the canvas.

The values come from the board's stack, which `agni stackup <design>` prints too (agni issue 1603).
To see the layers drawn apart, in that order, press **Stack** ([the board's layer stack](../board-stack/)).
Every board format agni reads carries one: KiCad, Altium, Allegro, ODB++ and IPC-2581. A board
whose file gives no thicknesses has a list that states none.

## Measure on the board

Say you want to check a connector's pitch against its datasheet. Press **M** with the pointer over
the board view or the canvas. A box in the view's corner shows where the cursor is, in
millimetres on the board, with Y up as the file places it. Click a point, then another, and the box
shows the distance between them and its steps along x and y. A third click starts a new
measurement. A click on a pad sets the pad's centre rather than the point under the cursor, so two
pins read their exact pitch. Two pins of a 2.54 mm header read "2.540 mm centre to centre", which
says both ends sat on centres. The box names the pad it snapped to, as "J1.2".

When both ends land on copper, the box gives the gap between the two features' edges beside the
centre distance (agni issue 2176). Two 1.7 mm pads at 2.54 mm pitch read "gap 0.840 mm", the pitch
less the two half-widths. A gap reads to a track's, an arc's or a via's edge, a pad's real outline
with its rounded or cut corners, and a pour's outline and holes. A gap of 0 means the copper touches.
The box gives the line's angle too, counterclockwise from the board's x axis.

Where a via sits on a pour, or a pad on a track, the box lists every feature under the cursor, as
"(1 of 2: via, pour; Tab to switch)". A click takes the first. **Tab** moves to the next and
**Shift-Tab** back, and while the cursor stays where you clicked, the point you just set moves with
it. So a via on a pour can be measured to the via's edge or to the pour's.

The box also reads the copper under the cursor (agni issue 2027). On a track it gives the track's
width and length, and on an arc its radius too. On a pad it gives the pad's size and shape, and its
drill and annular ring for a pad through the board. On a via it gives the drill, the pad on each
layer, the smallest annular ring and the layers the hole joins. On a pour it gives the copper's area.
Each reading ends with the distance from the copper's edge to the board's edge. A point snaps to a
pad's or a via's centre, or to the nearest point on a track's centreline. Hold **Alt** to set a point
where the cursor is, as a clearance to the board's edge wants. Copper on a layer you hide reads
nothing. A board view beside the canvas reads the copper too, whatever sheet the canvas shows, and
reads only the layers that view shows (agni issue 2056).

If the readout trails the cursor, open the browser's console. After every 120 moves with Measure
on, it logs one line such as `agni measure: 120 moves, handler median 0.9 ms, p95 1.6 ms, worst
119.2 ms; of 228118 features, 52 tested per move at p95 (most 54); pour edges walked per move median
0, p95 0 (most 0); the view's snap ran on 7 moves, median 0.2 ms, p95 0.4 ms, worst 0.4 ms; the
readout took median 0.1 ms, p95 0.2 ms, worst 0.3 ms, and tested 0 board-edge segments per move at p95
(most 1204)`. The readout measures a feature's distance to the board edge once, the first time the
cursor reaches it. A move
tests only the copper on show, so a pour on a hidden layer walks no edges. Where no copper holds the
point, the view snaps it to a pad itself, and the line times that and the readout apart. The line holds times and counts alone, so you can send it to us from a board you cannot share (agni
issue 2181). `agni trial --profile` gives the counts for every layer from the command line
([Sizing a server](../sizing-a-server/#read-the-report)).

Select two parts on the board, by Shift-clicking the second, and Properties gives how far apart they
sit (agni issue 2177). Shift-clicking a part's name in a query answer adds it the same way. A board
view beside the canvas follows the area by its parts and loose pins, turning to their side, and leaves
the layers its nets run on as they are (agni issue 2213). For each
pair it gives the distance between the parts' centres, the gap between their nearest pads' copper,
and the gap between their courtyards when both have one. A part's centre is the middle of the box
around its pads' centres, so two Measure clicks find the same point on a two-pad part. Properties
measures up to six parts pair by pair. A rule reads the same numbers through
[`board.part_distance`](../../reference/relations/board.part_distance/).

Select one part once the board is open, on the canvas or in a view, and Properties gives its
footprint, how big it is, how tall it stands and which side it sits on (agni issue 2173). The size is
the box around its pads along the footprint's own axes, so R119 on Jetson's cut reads `1.550 × 0.640
mm over pads · courtyard 1.850 × 0.940 mm` although the board turns it 180 degrees. A KiCad name such
as `R_0402_1005Metric` adds its chip size code, `0402 (1005 metric)`. The height comes from the board
file or the part's 3D model, and reads "not given" when neither states one. No reader gives a body's
length and width. A rule reads the same size through
[`board.footprint_size`](../../reference/relations/board.footprint_size/).

The **mm** button switches to mils. **Escape** puts the tool away, and while it is on a click
measures and selects nothing. It works in WebGL and in SVG, on the canvas and in each board view,
and it stops while the Stack view shows. `make try JOURNEY=measure-a-board` plays it (agni issue
133).

## See net names on the copper

Say you zoom into a dense corner of the board and want to know which net each track carries. Press
**N**. Each track then carries its net's name along it,
turned so it never reads upside down. A pad or a via carries the name at its centre, and a pour
carries a few names spread across its copper (agni issue 2029).

A name shows only where its copper can hold it. Zoomed out, a thin track carries nothing. As you zoom
in, the wider tracks take their names first, then the thinner ones and the pads. A name that would
cover another one stays off, and one net's names keep apart along a long track. A net named in a
hierarchy, such as `/USB Hub/USBC4_D+`, carries its last part, `USBC4_D+`, as KiCad's board editor
shows it. A subscript or an overbar in the name draws as one.

The copper on a layer you hide carries no names. The canvas and every board view beside it follow one
net-names setting, and the page keeps it for the design when you reload. The names draw in WebGL and in
SVG, and they stay off while the Stack view shows.

## Measure a net's length

Say a USB pair must match to within a millimetre. Open the **Tables** panel and press **Lengths**.
Type the nets in the **nets** box, separated by commas, and press **Measure**. A name or a pattern
works, such as `*USBC4_D*`, where `*` matches any run of characters and `?` one, without case. With
the box empty, Measure takes the selected net. Name a net in **against**, and each row gives its
skew against that net (agni issue 2028).

With a net selected, **with its pair** under **lengths** in Properties opens the table on that net
and its differential partner, with the selected net in **against** (agni issue 2061). The server
finds the partner. A pair the design declares comes first, then the naming convention's suffixes,
such as `_P` and `_N`. The nets box then names both nets, and a net with no partner says so under
the table.

Each row gives the net's length along its copper, from pad centre to pad centre, its vias, and its
length on each copper layer. On Jetson, `/USB Hub/USBC4_D+` reads 40.768 mm with 5 vias, and D-
reads 4.371 mm shorter. A net continues through a series resistor, capacitor, inductor, ferrite or
net tie, and `chain` lists the nets it runs through. `chain_length_mm` and `chain_vias` add them up.
So a PCIe lane reads its length on both sides of its AC-coupling capacitor. A chain stops at a
ground, a supply, or a net where a third part joins, since the table cannot say which branch the
signal takes. A part classed as a test point does not stop it, so a probe pad between a series
resistor and a capacitor leaves one chain.

`barrel_mm` adds the barrels of the net's vias, and `chain_barrel_mm` those along its chain. A
barrel runs from the middle of the via's from-layer copper to the middle of its to-layer copper,
through the stack's thicknesses. The length columns leave the barrels out, so they match KiCad's
length tuner. A barrel cell is blank when the stack lacks a thickness in a via's span.

`delay_ps` estimates the chain's propagation delay from the board's stack. A layer between two
dielectrics uses their mean εr, and an outer layer uses the usual microstrip estimate from the
dielectric's εr and thickness and the track's width. The cell is blank when a layer the chain routes
on lacks a value, so a partial sum never reads as the whole. [Seeing the board's layer stack
](../board-stack/) shows the values the file gives.

**Save CSV** writes the table, the same file `agni lengths --format csv` writes. A check or a query
reads the same numbers from `board.length` and `board.via_count`. `make try
JOURNEY=measure-a-net-length` plays it.

## Step back to what you selected before

Say you follow a fault from a connector pin to a protection diode, then to a regulator, then to its
feedback divider. You want to get back to the connector. Press `[` to step back one selection at a
time, and `]` to step forward again. The **←** and **→** arrows in the canvas bar do the same, and
so do the arrows in each sheet view's bar. They sit beside the sheet steps, **‹** and **›**, at the
bar's right end, and their tooltips say they step through selections, not sheets. Each step selects that part or net again in every view, and
each view moves to it as its link says.

The viewer keeps the last 100 selections. A new selection made after stepping back drops the ones
ahead of it, as a browser's Back does. Clearing the selection with Escape adds nothing. Opening
another design starts again (agni issue 1588).

## Mark a place and find it again

Say you're reviewing Jetson's cut and C38's value looks wrong. Select C38, press **mark** beside
its name in Properties, or press `B`, then type "suspect, check its value" and press Enter. The
Marks panel comes forward with the mark in it. A mark holds one part, one pin or one net. The Marks
panel is a tab in the Checks drawer, and a click on a mark selects its part, pin or net in every view
and frames it.

Marks hold on the design's later revisions in the same series. Open the cut's next revision,
`boards/jetson-cut-r2`, and each mark says what became of what it marks:

- **open** when nothing it recorded changed.
- **changed** when something did, with what. C38's mark reads "value C_100n_0402 to C_220n_0402",
  and the mark on GND reads changed, since C34 left it.
- **missing** when nothing in the revision has its name. C34 was removed, so its mark says missing.
  The mark on the renamed `UART3_DEBUG.TX` says missing too, since a guess at the new name could
  land on the wrong net. A missing mark selects nothing.

A mark made on another revision names the design it was made on. **delete** removes a mark from
every revision.

`agni open` keeps marks in a folder of your own, one per project, so they survive a restart with no
setup. `--marks-dir` picks another folder. `agni serve` keeps them in its `--store`, where the whole
team sees them. The browser engine keeps none yet (agni issue 2512).
[Marks and acknowledgements](../../architecture/design-marks/) has the design.

## Step through the sheets that draw the selection

Say a net crosses six sheets. Press `.` to open the next sheet that draws it, and `,` to go back.
The view centres on the net each time and reads where you are, such as "3 of 6". The **‹** and **›**
buttons beside that count do the same. The steps follow the design's sheet order and stop at the
first and last sheet. The board is never a step. An area selection steps through every sheet that
draws any part or net in it. With nothing selected, the same keys move to the next and previous
sheet (agni issue 1589).

The keys step the view you last pressed in. That is the canvas until you press in a sheet view
beside it. Then that view steps, and the canvas does not move.

## Check that the schematic and the board agree

Say you click a resistor on the schematic and nothing lights on the board. The board may lack the
part, or the cross-probe may have failed, and the two look the same. Before you trust a click, open
the agreement control at the right of the status bar under the canvas. It compares the design's schematic with its
board and says how much of each they share, such as "146 of 149 parts on the board". Afterwards the
button reads the short form, such as "146/149 parts · 160/167 nets", until you open another design. On a
design with no board the button is greyed out, and its tooltip says there is no board to compare
with (agni issue 1989). The lists open in the Agreement panel, in the Compare drawer on the right,
so the sheet stays in view beside them (agni issue 2257). Diff and Changes share that drawer. Click
the button again, or the panel's **Refresh**,
to compare again. Opening a design compares nothing, so a panel left open shows **Compare** until
you press it (agni issue 2188). Like any other panel, you can drag it to another group or a drawer,
resize it, or close it from its tab (agni issue 2003).

The comparison follows three rules.

- **Parts** match by ref-des.
- **Nets** match by name first. A net the two views name differently matches when both join exactly
  the same pins. Nothing is fuzzy, so a net with one pin more or less does not match by its pins.
- **Pins** match by ref-des and pin number, on the parts both views place. A pin counts once it is on
  a net in each view.

A power symbol's pin is no part, so the comparison leaves it out, and it leaves out a net that joins
no pin.

The panel lists what did not match.

| List | What it means |
| --- | --- |
| Parts only on the schematic | The board has no footprint with that ref-des, so the part is not placed yet or was renamed |
| Parts only on the board | A footprint with no schematic part, such as a mounting hole or a fiducial |
| Nets only on the schematic | No board net has that name or those pins |
| Nets only on the board | No schematic net has that name or those pins |
| Nets whose pins differ | Both views have a net of that name, with different pins. The entry says which pins the board adds or lacks |
| Nets named differently | The views name a net two ways and join the same pins, so the net matches |
| Pins on a net only on the schematic or the board | The pin is on a net in one view, and its pad or pin joins no net in the other |

Click an entry to select it in the view that draws it. A schematic entry moves the canvas, as a step
back does. A board entry lights in the board view, and a board view opens if none is.

A net named differently cross-probes like any other. The board view draws it under the schematic's
name, so a click on either side lights it on both. Clay R6's Allegro board is an example. Allegro
cuts a net's name to 31 characters, so 24 of its nets are named differently on the board, and each
one still lights across.

A design with no board, and a board opened on its own, read "not compared" with the reason. They
never show a count. The engine compares the views when you open the panel, or when a board view first
draws beside the schematic.

`agni diff <design>` prints the same counts and lists, and `--format json` gives the engine's answer
(agni issue 1590).

## Keys

| Key | What it does |
| --- | --- |
| `[` | Step back to the previous selection |
| `]` | Step forward to the next selection |
| `,` | Open the previous sheet that draws the selection |
| `.` | Open the next sheet that draws the selection |
| `/` | Open the find box |
| `M` | Turn the measuring tool on or off, on a board |
| `N` | Draw net names on the board's copper, or stop |
| Escape | Clear the selection |

None of these keys does anything while you are typing in a text field, such as the query box. A key
held with Ctrl, Cmd or Alt is left to the browser, so Alt+Left and Cmd+[ still go back a page.
