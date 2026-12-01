// writeReadout sets the canvas readout's text, and its tooltip to the same text. The readout
// truncates a long sheet name with an ellipsis, so the tooltip keeps the whole of it (agni issue
// 2001).
export function writeReadout(el: HTMLElement, text: string): void {
  el.textContent = text;
  el.title = text;
}
