import { describe, expect, it, vi } from "vitest";
import { BoardTextSetting, DEFAULT_TEXT_MODES, MIN_TEXT_PX, NEAR_PX, SMART_OFF, SmartText, parseModes, placeSmart, textCss, type SmartLabel } from "./boardtext.js";
import { textModesSection } from "./layerpopover.js";

function memoryStorage(): Storage {
  const m = new Map<string, string>();
  return { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => void m.set(k, v), removeItem: (k) => void m.delete(k), clear: () => m.clear(), key: () => null, length: 0 } as Storage;
}

const box = (kind: SmartLabel["kind"], left: number, top: number, w = 40, h = 10): SmartLabel => ({ kind, left, top, right: left + w, bottom: top + h });

describe("board text modes (agni issue 2251)", () => {
  it("opens with designators and values Smart, notes Off and board text On, and keeps a stored choice", () => {
    expect(parseModes(null)).toEqual(DEFAULT_TEXT_MODES);
    expect(DEFAULT_TEXT_MODES).toEqual({ reference: "smart", value: "smart", user: "off", gr: "on" });
    expect(parseModes('{"user":"on","value":"sideways"}')).toEqual({ ...DEFAULT_TEXT_MODES, user: "on" });
    expect(parseModes("not json")).toEqual(DEFAULT_TEXT_MODES);
  });

  it("hides an Off kind, hides a Smart kind's dropped labels by visibility, and leaves an On kind alone", () => {
    const css = textCss({ reference: "smart", value: "on", user: "off", gr: "on" });
    expect(css).toContain('text[data-text-kind="user"] { display: none; }');
    expect(css).toContain(`text[data-text-kind="reference"][${SMART_OFF}] { visibility: hidden; }`);
    expect(css).not.toContain('"value"');
    expect(css).not.toContain('"gr"');
  });

  it("keeps the reader's choice, rewrites its rule and tells its listeners", () => {
    const storage = memoryStorage();
    const s = new BoardTextSetting(() => storage);
    s.style(document);
    const heard = vi.fn();
    s.onChange(heard);
    s.set("user", "on");
    expect(heard).toHaveBeenCalledTimes(1);
    expect(new BoardTextSetting(() => storage).mode("user")).toBe("on");
    expect([...document.querySelectorAll("style")].some((el) => el.textContent?.includes('"user"'))).toBe(false);
    s.set("user", "off");
    expect([...document.querySelectorAll("style")].some((el) => el.textContent?.includes('text[data-text-kind="user"] { display: none; }'))).toBe(true);
  });
});

describe("placeSmart", () => {
  it("keeps a designator over the value it overlaps", () => {
    const kept = placeSmart([box("value", 0, 0), box("reference", 10, 2)], null);
    expect([...kept]).toEqual([1]);
  });

  it("keeps labels that overlap nothing, whatever their kind", () => {
    expect(placeSmart([box("user", 0, 0), box("value", 100, 0), box("reference", 200, 0)], null).size).toBe(3);
  });

  it("drops a label too small to read", () => {
    expect(placeSmart([box("reference", 0, 0, 30, MIN_TEXT_PX - 1)], null).size).toBe(0);
    expect(placeSmart([box("reference", 0, 0, 30, MIN_TEXT_PX)], null).size).toBe(1);
  });

  it("draws a value or a note near the cursor ahead of the designator it overlaps", () => {
    const labels = [box("reference", 10, 2), box("value", 0, 0)];
    expect([...placeSmart(labels, { x: 5, y: 5 })]).toEqual([1]);
    expect([...placeSmart(labels, { x: 5 + NEAR_PX + 50, y: 5 })]).toEqual([0]);
  });

  it("keeps the larger of two labels of a kind that overlap", () => {
    expect([...placeSmart([box("reference", 0, 0, 40, 8), box("reference", 5, 0, 40, 20)], null)]).toEqual([1]);
  });
});

describe("SmartText", () => {
  it("marks the labels Smart drops, and clears the marks when the kind is no longer Smart", () => {
    const storage = memoryStorage();
    const setting = new BoardTextSetting(() => storage);
    const root = document.createElement("div");
    const text = (kind: string, left: number) => {
      const t = document.createElementNS("http://www.w3.org/2000/svg", "text");
      t.setAttribute("data-text-kind", kind);
      t.getBoundingClientRect = () => ({ left, top: 0, right: left + 40, bottom: 10, width: 40, height: 10, x: left, y: 0, toJSON: () => ({}) }) as DOMRect;
      root.append(t);
      return t;
    };
    const ref = text("reference", 10);
    const val = text("value", 0);
    const smart = new SmartText(root, setting);
    smart.measure();
    expect(ref.hasAttribute(SMART_OFF)).toBe(false);
    expect(val.hasAttribute(SMART_OFF)).toBe(true);
    expect(smart.counts()).toEqual({ shown: 1, measured: 2 });
    setting.set("value", "on");
    expect(val.hasAttribute(SMART_OFF)).toBe(false);
    smart.dispose();
  });
});

describe("the layer popup's Text section", () => {
  it("shows each kind's mode, and sets it", () => {
    const setting = new BoardTextSetting(() => memoryStorage());
    const section = textModesSection(document, setting);
    const pressed = (kind: string) => section.element.querySelector(`[data-text-kind="${kind}"] button[aria-pressed="true"]`)?.getAttribute("data-mode");
    expect(pressed("user")).toBe("off");
    expect(pressed("reference")).toBe("smart");
    section.element.querySelector<HTMLButtonElement>('[data-text-kind="user"] button[data-mode="on"]')!.click();
    expect(setting.mode("user")).toBe("on");
    expect(pressed("user")).toBe("on");
    section.dispose();
  });
});
