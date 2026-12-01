## net.protect_harmed

### What it is

`net.protect_harmed(net)` yields one row per net whose discharge reach holds a part that `net.protect_damageable` names, or a second connector.

### For hardware engineers

It is the opposite of `net.nothing_to_protect`, and it names the nets an ESD rule goes on to judge.

### For software engineers

Two clauses. One joins `net.protect_reach` to `net.protect_damageable`, and one counts the distinct connectors on the reach and holds when there are two or more.

### Datalog

The connector-facing nets with something to protect:

```
net.connector_signal(?n), net.protect_harmed(?n) => ?n
```
