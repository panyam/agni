// `make try AGNI_URL=<url>` plays a journey against a server already running, such as make dev's
// (agni issue 2729), instead of the one serve.ts starts. It checks the server answers, and gives the
// specs its address as serve.ts does. The specs that run the CLI get make dev's bin/dev/agni.
import { existsSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");

export async function setup({ provide }: { provide: (key: string, value: unknown) => void }): Promise<void> {
  const base = (process.env.AGNI_URL ?? "").replace(/\/+$/, "");
  if (!base) throw new Error("attach.ts needs AGNI_URL, the running server's address");
  const ready = await fetch(`${base}/readyz`).then((r) => r.ok, () => false);
  if (!ready) throw new Error(`${base}/readyz doesn't answer; start the server first, such as with make dev`);
  const bin = join(repoRoot, "bin", "dev", "agni");
  provide("baseUrl", base);
  provide("agniBin", existsSync(bin) ? bin : "agni");
}
