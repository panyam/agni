"""Helpers for exercises/datasheets_push.sh (agni issue 2577). Run with python3 -I.

  datasheets_push.py pdf OUT N            writes a synthetic PDF of N pages to OUT
  datasheets_push.py pdf2doc PDF --pages F-L -o OUT
                                          a pdf2doc stand-in: writes a doc-IR of pages F to L

The PDF is made here, so the exercise needs no download and no docling. Each page prints its
number, and the stand-in's doc-IR gives each page a heading. PDF2DOC in the
exercise's environment runs the real pdf2doc instead.
"""
import hashlib
import sys

TITLE = "SYNTH0104"


def make_pdf(n):
    out = bytearray(b"%PDF-1.4\n")
    offsets = []

    def obj(body):
        offsets.append(len(out))
        out.extend(f"{len(offsets)} 0 obj\n{body}\nendobj\n".encode())

    kids = " ".join(f"{4 + 2 * i} 0 R" for i in range(n))
    obj("<< /Type /Catalog /Pages 2 0 R >>")
    obj(f"<< /Type /Pages /Kids [{kids}] /Count {n} >>")
    obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
    for i in range(n):
        text = f"BT /F1 24 Tf 72 700 Td ({TITLE} page {i + 1}) Tj ET"
        obj(f"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 3 0 R >> >> /Contents {5 + 2 * i} 0 R >>")
        obj(f"<< /Length {len(text)} >>\nstream\n{text}\nendstream")
    xref = len(out)
    out.extend(f"xref\n0 {len(offsets) + 1}\n0000000000 65535 f \n".encode())
    for o in offsets:
        out.extend(f"{o:010d} 00000 n \n".encode())
    out.extend(f"trailer\n<< /Size {len(offsets) + 1} /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n".encode())
    return bytes(out)


def page_count(pdf):
    return pdf.count(b"/Type /Page ")


def pdf2doc(args):
    pdf_path = args[0]
    first, last = (int(x) for x in args[args.index("--pages") + 1].split("-"))
    out = args[args.index("-o") + 1]
    pdf = open(pdf_path, "rb").read()
    n = page_count(pdf)
    lines = [f'content_hash: "sha256:{hashlib.sha256(pdf).hexdigest()}"', 'source_format: "pdf"',
             f'title: "{TITLE}"', 'producer: "datasheets_push.py/1"', f"page_count: {n}"]
    for p in range(first, min(last, n) + 1):
        lines += ["pages {", f"  number: {p}", "  width: 612", "  height: 792",
                  f'  text_blocks {{ id: "p{p}.x1" text: "{TITLE} page {p}" kind: "heading" bbox {{ x: 72 y: 72 width: 300 height: 24 }} }}',
                  "}"]
    open(out, "w").write("\n".join(lines) + "\n")


def main():
    if sys.argv[1] == "pdf":
        open(sys.argv[2], "wb").write(make_pdf(int(sys.argv[3])))
    elif sys.argv[1] == "pdf2doc":
        pdf2doc(sys.argv[2:])
    else:
        sys.exit(f"unknown command {sys.argv[1]}")


if __name__ == "__main__":
    main()
