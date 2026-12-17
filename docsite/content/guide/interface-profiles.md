---
title: "Interface profiles"
description: "Declare an interface's signals and what must be true of them, and check enforces that reading wherever the interface appears."
---

A {{ explainable "bus" }} has a fixed structure. CAN is a CANH/CANL {{ explainable "differential-pair" "pair" }} with a
{{ explainable "termination" }} resistor across it, driven by a {{ explainable "transceiver" }} with
TXD and RXD. I2C is SCL and SDA, both pulled up.

An interface profile writes that structure down as YAML, and the engine compiles it into check
rules. agni ships profiles for SPI-NOR, eMMC, SD, CAN, LIN, A2B, PCIe, SGMII and MDIO. Your own go
in a directory you hand to `--profile-path`.

## Write a profile

I2C is not a built-in. It has two signals, both needing a {{ explainable "pull-up" }}:

```yaml
# profiles/i2c.yaml
name: I2C
signals:
  - {name: SCL, suffix: SCL, pullup: true, anchor: true}
  - {name: SDA, suffix: SDA, pullup: true}
requirements:
  - {type: signal-missing}
  - {type: missing-pullup}
  - {type: signal-dangling}
```

Point `check` at the directory. `--tag profile=I2C` narrows the run to this profile's rules:

{{ agniRun "content/guide/runs/profile-i2c.yaml" }}

Each requirement became one rule, and the last line shows all three ran. With the pull-ups
fitted, they run and report nothing:

{{ agniRun "content/guide/runs/profile-i2c-clean.yaml" }}

```mermaid
flowchart LR
    subgraph d["i2c.yaml"]
      S["signals<br/>SCL: anchor, pullup<br/>SDA: pullup"]
      R["requirements<br/>signal-missing<br/>missing-pullup<br/>signal-dangling"]
    end
    R --> C["compile,<br/>once at load"]
    C --> R1["profile-overlay/<br/>i2c-signal-missing"]
    C --> R2["profile-overlay/<br/>i2c-missing-pullup"]
    C --> R3["profile-overlay/<br/>i2c-signal-dangling"]
    R1 --> D["each rule binds<br/>its signals to nets<br/>by net name"]
    R2 --> D
    R3 --> D
    S -.->|"the matchers"| D
```

The requirements decide how many rules there are. The signals decide what each one looks at.

Each source of profiles has its own rule namespace:

| Profile from | Rule name |
|---|---|
| shipped with agni | `profile/<name>-missing-pullup` |
| `--profile-path` | `profile-overlay/<name>-missing-pullup` |
| a request's `AnalysisConfig.profile_uris` | `request-profiles/<name>-missing-pullup` |

Asking for a request profile's rule as `profile/<name>-missing-pullup` runs nothing and reports no
error today (#905).

## The shape of the file

| key | what it is |
|---|---|
| `name` | used in rule names, finding messages and the `profile` tag |
| `signals` | the roles, each a `name` (e.g. `SCL`) and one matcher |
| `requirements` | the checks, each naming a registered type |
| `host` | optional, binds the interface to the component that declares it |
| `instance` | optional, `anchor_stem` judges each bus on its own ([One bus at a time](#one-bus-at-a-time)) |
| `excludes` | optional, only with `instance`, signals that mark a bus as another interface |

`host` takes `{attr: <key>, value: <val>}` to match a component attribute (`interface=CAN`), or
`{class: <device-class>}` to match a part's datasheet class, or both. The class form needs
[`--datasheets`](../datasheets/), and finds nothing without it.

## The four matcher forms

A signal is found by net name, and declares exactly one of these:

| form | example | when to use it |
|---|---|---|
| `suffix` | `suffix: _CANH` | the readable default. The role is the tail of the net name. |
| `prefix` + `suffix` | `prefix: PCIE_`, `suffix: _TXP` | the tail is shared with a foreign bus, and a bus prefix tells them apart. |
| `glob` | `glob: ETH_SW*_A_H` | the identity is in the head of the name and the tail is not distinctive. |
| `regex` | `regex: ^ETH_SW\d+_P\d+_.*_H$` | multi-instance naming a glob cannot express. RE2, not auto-anchored, so anchor it yourself. |

- A `glob` follows `str.glob`'s SQLite rules, so a literal `[` is written `[[]` (see
  [Querying](../querying/#find-something-by-name)).
- Prefix and suffix together count as one form, and both must match.
- Two forms on one signal is an error.

KiCad puts the sheet path in a net's name, as in `/host/PCIE_TXP`. A prefix matches the start of
the whole name or the part after the last slash, so `prefix: PCIE_` matches it. A sheet called
`PCIE_X` does not make its nets match. A glob or regex sees the whole name, sheet path included.

## Requirements

| type | what it checks | params |
|---|---|---|
| `signal-missing` | every declared signal appears on a bus that is in use | |
| `host-incomplete` | a declared host is wired to all of the interface's signals | |
| `missing-pullup` | a signal marked `pullup: true` reaches a {{ explainable "rail" }} | |
| `signal-dangling` | a signal net has at least two connections | |
| `termination` | a terminating device bridges the bus pair | `high`, `low` |
| `esd` | a signal leaving through a connector has an ESD clamp | |

Only `termination` takes params. They name the two bridged net-name suffixes. The shipped CAN
profile is the worked example, and the file below is the built-in itself:

```yaml
# stdlib/profiles/builtins/can.yaml
name: CAN
host: {attr: interface, value: CAN}
signals:
  - {name: CANH, suffix: _CANH, anchor: true}
  - {name: CANL, suffix: _CANL}
  - {name: TXD,  suffix: _TXD}
  - {name: RXD,  suffix: _RXD}
requirements:
  - {type: signal-missing}
  - {type: host-incomplete}
  - {type: termination, params: {high: CANH, low: CANL}}
  - {type: signal-dangling}
  - {type: esd}
```

Any other param key fails at load with the accepted keys listed, so a typo such as `lo:` is an
error.

### Two requirements of one type

A multi-drop bus with two termination pairs needs two `termination` requirements. Give each an
`id`:

```yaml
requirements:
  - {id: pair-a, type: termination, params: {high: AH, low: AL}}
  - {id: pair-b, type: termination, params: {high: BH, low: BL}}
```

These compile to `<profile>-termination-missing-pair-a` and `-pair-b`, and a review item selects
one with `requirement: pair-a`. Load refuses two requirements of one type without ids. An id is
lowercase letters, digits, `-` and `_`.

## A profile with no host

For exported boards nobody will annotate, copy the shipped MDIO profile. It declares no `host:`.

```yaml
name: MDIO
signals:
  - {name: MDIO, regex: '(?i)(^|[^A-Z])MDIO([^A-Z]|$)', pullup: true, anchor: true}
  - {name: MDC,  regex: '(?i)(^|[^A-Z])MDC([^A-Z]|$)'}
requirements:
  - {type: signal-missing}
  - {type: missing-pullup}
  - {type: signal-dangling}
```

Its rules gate on the in-use test below, not on a host part, so it evaluates on any board with
conventionally named nets.

- **MDIO carries `pullup` and MDC does not.** MDIO is open-drain and undriven between frames, and
  IEEE 802.3 clause 22 calls for a pull-up. MDC is a push-pull clock. Put `pullup` only on signals
  that float when nobody drives them, or reviewers learn to ignore the failures.
- The patterns need a non-letter on each side, so `MDCLK` does not match `MDC`. RE2 has no
  lookaround, so the boundary is written as character classes.
- A profile finding names only the net. The built-in I2C rule also names the resistor and rail it
  walked through (agni issue 516).

## The anchor, and when a profile decides it is looking at your board

A board with no CAN is not a board with a broken CAN bus. Two gates decide whether a profile
reports:

- The **in-use gate** wants at least two distinct signals to appear as nets. One match is not
  evidence, since a design has many `_CS` nets.
- You mark one signal `anchor: true`. This **anchor** is always present when the interface is.
  Completeness is reported against it: `CAN interface (anchored at net CAN_CANH) is missing
  required signal RXD`. At most one signal may be the anchor, and a profile with none generates no
  completeness rule.

```mermaid
flowchart TB
    A["every signal matched<br/>against every net name"] --> B{"two or more distinct<br/>signals matched?"}
    B -->|no| S["silent: no interface<br/>on this board"]
    B -->|yes| C{"an anchor declared,<br/>and its net present?"}
    C -->|no| E["pull-up and dangling<br/>rules evaluate, but no<br/>completeness finding"]
    C -->|yes| F["those, plus missing<br/>signals reported<br/>against the anchor net"]
```

## One bus at a time

Without an `instance` key, every matching net on the design is one interface. Two buses sharing
suffixes, such as an SD slot next to an eMMC, then lend each other signals.

`instance: anchor_stem` splits the design into buses:

{{ includeFile "figures/interface-profiles-anchor-stem.svg" }}

1. Each net the anchor matches founds a bus, named by the net less the anchor's suffix. `SD2_CMD`
   founds `SD2`.
2. A `suffix` signal joins when its net is exactly the stem plus the suffix (`SD2_CLK`).
3. A `glob` or `regex` signal joins when its net matches and starts with the stem plus the anchor
   suffix's first character, so bus `SD` never takes `SD2_DATA0`.
4. Every gate, check and the coverage panel run per bus, against that bus's anchor.

`excludes` lists signals that mark a bus as some other interface. An SD card shares eMMC's names,
so the shipped eMMC profile excludes a card detect line:

```yaml
# stdlib/profiles/builtins/emmc.yaml
instance: anchor_stem
signals:
  - {name: CMD,  suffix: _CMD, pullup: true, anchor: true}
  - {name: DAT0, regex: '_DATA?0$'}
  # ...
excludes:
  - {name: CD, regex: '_(CD|CD_B|CD_N|CDn|nCD|DET)$'}
```

- A bus carrying an excluded signal is not in use. Nothing on it is required or judged, and a
  review item bound to the profile reads it as absent.
- The shipped SD profile excludes an eighth data line and a reset, the marks of an eMMC.
- An `instance` key needs an anchor declared by `suffix`.
- Every requirement runs per bus, so one bus's terminator never clears another. `esd` judges a line
  only on a bus in use.
- A review item bound to the profile reads every bus in use together, as DECISIONS.md records.

## Re-bind a built-in instead of re-writing it

When only the net naming differs, a naming map re-binds the roles:

```yaml
# profiles/can.yaml
override: CAN
suffixes:
  CANH: _CAN_P
  CANL: _CAN_N
```

Unmapped roles, requirements, host binding and anchor come across unchanged. The profile replaces
the built-in's rules, and the CLI says so on stderr:

```
note: profile-overlay supersedes 5 rule(s): profile/can-signal-missing, profile/can-host-incomplete, profile/can-termination-missing, profile/can-signal-dangling, profile/can-esd-missing
```

Running both would report each re-bound role as missing. [Extending and embedding the engine](../../build/extending/) covers the mechanism.

## Where the flag reaches

`agni check` and `agni review` accept `--profile-path`. A server reads a design's profiles from its
project or its rule sets, and the viewer's interface-coverage matrix gives each one a row (agni
issues 838, 456).

## What the tooling tells you when the declaration is wrong

A profile that cannot do what it says is refused at load. The error names what was available.

<details>
<summary>The load-time refusals, verbatim</summary>

A key not in the `ProfileDef` schema (`protos/agni/v1/checks/ruledef.proto`):

```
error: profiles: i2c.yaml: profile: line 3: unknown key "pull_up" in "signals[0]" (known: anchor, glob, name, prefix, pullup, regex, suffix)
```

An unregistered requirement type:

```
error: profiles: i2c.yaml: profile "I2C": unknown requirement type "pullup" (known: esd, host-incomplete, missing-pullup, signal-dangling, signal-missing, termination)
```

A requirement missing a param it cannot work without:

```
error: profiles: mybus.yaml: profile "MYBUS": requirement "termination": needs the low param, naming the two bridged net-name suffixes (e.g. high: _CANH, low: _CANL); got map[high:_H]
```

A param the requirement's type does not accept:

```
error: profiles: mybus.yaml: profile "MYBUS": requirement "termination": unknown param lo; the termination requirement takes: high, low
```

Two requirements of one type with no ids to tell them apart:

```
error: profiles: mybus.yaml: profile "MYBUS": two requirements of type "termination"; give each an "id" so they compile to two rules
```

A signal declaring more than one matcher form:

```
error: profiles: mybus.yaml: profile "MYBUS": signal "H" declares 2 matcher forms: set exactly one of suffix/prefix, glob, or regex
```

</details>

A matcher that is only too loose depends on the board, so `check` and `review` warn about it
against the design. `review` over several designs prefixes each warning with its design. A signal
claiming an implausible share of the nets:

```
warning: profile "ETH100": signal "AP" (regex "_H") matches 8 of 32 nets (25%). The matcher looks too broad to name one role; narrow it with a prefix, a glob, or an anchored regex
```

A profile that cannot tell two of its own roles apart:

```
warning: profile "MYBUS": signals "DATA" and "CLK" both match net "CAN_CANH". The profile cannot tell these two roles apart, so whichever rule runs first claims the net
```

The share warning fires at 8 or more nets and a quarter or more of the design. A board with 16
LIN channels can match more than that correctly, so a profile can raise its own bar. A field left
out keeps its default:

```yaml
over_broad: {share: 0.5, floor: 20}
```

Neither warning is a finding. They go to stderr, never change the exit code, and are left out of
`--format json`.

## What a profile cannot do

A suffix-named profile fires only on designs that follow that naming. Rename the nets, and the
interface goes invisible without a word. A `host` binding anchors the check whatever the nets are
called. When the naming is only different, a naming map is the cheaper fix.

## Where to go next

- [Checks and reports](../checks-and-reports/) reads profile findings like any other, and
  `--fail-on` can gate on them.
- [Extending and embedding the engine](../../build/extending/) ships profiles in your own module.
- [CLI reference](../cli-reference/) documents `--profile-path`.
- [How a rule gets written](../../architecture/rules-and-checks/#how-a-rule-gets-written) places a
  profile among the four ways to author a rule.
