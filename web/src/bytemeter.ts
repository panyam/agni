// A board's layers can take most of a minute to arrive over a slow link, and the loader says how many
// bytes have come so far (agni issue 2158). The page's transport counts each answer's bytes as it
// reads them, and a watcher hears the counts for the answers whose URL it matches.

// ByteWatch hears the bytes of each matching answer as they arrive, and when an answer has arrived
// whole. The counts are of the body as the page reads it, after the browser undoes any gzip, so they
// match the answer's encoded size and not the bytes on the wire.
export interface ByteWatch {
  onBytes(n: number): void;
  onDone?(): void;
}

// ByteMeter holds the watchers. A watcher hears only answers whose response arrives after it starts
// watching, and stops when its stop function is called.
export class ByteMeter {
  private readonly watches = new Set<{ match: (url: string) => boolean; watch: ByteWatch }>();

  watch(match: (url: string) => boolean, watch: ByteWatch): () => void {
    const entry = { match, watch };
    this.watches.add(entry);
    return () => this.watches.delete(entry);
  }

  watchers(url: string): ByteWatch[] {
    return [...this.watches].filter((e) => e.match(url)).map((e) => e.watch);
  }
}

// pageMeter is the page's one meter. newTransport counts through it, and the viewer watches it.
export const pageMeter = new ByteMeter();

// countingFetch wraps a fetch so each answer's body reports its bytes to the meter's watchers as the
// caller reads it. An answer nobody watches goes back untouched.
export function countingFetch(inner: typeof globalThis.fetch, meter: ByteMeter = pageMeter): typeof globalThis.fetch {
  return async (input, init) => {
    const res = await inner(input, init);
    const watchers = meter.watchers(urlOf(input));
    if (watchers.length === 0 || !res.body) return res;
    const reader = res.body.getReader();
    const body = new ReadableStream<Uint8Array>({
      async pull(out) {
        const { done, value } = await reader.read();
        if (done) {
          for (const w of watchers) w.onDone?.();
          out.close();
          return;
        }
        for (const w of watchers) w.onBytes(value.byteLength);
        out.enqueue(value);
      },
      cancel(reason) {
        return reader.cancel(reason);
      },
    });
    return new Response(body, { status: res.status, statusText: res.statusText, headers: res.headers });
  };
}

function urlOf(input: Parameters<typeof globalThis.fetch>[0]): string {
  if (typeof input === "string") return input;
  if (input instanceof URL) return input.href;
  return input.url;
}
