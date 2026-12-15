package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/datasheet/upload"
	"github.com/panyam/agni/internal/credentials"
	"github.com/panyam/agni/internal/teamca"
)

// datasheetsCmd groups the commands that keep datasheets on an agnids serve (agni issue 2577).
func datasheetsCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "datasheets",
		Short: "Keep datasheets on an agnids serve, as designs are kept",
	}
	c.AddCommand(createCmd())
	return c
}

// createCmd creates a datasheet from a PDF, sends the PDF unless --no-pdf, and prints its URL.
func createCmd() *cobra.Command {
	var remote, title, maker, sourceURL, format string
	var mpns, covers []string
	var noPDF bool
	c := &cobra.Command{
		Use:   "create <pdf> --remote <url>",
		Short: "Create a datasheet on an agnids serve from a PDF, and print its URL",
		Long: `create reads the PDF's SHA-256 and its page count, from the PDF's page tree with no pdf2doc,
and creates the datasheet on the server, datasheets/<sha256>. It then sends the PDF, unless --no-pdf
keeps it here for a vendor whose licence forbids a copy. It prints the datasheet's URL.

Creating the same PDF again answers the datasheet already there and changes nothing. agnids push
then reads its pages.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, base, err := storeClient(remote)
			if err != nil {
				return err
			}
			sinks := upload.Remote{Client: client}
			u := &upload.Uploader{Parts: sinks, Records: sinks}
			rec, err := u.Create(cmd.Context(), upload.CreateRequest{
				PDF: args[0], NoPDF: noPDF,
				Datasheet: &dsapi.Datasheet{Title: title, Maker: maker, Covers: covers, Variants: mpns, SourceUrl: sourceURL, FileName: filepath.Base(args[0])},
			})
			if err != nil {
				return err
			}
			return printDatasheet(cmd.OutOrStdout(), base, rec, format)
		},
	}
	remoteFlags(c, &remote, &format)
	c.Flags().StringArrayVar(&mpns, "mpn", nil, "an ordering code the sheet names, such as TXB0104PWR, which a BOM carries (repeatable). A part list finds the datasheet by any of these")
	c.Flags().StringArrayVar(&covers, "cover", nil, "a part designation the sheet prints, such as TXB0104 (repeatable)")
	c.Flags().StringVar(&title, "title", "", "the datasheet's title")
	c.Flags().StringVar(&maker, "maker", "", "the part's manufacturer, such as Texas Instruments")
	c.Flags().StringVar(&sourceURL, "source-url", "", "where the PDF was downloaded from, kept in the record")
	c.Flags().BoolVar(&noPDF, "no-pdf", false, "create the datasheet without sending the PDF, for a vendor whose licence forbids keeping it")
	return c
}

// pushCmd reads pages of a datasheet's PDF with pdf2doc here and sends them to the agnids serve that
// keeps the datasheet, one part per page (agni issue 2577). The server reads no PDF.
func pushCmd() *cobra.Command {
	var remote, pdf2doc, pages, format string
	var runPages int
	c := &cobra.Command{
		Use:   "push <datasheet> <pdf> --remote <url>",
		Short: "Read pages of a datasheet's PDF with pdf2doc here and send them to the agnids serve that keeps it",
		Long: `push reads pages of a PDF with pdf2doc on this machine, --pages-per-run at a time, splits each
run into one part per page, and sends the server the parts it lacks and a record per page. The
datasheet is its URL, as agnids datasheets create prints it, or its name, datasheets/<sha256>.

push never creates a datasheet: one the server lacks is refused, and so is a PDF other than the
datasheet's. --pages reads a range, such as 1-20, so several pushes of disjoint ranges can run at
once. Pushing a range again sends and changes nothing. A page another push already named with
other bytes keeps the first, and push reports it.

A server started with --auth asks for a token: AGNI_TOKEN, or the one agni login kept for the
server. AGNI_CA_FILE names a team's own certificate authority.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := datasheetName(args[0])
			if err != nil {
				return err
			}
			first, last, err := pageRange(pages)
			if err != nil {
				return err
			}
			client, base, err := storeClient(remote)
			if err != nil {
				return err
			}
			sinks := upload.Remote{Client: client}
			errw := cmd.ErrOrStderr()
			u := &upload.Uploader{
				Extract: upload.Pdf2Doc{Cmd: strings.Fields(pdf2doc)}, Parts: sinks, Records: sinks, RunPages: runPages,
				Progress: func(p upload.Progress) {
					if p.Done {
						fmt.Fprintf(errw, "pushed %d pages: %d parts sent, %d the server held; %d pages recorded, %d unchanged, %d kept from an earlier push\n",
							p.PagesRead, p.PartsSent, p.PartsKept, p.Created, p.Unchanged, p.Kept)
						return
					}
					fmt.Fprintf(errw, "read %d of %d pages, %d parts sent, %d the server held\n", p.PagesRead, p.PagesToRead, p.PartsSent, p.PartsKept)
				},
			}
			rec, err := u.Push(cmd.Context(), upload.PushRequest{Name: name, PDF: args[1], First: first, Last: last})
			if err != nil {
				return err
			}
			return printDatasheet(cmd.OutOrStdout(), base, rec, format)
		},
	}
	remoteFlags(c, &remote, &format)
	c.Flags().StringVar(&pages, "pages", "", "the pages to read, FIRST-LAST, such as 21-45. Empty reads every page")
	c.Flags().StringVar(&pdf2doc, "pdf2doc", "python3 datasheet/tools/pdf2doc/pdf2doc.py", "the command that reads a PDF's pages into a doc-IR, as agnids serve's --pdf2doc")
	c.Flags().IntVar(&runPages, "pages-per-run", upload.DefaultRunPages, "how many pages pdf2doc reads at a time")
	return c
}

func remoteFlags(c *cobra.Command, remote, format *string) {
	c.Flags().StringVar(remote, "remote", "", "the agnids serve that keeps the datasheet, such as https://datasheets.example (required)")
	c.Flags().StringVar(format, "format", "text", "text, or json for the datasheet as protojson")
}

// storeClient is a DatasheetStoreService client for the agnids serve at remote, sending its token
// and trusting its team's CA, and the base URL a datasheet's URL starts with.
func storeClient(remote string) (dsapiconnect.DatasheetStoreServiceClient, string, error) {
	if remote == "" {
		return nil, "", fmt.Errorf("--remote names the agnids serve that keeps the datasheet, such as https://datasheets.example")
	}
	u, err := url.Parse(remote)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, "", fmt.Errorf("--remote %q: want a URL like http://localhost:8090", remote)
	}
	base := strings.TrimRight(remote, "/")
	tr, err := teamca.Transport()
	if err != nil {
		return nil, "", fmt.Errorf("--remote %s: %w", remote, err)
	}
	if token := credentials.ForServer(base); token != "" {
		tr = credentials.Bearer(token, tr)
	}
	return dsapiconnect.NewDatasheetStoreServiceClient(&http.Client{Transport: tr}, base+APIPrefix), base, nil
}

// printDatasheet prints rec's URL and how it stands, or rec as protojson.
func printDatasheet(w io.Writer, base string, rec *dsapi.Datasheet, format string) error {
	if format == "json" {
		b, err := protojson.Marshal(rec)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(w, string(b))
		return err
	}
	_, err := fmt.Fprintf(w, "%s/%s\n  %d of %d pages read, PDF stored: %v\n", base, rec.GetName(), rec.GetPagesPresent(), rec.GetPageCount(), rec.GetPdfStored())
	return err
}

var datasheetRef = regexp.MustCompile(`(?:^|/)datasheets/([0-9a-f]{64})/?$`)

// datasheetName reads a datasheet's URL or name into its name.
func datasheetName(arg string) (string, error) {
	m := datasheetRef.FindStringSubmatch(arg)
	if m == nil {
		return "", fmt.Errorf("%q names no datasheet: want its URL, such as https://host/datasheets/<sha256>, or datasheets/<sha256>", arg)
	}
	return "datasheets/" + m[1], nil
}

// pageRange reads --pages, FIRST-LAST. Empty is every page, 0 and 0.
func pageRange(s string) (int, int, error) {
	if s == "" {
		return 0, 0, nil
	}
	var first, last int
	if n, err := fmt.Sscanf(s, "%d-%d", &first, &last); err != nil || n != 2 || first < 1 || last < first {
		return 0, 0, fmt.Errorf("--pages %q: want FIRST-LAST, such as 21-45", s)
	}
	return first, last, nil
}
