import { describe, it, expect } from "vitest";
import { CACHE_NAME, StoragePartCache, partKey, sha256 } from "./partcache.js";

// fakeStorage is a CacheStorage that keeps each cache's entries in a map, as Chrome's would. opens
// counts the caches opened, and failing makes open reject, as a private window's can.
function fakeStorage(failing = false) {
  const caches = new Map<string, Map<string, ArrayBuffer>>();
  const storage = {
    async open(name: string) {
      if (failing) throw new DOMException("no storage", "SecurityError");
      let entries = caches.get(name);
      if (!entries) caches.set(name, (entries = new Map()));
      const m = entries;
      return {
        async match(key: string) {
          const b = m.get(key);
          return b ? new Response(b.slice(0)) : undefined;
        },
        async put(key: string, res: Response) {
          m.set(key, await res.arrayBuffer());
        },
        async delete(key: string) {
          return m.delete(key);
        },
      } as unknown as Cache;
    },
  } as unknown as CacheStorage;
  return { storage, caches };
}

async function part(text: string) {
  const bytes = new TextEncoder().encode(text).buffer as ArrayBuffer;
  return { ref: { hash: await sha256(bytes), size: BigInt(bytes.byteLength) }, bytes };
}

describe("the part cache", () => {
  it("answers a part it was given, by its hash alone", async () => {
    const { storage } = fakeStorage();
    const c = new StoragePartCache(storage);
    const p = await part("layer F.Cu");
    expect(await c.get(p.ref)).toBeUndefined();
    await c.put(p.ref, p.bytes);
    const got = await c.get(p.ref);
    expect(got && new TextDecoder().decode(got)).toBe("layer F.Cu");
  });

  it("drops a copy whose bytes no longer hash to its ref, so the page fetches it again", async () => {
    const { storage, caches } = fakeStorage();
    const c = new StoragePartCache(storage);
    const p = await part("layer F.Cu");
    await c.put(p.ref, p.bytes);
    caches.get(CACHE_NAME)!.set(partKey(p.ref.hash), new TextEncoder().encode("layer B.Cu").buffer as ArrayBuffer);
    expect(await c.get(p.ref)).toBeUndefined();
    expect(caches.get(CACHE_NAME)!.has(partKey(p.ref.hash))).toBe(false);
  });

  it("drops a copy of the wrong size", async () => {
    const { storage } = fakeStorage();
    const c = new StoragePartCache(storage);
    const p = await part("layer F.Cu");
    await c.put(p.ref, p.bytes);
    expect(await c.get({ hash: p.ref.hash, size: 3 })).toBeUndefined();
  });

  it("evicts the least recently used parts past its cap, across pages", async () => {
    const { storage, caches } = fakeStorage();
    let t = 0;
    const c = new StoragePartCache(storage, 25, () => ++t);
    const a = await part("aaaaaaaaaa"), b = await part("bbbbbbbbbb"), d = await part("dddddddddd");
    await c.put(a.ref, a.bytes);
    await c.put(b.ref, b.bytes);
    expect(await c.get(a.ref)).toBeDefined();
    await c.put(d.ref, d.bytes);
    const held = caches.get(CACHE_NAME)!;
    expect([held.has(partKey(a.ref.hash)), held.has(partKey(b.ref.hash)), held.has(partKey(d.ref.hash))]).toEqual([true, false, true]);

    // Another page reads the index the first one wrote, so the cap still counts a and d.
    const next = new StoragePartCache(storage, 25, () => ++t);
    const e = await part("eeeeeeeeee");
    expect(await next.get(d.ref)).toBeDefined();
    await next.put(e.ref, e.bytes);
    expect([held.has(partKey(a.ref.hash)), held.has(partKey(d.ref.hash)), held.has(partKey(e.ref.hash))]).toEqual([false, true, true]);
  });

  it("keeps no part larger than its cap", async () => {
    const { storage, caches } = fakeStorage();
    const c = new StoragePartCache(storage, 5);
    const p = await part("too large for the cap");
    await c.put(p.ref, p.bytes);
    expect(await c.get(p.ref)).toBeUndefined();
    expect(caches.get(CACHE_NAME)?.has(partKey(p.ref.hash)) ?? false).toBe(false);
  });

  it("answers nothing and throws nothing when the browser refuses Cache Storage", async () => {
    const { storage } = fakeStorage(true);
    const c = new StoragePartCache(storage);
    const p = await part("layer F.Cu");
    await expect(c.put(p.ref, p.bytes)).resolves.toBeUndefined();
    await expect(c.get(p.ref)).resolves.toBeUndefined();
  });
});
