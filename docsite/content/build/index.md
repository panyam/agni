---
title: "Build on it"
description: "Extend, embed and verify the engine, from new readers and rules to the gate and the evidence habits."
---

These guides are for people extending Agni. Most assume you read Go.

- **[Adding a format reader](format-reader/)** shows how to wire a new EDA format into the neutral IR.
- **[Authoring a check rule](check-rule/)** follows one rule from a checklist item to a shipped rule.
- **[Circuit shapes a rule steps down on](circuit-shapes/)** lists the shapes the built-in rules
  recognise before they judge a net, and the reason each verdict gives.
- **[Adding a library member](library-member/)** covers the derived relations agni ships in Datalog,
  when a question belongs there, and the edits that ship one.
- **[Extending and embedding the engine](extending/)** builds a private module with your own readers and
  house rules, depending on the public engine without forking it.
- **[Calling agni from another language](other-languages/)** covers the typed Python client over the
  CLI or a server, and what the same contract offers any other language.
- **[Writing an agni client](client-contract/)** says what a client in any language does against a
  shared server, and how the wire fixtures prove it.
- **[Drawing a board from agni](board-geometry/)** says how a front end in any language reads a
  board's geometry page by page, and what each message means.
- **[What a front end decides for itself](front-end-rules/)** lists what the server answers for a
  front end, and writes out the rules it applies itself: picking, highlighting, choosing sheets and
  drawing the stack in depth.
- **[Wire compatibility](compatibility/)** says what a client built against one release can rely on in
  later ones, and how a client checks the server it reached.
- **[Driving an embedded viewer](embedding-the-viewer/)** frames the viewer in your own page and moves
  it over postMessage, and gives the contract for what a link carries.
- **[Native verification](native-verification/)** checks a reader against the format's own EDA
  tool as an oracle.
- **[Live reload on your machine](dev-loop/)** runs the ingest and serve roles behind a dev ingress over
  a shared Postgres, and rebuilds and restarts them on each edit.
- **[A team's install on your machine](team-install/)** runs agni's chart on kind the way a team's
  server runs, seeded from agni-samples, and reloads a change into it without an image build.
- **[Running the gate](the-gate/)** says what `make testall` covers, and the three ways it reads
  green when it is not.
- **[Evidence](evidence/)** is about measuring, testing, and the habits that keep a result falsifiable.
