## net.pullup_lone_part

### What it is

`net.pullup_lone_part(net, component)` yields one row per line with exactly one `net.pullup_part` and at least one fitted test point, naming that part.

### For hardware engineers

A multiplexer's unused channel is one case. No second device uses the bus, so nothing on it needs a pull-up, and `i2c-pull-up` steps down (agni issues 1911, 1956).

### For software engineers

Counts the distinct `net.pullup_part` rows per line and requires a fitted `test_point` on one of the `net.joined` nets.

### Datalog

The lines only one part uses:

```
net.pullup_lone_part(?n, ?p) => ?n, ?p
```
