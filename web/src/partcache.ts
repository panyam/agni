// Keeps fetched parts in the browser under their hash alone (agni issue 2278). A part's URL carries a
// token, /parts/{hash}?t={token}, and the browser's HTTP cache keys on the whole URL. A token's expiry
// rounds to six hours and a restarted server signs with a new key, so the URL changes and the HTTP
// cache misses even though the part has not. Cache Storage, keyed by /parts/{hash} with no query,
// answers the part across those changes.
//
// A part is immutable under its hash, so a cached copy never goes stale. It can still be damaged, so
// get checks it against the hash and size as fetchBlob checks a fetched one, and drops a copy that
// fails. The cache holds at most capBytes and drops the least recently used parts past it. An index of
// each part's size and last use sits in the same cache under INDEX_KEY, so the cap holds across pages.
//
// The cache knows nothing of fetching, so any host that reads parts can put it in front of its own
// source: the viewer's fetch of /parts/ today, and the browser engine's store later (agni issue 2196).

// PartKey is what the cache needs of a part's ref: its hash and, when known, its size.
export interface PartKey {
  hash: string;
  size?: bigint | number;
}

// PartCache keeps part bytes by hash. get answers undefined for a part it lacks, or one whose copy no
// longer matches its hash, and never throws, so a broken cache costs a fetch and nothing else. put
// keeps bytes the caller has already checked against the hash.
export interface PartCache {
  get(ref: PartKey): Promise<ArrayBuffer | undefined>;
  put(ref: PartKey, bytes: ArrayBuffer): Promise<void>;
}

// CACHE_NAME is the Cache Storage entry the viewer keeps parts in. A change to how parts are stored
// takes a new name.
export const CACHE_NAME = "agni-parts-v1";

// DEFAULT_CAP_BYTES is how much the viewer keeps. The full pour board's parts take about 49 MB.
export const DEFAULT_CAP_BYTES = 256 * 1024 * 1024;

const INDEX_KEY = "/parts/.index";

// partKey is where a part sits in the cache.
export function partKey(hash: string): string {
  return `/parts/${hash}`;
}

// sha256 is the hash of bytes in the form a PartRef names, "sha256:" and 64 lowercase hex digits.
export async function sha256(bytes: ArrayBuffer): Promise<string> {
  const d = new Uint8Array(await crypto.subtle.digest("SHA-256", bytes));
  return "sha256:" + Array.from(d, (b) => b.toString(16).padStart(2, "0")).join("");
}

interface Entry {
  size: number;
  used: number;
}

// StoragePartCache is a PartCache over Cache Storage.
export class StoragePartCache implements PartCache {
  private cache: Promise<Cache> | undefined;
  private index: Map<string, Entry> | undefined;
  // Every change to the cache and its index runs on this chain, one after another, so two puts never
  // read the index the other is about to write.
  private chain: Promise<unknown> = Promise.resolve();

  constructor(
    private readonly storage: CacheStorage,
    private readonly capBytes = DEFAULT_CAP_BYTES,
    private readonly now: () => number = () => Date.now(),
  ) {}

  async get(ref: PartKey): Promise<ArrayBuffer | undefined> {
    try {
      const cache = await this.open();
      const res = await cache.match(partKey(ref.hash));
      if (!res) return undefined;
      const bytes = await res.arrayBuffer();
      const want = ref.size === undefined ? 0 : Number(ref.size);
      if ((want > 0 && bytes.byteLength !== want) || (await sha256(bytes)) !== ref.hash) {
        await this.run(async (index) => {
          index.delete(ref.hash);
          await cache.delete(partKey(ref.hash));
        });
        return undefined;
      }
      await this.run(async (index) => index.set(ref.hash, { size: bytes.byteLength, used: this.now() }));
      return bytes;
    } catch {
      return undefined;
    }
  }

  async put(ref: PartKey, bytes: ArrayBuffer): Promise<void> {
    if (bytes.byteLength > this.capBytes) return;
    try {
      const cache = await this.open();
      await this.run(async (index) => {
        await cache.put(partKey(ref.hash), new Response(bytes, { headers: { "Content-Type": "application/x-protobuf" } }));
        index.set(ref.hash, { size: bytes.byteLength, used: this.now() });
        let total = 0;
        for (const e of index.values()) total += e.size;
        const oldest = [...index.entries()].filter(([h]) => h !== ref.hash).sort((a, b) => a[1].used - b[1].used);
        for (const [h, e] of oldest) {
          if (total <= this.capBytes) break;
          index.delete(h);
          total -= e.size;
          await cache.delete(partKey(h));
        }
      });
    } catch {
      // A cache that will not take the part leaves the page reading it from the network next time.
    }
  }

  // run applies change to the index, then writes the index back, after every earlier change.
  private run(change: (index: Map<string, Entry>) => Promise<unknown>): Promise<void> {
    const next = this.chain.then(async () => {
      const cache = await this.open();
      const index = await this.loadIndex(cache);
      await change(index);
      await cache.put(INDEX_KEY, new Response(JSON.stringify([...index.entries()]), { headers: { "Content-Type": "application/json" } }));
    });
    this.chain = next.catch(() => {});
    return next;
  }

  private async loadIndex(cache: Cache): Promise<Map<string, Entry>> {
    if (this.index) return this.index;
    let entries: [string, Entry][] = [];
    try {
      const res = await cache.match(INDEX_KEY);
      if (res) entries = (await res.json()) as [string, Entry][];
    } catch {
      entries = [];
    }
    this.index = new Map(entries);
    return this.index;
  }

  private open(): Promise<Cache> {
    this.cache ??= this.storage.open(CACHE_NAME);
    return this.cache;
  }
}

let shared: PartCache | null | undefined;

// defaultPartCache is the page's own part cache, or null where the browser offers no Cache Storage,
// as in an insecure context or some private windows. A page then reads every part from the network.
export function defaultPartCache(): PartCache | null {
  if (shared === undefined) shared = typeof caches === "undefined" ? null : new StoragePartCache(caches);
  return shared;
}
