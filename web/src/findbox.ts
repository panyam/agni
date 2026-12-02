// FindBox is the viewer's find box (agni issue 2035): a field beside the control bar that lists the
// parts, nets and pins matching what the reader types, as they type. Enter or a click on a row goes to
// that match. A pattern goes to every match at once. / puts the cursor in the box from anywhere on
// the page, and Escape clears it. The matching lives in findindex.ts, and the host decides what going
// to a match does.

import { find, type FindEntry, type FindResult } from "./findindex.js";

// SHOWN is how many rows the list draws. The count above it says how many matched.
const SHOWN = 50;

export interface FindBoxHost {
  // choose goes to one match, and chooseAll to every match of a pattern.
  choose(entry: FindEntry): void;
  chooseAll(entries: FindEntry[]): void;
}

export class FindBox {
  readonly element: HTMLElement;
  private readonly input: HTMLInputElement;
  private readonly list: HTMLElement;
  private readonly count: HTMLElement;
  private entries: FindEntry[] = [];
  private result: FindResult = { matches: [], pattern: false };
  private active = 0;

  constructor(
    private readonly host: FindBoxHost,
    doc: Document = document,
  ) {
    this.element = doc.createElement("div");
    this.element.className = "find-box";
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
    this.element.append(this.input, this.count, this.list);
    this.input.addEventListener("input", () => this.update());
    this.input.addEventListener("keydown", (e) => this.key(e));
    this.input.addEventListener("focus", () => this.render());
    // The list closes once the field loses focus. A press on a row keeps the focus, so its click lands.
    this.input.addEventListener("blur", () => (this.list.hidden = true));
    this.list.addEventListener("mousedown", (e) => e.preventDefault());
  }

  // setEntries takes the names of a newly read design, or none while no design is read.
  setEntries(entries: FindEntry[]): void {
    this.entries = entries;
    this.update();
  }

  // focus puts the cursor in the box and selects what it holds, for the / shortcut.
  focus(): void {
    this.input.focus();
    this.input.select();
  }

  private update(): void {
    this.result = find(this.entries, this.input.value);
    this.active = 0;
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
      this.go(this.result.pattern ? -1 : this.active);
    } else if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      this.input.value = "";
      this.update();
      this.input.blur();
    }
  }

  // go goes to the match at i, or to every match of a pattern for -1.
  private go(i: number): void {
    const { matches } = this.result;
    if (!matches.length) return;
    if (i < 0) this.host.chooseAll(matches);
    else if (matches[i]) this.host.choose(matches[i]);
    this.list.hidden = true;
  }

  private render(): void {
    const { matches, pattern } = this.result;
    const typed = this.input.value.trim() !== "";
    this.element.dataset.findCount = String(typed ? matches.length : 0);
    const n = matches.length;
    const counted = `${n} ${n === 1 ? "match" : "matches"}`;
    this.count.textContent = !typed ? "" : n === 0 ? "no match" : pattern ? `${counted}, Enter lights all` : counted;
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
