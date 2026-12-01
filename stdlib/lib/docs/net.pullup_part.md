## net.pullup_part

### What it is

`net.pullup_part(net, component)` yields one row per fitted part on a net or on a net `net.joined` joins to it, leaving out virtual power symbols, the zero-ohm links themselves and test points.

### For hardware engineers

These are the parts that use a bus line. A test point probes the line and uses nothing, and a jumper is part of the wire.

### For software engineers

Joins `net.joined` to `component.net`, then drops `component.dnp`, a `#` ref-des, `net.zero_ohm_link` and the `test_point` class.

### Datalog

The parts on an I2C line:

```
net.pullup_part("SDA", ?p) => ?p
```
