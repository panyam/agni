// FindBox is the viewer's find box (agni issue 2035): a field beside the control bar that lists the
// parts, nets and pins matching what the reader types, as they type. Enter or a click on a row goes to
// that match. A pattern goes to every match at once. / puts the cursor in the box from anywhere on
// the page, and Escape clears it. The matching lives in findindex.ts, and the host decides what going
// to a match does.
//
// The box shows as a small Find button until the reader opens it, so it covers no drawing while
// nobody searches. A click on the button or / opens it, and it closes again once it loses the focus
// with nothing typed.

import { find, type FindEntry, type FindResult, type LitCount } from "./findindex.js";

// SHOWN is how many rows the list draws. The count above it says how many matched.
const SHOWN = 50;

export interface FindBoxHost {
  // choose goes to one match, and chooseAll to every match of a pattern. chooseAll answers where the
  // matches are drawn, for the count line, or null when it cannot say.
  choose(entry: FindEntry): void;
  chooseAll(entries: FindEntry[]): Promise<LitCount | null>;
  // opened hears the field take the focus, so the page can fetch what a search reads only once
  // someone searches, such as the engine's pin names (agni issue 2319). A promise it returns settles
  // once those entries are in, and until then the count says more may come and Enter waits.
  opened?(): Promise<void> | void;
}

export class FindBox {
  readonly element: HTMLElement;
  private readonly input: HTMLInputElement;
  private readonly opener: HTMLButtonElement;
  private readonly list: HTMLElement;
  private readonly count: HTMLElement;
  private entries: FindEntry[] = [];
  private result: FindResult = { matches: [], pattern: false };
  private active = 0;
  private lit: LitCount | null = null;
  // pending is the page's fetch of more entries, and queued says Enter was pressed while it ran, so
  // the box goes once it settles. Escape, leaving the field or typing again drops the queued Enter.
  private pending: Promise<void> | null = null;
  private queued = false;

  constructor(
    private readonly host: FindBoxHost,
    doc: Document = document,
  ) {
    this.element = doc.createElement("div");
    this.element.className = "find-box";
    this.element.dataset.open = "false";
    this.opener = doc.createElement("button");
    this.opener.type = "button";
    this.opener.className = "mode-btn find-open";
    this.opener.dataset.action = "find";
    this.opener.textContent = "Find  /";
    this.opener.title = "find a part, net or pin by name (/)";
    this.opener.addEventListener("click", () => this.focus());
    this.input = doc.createElement("input");
    this.input.type = "search";
    this.input.className = "find-input";
    this.input.placeholder = "Find a part, net or pin  /";
    this.input.setAttribute("aria-label", "Find a part, net or pin");
    this.input.spellcheck = false;
    this.input.autocomplete = "off";
    this.count = doc.createElement("div");
    this.count.className = "find-count";
    this.list = doc.createElement("ul");
    this.list.className = "find-results";
    this.list.setAttribute("role", "listbox");
    this.list.hidden = true;
    this.element.append(this.opener, this.input, this.count, this.list);
    this.setOpen(false);
    this.input.addEventListener("input", () => {
      this.queued = false;
      this.update();
    });
    this.input.addEventListener("keydown", (e) => this.key(e));
    this.input.addEventListener("focus", () => {
      this.wait(this.host.opened?.());
      this.render();
    });
    // The list closes once the field loses focus. A press on a row keeps the focus, so its click lands.
    this.input.addEventListener("blur", () => {
      this.queued = false;
      this.list.hidden = true;
      if (this.input.value.trim() === "") this.setOpen(false);
    });
    this.list.addEventListener("mousedown", (e) => e.preventDefault());
  }

  // setEntries takes the names of a newly read design, or none while no design is read.
  setEntries(entries: FindEntry[]): void {
    this.entries = entries;
    this.update();
  }

  // wait holds the count and Enter until p settles, and then goes if Enter was pressed meanwhile.
  private wait(p: Promise<void> | void): void {
    if (!p || this.pending === p) return;
    this.pending = p;
    void p
      .catch(() => {})
      .then(() => {
        if (this.pending !== p) return;
        this.pending = null;
        this.render();
        if (this.queued) {
          this.queued = false;
          this.go(this.result.pattern ? -1 : this.active);
        }
      });
  }

  // focus puts the cursor in the box and selects what it holds, for the / shortcut.
  focus(): void {
    this.setOpen(true);
    this.input.focus();
    this.input.select();
  }

  // setOpen shows the field or the button that opens it.
  private setOpen(open: boolean): void {
    this.element.dataset.open = String(open);
    this.opener.hidden = open;
    this.input.hidden = !open;
    this.count.hidden = !open;
  }

  private update(): void {
    this.result = find(this.entries, this.input.value);
    this.active = 0;
    this.lit = null;
    this.render();
  }

  private key(e: KeyboardEvent): void {
    const n = Math.min(this.result.matches.length, SHOWN);
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      e.preventDefault();
      if (n) this.active = (this.active + (e.key === "ArrowDown" ? 1 : n - 1)) % n;
      this.render();
    } else if (e.key === "Enter") {
      e.preventDefault();
      if (this.pending) {
        this.queued = true;
        this.render();
      } else this.go(this.result.pattern ? -1 : this.active);
    } else if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      this.queued = false;
      this.input.value = "";
      this.update();
      this.input.blur();
    }
  }

  // go goes to the match at i, or to every match of a pattern for -1.
  private go(i: number): void {
    const { matches } = this.result;
    if (!matches.length) return;
    if (i < 0) {
      const result = this.result;
      void this.host.chooseAll(matches).then((lit) => {
        if (this.result !== result) return;
        this.lit = lit;
        this.render();
      });
    } else if (matches[i]) this.host.choose(matches[i]);
    this.list.hidden = true;
  }

  private render(): void {
    const { matches, pattern } = this.result;
    const typed = this.input.value.trim() !== "";
    this.element.dataset.findCount = String(typed ? matches.length : 0);
    if (this.pending) this.element.dataset.findPending = "true";
    else delete this.element.dataset.findPending;
    const n = matches.length;
    const counted = `${n} ${n === 1 ? "match" : "matches"}${this.pending ? " so far, more on their way" : ""}`;
    this.count.textContent = !typed
      ? ""
      : this.queued
        ? `${counted}, going once they arrive`
        : n === 0 && !this.pending
          ? "no match"
          : this.lit
            ? litLine(this.lit)
            : pattern
              ? `${counted}, Enter lights all`
              : counted;
    if (this.lit) this.element.dataset.findLit = `${this.lit.here}/${this.lit.elsewhere}/${this.lit.sheets}`;
    else delete this.element.dataset.findLit;
    this.list.replaceChildren(
      ...matches.slice(0, SHOWN).map((m, i) => {
        const li = this.list.ownerDocument.createElement("li");
        li.className = `find-row${i === this.active && !pattern ? " active" : ""}`;
        li.setAttribute("role", "option");
        li.dataset.kind = m.kind;
        const kind = this.list.ownerDocument.createElement("span");
        kind.className = "find-kind";
        kind.textContent = m.kind;
        const label = this.list.ownerDocument.createElement("span");
        label.className = "find-label";
        label.textContent = m.label;
        li.append(kind, label);
        li.addEventListener("click", () => this.go(i));
        return li;
      }),
    );
    this.list.hidden = !typed || matches.length === 0 || this.input.ownerDocument.activeElement !== this.input;
  }
}

// litLine says where a pattern's matches lit, such as "6 lit here, 14 on 3 other sheets". The canvas's
// sheet steps go to those sheets.
export function litLine(lit: LitCount): string {
  const here = `${lit.here} lit here`;
  if (lit.elsewhere === 0) return here;
  return `${here}, ${lit.elsewhere} on ${lit.sheets} other ${lit.sheets === 1 ? "sheet" : "sheets"}`;
}
