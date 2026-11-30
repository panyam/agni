// brandName is what this server calls itself on its pages (--brand-name, agni issue 1986). The page
// shell writes it into <meta name="agni-brand">, and a page with none is agni's own.
export function brandName(doc: Document = document): string {
  const v = doc.querySelector('meta[name="agni-brand"]')?.getAttribute("content")?.trim();
  return v || "Agni";
}
