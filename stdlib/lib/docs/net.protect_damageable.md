## net.protect_damageable

### What it is

`net.protect_damageable(component)` yields one row per fitted part a discharge could damage: every part on a net that is neither harmless nor a connector the walk allows, a virtual power symbol aside.

### For hardware engineers

An IC, an LED and a part with no class all count. So does a connector declared internal, since the module across it holds parts the board cannot see.

### For software engineers

A part on some net that `component.dnp`, `net.protect_harmless` and `net.protect_connector` all leave out, and whose ref-des does not start with `#`.

### Datalog

The parts a discharge into a net could reach and damage:

```
net.protect_reach("USB_DP", ?o), component.net(?p, ?o), net.protect_damageable(?p) => ?p
```
