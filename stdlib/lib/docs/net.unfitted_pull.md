## net.unfitted_pull

### What it is

`net.unfitted_pull(net, resistor, dir)` yields one row per resistor marked do-not-populate that runs
from the net to ground (`dir` is `down`) or to a supply rail (`dir` is `up`). A supply rail is a net
`net.supply_rail` holds for and that is not ground.

### For hardware engineers

A strap is a resistor footprint that sets a pin's level, and a designer often draws both
positions and fits one. This member lists the positions the build leaves empty.
`net.unfitted_strap_pair` pairs them.

### For software engineers

A join of a resistor's two `component.net` rows, with the far net classified by `net.ground` or
`net.supply_rail`. A resistor on three nets can answer twice.

### Datalog

Every unfitted pull-up:

```
net.unfitted_pull(?n, ?r, "up") => ?n, ?r
```
