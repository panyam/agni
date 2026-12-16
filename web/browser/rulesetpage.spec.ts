// A rule set's page edits its parts through one draft (agni issues 2647, 2651). The walk keeps rule
// set team on a server through the API, then drives the page as a person does. It adds group kind i2c
// and an assert pulled-up over it, picking the template's arguments from the form, and sees both marked
// while the rule set is unchanged. A removal of i2c is refused and names the assert. Commit makes the
// draft the rule set's next version, which the API then reads. SCREENSHOT_DIR keeps a screenshot of
// each page it reaches.

import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { mkdirSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const shots = process.env.SCREENSHOT_DIR ?? "";

let browser: Browser;
let server: Server;

async function shot(page: Page, name: string): Promise<void> {
  if (!shots) return;
  mkdirSync(shots, { recursive: true });
  await page.screenshot({ path: join(shots, name), fullPage: true });
}

// rpc calls the server's API as Connect JSON and returns the answer.
async function rpc(method: string, body: unknown): Promise<Record<string, unknown>> {
  const r = await fetch(`${server.base}/agni.v1.webapi.${method}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  const out = (await r.json()) as Record<string, unknown>;
  if (!r.ok) throw new Error(`${method}: ${JSON.stringify(out)}`);
  return out;
}

beforeAll(async () => {
  const store = mkdtempSync(join(tmpdir(), "agni-rulesetpage-store-"));
  const uploads = mkdtempSync(join(tmpdir(), "agni-rulesetpage-uploads-"));
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (rule set page)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
  browser = await launch();
  await rpc("RuleSetService/CreateRuleSet", {
    ruleSetId: "team",
    ruleSet: {
      title: "Team checks",
      config: {
        edgeClasses: { "tvs-path": { part: { class: ["tvs"] }, throughRails: true } },
        groupKinds: { usb: { key: "usb", role: "signal", roles: ["dp", "dn"] } },
        asserts: [{ name: "usb-esd", template: "esd-protected", params: { kind: "usb", clamp: "tvs-path" } }],
      },
    },
  });
}, 120_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("a rule set's page", () => {
  it("adds a group kind and an assert over it into one draft, refuses removing the kind, and commits", async () => {
    await withPage(browser, async (page) => {
      const rs = `${server.base}/rulesets/team`;
      await page.goto(rs);
      await page.getByTestId("ruleset-overview").waitFor();
      await shot(page, "overview.png");

      await page.goto(`${rs}/group-kinds`);
      await page.locator("[data-action=new-group-kind]").click();
      const kind = page.getByTestId("group-kind-modal");
      await kind.locator("[name=name]").fill("i2c");
      await kind.locator("[name=key]").fill("bus");
      await kind.locator("[name=role]").fill("signal");
      await kind.locator("[name=roles]").fill("scl, sda");
      await kind.locator("[data-action=save]").click();
      await kind.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name=i2c] [data-mark]").textContent()).toBe("added in draft");
      await shot(page, "group-kinds.png");

      await page.goto(`${rs}/asserts`);
      await page.locator("[data-action=new-assert]").click();
      const assert = page.getByTestId("assert-modal");
      await assert.locator("[name=name]").fill("i2c-pulled-up");
      await assert.locator("[name=template]").selectOption("pulled-up");
      await assert.locator("[name=kind]").selectOption("i2c");
      // pulled-up reads roles alone, so the form shows no clamp, host or count.
      expect(await assert.locator("[name=clamp]").count()).toBe(0);
      await assert.locator("[name=roles]").fill("scl, sda");
      await shot(page, "assert-modal.png");
      await assert.locator("[data-action=save]").click();
      await assert.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name=i2c-pulled-up] [data-mark]").textContent()).toBe("added in draft");
      expect(await page.getByTestId("draft-bar").textContent()).toContain("2 changes, not yet in the rule set");
      await shot(page, "asserts.png");

      const before = (await rpc("RuleSetService/GetRuleSet", { name: "rulesets/team" })) as { config: { asserts: unknown[] } };
      expect(before.config.asserts).toHaveLength(1);

      await page.goto(`${rs}/group-kinds`);
      await page.locator("[data-name=i2c] [data-action=remove]").click();
      const confirm = page.getByTestId("confirm-remove");
      await confirm.locator("[data-action=save]").click();
      await expect.poll(() => page.getByTestId("confirm-remove-error").textContent()).toContain("i2c-pulled-up");
      await shot(page, "remove-refused.png");
      await confirm.locator("[data-action=cancel]").click();

      await page.goto(`${rs}/draft`);
      await expect.poll(() => page.locator("[data-testid=draft-ops] tbody tr").count()).toBe(2);
      await shot(page, "draft.png");
      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("ruleset-status").textContent()).toContain("Committed as");
      const after = (await rpc("RuleSetService/GetRuleSet", { name: "rulesets/team" })) as { config: { asserts: { name: string; params: { kind: string; roles: string[] } }[]; groupKinds: Record<string, unknown> } };
      expect(after.config.asserts.map((a) => a.name)).toEqual(["usb-esd", "i2c-pulled-up"]);
      expect(after.config.asserts[1].params).toEqual({ kind: "i2c", roles: ["scl", "sda"] });
      expect(Object.keys(after.config.groupKinds).sort()).toEqual(["i2c", "usb"]);
    });
  }, 120_000);
});
