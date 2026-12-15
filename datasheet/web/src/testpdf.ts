// makePdf writes a PDF of n pages, each printing its number, for tests (agni issue 2578). It is the
// same PDF exercises/datasheets_push.py makes, so no vendor document is involved.
export function makePdf(n: number, title = "SYNTH0104"): Uint8Array {
  let out = "%PDF-1.4\n";
  const offsets: number[] = [];
  const obj = (body: string): void => {
    offsets.push(out.length);
    out += `${offsets.length} 0 obj\n${body}\nendobj\n`;
  };
  const kids = Array.from({ length: n }, (_, i) => `${4 + 2 * i} 0 R`).join(" ");
  obj("<< /Type /Catalog /Pages 2 0 R >>");
  obj(`<< /Type /Pages /Kids [${kids}] /Count ${n} >>`);
  obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>");
  for (let i = 0; i < n; i++) {
    const text = `BT /F1 24 Tf 72 700 Td (${title} page ${i + 1}) Tj ET`;
    obj(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents ${5 + 2 * i} 0 R >>`);
    obj(`<< /Length ${text.length} >>\nstream\n${text}\nendstream`);
  }
  const xref = out.length;
  out += `xref\n0 ${offsets.length + 1}\n0000000000 65535 f \n`;
  for (const o of offsets) out += `${String(o).padStart(10, "0")} 00000 n \n`;
  out += `trailer\n<< /Size ${offsets.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;
  return new TextEncoder().encode(out);
}
