## net.protect_connector

### What it is

`net.protect_connector(component)` yields one row per fitted connector a cable or a probe reaches: an exposed connector or a test connector, when it is not also harmless.

### For hardware engineers

The discharge comes in through a connector, so the walk allows one. A second connector on the same reach carries the discharge on to whatever mates with it, and the board cannot see that part.

### For software engineers

`component.exposed_connector` or the `test_connector` class, fitted, and not in `net.protect_harmless`.

### Datalog

The connectors a discharge can enter through:

```
net.protect_connector(?j) => ?j
```
