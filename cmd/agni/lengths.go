package main

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/core/render"
	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// lengthsCmd measures nets' routed lengths, vias, skew and delay (agni issue 2028). It asks
// MeasureNetLengths, so the terminal and the viewer read one answer, and --format csv writes the
// lengths table Tabulate projects (C35).
func lengthsCmd() *cobra.Command {
	var nets []string
	var ref, format, outPath, remoteURL string
	var orderBy []string
	cmd := &cobra.Command{
		Use:   "lengths <file>",
		Short: "Measure nets' routed lengths, vias, skew and delay on the board",
		Long: "lengths measures each net --net names along its copper, from pad centre to pad centre, and\n" +
			"counts its vias. A pattern matches whole names without case, * any run and ? one character,\n" +
			"such as --net 'USBC*_D*'. A net continues through one series resistor, capacitor, inductor,\n" +
			"ferrite or net tie at a time, and the chain columns add up the nets it passes through.\n\n" +
			"--ref names the net skew is measured against. delay_ps estimates the chain's delay from the\n" +
			"board's stack, and is blank where the stack lacks a thickness or dielectric constant.\n" +
			"board.length and board.via_count answer the same numbers in a query or a rule.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "text" && format != "json" && format != "csv" {
				return fmt.Errorf("--format %s: want text, json or csv", format)
			}
			if len(nets) == 0 {
				return fmt.Errorf("name the nets to measure with --net, such as --net 'USBC*_D*'")
			}
			closeOut, err := redirectOut(cmd, outPath)
			if err != nil {
				return err
			}
			defer closeOut()
			ll := &localLoader{loader: newLoader()}
			var svc lengthsAPI = service.NewDesignViewService(ll, nil, render.Style{}, cliProjects())
			var snaps snapshotAPI = service.NewSnapshotService(ll, cliProjects(), nil, "")
			addr := cliArgURI
			if remoteURL != "" {
				if err := refuseLocalOnly(cmd); err != nil {
					return err
				}
				r, err := dialRemote(cmd.Context(), remoteURL)
				if err != nil {
					return err
				}
				svc, snaps, addr = r.lengths(), r.snapshots(), r.uri
			}
			uri, err := addr(args[0])
			if err != nil {
				return err
			}
			snap, drop, err := ingest(cmd.Context(), snaps, &webapi.Snapshot{Uri: uri})
			if err != nil {
				return rpcFailed(err)
			}
			defer drop()
			resp, err := svc.MeasureNetLengths(cmd.Context(), &webapi.MeasureNetLengthsRequest{Snapshot: snap, Nets: nets, Reference: ref})
			if err != nil {
				return rpcFailed(err)
			}
			w := cmd.OutOrStdout()
			switch format {
			case "json":
				b, err := protojson.MarshalOptions{Multiline: true, Indent: "  ", EmitUnpopulated: true}.Marshal(resp)
				if err != nil {
					return err
				}
				fmt.Fprintln(w, string(b))
			case "csv":
				out, err := service.TableService{}.Tabulate(context.Background(), &webapi.TabulateRequest{Answer: &webapi.TabulateRequest_Lengths{Lengths: resp}})
				if err != nil {
					return err
				}
				if err := writeTableCSV(w, out.GetTables()[0], orderBy); err != nil {
					return err
				}
			default:
				if err := writeLengthsText(w, resp); err != nil {
					return err
				}
			}
			switch {
			case !resp.GetHasBoard():
				return fmt.Errorf("%s has no board, so no net has a routed length", args[0])
			case len(resp.GetRows()) == 0:
				return fmt.Errorf("no net matches %s", strings.Join(nets, ", "))
			}
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&nets, "net", nil, "a net name or pattern to measure, such as USBC*_D*; repeat for more")
	cmd.Flags().StringVar(&ref, "ref", "", "the net each row's skew is measured against")
	cmd.Flags().StringVar(&format, "format", "text", "text|json|csv")
	cmd.Flags().StringSliceVar(&orderBy, "order-by", nil, "with --format csv, sort by these columns (prefix - to reverse)")
	outFileFlag(cmd, &outPath)
	remoteFlag(cmd, &remoteURL)
	return cmd
}

// writeLengthsText writes one line per net, then a line for each pattern that matched nothing.
func writeLengthsText(w io.Writer, resp *webapi.MeasureNetLengthsResponse) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NET\tLENGTH\tVIAS\tTHROUGH\tCHAIN LENGTH\tCHAIN VIAS\tSKEW\tDELAY\tLAYERS")
	mm := func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) + " mm" }
	for _, r := range resp.GetRows() {
		skew, delay := "", ""
		if r.SkewMm != nil {
			skew = mm(r.GetSkewMm())
		}
		if r.DelayPs != nil {
			delay = strconv.FormatFloat(r.GetDelayPs(), 'f', 1, 64) + " ps"
		}
		var layers []string
		for _, l := range r.GetLayers() {
			layers = append(layers, l.GetLayer()+" "+mm(l.GetLengthMm()))
		}
		fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\t%d\t%s\t%s\t%s\n", r.GetNet(), mm(r.GetLengthMm()), r.GetVias(),
			strings.Join(r.GetThrough(), ", "), mm(r.GetChainLengthMm()), r.GetChainVias(), skew, delay, strings.Join(layers, ", "))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	for _, p := range resp.GetUnmatched() {
		fmt.Fprintf(w, "\n%s names no net.", p)
	}
	if resp.GetReferenceMissing() {
		fmt.Fprint(w, "\n--ref names no measured net, so no row has a skew.")
	}
	if len(resp.GetUnmatched()) > 0 || resp.GetReferenceMissing() {
		fmt.Fprintln(w)
	}
	return nil
}
