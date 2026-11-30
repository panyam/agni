// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { COUNTDOWN_SECONDS, countdown, openingSoon } from "./loadcountdown.js";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

// A Load page failure the viewer can recover from opens the viewer by itself, counting down on the
// button, unless the reader stays (agni issue 1998).
describe("countdown", () => {
  it("ticks from the start to 1, then is done", () => {
    const ticks: number[] = [];
    const done = vi.fn();
    countdown(3, (n) => ticks.push(n), done);
    vi.advanceTimersByTime(2000);
    expect(done).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1000);
    expect(ticks).toEqual([3, 2, 1]);
    expect(done).toHaveBeenCalledOnce();
  });

  it("is never done once stopped", () => {
    const done = vi.fn();
    const stop = countdown(3, () => {}, done);
    vi.advanceTimersByTime(1000);
    stop();
    vi.advanceTimersByTime(5000);
    expect(done).not.toHaveBeenCalled();
  });
});

describe("openingSoon", () => {
  function page() {
    document.body.innerHTML = `<div class="ld-actions"><a id="load-anyway" href="/mounts/m/b.kicad_sch/view?loaded=1">Open the viewer anyway</a></div>`;
    return document.getElementById("load-anyway") as HTMLAnchorElement;
  }

  it("counts down on the link and then opens it", () => {
    const link = page();
    const go = vi.fn();
    openingSoon(link, go);
    expect(link.textContent).toBe(`Open the viewer anyway (${COUNTDOWN_SECONDS})`);
    vi.advanceTimersByTime((COUNTDOWN_SECONDS - 1) * 1000);
    expect(link.textContent).toBe("Open the viewer anyway (1)");
    expect(go).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1000);
    expect(go).toHaveBeenCalledWith(link.href);
  });

  it("stays when the reader clicks Stay, and leaves the link to click", () => {
    const link = page();
    const go = vi.fn();
    openingSoon(link, go);
    const stay = document.getElementById("load-stay") as HTMLButtonElement;
    expect(stay.hidden).toBe(false);
    stay.click();
    vi.advanceTimersByTime(10_000);
    expect(go).not.toHaveBeenCalled();
    expect(link.textContent).toBe("Open the viewer anyway");
    expect(stay.hidden).toBe(true);
  });
});
