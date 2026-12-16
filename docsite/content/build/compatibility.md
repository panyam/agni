---
title: "Wire compatibility"
description: "What a client built against one agni release can rely on in later ones, how the gate holds the protos to it, and how a client checks the server it reached."
---
A team builds a tool against agni v0.7.0's protos, in TypeScript, Rust, Java or C++, and points it
at a shared `agni serve`. A month later the server is upgraded. This page says what the tool can rely
on then, and how the repo keeps that promise (agni issue 1629).

## What a release may change

The protos under `protos/agni/v1` are the contract. Every rpc's request and response is a message
there, and the CLI's `--format json` prints the same messages (C31).

| Release | May add | May remove or rename |
|---|---|---|
| A patch, such as v0.7.1 | an optional field or an rpc, which an older client ignores | nothing |
| A minor, such as v0.8.0 | fields, rpcs and services | a field or rpc deprecated in an earlier release, named under Breaking in the notes with its replacement |
| A new package, `agni.v2` | a change that cannot keep a field's number, type and name | nothing in `agni.v1`, which is served beside it |

The package `agni.v1` does not change within v0. The rules follow protobuf's, because old and new
clients meet on the wire. A field keeps its number, its type and its name. A JSON client reads the
name rather than the number. A removed field's number is reserved and never reused.

## How the gate holds the protos to it

{{ includeFile "figures/build-compatibility-deprecation.svg" }}

`make proto-check` runs `buf breaking` against the latest release tag, with the `FILE` rules in
`buf.yaml`. A pull request that renames `Snapshot.uri` fails, and the gate names the field and its
JSON name. The change has to keep the old field, mark it deprecated, and add the new one beside it.
CI fetches the tags. A checkout without them fails the check and says to fetch them.

Until agni has public clients, a removal may skip the deprecation release. `buf.yaml` then ignores
that one rule for that one file under `breaking.ignore_only`, and the ignore comes out once a later
release tag exists. agni 1660 removed `ir.Design.stackup` this way. The check tells buf to leave
out imports, so each proto is checked once, in its own module, where that module's ignores apply.

## Deprecating a field or an rpc

1. Add the replacement beside the old one, and have the server fill or answer both.
2. Mark the old one `[deprecated = true]` in the proto, and say in its comment what replaces it and
   from which release.
3. Name it in that release's notes.
4. Remove it in a later minor release, no sooner than one minor after the deprecation, with its field
   number reserved.

## How a client checks the server it reached

A client calls `ServerService.GetServerInfo` first. It answers the release the server was built from,
the package it speaks (`agni.v1`), and the optional features it has on:

| Feature | What it means |
| --- | --- |
| `grpc` | The server answers gRPC and gRPC-Web beside Connect, on the same port. |
| `snapshot_recovery` | A question on a snapshot the server evicted is answered after it ingests the snapshot again. |
| `snapshot_store` | The server keeps snapshot definitions across a restart (`--store`), so recovery works after one too. |
| `design_store` | The server keeps designs, so `CreateDesign` makes one (`--store`). |
| `design_files` | The server keeps a stored design's files, so `ImportDesignFiles`, `UpdateArtifact` and `LinkArtifact` write them (`--store` and `--uploads`). |
| `design_import` | The server copies a commit of a GitHub repo into a design (`ImportDesign`). |
| `prepare_on_demand` | A `--role serve` host passes `SnapshotService.PrepareSnapshot` on to ingest (`--ingest-url`). |
| `auth` | The server asks every caller who they are (`--auth`). |
| `mcp_open`, `mcp_oauth` | The server answers MCP over HTTP, open or behind OAuth. |

A client tests for a feature by name rather than comparing versions. Configuration can turn a feature
off, such as `snapshot_store` on a server with no `--store`, and the client does not mistake that for
the server's age. A client that needs a missing feature says so at once, rather than failing at its
first call.
