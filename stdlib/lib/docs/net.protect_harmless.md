## net.protect_harmless

### What it is

`net.protect_harmless(component)` yields one row per part a discharge cannot damage: a passive, a TVS diode or a Zener.

### For hardware engineers

A TVS or a Zener is there to take the discharge, and a passive passes it on. So a net whose reach holds only these, plus one connector, has nothing to protect.

### For software engineers

`net.protect_passive` plus the `tvs` and `zener` classes of `component.class`.

### Datalog

The clamps on a net:

```
net.protect_harmless(?p), component.net(?p, "USB_DP"), component.class(?p, "tvs") => ?p
```
