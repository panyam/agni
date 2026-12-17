// A person resolves a part's value in the datasheets workbench (agni issue 261). A review names
// LM1117 and VIN as needing a person. The walk opens /datasheets/resolve/LM1117/VIN on agnids, which
// finds the datasheet through the corpus listing. The Candidates panel proposes the derived rows,
// each citing its cell. The walk shows one on the page, accepts it, and publishes the draft. The
// published spec then holds the value, verified, with the proposer's method.
//
// The fixture is the datasheet module's LM1117 doc-IR, with its page renumbered to 1, beside a
// one-page PDF the repo already carries. TI's PDF is not in the repo, and the walk checks the
// workbench's wiring, never what pdf.js draws.
//
// A second document, listed for TL431, has three blank pages with the same tables on page 3. A link
// that cites page 3, as the viewer's parts panel writes one, opens it there (agni issue 1212).

import { afterAll, beforeAll, describe, expect, it } from "vitest";
import type { Browser } from "playwright-core";
import { execFileSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const testdata = join(repoRoot, "datasheet", "dsservice", "testdata");

let browser: Browser;
let server: Server;
let corpus: string;

// blankPdf writes a PDF of n empty pages, with the byte offsets its cross-reference table needs.
function blankPdf(n: number): string {
  const objs = [
    "<< /Type /Catalog /Pages 2 0 R >>",
    `<< /Type /Pages /Kids [${Array.from({ length: n }, (_, i) => `${i + 3} 0 R`).join(" ")}] /Count ${n} >>`,
    ...Array.from({ length: n }, () => "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>"),
  ];
  let out = "%PDF-1.4\n";
  const offsets: number[] = [];
  objs.forEach((o, i) => {
    offsets.push(out.length);
    out += `${i + 1} 0 obj\n${o}\nendobj\n`;
  });
  const xref = out.length;
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n`;
  for (const o of offsets) out += `${String(o).padStart(10, "0")} 00000 n \n`;
  return out + `trailer\n<< /Size ${objs.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
}

beforeAll(async () => {
  const lab = mkdtempSync(join(tmpdir(), "agni-resolve-"));
  const docs = join(lab, "docs", "ti");
  corpus = join(lab, "corpus");
  mkdirSync(docs, { recursive: true });
  mkdirSync(corpus, { recursive: true });
  copyFileSync(join(repoRoot, "datasheet", "tools", "pdf2doc", "testdata", "warmup.pdf"), join(docs, "LM1117.pdf"));
  const docIR = readFileSync(join(testdata, "lm1117-docir.textproto"), "utf8").replace(/^  number: 4$/m, "  number: 1");
  writeFileSync(join(docs, "LM1117.doc.textproto"), docIR);
  writeFileSync(join(docs, "TL431.pdf"), blankPdf(3));
  const threePages = readFileSync(join(testdata, "lm1117-docir.textproto"), "utf8")
    .replace(/^  number: 4$/m, "  number: 3")
    .replace(/^page_count: 1$/m, "page_count: 3")
    .replace(/^content_hash: .*$/m, 'content_hash: "sha256:tl431-three-pages"');
  writeFileSync(join(docs, "TL431.doc.textproto"), threePages);
  writeFileSync(
    join(corpus, "index.yaml"),
    [
      "documents:",
      "  - pdf: ti/LM1117.pdf", "    kind: datasheet", "    title: LM1117 LDO", "    covers: [LM1117]", "    variants: [LM1117]",
      "  - pdf: ti/TL431.pdf", "    kind: datasheet", "    title: TL431 reference", "    covers: [TL431]", "    variants: [TL431]",
      "",
    ].join("\n"),
  );

  // agnids is the datasheet module's binary, which the suite's setup does not build.
  const agnids = join(lab, "agnids");
  execFileSync("go", ["build", "-o", agnids, "./cmd/agnids"], { cwd: join(repoRoot, "datasheet"), stdio: "inherit" });
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agnids serve (resolve a value)",
    command: agnids,
    args: [
      "serve",
      "--addr", `127.0.0.1:${port}`,
      "--mount", `ds=${join(lab, "docs")}`,
      "--documents-mount", "ds",
      "--corpus", corpus,
      "--recipes", join(testdata, "recipes"),
      "--web-dir", join(repoRoot, "datasheet", "web"),
    ],
    cwd: repoRoot,
    base,
    health: `${base}/healthz`,
  });
  browser = await launch();
}, 300_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("resolving a part's value in the workbench", () => {
  it("opens the listed datasheet, accepts a cited candidate, and publishes it once it names its maker", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/datasheets/resolve/LM1117/VIN`);
      await expect.poll(() => page.locator(".rs-note").textContent(), { timeout: 30_000 }).toBe("Opened LM1117 LDO.");

      // Derive reads VIN from both tables, so two candidates carry a value, each quoting its cell.
      // Retrieval adds passages that mention VIN, with no value and so no Accept.
      const valued = page.locator(".cd-row").filter({ has: page.locator(".cd-accept-btn") });
      await expect.poll(() => valued.count(), { timeout: 30_000 }).toBe(2);
      // Found by its text, since an accepted row has no Accept button left.
      const recommended = page.locator(".cd-row").filter({ hasText: "recommended operating" }).filter({ hasText: "max 15 V" });
      expect(await recommended.locator(".cd-val").textContent()).toBe("max 15 V");
      expect(await recommended.locator(".cd-quote").textContent()).toBe("15");

      // The citation highlights its table on the page.
      await recommended.locator(".cd-cite").click();
      await expect.poll(() => page.locator(".ds-region.selected").count()).toBe(1);

      await recommended.locator(".cd-accept-btn").click();
      await recommended.locator(".cd-done").waitFor();
      await expect.poll(() => page.locator(".tx-draft.active").textContent()).toBe("LM1117");

      // Accept started the draft with no maker. A part reads only a spec naming its maker, so
      // publishing it is refused, and the page says why (agni issue 2633).
      await page.getByRole("button", { name: "Publish LM1117" }).click();
      await expect.poll(() => page.locator(".ds-note").textContent()).toContain("names no manufacturer");
      expect(existsSync(join(corpus, "LM1117.textproto"))).toBe(false);

      // The maker typed after the draft started saves into it, with no conflict, and publishing
      // then writes it. Every save before agni issue 2633 answered 409 here.
      await page.getByLabel("Manufacturer").fill("Texas Instruments");
      await page.waitForTimeout(1500);
      expect(await page.locator(".ds-note").textContent()).not.toContain("Reloaded");
      await page.getByRole("button", { name: "Publish LM1117" }).click();
      await expect.poll(() => page.locator(".ds-note").textContent()).toContain("Published LM1117");
      expect(await page.locator(".ds-note").textContent()).not.toContain("Reloaded");
    });

    const published = join(corpus, "LM1117.textproto");
    expect(existsSync(published)).toBe(true);
    const spec = readFileSync(published, "utf8");
    expect(spec).toMatch(/manufacturer: "Texas Instruments"/);
    expect(spec).toMatch(/symbol: "VIN"/);
    expect(spec).toMatch(/max: 15/);
    // The proposer names itself, as derive/v1, where a hand-transcribed row says hand.
    expect(spec).toMatch(/method: "derive\//);
    expect(spec).toMatch(/verification: \{\s+by: "[^"]+"\s+doc_content_hash: "sha256:lm1117-snos412q-fixture"/);
  }, 600_000);

  // agni issue 1212: the parts panel's citation link names the page, and the document opens there.
  it("opens the document at the page a link cites, and at its first page with none", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/datasheets/resolve/TL431/VIN?page=3`);
      await expect.poll(() => page.locator(".rs-note").textContent(), { timeout: 30_000 }).toBe("Opened TL431 reference.");
      await expect.poll(() => page.locator(".ds-pageinput").inputValue(), { timeout: 30_000 }).toBe("3");
      await expect.poll(() => page.locator(".ds-region").count(), { timeout: 30_000 }).toBeGreaterThan(0);

      // The sidebar lists what agnids's recipes left out. The listing names no revision for TL431,
      // so the run says the document is unidentified, and that gap is about no table.
      await expect.poll(() => page.locator("#ds-gaps .gp-group summary").allTextContents(), { timeout: 30_000 }).toContain("unidentified-document 1");
      expect(await page.locator("#ds-gaps").textContent()).not.toContain("runs no recipes");

      await page.goto(`${server.base}/datasheets/resolve/TL431/VIN`);
      await expect.poll(() => page.locator(".rs-note").textContent(), { timeout: 30_000 }).toBe("Opened TL431 reference.");
      await expect.poll(() => page.locator(".ds-pageinput").inputValue(), { timeout: 30_000 }).toBe("1");
      expect(await page.locator(".ds-region").count()).toBe(0);
    });
  }, 300_000);
});
