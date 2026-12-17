---
title: "Cross-probing a schematic and its board"
description: "Open a design's board beside its schematic, click a part in one and find it in the other."
---

Say you are chasing a fault with the schematic on one side of the screen and the board on the
other. You click a decoupling capacitor on the schematic, and the board view finds its footprint.
The capacitor sits on the bottom, so the board view turns over to show the bottom.

## Open the board beside the schematic

Open the design with `agni open <design>` or from the server's file browser. Press **Sheets** on
the left rail and open the Board tile. The board opens in a view you can dock or float anywhere.
**Checks** and **Review** on the right rail each open a drawer. A tab's ⋯ menu moves a panel to
another drawer.

A board opens on the side in view, with its outer copper and silkscreen, edge, drills, pours and
zones. Inner copper, the other side, mask, paste and courtyard start hidden, and load when you show
them.

- A part you select on a hidden side shows with that side's copper and silkscreen.
- **Open boards with every layer**, in the layer list, opens every later board with all its layers.
  `?layers=all` in the page's address does the same for that page.

## Keys for the board

Move the pointer over the board and press **L**. The layer list opens beside the pointer (agni issues
2178 and 2184).

| In the list | Does |
|---|---|
| type `silk` | keeps the rows that match, here the two silkscreen rows |
| arrow keys | move along the rows |
| **Space** | shows or hides the row you are on |
| **Enter** | shows that layer alone, with its edge; the arrows then step layers; **Enter** again restores |
| **Escape** | closes the list |

On Jetson, **L**, **Enter**, then the down arrow walks the copper from F.Cu to B.Cu.

**Mask and paste.** Show F.Mask and each front pad draws its mask window, the pad grown by its mask
margin. F.Paste draws paste windows the same way, shrunk by the paste margin (agni issue 2226).

- A window with no copper under it, such as the paste over Glasgow's U1, draws at its own size.
- The mask and paste rows open hidden even with every layer shown, because a window covers each pad.
- An untented via draws a window on F.Mask or B.Mask (agni issue 2231).
- agni reads these windows from KiCad, ODB++ and IPC-2581 boards.

**Text.** Each part carries fab text, such as its value, its designator again, and its footprint
library's licence lines. The **Text** section at the foot of the layer list sets each kind apart
from its layer (agni issue 2251):

| Kind | Starts |
|---|---|
| Designators | Smart |
| Values | Smart |
| Notes, a footprint's own text such as licence lines | Off |
| Board text, such as a title or a revision | On |

Off hides that kind everywhere. Smart draws a label only where it fits and can be read. Designators
win over values, and a value or a note under the cursor draws ahead of the rest.

The browser keeps your choice for every board.

**Flipping.** Turn a board view over, and each layer on the new side takes the state of its partner
on the old side. Silkscreen hidden on the front is hidden on the back. A reload keeps both.

**Other keys.** **M** turns Measure on and off, and **N** draws net names on the copper. Both act on
the board under the pointer. **?** lists every key, and a click on a row runs it.

A note about the whole design, such as renamed placements, opens at the canvas's top right. **×**
closes it until you close the tab, and **Notes** in the status bar shows it again (agni issue 2608).

The **WebGL** checkbox switches a board view to SVG. An SVG board answers no clicks until it has
drawn, so past 150,000 shapes the view asks first, with **Switch to SVG**.

**Find.** Press **Find** in the canvas's bar, or **/**, and type part of a name. Enter goes to the
first match.

- When no name holds what you typed, its letters in order still match. `usbc4dp` finds
  `/USB Hub/USBC4_D+`, with `p` and `n` standing for a pair's `+` and `-`.
- A match at the start of a name, or of a net's last segment, lists first.
- A pattern such as `RGMII*TXD*` lights every match on the sheet on show, or opens the first sheet
  that has one. The box counts matches on other sheets, and the sheet steps go to them.

A click on a part, a pin or a net in either view selects it in both. The other view opens a sheet
that draws it and centres on it. A view whose link is `off` lights the selection in place and does
not move.

## The board turns to what you select

The board view's **Follow side** checkbox is on by default. Each selection made elsewhere on the
page then turns the board and shows layers:

- **Side.** A part on the bottom turns the board over, and a part on the top turns it back. A part on
  both sides, a part with no side in the file, and a net keep the side you have.
- **Layers.** A part shows its side's copper and silkscreen. A net shows every copper layer its
  tracks, pours and single-layer pads use, inner layers included. Vias and through-hole pads add no
  layer, because the Through row draws them.

- A selection only turns layers on. A layer you hid stays hidden until a selection uses it.
- When the view turns over for a selection, the new side takes your choices from the old one, as a
  flip by hand does ([keys for the board](#keys-for-the-board)).
- A side you chose with the flip buttons holds until the next selection.
- Clear **Follow side** to keep your side and layers. Every board view shares the choice, and the
  browser keeps it across reloads.

The engine answers the side and the layers. `LocateSubjects` reads the board and returns them with
the sheets that draw the selection (agni issues 1587 and 1635).

## Read how thick each layer is

Say a net runs on In2.Cu and you want to know how deep it sits. Press **L** over the board view.

- Copper, mask and silkscreen rows state a thickness, such as "0.035 mm", or "thickness unknown".
- A **Stack** table under the rows lists the board from the top down, dielectrics included.
- Its last line says whether the layers add up to the board thickness the file states. On Jetson it
  reads "1.711 mm, as the file states". It turns red past a 10% difference.

The Board tile shows the same list, and `agni stackup <design>` prints it (agni issue 1603). Every
board format agni reads carries a stack. Press **Stack** to see the layers drawn apart
([the board's layer stack](../board-stack/)).

## Measure on the board

Say you want to check a connector's pitch against its datasheet. Press **M** over the board view or
the canvas. A box in the corner shows the cursor's position in board millimetres, Y up as the file
places it.

1. Click a point. A click on a pad sets the pad's centre.
2. Click another. The box shows the distance and its x and y steps, and the line's angle,
   counterclockwise from the board's x axis.
3. A third click starts a new measurement.

Two header pins read "2.540 mm centre to centre", and the box names the pad it snapped to, as
"J1.2".

When both ends sit on copper, the box adds the edge-to-edge gap (agni issue 2176). Two 1.7 mm pads
at 2.54 mm pitch read "gap 0.840 mm". The gap follows a pad's real outline, corners included, and a
pour's holes. A gap of 0 means the copper touches.

Where features overlap, such as a via on a pour, the box reads "(1 of 2: via, pour; Tab to
switch)". **Tab** and **Shift-Tab** move the point you just set between them.

The box also reads the copper under the cursor (agni issue 2027):

| Under the cursor | The box gives |
|---|---|
| track | width and length, and an arc's radius |
| pad | size and shape, and the drill and annular ring of a through pad |
| via | drill, the pad on each layer, the smallest annular ring, the layers the hole joins |
| pour | the copper's area |

Each reading ends with the distance from the copper's edge to the board's edge.

- A point snaps to a pad's or a via's centre, or to the nearest point on a track's centreline. Hold
  **Alt** to set it where the cursor is, as a clearance to the board's edge wants.
- Copper on a hidden layer reads nothing.
- Each board view reads only the layers it shows (agni issue 2056).
- **mm** switches to mils, and **Escape** puts the tool away. While it is on, a click selects
  nothing.
- It stops while the Stack view shows. `make try JOURNEY=measure-a-board` plays it (agni issue 133).

If the readout trails the cursor, open the browser's console. Every 120 moves it logs one line of
times and counts, starting `agni measure: 120 moves, handler median 0.9 ms, p95 1.6 ms`. The line
names nothing on the board, so you can send it to us from a board you cannot share (agni issue
2181). `agni trial --profile` gives the counts per layer
([Sizing a server](../sizing-a-server/#read-the-report)).

**Two or more parts.** Select one part and Shift-click another, on the board or by name in a query
answer. Properties gives, for each pair (agni issue 2177):

- the distance between the parts' centres, where a centre is the middle of the box around its pads'
  centres;
- the gap between their nearest pads' copper;
- the gap between their courtyards, when both have one.

Properties measures up to six parts. A rule reads the same numbers through
[`board.part_distance`](../../reference/relations/board.part_distance/).

**One part.** Properties gives its footprint, size, height and side (agni issue 2173).

- The size is the box around its pads along the footprint's own axes. R119 on Jetson's cut reads
  `1.550 × 0.640 mm over pads · courtyard 1.850 × 0.940 mm`, although the board turns it 180 degrees.
- A KiCad name such as `R_0402_1005Metric` adds its chip size code, `0402 (1005 metric)`.
- The height comes from the board file or the part's 3D model, or reads "not given".
- No reader gives a body's length and width.
- A rule reads the size through [`board.footprint_size`](../../reference/relations/board.footprint_size/).

## See net names on the copper

Press **N** to see which net each track carries (agni issue 2029). A track carries its net's name
along it, a pad or a via at its centre, and a pour a few times across its copper.

- A name shows only where its copper can hold it. As you zoom in, wider tracks take names first, then
  thinner ones and the pads.
- A name that would cover another is left off, and one net's names keep apart along a long track.
- A hierarchical name such as `/USB Hub/USBC4_D+` shows its last part, `USBC4_D+`, as KiCad's board
  editor does. A subscript or an overbar draws as one.
- Copper on a hidden layer carries no names. The names stay off while the Stack view shows.
- The canvas and every board view share one setting, kept across reloads.

## Measure a net's length

Say a USB pair must match to within a millimetre. Open the **Tables** panel and press **Lengths**.
Type the nets in the **nets** box, separated by commas, and press **Measure** (agni issue 2028).

- A pattern works, such as `*USBC4_D*`. `*` matches any run of characters and `?` one, without case.
- With the box empty, Measure takes the selected net.
- Name a net in **against**, and each row gives its skew against that net.

**with its pair**, under **lengths** in Properties, opens the table on the selected net and its
differential partner, measured against the selected net (agni issue 2061). The server looks for a
pair the design declares, then for suffixes such as `_P` and `_N`.

Each row gives the net's length along its copper, pad centre to pad centre, its vias, and its length
on each copper layer. On Jetson, `/USB Hub/USBC4_D+` reads 40.768 mm with 5 vias, and D- reads
4.371 mm shorter.

A net continues through a series resistor, capacitor, inductor, ferrite or net tie:

{{ includeFile "figures/cross-probing-length-chain.svg" }}

- `chain` lists the nets the chain runs through. `chain_length_mm` and `chain_vias` add them up, so
  a PCIe lane reads its length on both sides of its AC-coupling capacitor.
- A chain stops at a ground, a supply, or a net where a third part joins. The table cannot say which
  branch the signal takes.
- A test point does not stop a chain.

The other columns:

| Column | Gives | Blank when |
|---|---|---|
| `barrel_mm`, `chain_barrel_mm` | the via barrels, from the middle of the from-layer copper to the middle of the to-layer copper | the stack lacks a thickness in a via's span |
| `delay_ps` | the chain's propagation delay | a layer the chain routes on lacks a value |

The length columns leave the barrels out, so they match KiCad's length tuner. `delay_ps` uses the
mean εr of the two dielectrics around an inner layer. An outer layer uses the usual microstrip
estimate from the dielectric's εr and thickness and the track's width. [Seeing the board's layer
stack](../board-stack/) shows the values the file gives.

**Save CSV** writes the table, the same file `agni lengths --format csv` writes. A check or a query
reads the same numbers from `board.length` and `board.via_count`. `make try
JOURNEY=measure-a-net-length` plays it.

## Step back to what you selected before

Say you follow a fault from a connector pin through a diode to a regulator. Press `[` to step back
one selection at a time, and `]` to step forward. The **←** and **→** arrows in each view's bar do
the same. Each step selects that part or net again in every view.

- The viewer keeps the last 100 selections.
- A new selection after stepping back drops the ones ahead of it, as a browser's Back does.
- Clearing the selection with Escape adds nothing.
- Opening another design starts again (agni issue 1588).

## Mark a place and find it again

Say C38's value on Jetson's cut looks wrong. Select C38, press **mark** in Properties or press `B`,
type "suspect, check its value" and press Enter. The mark appears in the Marks panel, in the Checks
drawer. A mark holds one part, pin or net, and a click on it selects it in every view.

Marks carry over to later revisions in the same series. Open `boards/jetson-cut-r2`, and each mark
says what became of what it marks:

- **open** when nothing it recorded changed.
- **changed** when something did, with what. C38's mark reads "value C_100n_0402 to C_220n_0402".
  The mark on GND reads changed, because C34 left it.
- **missing** when nothing in the revision has its name. C34 was removed. The renamed
  `UART3_DEBUG.TX` reads missing too, because a guess at the new name could pick the wrong net. A
  missing mark selects nothing.

A mark made on another revision names its design. **delete** removes a mark from every revision.

Press **resolve** on a mark once you've checked it. It stays resolved on later revisions, whatever
became of what it marks, and **reopen** puts it back. Open marks list first. Once any mark is
resolved, **hide N resolved** at the top of the panel takes the resolved ones out of the list.

**link** copies a link to a mark. Say a teammate should look at C38. Copy its link on
`boards/jetson-cut-r2` and paste it in a chat. The link opens that revision with C38 selected and
framed, and its mark highlighted in the Marks panel. When the revision has nothing with the mark's
name, the design still opens, and a note on the drawing says the mark is missing. When the mark was
made on another revision, the note also offers to open it there.

### Lists of marks, in and out as CSV

Review work often arrives as a list. Say a test engineer sends `bring-up.csv`:

```
mark,note
C38,check its value
U6,ran hot
R123.1,TX side
GND,return
R1l9,a typo for R119
```

Press **import** in the Marks panel and choose the file. Each row becomes a mark in a list named
`bring-up`, and the panel shows that list. The first column is a part's reference, a pin as REF.PIN
or by its name (`U1.SDA`), or a net's name, in any case. A part wins over a net of the same name.
The second column is the note, and an optional third says `open` or `resolved`. A header row is
skipped. The line under the picker says how many marks the import added. It also lists each row
that matched nothing, here `line 6 R1l9`. Importing the same file again adds nothing new.

The picker at the top of the panel switches between lists, and **new list…** makes one. A mark you
make goes into the list on show. **rename** moves the list on show, marks and all, to a new name,
and a name another list already has merges the two. **delete list** deletes a named list and every
mark in it, once you press it a second time to confirm. **export** saves that list as the same three columns, so it can go
back to whoever sent it with each mark's status.

**Acknowledgements** in the picker imports and exports the team's acknowledgements the same way. The
first column is the finding's verdict id, such as `bulk-cap:(net:/Power/USBPD1_HV)`, and the note is
the reason. An import matches findings of the last check run, so run the checks first.

You can mark an unconnected pin too, when its part's type declares it. An import of such a
pin matches it on the server, so a row for a pin the part lacks is listed with the rows that matched
nothing. A list holds at most 2,000 marks, and a series at most 10,000.

| Started with | Keeps marks in |
|---|---|
| `agni open` | a folder of your own, one per project, or `--marks-dir` |
| `agni serve` | its `--store`, shared with the team |
| the browser engine | nowhere yet (agni issue 2512) |

[Marks and acknowledgements](../../architecture/design-marks/) has the design.

## Step through the sheets that draw the selection

Say a net crosses six sheets. Press `.` to open the next sheet that draws it, and `,` to go back. The
view centres on the net and reads where you are, such as "3 of 6". The **‹** and **›** buttons do the
same (agni issue 1589).

- The steps follow the design's sheet order and stop at either end. The board is never a step.
- An area selection steps through every sheet that draws any part or net in it.
- With nothing selected, the keys move to the next and previous sheet.
- The keys step the view you last pressed in. Press in a sheet view, and that view steps while the
  canvas stays put.

## Check that the schematic and the board agree

Say you click a resistor on the schematic and nothing lights on the board. Either the board lacks the
part or the cross-probe failed, and the two look the same. Before you trust a click, open the
agreement control at the right of the status bar. It compares the schematic with the board and says
how much they share, such as "146 of 149 parts on the board".

The button then reads the short form,
such as "146/149 parts · 160/167 nets", until you open another design.

- On a design with no board, the button is greyed out, and its tooltip says why (agni issue 1989).
- The lists open in the Agreement panel, in the Compare drawer on the right, beside the sheet (agni
  issues 2257 and 2003).
- Opening a design compares nothing. Click the button again, or the panel's **Refresh** or
  **Compare**, to compare (agni issue 2188).

The comparison matches in this order:

```mermaid
flowchart LR
    P["parts"] -->|"by ref-des"| PM["matched part"]
    N["nets"] -->|"same name"| NM["matched net"]
    N -->|"different name,<br/>exactly the same pins"| NR["matched,<br/>named differently"]
    I["pins on parts<br/>both views place"] -->|"ref-des and pin number,<br/>on a net in each view"| IM["matched pin"]
```

Nothing is fuzzy, so a net with one pin more or less does not match by its pins. A power symbol's pin
is no part and is left out, and so is a net that joins no pin.

The panel lists what did not match:

| List | What it means |
| --- | --- |
| Parts only on the schematic | The board has no footprint with that ref-des, so the part is not placed yet or was renamed |
| Parts only on the board | A footprint with no schematic part, such as a mounting hole or a fiducial |
| Nets only on the schematic | No board net has that name or those pins |
| Nets only on the board | No schematic net has that name or those pins |
| Nets whose pins differ | Both views have a net of that name, with different pins. The entry says which pins the board adds or lacks |
| Nets named differently | The views name a net two ways and join the same pins, so the net matches |
| Pins on a net only on the schematic or the board | The pin is on a net in one view, and its pad or pin joins no net in the other |

Click an entry to select it in the view that draws it, opening a board view if needed.

A net named differently cross-probes like any other. On Clay R6's Allegro board, Allegro cuts names
to 31 characters, so 24 nets differ in name, and each one still lights across.

A design with no board, or a board opened on its own, reads "not compared" with the reason, never a
count. `agni diff <design>` prints the same counts and lists, and `--format json` gives the engine's
answer (agni issue 1590).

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

None of these keys acts while you type in a text field, such as the query box. A key held with Ctrl,
Cmd or Alt goes to the browser, so Alt+Left and Cmd+[ still go back a page.
