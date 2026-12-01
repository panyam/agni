## net.protect_crossing

### What it is

`net.protect_crossing(component)` yields one row per part the ESD discharge walk crosses: a fitted part on exactly two nets that is a passive other than a test point, or a net tie.

### For hardware engineers

A series resistor, a ferrite or an AC-coupling capacitor sits between a connector pin and what it feeds. A fast edge goes through all three, so the walk crosses them. A test point is a pad with one side, so it is no crossing.

### For software engineers

Reads `net.protect_passive`, `component.class`, `component.dnp` and `component.net_count`. A part on three nets is no crossing, since the walk could not tell which side the edge leaves by.

### Datalog

The parts the walk can cross:

```
net.protect_crossing(?p) => ?p
```
