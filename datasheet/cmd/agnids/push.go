package main

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/datasheet/upload"
	"github.com/panyam/agni/internal/credentials"
	"github.com/panyam/agni/internal/teamca"
)

// pushCmd reads a datasheet PDF with pdf2doc here and pushes it to a running agnids serve as
// per-page parts (agni issue 2577). The server pays no extraction cost.
func pushCmd() *cobra.Command {
	var remote, pdf2doc, title, maker, sourceURL, format string
	var mpns, covers []string
	var noPDF bool
	var runPages int
	c := &cobra.Command{
		Use:   "push <pdf> --remote <url>",
		Short: "Read a datasheet PDF with pdf2doc here and push it to an agnids serve as one part per page",
		Long: `push reads a datasheet PDF with pdf2doc on this machine, --pages-per-run pages at a time, and
splits each run into one part per page. It asks the server which parts it lacks and sends only
those, then the PDF unless --no-pdf, then the datasheet's record. Pushing the same PDF again sends
nothing. The server keeps the pages in agni serve's parts store, the PDF in its --uploads, and the
record in its --store (agni issue 2577).

--no-pdf keeps the PDF off the server, for a vendor whose licence forbids keeping it. The record
says so and keeps --source-url, and the pages are still served.

A server started with --auth asks for a token: AGNI_TOKEN, or the one agni login kept for the
server. AGNI_CA_FILE names a team's own certificate authority.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if remote == "" {
				return fmt.Errorf("--remote names the agnids serve to push to, such as https://datasheets.example")
			}
			u, err := url.Parse(remote)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return fmt.Errorf("--remote %q: want a URL like http://localhost:8090", remote)
			}
			base := strings.TrimRight(remote, "/")
			tr, err := teamca.Transport()
			if err != nil {
				return fmt.Errorf("--remote %s: %w", remote, err)
			}
			if token := credentials.ForServer(base); token != "" {
				tr = credentials.Bearer(token, tr)
			}
			client := dsapiconnect.NewDatasheetStoreServiceClient(&http.Client{Transport: tr}, base+APIPrefix)
			sinks := upload.Remote{Client: client}
			out, errw := cmd.OutOrStdout(), cmd.ErrOrStderr()
			u2 := &upload.Uploader{
				Extract: upload.Pdf2Doc{Cmd: strings.Fields(pdf2doc)}, Parts: sinks, Records: sinks, RunPages: runPages,
				Progress: func(p upload.Progress) {
					switch {
					case p.Done:
						fmt.Fprintf(errw, "pushed: %d pages, %d parts sent, %d the server held, PDF sent: %v\n", p.PageCount, p.PartsSent, p.PartsKept, p.PDFSent)
					default:
						fmt.Fprintf(errw, "read %d of %d pages, %d parts sent, %d the server held\n", p.PagesRead, p.PageCount, p.PartsSent, p.PartsKept)
					}
				},
			}
			rec, err := u2.Upload(cmd.Context(), upload.Request{
				PDF: args[0], NoPDF: noPDF,
				Datasheet: &dsapi.StoredDatasheet{Title: title, Maker: maker, Covers: covers, Variants: mpns, SourceUrl: sourceURL},
			})
			if err != nil {
				return err
			}
			if format == "json" {
				b, err := protojson.Marshal(rec)
				if err != nil {
					return err
				}
				fmt.Fprintln(out, string(b))
				return nil
			}
			fmt.Fprintf(out, "%s: %q, %d pages, PDF stored: %v\n  producer: %s\n", rec.GetName(), rec.GetTitle(), rec.GetPageCount(), rec.GetPdfStored(), rec.GetProducer())
			return nil
		},
	}
	c.Flags().StringVar(&remote, "remote", "", "the agnids serve to push to, such as https://datasheets.example (required)")
	c.Flags().StringArrayVar(&mpns, "mpn", nil, "an ordering code the sheet names, such as TXB0104PWR, which a BOM carries (repeatable). A part list finds the datasheet by any of these")
	c.Flags().StringArrayVar(&covers, "cover", nil, "a part designation the sheet prints, such as TXB0104 (repeatable)")
	c.Flags().StringVar(&title, "title", "", "the datasheet's title. Empty takes the one pdf2doc reads")
	c.Flags().StringVar(&maker, "maker", "", "the part's manufacturer, such as Texas Instruments")
	c.Flags().StringVar(&sourceURL, "source-url", "", "where the PDF was downloaded from, kept in the record")
	c.Flags().BoolVar(&noPDF, "no-pdf", false, "push the pages and the record without the PDF, for a vendor whose licence forbids keeping it")
	c.Flags().StringVar(&pdf2doc, "pdf2doc", "python3 datasheet/tools/pdf2doc/pdf2doc.py", "the command that reads a PDF's pages into a doc-IR, as agnids serve's --pdf2doc")
	c.Flags().IntVar(&runPages, "pages-per-run", upload.DefaultRunPages, "how many pages pdf2doc reads at a time")
	c.Flags().StringVar(&format, "format", "text", "text, or json for the record as protojson")
	return c
}
