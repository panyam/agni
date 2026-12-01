## net.zero_link_step

### What it is

`net.zero_link_step(from, to)` yields one row per pair of nets a zero-ohm link on exactly two nets joins, where `to` is not a ground.

### For hardware engineers

A 0 Ohm link that ties a rail's return to a chassis net does not make the ground part of the line, so the step never enters a ground.

### For software engineers

Joins `component.net` across `net.zero_ohm_link` and `component.net_count`, keeping `to` out of `net.ground`. `net.joined` walks it.

### Datalog

The nets one zero-ohm link away:

```
net.zero_link_step("SDA", ?to) => ?to
```
