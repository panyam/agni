import { describe, it, expect } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { fromBinary, toBinary } from "@bufbuild/protobuf";
import { BoardStackKeysSchema, BoardStackViewSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { joinStack } from "./boardstack.js";

// The Go twin (core/render/boardstackkeys_test.go, TestStackJoinTwin): the Jetson cut's stack as read,
// what its schematic adds, and the stack of the board joined with that schematic.
const dir = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "core", "render", "testdata", "stack_join_twin");
const bytes = (name: string) => new Uint8Array(readFileSync(join(dir, name)));
const read = fromBinary(BoardStackViewSchema, bytes("read.binpb"));
const keys = fromBinary(BoardStackKeysSchema, bytes("keys.binpb"));
const joined = fromBinary(BoardStackViewSchema, bytes("joined.binpb"));

describe("joinStack (agni issue 2051)", () => {
  it("puts the stack's two halves back together as the server joins them", () => {
    // The twin has something to join, or this proves nothing.
    expect(keys.bodies.some((b) => b.partClass !== "")).toBe(true);
    expect(keys.drills.some((d) => d.net.length > 0)).toBe(true);
    expect(toBinary(BoardStackViewSchema, read)).not.toEqual(toBinary(BoardStackViewSchema, joined));
    const before = toBinary(BoardStackViewSchema, read);
    expect(joinStack(read, keys)).toEqual(joined);
    // The stack as read is left as it was.
    expect(toBinary(BoardStackViewSchema, read)).toEqual(before);
  });

  it("answers the stack as it is with no keys", () => {
    expect(joinStack(read, undefined)).toBe(read);
    expect(joinStack(undefined, keys)).toBeUndefined();
  });
});
