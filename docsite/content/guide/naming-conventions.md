---
title: "Naming conventions"
description: "Write your net and ref-des house style down once as patterns, and check enforces it on every design."
---

Your team has a house style for net and
{{ explainable "reference-designator" "reference-designator" }} names: power nets look like `+3V3`,
signals are `UPPER_SNAKE`, no ref des is reused. A **convention** writes that style down once, with
no code. It has two halves:

{{ includeFile "figures/naming-two-halves.svg" }}

- **Rules** say whether a name is allowed, and `check` reports the names that aren't.
- **The lexicon** says what a name means, so the built-in rules reason about your board in your words.

## Write a conventions file

A rule is a set of allowed patterns and a set of exemptions:

```yaml
# example.yaml
name: example
rules:
  - name: signal-net-naming
    severity: info
    why: "signal nets are UPPER_SNAKE, rails and stubs are exempt"
    allow: ["^[A-Z][A-Z0-9_]*$"]
    exempt: ["^\\+", "^GND"]
```

- **`allow`** passes a name that matches any pattern.
- **`exempt`** skips a name that matches any pattern, here {{ explainable "rail" "rails" }} starting
  with `+`, and `GND`.
- **`name`** is the namespace, so the rule is `example/signal-net-naming` in the catalog.

## Run it

`--conventions` adds the file to a run. On a board that conforms, the rule says how many names it
looked at, and reports nothing:

{{ agniRun "content/guide/runs/conventions-quiet.yaml" }}

On a board that doesn't, the names that miss `allow` surface. Both carry a trailing character, and
neither starts with `+`, so `^\+` doesn't exempt them:

{{ agniRun "content/guide/runs/conventions-findings.yaml" }}

A review checklist can bind the rule by its namespaced name, such as `house/signal-net-naming`. With
no convention loaded, the item reads `needs-config`. With a convention of another name, it reads
`not-automated`. Either way its note names the convention.

## In a project

A project writes the same content as the `conventions:` section of its `project.yaml`, and every run
on its designs uses it with no flag. Teams sharing a vocabulary put it in a project of their own,
which the others name with `extends`, as
[Projects and designs](../../architecture/projects-and-designs/) shows. A `--conventions` file
replaces the project's section for one run.

## Tool-generated names are exempt by default

KiCad's `unconnected-(...)` and `Net-(...)`, and gEDA's and EDIF's `N$…` names, are stubs the tool
invented. They are exempt automatically, so a convention flags only names a person chose.

## Scope of a match

A pattern matches the **leaf** of a hierarchical name, so `/amp2/CTRL` is tested as `CTRL`, and one
convention works on every sheet.

## How a request replaces a convention

A run uses the built-in vocabulary and rules, plus exactly one convention, the first of these that
exists:

```mermaid
flowchart LR
  R["the request's --conventions"] -->|"none? then"| D["the design's own"]
  D -->|"none? then"| P["the project's conventions:"]
  P -->|"none? then"| S["the built-in vocabulary"]
```

A server has no convention of its own (agni issue 456). A design it holds reads under the lexicon
its read config names, and `lexicons/default` when nothing names one.

- **Replacing is not adding.** A request carries the whole convention it wants. If it wants the house
  rules plus its own, it sends both. That way a request can ask "what does this board look like
  under my vocabulary", and get exactly that.
- **A finding can disappear because its rule stopped running**, not because the design improved.
  The vocabulary bar says which convention the answers on screen came from.
- Only the convention is replaced. The built-in rules and `--profile-path` profiles stay. A
  request's `--intent-path` replaces the design's intent the same way.

### In the browser

- The **vocabulary** control in the top bar lists the convention files beside the open design.
  Picking one applies it to checks, the report and a review, and clears the findings on screen. A
  design whose project declares conventions offers none, since they're already in every run.
- The **Pack** panel, beside Rules, shows the open design's assignments, each with the layer that
  defines it, or a stored lexicon's or rule set's parts (agni issue 2423). Edits go into a draft that
  survives a reload. **Try here** runs the draft on the open design, **Try on every design** runs it on
  every stored design that uses the pack, and each changed claim, role or finding is a row that
  selects its entity. **Commit** writes a stored pack's next version, or downloads a linked pack's
  YAML. **Save YAML** writes a `project.yaml`.
- Below the pack sit the vocabularies, with each entry's source. Add or remove an entry, turn a
  vocabulary off, or switch rail inference, and **Try** shows the nets whose roles change and the
  findings that come or go, as `agni lexicon --try` does (agni issue 2473). **Apply** uses the draft
  for the session. Only **Save YAML** writes a file others see.
- **Colour by**, beside the find box, colours the drawing by one key, such as `domain` (agni issue
  2425). The eight most common values get a colour, a net with no value is grey, and a net whose
  claims disagree is hatched.

## Teach it your vocabulary

The lexicon tells the engine what names mean. Every value it reads is a **claim** on a net or a pin,
set by an **assignment**: a pattern that selects names, and the keys it sets on them. The engine's
own defaults are assignments too, in the default pack (`core/classify/defaultpack.yaml`).

{{ includeFile "figures/naming-assignment.svg" }}

### Assignments: keys from a name's parts

A house name often says more than one thing. `PMIC_IO_1V8` names a domain, a type and a voltage, and
one assignment reads all three (agni issue 2412):

```yaml
lexicon:
  assign:
    - name: rail-volts
      match: ['^(?P<domain>[A-Z]+)_(?P<type>IO|CORE|AUX)_(?P<volts>\d+V\d+)$']
      sets: {role: rail}
```

- Each named group sets the key it's named for. A `volts` group reads `1V8` as 1.8 V, widened to 1.71
  to 1.89 V by its key's tolerance.
- `sets` adds the same values to every net it selects.
- `name_is` selects one exact name in place of `match`. `exclude` takes a name back out.
  `tokens: true` matches each token of the name, as the pack's `voltage` does.
- A claim's producer is `assign:<name>`. A net keeps every claim, and
  [`net.property`](../../reference/relations/net.property/) lists them with their producers:

```
bin/agni query examples/properties-project/boards/rev-1/rev-1.tel 'net.property("PMIC_IO_1V8", ?k, ?v, ?s, ?p) => ?k, ?v, ?p'
```

**Which claim counts.** `overrides:` names assignments this one beats on the nets both select. The
beaten assignment's claims stay on the net, marked overridden, and don't count. `yields_to:` says the
same from the losing side. A project can't edit the default pack, so its assignments yield to the
pack's.

**Overlaps.** Two assignments setting one key to different values, with neither beating the other,
overlap (agni issue 2415). Say a project adds `rail-prefix`, a rail for every name starting with a
voltage. On `3V3_FB` the pack says `feedback`, neither claim counts, and every rail rule skips the
net. `assignment-overlap` reports it once, as an error:

```
[error] assignment-overlap: 12V_FB (role on 12V_FB, 3V3_FB: "feedback" (assign:feedback) and "rail" (assign:rail-prefix) both set it, and neither assignment overrides the other)
```

`yields_to: [feedback, switching]` on `rail-prefix` resolves it.
[`net.conflicting_property`](../../reference/relations/net.conflicting_property/) lists the
overlapping claims, and `agni explain --net 3V3_FB` marks each one's other side. Two assignments that
agree both count.

**Pins.** An assignment can select a pin of a part, when a board uses a pin differently from its
datasheet (agni issue 2417):

```yaml
lexicon:
  assign:
    - name: stb-gpio
      applies_to: pin
      pin: {part: SYN-CAN-DUAL, pin: STB}
      sets: {interface: GPIO}
```

It sets claims on that pin of every part with that part number. A `role` is a pin-table role:
`power_in`, `power_out`, `ground`, `input`, `output`, `bidirectional`, `passive` or `no_connect`.
`pin-claims-agree` reports where it differs from the datasheet, and
`examples/can-transceiver-project` shows one.

A load error names the assignment, for a missing name, a bad group or key name, an unknown role, a
`volts` that doesn't read, or an override naming no assignment.

### Keys: what an assignment may set

Every key needs a declared type (agni issue 2413). The engine declares `role`, `volts`, `bus`,
`pair`, `interface`, `signal` and `channel`, and `keys:` adds the house's own:

```yaml
lexicon:
  keys:
    domain: {type: string}
    type: {type: enum, values: [IO, CORE, AUX]}
```

| Type | Reads |
|---|---|
| `string` | any text |
| `enum` | one of its listed values, any case, stored in the listed spelling |
| `voltage`, `current` | a name's spelling, widened into a range by the key's `tolerance` (0.05 unless a pack sets one) |

So `PMIC_CORE_3V3` claims 3.135 to 3.465 V, and `volts-agreement` compares that range with an intent
row or a datasheet. A pack may set an engine key's tolerance, not its type. An undeclared key, or a
value of the wrong type, fails the load:

```
assignment rail-volts: sets key domain, which no keys block declares; declare it under keys: with its type
```

### The vocabularies

Each vocabulary is shorthand for patterns added to one of the pack's assignments:

```yaml
lexicon:
  net:
    rail:      { patterns: ["^HV_"] }        # added to the built-ins
    ground:    { patterns: ["^CHASSIS_"] }
    feedback:  { patterns: ["_FBK$"] }
    switching: { patterns: ["_HSD$"] }
    control:   { patterns: ["_SHDN$"] }
    gate_drive: { patterns: ["_VBOOST$"] }
    i2c:       { exclude: ["^DDC_"] }        # SDA/SCL by default, I2S lines excluded
    no_connect: { patterns: ["^OPEN_"] }     # NC_ and no_connect by default
    diff_pair:
      pairs:
        - { positive: "_PLUS", negative: "_MINUS" }  # _P/_N, _DP/_DN and +/- by default
    voltage:   { patterns: ["^(\\d+)P(\\d+)$"] }  # reads VDD_3P3 as 3.3V
    infer_rail_from_supply_pins: false       # on unless a convention turns it off
  pin:
    supply: { patterns: ["^PWR_"] }         # VCC/VDD/VIN... by default; VIN1A_D10, VBUS_DET excluded
    gate:   { patterns: ["^DRV$"] }
    source: { patterns: ["^SRC_"] }
    drain:  { patterns: ["^DRN_"] }
    exposed_pad: { patterns: ["^GND_PAD$"] }
    anode:     { patterns: ["^POS$"] }
    cathode:   { patterns: ["^NEG$"] }
    feedback:  { patterns: ["^FDBK[0-9]*$"] }
    switching: { patterns: ["^HSD[0-9]*$"] }
    cable_supply: { patterns: ["^VCABLE"] }  # ^VBUS by default; a name must be a supply pin too
    through_pair:
      pairs:
        - { a: "IO{n}_L", b: "IO{n}_H" }  # A{n}/B{n}, {n}A/{n}Y, SDA1/SDA2 and SCL1/SCL2 by default
```

- Patterns are RE2, case-insensitive, on the name's leaf, so `/DCDC/12V_SW` is tested as `12V_SW`.
- Patterns **add** to the built-ins. `replace: true` makes yours the whole vocabulary, and with no
  patterns it turns a role off.
- `exclude` takes a name back out, since RE2 can't say "SDA, but not `I2S0_RX_SDA`".
- A project's own `rail` pattern keeps the pack's overrides, so `12V_FB` stays feedback alone.
- Each role records why: the pattern that matched, or the supply pin an inferred rail feeds.
  `agni stats <design> --format json --mask design.nets` prints the reasons.

**`voltage`** reads the voltage a name states, one token at a time, splitting on anything but
letters, digits, `.` and `+`. So `VDD_3P3_EN` is `VDD`, `3P3` and `EN`. The first capture group is the
whole volts and the next one that matched is the fraction, so the built-in `^\+?(\d+)V(\d+)?$` reads
`3V3` as 3.3 and `12V` as 12. A name stating two voltages, such as `12V_TO_5V`, states none.
`rail-not-classified`, the absolute-maximum rules, `cap-voltage` and `net.nominal_voltage` read it.

The other vocabularies, briefly:

| Vocabulary | Reads | Notes |
|---|---|---|
| `net.negative_rail` | a rail below ground, such as `VEE`, `VNEG`, `-12V` | still a rail. `led-polarity` won't call an LED to VEE reversed (agni issue 1953) |
| `pin.feedback`, `pin.switching` | a regulator's own pins | a connector on a buck's output reads as an outlet |
| `pin.cable_supply` | supply pins fed from a cable's bus, such as `VBUS1` | must also match `pin.supply`, so `VBUS_DET` stays out (agni issue 1934) |
| `pin.anode`, `pin.cathode` | the diode family's pins | match the whole pin name, so `A/K` isn't read |
| `net.diff_pair` | a suffix pair | matched at the end of the name, longest wins, and the complement keeps its casing, so `usb_p` expects `usb_n`. Declared pairs need none (agni issue 1360) |
| `pin.through_pair` | two pins carrying one signal across a part | `agni walk` crosses only to the partner. `{n}` is a channel number, never on a connector (agni issue 1338) |

### Rails inferred from the pins they feed

The built-in `rail` patterns read a leading supply word (`VCC`, `VDD`, `VIN`), a `+`, a voltage such as
`3V3` or `P1V8`, `AVDD`-style supplies, `VTT` and `SUPPLY_` (agni issue 2012). `agni lexicon` prints
them all.

A rail named after what it feeds, such as `FAN_VDD`, needs a second sign. With
`infer_rail_from_supply_pins` on, the default, a net is a rail when:

- a later token of its name is a supply word, **and**
- it feeds a `power_in` pin of a fitted part that isn't a connector.

So `EN_VCC`, which feeds no supply pin, stays a signal. A pour on a signal layer is the other second
sign, so `TYPEC_VBUS` poured on copper is a rail, unless its name ends in `-` or the word is `VEE`.
A voltage-named rail such as `CSIA_3V3` isn't inferred, and `rail-not-classified` reports it.

### The four roles that mean "named after a rail, but not a rail"

A 12 V converter's nodes are named `12V_FB`, `12V_SW`, `12V_MODE1` and `12V_VDRV`. All match `rail`,
and none carries 12 V. Four roles override `rail` and `voltage` in the default pack, so these nets
are not rails and state no voltage (agni issue 2414).
[`net.overridden_property`](../../reference/relations/net.overridden_property/) lists the claims they
beat.

| role | typical suffixes | what it is | safe to probe? |
|---|---|---|---|
| `feedback` | `_FB`, `_VSENSE` | the divider tap setting the output | no, probing shifts regulation |
| `switching` | `_SW`, `_BOOT`, `_PHASE`, `_LX` | the power-stage node | no, highest dV/dt net on the board |
| `control` | `_EN`, `_MODE1`, `_SEL` | enable and configuration inputs | yes |
| `gate_drive` | `_VDRV`, `_VGATE`, `_GATE` | the gate driver's own supply, or a gate node such as `30V_GATE` | yes |

Probe-point rules skip the first two because probing them does harm, and the last two because they
aren't rails. A house that spells a switched output `3V3_SW` narrows `switching` with `replace`.

### Component classes

A part's class comes from its ref-des prefix (`R`, `TP`, `RT`), the words in its name and
attributes (`ferrite`, `tvs`, `crystal`), and its part-number family. The `class` block extends them:

```yaml
lexicon:
  class:
    thermistor: { prefixes: ["TH"] }         # your house writes TH12, not RT12
    zener:      { prefixes: ["Z"] }
    tvs:        { families: ["^acmeesd"] }   # a house part-number family the built-in list lacks
```

- **Families.** A part in a common ESD or TVS family (`TPD4E05U06`, `PESD5Z5.0F`, `USBLC6`, `SMAJ` and
  others) is a `tvs` whatever symbol it sits under. A pattern matches the start of a word, so
  `^cdsod323-t\d` can name a series after a hyphen. The bare words `tvs` and `esd` refine only a diode.
- **Prefixes** are the ref-des's leading letters, any case, added to the built-ins. Yours win, so a
  house that writes `F` for ferrites moves `F` off fuse. `exclude_prefixes` takes a built-in out:
  `diode: { exclude_prefixes: ["D"] }` for a house whose `D` parts are displays.
- The family tag follows the class, so a `TH12` is both a `thermistor` and a `resistor`.
- A connector facing another board of the same product isn't a class. Declare it in the design's
  [intent](../design-intent/), which replaced the `internal_connector` class.

Four mistakes fail the load rather than matching nothing: an unknown class (`unknown component class
"esd_array"`), a prefix with anything but letters, one prefix under two classes, and an excluded
prefix that isn't the class's own. A project can't declare a class of its own yet, and
DECISIONS.md records what would change that.

### Values written as a bare number

A capacitor marked `100` has no standard unit. Only a resistor's bare number is read, as ohms.
`value_unit` gives another class one:

```yaml
lexicon:
  value_unit:
    capacitor: pF        # a bare 100 on a capacitor is 100 pF
    inductor: uH
```

A prefix scales only a bare number, so `10u` is still 10 µF.

### Part numbers, makers, values and do-not-populate

`attribute` names the keys a part's number, maker, value and fitted flag are read from, and
`manufacturer` names a maker's other spellings:

```yaml
lexicon:
  attribute:
    mpn:          { keys: ["Manufacturer_No"] }   # MPN, Manufacturer_PN, Part Number and others by default
    manufacturer: { keys: ["Hersteller"] }        # Manufacturer, MFR and others by default
    value:        { keys: ["Wert"] }              # Value and three aliases by default
    dnp:          { keys: ["DNF"] }               # dnp by default
    dnp_values:   { keys: ["fit-no"] }            # yes, true, 1, y and DNP by default
  manufacturer:
    "Acme Power": { keys: ["ACME", "Acme Pwr"] }  # the other names a maker is stated under
```

- Keys match any case, in order, and the first non-empty one answers. Lists add to the built-ins
  unless `replace: true`.
- A part is unfitted when any `dnp` key holds a `dnp_values` value.
- A maker matches a datasheet entry by the name `manufacturer` gives it, so `TI` matches `Texas
  Instruments`. Legal words such as Inc. need no entry, and neither does a division such as Vishay
  Siliconix.
- A typo such as `Acme Semi` needs an entry. `agni lexicon <design> --makers` finds them and prints
  the entry to add (agni issue 2551):

```
note: 2 part(s) (U2, U10) name maker "Acme Semi" for AC1234-X; the datasheets have it only from Acme Semiconductor

To join them, add to the conventions file's lexicon:

lexicon:
  manufacturer:
    "Acme Semiconductor": { keys: ["Acme Semi"] }
```

A KiCad symbol's own fields, such as `Part Number`, `DNP` and `Description`, are read off the symbol
instance, and the component keeps only Value, MPN, Manufacturer, Footprint and Datasheet. Otherwise a
description like "card edge connector" would class an M.2 socket as a test connector.

## See how your names were read

`agni lexicon <design>` lists each vocabulary a run uses, with each pattern's source: built in, or
the one convention that won. A built-in switched off by `replace: true` is listed and marked.

`--net` says why one net has its roles, and `--try` reads the design again with another conventions
file and says what moves. Here the sensor's regulator output, `SENSOR_3V3`, is a rail only through
the design's own pattern. Without it, the I2C pull-ups to it stop counting:

{{ agniRun "content/guide/runs/lexicon.yaml" }}

- When the changes are the ones you meant, put the file in the project's `conventions:` section.
  A `--conventions` file reaches only `check`, `review`, `query` and `lexicon`.
- `agni lexicon <design> --format yaml` writes the whole effective vocabulary as a starting file.
- The `verify-lexicon` agent skill walks these commands with you on your own board, and its summary
  names none of the board's parts or nets.
  [Asking through an LLM](../asking-with-an-llm/#skills-for-your-coding-agent) says how to install it.

## Where to go next

- [Checks and reports](../checks-and-reports/): conventions findings read like any other, and
  `--fail-on` can gate on them.
- [CLI reference](../cli-reference/): the `--conventions` flag and `agni lexicon`.
