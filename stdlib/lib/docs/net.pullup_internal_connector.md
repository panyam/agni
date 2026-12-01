## net.pullup_internal_connector

### What it is

`net.pullup_internal_connector(net, connector)` yields one row per connector on a line that the design declares internal.

### For hardware engineers

A module socket such as a Jetson board-to-board connector carries the line to a module that may hold the pull-up, and the baseboard alone cannot say. `i2c-pull-up` steps down on such a line and names the connectors (agni issues 1911, 1956). A connector a cable plugs into stays judged.

### For software engineers

A `net.pullup_part` of class `connector` that `component.exposed_connector` leaves out, which is how a design's `exposure: internal` intent reads. `check.PullUpOffBoard` names the connectors in natural order.

### Datalog

The lines that leave the board through a module socket:

```
net.pullup_internal_connector(?n, ?j) => ?n, list(distinct ?j)
```
