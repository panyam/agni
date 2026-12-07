// The read a design gets before the viewer shows it (agni issue 1072). The Load page runs it, and so
// does the viewer when it opens a design this browser has not read (agni issue 2080). The viewer then
// keeps the engine it read the design with, so a cold visit starts the engine once rather than once
// per page. Both pages build the read's ports here, so they read a design the same way.

import { designListing, fetchSeed, loadedKey, pageEngine, seedDesign, startPageEngine } from "./engineboot.js";
import { designViewClient, snapshots } from "./api.js";
import { currentLocation } from "./router.js";
import { artifactUri } from "@agni/web-shared/uri.js";
import type { LoadDeps } from "./loadflow.js";
import { recordLoaded } from "./loaded.js";
import type { DropStore } from "./drops.js";
import { BROWSER_MOUNT } from "./wasm/drop.js";
import type { Files, WasmEngine } from "./wasm/client.js";

// LoadEngine is the engine a load runs on, and the designs whose store the server's seed filled.
export interface LoadEngine {
  engine: WasmEngine | undefined;
  seeded: Set<string>;
}

// ENGINE_STARTING and ENGINE_SEEDING name the browser engine's phases on a loader (agni issue 2158).
// Starting fetches and instantiates agni.wasm in the engine's workers. Seeding waits for the server's
// parsed board, which the server builds on a design's first visit, and restores it.
export const ENGINE_STARTING = "starting the engine…";
export const ENGINE_SEEDING = "restoring the parsed board…";

// startLoadEngine starts the page's engine for a load of mount/path. On the browser engine it asks
// for the server's seed first, so the server builds the seed while the engine starts (agni issue
// 1525). dropped is a dropped design's files, which the engine is given before the seed. onFetched
// hears each design file the engine fetches. onPhase hears the phase the start is in, for a loader
// (agni issue 2158). It throws when the engine does not start.
export async function startLoadEngine(
  mount: string,
  path: string,
  opts: { dropped?: Files; onFetched?: (path: string, bytes: number) => void; onPhase?: (label: string) => void } = {},
): Promise<LoadEngine> {
  const wasm = pageEngine() === "wasm";
  const seed = wasm ? fetchSeed(mount, path) : Promise.resolve(undefined);
  const seeded = new Set<string>();
  if (wasm) opts.onPhase?.(ENGINE_STARTING);
  const engine = await startPageEngine({ onFetched: opts.onFetched, seeded });
  if (engine && opts.dropped) await engine.add(BROWSER_MOUNT, opts.dropped);
  if (engine) opts.onPhase?.(ENGINE_SEEDING);
  if (engine && (await seedDesign(engine, await seed))) seeded.add(artifactUri(mount, path));
  return { engine, seeded };
}

// designLoadDeps are a LoadFlow's ports for reading mount/path on this page's engine. open is what
// the flow does once the read is recorded.
export function designLoadDeps(o: {
  mount: string;
  path: string;
  drops: DropStore;
  seeded: ReadonlySet<string>;
  storage: Storage | undefined;
  open: () => void;
}): LoadDeps {
  const uri = artifactUri(o.mount, o.path);
  return {
    uri,
    fetches: pageEngine() === "wasm" && o.mount !== BROWSER_MOUNT,
    listing: async () => {
      const l = await designListing(o.mount, o.path, o.drops);
      if (!l) throw new Error("This browser no longer keeps the files of this dropped design.");
      return l;
    },
    // An address that opens on the board skips the schematic, which the board does not draw from
    // (agni issue 1501). The viewer reads the sheets after the board is on screen.
    drawing:
      currentLocation().sheet === "board"
        ? undefined
        : async () => {
            await designViewClient().getSummary({ snapshot: await snapshots().of(uri) });
          },
    seeded: o.seeded.has(uri),
    board: async () => {
      const t = (await snapshots().readBoard(uri)).tiers;
      return { boardRead: t?.boardRead ?? false, boardPersisted: t?.boardPersisted ?? false };
    },
    record: (stamp) => recordLoaded(o.storage, loadedKey(o.mount, o.path), stamp),
    open: o.open,
    log: (line) => console.info(line),
  };
}
