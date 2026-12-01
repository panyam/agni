## net.protect_step

### What it is

`net.protect_step(from, to)` yields one row per pair of nets a crossing part joins, where `to` is neither a supply rail nor bus-like. It is one step of the ESD discharge walk.

### For hardware engineers

The walk stops at a supply rail and at a ground or another bus-scale net. A discharge that reaches a rail meets the rail's own decoupling, and walking into it would visit half the board.

### For software engineers

Joins `component.net` across `net.protect_crossing`, keeping `to` out of `net.supply_rail` and `net.bus_like`. `net.protect_reach` walks it with `graph.closure`.

### Datalog

Where one step from a connector pin's net leads:

```
net.protect_step("USB_DP", ?to) => ?to
```
