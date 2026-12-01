## net.joined

### What it is

`net.joined(net, other)` yields one row per net joined to `net` through zero-ohm links, any number of them, the net itself included.

### For hardware engineers

It is one circuit node as the netlist splits it. A pull-up placed on the far side of a 0 Ohm link still pulls the line up.

### For software engineers

The net itself, plus `graph.closure("zero_link_step", ?n, ?o, 1, 0, _)`, which walks with no depth limit.

### Datalog

Every net that makes up one line:

```
net.joined("SDA", ?o) => ?o
```
