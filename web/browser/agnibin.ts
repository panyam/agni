// The agni binary a spec runs to compare the page against the CLI.
//
// serve.ts builds it once per run and provides it. Some configs have no such setup, such as
// vitest.site.config.ts, which tests a prebuilt demo. Those get one built here instead, once per
// worker. Either way it is built with the developer's own environment, never under a spec's empty
// HOME. An empty HOME would point Go's build cache at an empty directory and rebuild agni on every
// call (see serve.ts).

import { execFileSync } from "node:child_process";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { inject } from "vitest";

const repo = resolve(fileURLToPath(new URL("../..", import.meta.url)));
let built: string | undefined;

export function agniBin(): string {
  const given = inject("agniBin");
  if (given) return given;
  if (!built) {
    built = join(mkdtempSync(join(tmpdir(), "agni-spec-bin-")), "agni");
    execFileSync("go", ["build", "-o", built, "./cmd/agni"], { cwd: repo, stdio: "inherit" });
    // agni starts agnids beside it for a project's datasheets folder (agni issue 2523).
    execFileSync("go", ["build", "-o", join(dirname(built), "agnids"), "./cmd/agnids"], { cwd: join(repo, "datasheet"), stdio: "inherit" });
  }
  return built;
}
