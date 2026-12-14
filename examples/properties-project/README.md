# Properties exercise project

Mission #2409 asks where a net's name, its intent and its circuit disagree. `make -C exercises
properties` walks the mission's steps over this project (agni issue 2410). Every name and part
number in it is invented.

The board runs from a battery. VBAT feeds U1, a boost converter that makes `PMIC_MAIN_12V0`. U2 bucks
that to `PMIC_CORE_3V3`, and U3, an LDO, makes the IO rail for U4's VDDIO pin. `12V_SW` and `12V_FB`
are U1's switching node and feedback tap, and `3V3_SW` and `3V3_FB` are U2's. Each feedback and
switching net is named after the rail it makes, so a rail pattern that matches a leading voltage
overlaps the feedback and switching patterns.

| Revision | U3 | IO rail | What it tests |
|---|---|---|---|
| `boards/rev-1` | SYN-LDO-1V8 | `PMIC_IO_1V8` at 1.8 V | The baseline. Name, intent and datasheet agree. |
| `boards/rev-2` | SYN-LDO-3V0 | `BLAH_3V0` at 3.0 V | A rename. Intent keyed by name loses the rail. |
| `boards/rev-2b` | SYN-LDO-3V0 | `PMIC_IO_1V8` at 3.0 V | A new regulator under the old name. Only the datasheet says 3.0 V. |

The three netlists differ only in U3's part number, its description, and, in rev 2, the IO rail's
name. Each `design.yaml` carries the same `intent:` section, copied forward from rev 1.

`params/` seeds the regulators U2 and U3 from synthetic datasheets. U3's pin table names VOUT, pin
5, as its power output, so its output row lands on the IO rail as a datasheet volts claim with a
range (agni issue 2418). On rev 1 that is SYN-LDO-1V8's 1.76 to 1.84 V, which agrees with the 1.8 V
in the name. On rev 2b it is SYN-LDO-3V0's 2.94 to 3.06 V under the same name, and the
`volts-agreement` rule reports it. U2 is a buck, whose output leaves through L2 rather than a pin,
so `PMIC_CORE_3V3` has name claims only. Intent rows become claims with agni issue 2416.

`project.yaml` adds one rail pattern, `_[0-9]+V[0-9]$`, so the function-first rail names read as
rails. The built-in rail pattern `^[0-9]+V` also matches `12V_FB` and `3V3_FB`, and so does the
built-in feedback pattern `_FB$`. The default pack's feedback assignment overrides rail and voltage,
so those nets are feedback alone, and the beaten claims stay on them, marked (agni issue 2414).

`project.yaml` also adds an assignment, `rail-volts`. Its named groups read a house name's three
parts, so `PMIC_IO_1V8` gets `domain` PMIC, `type` IO and `volts` 1.8, each with `assign:rail-volts`
as its producer (agni issue 2412).

A second assignment, `elephant`, states a net's properties by hand. `MY_HAPPY_ELEPHANT` brings in an
external 8.2 V supply on J2, and nothing in its name says so. The assignment selects that one net
with `name_is` and sets `role` rail, `domain` power, `type` IO and `volts` 8.2, each with
`assign:elephant` as its producer. `name_is` matches the exact name, so renaming the net drops the
claims.

Try it from the repo root after `make agni`.

```
bin/agni query examples/properties-project/boards/rev-1/rev-1.tel 'net.property("PMIC_IO_1V8", ?k, ?v, ?s, ?p) => ?k, ?v, ?p'
bin/agni query examples/properties-project/boards/rev-1/rev-1.tel 'net.property("MY_HAPPY_ELEPHANT", ?k, ?v, ?s, ?p) => ?k, ?v, ?p'
bin/agni query examples/properties-project/boards/rev-1/rev-1.tel 'net.overridden_property(?n, ?k, ?v, ?p, ?by) => ?n, ?k, ?by'
bin/agni lexicon examples/properties-project/boards/rev-1 --net PMIC_IO_1V8
bin/agni explain examples/properties-project/boards/rev-2b --net PMIC_IO_1V8
bin/agni explain examples/properties-project/boards/rev-1 --net PMIC_CORE_3V3
bin/agni explain examples/properties-project/boards/rev-1 --pin U3.VOUT
bin/agni explain examples/properties-project/boards/rev-2b --claims 'key = "volts" AND disagrees'
bin/agni check examples/properties-project/boards/rev-2
bin/agni check examples/properties-project/boards/rev-2b
bin/agni query examples/properties-project/boards/rev-2b 'net.reading("PMIC_IO_1V8", "volts", ?r, ?t, ?v, ?p) => ?r, ?v, ?p'
```

`agni explain` lists rev 2b's PMIC_IO_1V8 claims with the layer that made each: the default pack, the
project's convention, the intent and U3's datasheet. Its agreement line says the intent's 1.8 V
disagrees with the datasheet's 2.94 to 3.06 V. `--claims` lists the same four volts claims from the
whole board (agni issue 2420).

On rev 1, PMIC_CORE_3V3 gets a datasheet claim from U2, the SYN-BUCK-3V3 buck. Its params seed no pin
table. Its SW pin drives L2, L2's far side is PMIC_CORE_3V3, and R3 joins that net to U2's FB pin. The
claim is 3.25 to 3.31 V, and the name, the intent and the datasheet agree (agni issue 2462).

The query reads the board folder, so the project's `params/` load. `effective` reads 3 V from the
datasheet, `max` reads 3.06 V from it, and `min` reads 1.8 V from the name.

The same datasheet claims can come from a server's corpus. `agnids params serve`, the datasheet
service's read side, serves this project's `params/` over `PartSpecService`, and `agni serve --datasheets` reads it, as it would read a datasheet
service (agni issue 2474). A design in a project without its own `params:` then gets U2's and U3's
claims from the served folder.

```
bin/agnids params serve examples/properties-project/params
bin/agni serve --datasheets http://127.0.0.1:8090
```

The project's `keys:` block declares `domain` and `type`, the two keys its assignments set beyond the
engine's own (agni issue 2413). Without it the project fails to load, naming `rail-volts` and the key.
A name's voltage is a range by its key's tolerance, so PMIC_IO_1V8's name claims 1.71 to 1.89 V.

In the viewer, Properties lists a selected net's claims, and a claim's source opens its assignment in
the Pack panel (agni issues 2423 and 2424). There, giving `rail-prefix` a `yields_to` and pressing Try
lists the claims that change, as `CompareAssignments` does. `web/browser/pack-walk.spec.ts` walks both.
