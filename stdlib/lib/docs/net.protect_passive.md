## net.protect_passive

### What it is

`net.protect_passive(component)` yields one row per part that carries a passive class: a resistor, capacitor, inductor, ferrite, fuse, thermistor or test point.

### For hardware engineers

A passive part passes a discharge on or soaks it up, and nothing in it breaks the way an IC input does. The discharge walk crosses passives and counts them as harmless.

### For software engineers

One clause per class over `component.class`, so a part answers when any of its class tags is passive. A ferrite answers through `ferrite` and through `inductor`.

### Datalog

Every passive on a net:

```
net.protect_passive(?p), component.net(?p, "SDA") => ?p
```
