---
title: "Use it"
description: "Run Agni on a design: checks, diff, query, naming, datasheets."
---

These guides are for people who use Agni on a design. You do not need to read any Go.

Each page here documents one feature on its own, so reach for them when you already know the name
of the thing you need. If you are starting from nothing, the [tutorials](../tutorials/) take one board
from first read through to a house checklist gating CI, adding one capability at a time.

- **[Getting started](getting-started/)** takes you from install to your first check and its report.
- **[Concepts](concepts/)** maps the ideas behind the tool back to bench intuition.
- **[Projects and designs](projects/)** lays out the two files that let every command find your config.
- **[Trying agni on your own boards](trying-agni/)** runs a release from one compose file, walks the guided trial, and sends back a report that holds nothing from your design.
- **[Checks and reports](checks-and-reports/)** runs the rule catalog and explains its findings.
- **[Comparing revisions](comparing-revisions/)** diffs two revisions as a schematic redline.
- **[Beside an older comparison tool](older-comparison-tools/)** explains the rows where a semantic diff and a netlist-export spreadsheet disagree.
- **[Querying](querying/)** searches a design as data, with every answer cited.
- **[Asking through an LLM](asking-with-an-llm/)** points Claude Code or any MCP client at agni, so a model asks the questions and every answer comes back as cited rows.
- **[Naming conventions](naming-conventions/)** encodes house style and checks it on every export.
- **[Interface profiles](interface-profiles/)** declares a bus's signals and checks every design against it.
- **[Design intent](design-intent/)** declares what a board is supposed to contain, and catches it drifting.
- **[Datasheets](datasheets/)** compares a design against a part's real limits.
- **[Cross-probing a schematic and its board](cross-probing/)** opens the board beside the schematic, and the board turns to each part's side.
- **[Seeing the board's layer stack](board-stack/)** draws the board's layers apart, so you can see which inner layer carries a net and which layers a via joins.
- **[Running the server](running-the-server/)** brings the viewer up with Docker over your mounted designs.
- **[Keeping designs on a server](server-designs/)** keeps designs, revisions and runs in its store, linked to their repos.
- **[Sharing a server and signing in](server-sign-in/)** runs one server for a team, with TLS and sign-in.
- **[A server's performance](server-performance/)** covers kept reads, replicas, memory and request time.
- **[Deploying](deploying/)** takes an admin from a fresh machine or cluster to agni against their own GitHub Enterprise Server.
- **[Sizing a server](sizing-a-server/)** measures what serving your own boards costs, with a report that holds nothing from them, and turns it into a pod's memory.
- **[CLI reference](cli-reference/)** lists every command and flag.
