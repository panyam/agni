---
title: "net.unfitted_strap_pair"
description: "A net with both strap positions drawn and neither fitted, naming the resistor up and the one down. Floating is then a position the designer chose, and only the part's datasheet says it is valid."
---

### What it is

`net.unfitted_strap_pair(net, up, down)` holds when an unfitted resistor runs from the net to a
supply rail and a second unfitted resistor runs from it to ground. One row per such pair, so a net
with two of each answers four times.

### For hardware engineers

The designer drew both strap positions and fitted neither, so floating is one of the strap's
positions. A four-level input such as a TUSB1046 EQ pin reads a floating pin as its own level, and
only the part's datasheet says whether that level is valid. `floating-input` reads this member and
answers not-considered, naming the two resistors (agni issue 1916). An input with one unfitted pull
and nothing on the other side is not this case, and still floats.

### For software engineers

A self-join of `net.unfitted_pull` on the net, one side `up` and the other `down`. A Go rule
groups the rows by net and names the first pair in natural ref-des order.

### Datalog

Every strap left floating on purpose:

```
net.unfitted_strap_pair(?n, ?up, ?down) => ?n, ?up, ?down
```

### How it is defined

`net.unfitted_strap_pair(n: net, up: component, down: component)`, a derived relation in the `net` module, defined in Datalog in [`stdlib/lib/net.dl`](https://github.com/panyam/agni/blob/main/stdlib/lib/net.dl). In a clause, a bare name is another member of the same module and a dotted name is a full path.

```
unfitted_strap_pair(?n: net, ?up: component, ?down: component) :- unfitted_pull(?n, ?up, "up"), unfitted_pull(?n, ?down, "down");
```

`agni query --relations net.unfitted_strap_pair` prints the same definition. [Adding a library member](../../../build/library-member/) explains how the library is built.
