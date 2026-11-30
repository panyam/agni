// A Load page failure the viewer can recover from opens the viewer by itself after a few seconds
// (agni issue 1998). The button that opens it counts down, and Stay keeps the reader on the page. A
// reader who only wants to look at the board never has to act on an error they cannot fix.

// COUNTDOWN_SECONDS is how long the page waits before it opens the viewer.
export const COUNTDOWN_SECONDS = 5;

// Timers is the clock the countdown runs on, so a test can drive it.
export interface Timers {
  setInterval(fn: () => void, ms: number): unknown;
  clearInterval(id: unknown): void;
}

// countdown counts seconds down from `from`, calling tick with each value left, from `from` to 1.
// After the last it calls done. It returns stop, which ends it with done never called.
export function countdown(from: number, tick: (left: number) => void, done: () => void, timers: Timers = globalThis as unknown as Timers): () => void {
  let left = from;
  tick(left);
  const id = timers.setInterval(() => {
    left -= 1;
    if (left > 0) {
      tick(left);
      return;
    }
    timers.clearInterval(id);
    done();
  }, 1000);
  return () => timers.clearInterval(id);
}

// openingSoon starts the countdown on the page's "Open the viewer anyway" link and adds a Stay button
// beside it. At zero the page goes to the link. Stay ends the countdown and puts the link's text back,
// and the reader can still click it.
export function openingSoon(link: HTMLAnchorElement, go: (href: string) => void, timers?: Timers): () => void {
  const text = link.textContent ?? "";
  const doc = link.ownerDocument;
  let stay = doc.getElementById("load-stay") as HTMLButtonElement | null;
  if (!stay) {
    stay = doc.createElement("button");
    stay.id = "load-stay";
    stay.type = "button";
    stay.className = "ld-stay";
    stay.textContent = "Stay";
    link.after(stay);
  }
  stay.hidden = false;
  const stayButton = stay;
  const stop = countdown(
    COUNTDOWN_SECONDS,
    (left) => {
      link.textContent = `${text} (${left})`;
    },
    () => go(link.href),
    timers,
  );
  const cancel = () => {
    stop();
    link.textContent = text;
    stayButton.hidden = true;
  };
  stayButton.onclick = cancel;
  return cancel;
}
