// A server in front of several replicas routes a design's requests by the X-Agni-Design header (agni
// issue 1827). The server writes the routing key of the design a page opens into the page's shell,
// as data-design-key, and the page sends it with every request it makes, its first included. A
// router hashing the header then sends them all to the replica reading that design. A page with no
// key sends no header, and a single server ignores it.
import type { Interceptor } from "@connectrpc/connect";

// DESIGN_HEADER is service.RoutingHeader.
export const DESIGN_HEADER = "X-Agni-Design";

let key: string | undefined;

// designKey is the routing key the server wrote into this page, or "" for none.
export function designKey(): string {
  key ??= globalThis.document?.querySelector<HTMLElement>(".app")?.dataset.designKey ?? "";
  return key;
}

// setDesignKey replaces the page's routing key, for a test.
export function setDesignKey(k: string | undefined): void {
  key = k;
}

// routingInterceptor sends the page's routing key with each Connect request.
export function routingInterceptor(): Interceptor {
  return (next) => (req) => {
    const k = designKey();
    if (k) req.header.set(DESIGN_HEADER, k);
    return next(req);
  };
}

// routedFetch sends the page's routing key with each request f makes, such as a design's raw files
// and its seed.
export function routedFetch(f: typeof globalThis.fetch): typeof globalThis.fetch {
  return (input, init) => {
    const k = designKey();
    if (!k) return f(input, init);
    const headers = new Headers(init?.headers ?? (input instanceof Request ? input.headers : undefined));
    headers.set(DESIGN_HEADER, k);
    return f(input, { ...init, headers });
  };
}
