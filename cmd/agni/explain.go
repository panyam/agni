package main

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/panyam/agni/core/check"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// propertyAPI is the PropertyService surface agni explain reads, in process or on a server.
type propertyAPI interface {
	ExplainEntity(context.Context, *webapi.ExplainEntityRequest) (*webapi.ExplainEntityResponse, error)
	ListClaims(context.Context, *webapi.ListClaimsRequest) (*webapi.ListClaimsResponse, error)
}

func explainCmd() *cobra.Command {
	var netName, pin, component, claims, format, remoteURL, outPath string
	cmd := &cobra.Command{
		Use:   "explain <design>",
		Short: "Say what a net, a pin or a part is claimed to be, by which source, and where the claims disagree",
		Long: "explain lists every claim on one entity of a design: --net by name, --pin as REF.PIN with the pin's " +
			"designator or its datasheet name, or --component by ref-des. Each claim shows its source (name, " +
			"declared or datasheet), its producer, the layer that made it, and whether it counts. Claims of " +
			"different kinds about one key are compared, and a disagreement is printed with both sources. " +
			"--claims lists every claim in the design instead, filtered by an AIP-160 expression such as " +
			"'key = \"volts\" AND disagrees' (agni issue 2420).\n\n" +
			"Each claim also gives its key and value, with a datasheet's range. A claim beaten by an override says so, " +
			"and so does a claim in an unresolved overlap. Below the claims, agreement compares the claims of " +
			"different kinds about each key, as the volts-agreement rule does.\n\n" +
			"The --claims filter takes the fields subject_kind, subject, pin, key, value, num, source, producer, " +
			"layer, counts, overridden, conflicting and disagrees. A bare name tests one of the last four. Text " +
			"fields compare without case and take =, != and : (a substring), and num takes the ordering operators " +
			"too. Quote a value holding : or *, as in 'producer = \"intent:*\"'. A quoted value may start or end " +
			"with * for a suffix or prefix match. agni lexicon --net shows a net's roles and the patterns its " +
			"name matches.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			listing := cmd.Flags().Changed("claims")
			asked := 0
			for _, v := range []string{netName, pin, component} {
				if v != "" {
					asked++
				}
			}
			if listing {
				asked++
			}
			if asked != 1 {
				return fmt.Errorf("pass exactly one of --net, --pin, --component or --claims")
			}
			switch {
			case format == "csv" && !listing:
				return fmt.Errorf("--format csv writes the --claims table")
			case format != "text" && format != "json" && format != "csv":
				return fmt.Errorf("--format %s: want text, json or csv", format)
			}
			subject, err := explainSubject(netName, pin, component)
			if err != nil {
				return err
			}
			closeOut, err := redirectOut(cmd, outPath)
			if err != nil {
				return err
			}
			defer closeOut()

			ll := &localLoader{loader: newLoader()}
			checks := service.NewCheckService(ll, check.DefaultCatalog(), nil, "", nil, cliProjects())
			var svc propertyAPI = service.NewPropertyService(checks)
			var snaps snapshotAPI = checks.Snapshots()
			addr := cliArgURI
			if remoteURL != "" {
				r, err := dialRemote(cmd.Context(), remoteURL)
				if err != nil {
					return err
				}
				svc, snaps, addr = r.properties(), r.snapshots(), r.uri
			}
			uri, err := addr(args[0])
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			snap, drop, err := ingest(ctx, snaps, &webapi.Snapshot{Uri: uri})
			if err != nil {
				return rpcFailed(err)
			}
			defer drop()
			out := cmd.OutOrStdout()

			var resp proto.Message
			if listing {
				t, err := allClaims(ctx, svc, snap, claims)
				if err != nil {
					return rpcFailed(err)
				}
				resp = t
				switch format {
				case "text":
					writeClaimTable(out, t)
				case "csv":
					return writeTableCSV(out, t, nil)
				}
			} else {
				r, err := svc.ExplainEntity(ctx, &webapi.ExplainEntityRequest{Snapshot: snap, Subject: subject})
				if err != nil {
					return rpcFailed(err)
				}
				resp = r
				if format == "text" {
					writeExplainEntity(out, r)
				}
			}
			if format == "json" {
				// protojson of the wire message (C31).
				b, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(resp)
				if err != nil {
					return err
				}
				fmt.Fprintln(out, string(b))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&netName, "net", "", "explain this net, by its name or a hierarchy leaf only one net has")
	cmd.Flags().StringVar(&pin, "pin", "", "explain this pin, as REF.PIN, such as U3.VOUT or U3.5")
	cmd.Flags().StringVar(&component, "component", "", "explain this part, by its ref-des")
	cmd.Flags().StringVar(&claims, "claims", "", "list every claim the AIP-160 filter selects; \"\" lists them all")
	cmd.Flags().StringVar(&format, "format", "text", "text | json (the wire message) | csv (--claims only)")
	remoteFlag(cmd, &remoteURL)
	outFileFlag(cmd, &outPath)
	return cmd
}

// explainSubject is the entity the flags name, or nil for --claims.
func explainSubject(netName, pin, component string) (*checkspb.Subject, error) {
	switch {
	case netName != "":
		return &checkspb.Subject{Kind: "net", Ref: netName}, nil
	case component != "":
		return &checkspb.Subject{Kind: "component", Ref: component}, nil
	case pin != "":
		ref, p, ok := strings.Cut(pin, ".")
		if !ok || ref == "" || p == "" {
			return nil, fmt.Errorf("--pin %s: want REF.PIN, such as U3.VOUT", pin)
		}
		return &checkspb.Subject{Kind: "pin", Ref: ref, Pin: p}, nil
	}
	return nil, nil
}

// allClaims reads every page of ListClaims into one table.
func allClaims(ctx context.Context, svc propertyAPI, snap, filter string) (*webapi.Table, error) {
	var t *webapi.Table
	token := ""
	for {
		r, err := svc.ListClaims(ctx, &webapi.ListClaimsRequest{Snapshot: snap, Filter: filter, PageSize: 5000, PageToken: token})
		if err != nil {
			return nil, err
		}
		if t == nil {
			t = r.GetClaims()
		} else {
			t.Rows = append(t.Rows, r.GetClaims().GetRows()...)
		}
		if token = r.GetNextPageToken(); token == "" {
			return t, nil
		}
	}
}

// claimLayerLabel spells a claim's layer as the lexicon listing spells a tier, "project (properties)".
func claimLayerLabel(c *webapi.Claim) string {
	w := service.LayerWord(c.GetLayer())
	if c.GetLayerName() != "" {
		w += " (" + c.GetLayerName() + ")"
	}
	return w
}

func claimValue(v string, minV, maxV *float64) string {
	if minV == nil && maxV == nil {
		return v
	}
	f := func(p *float64) string {
		if p == nil {
			return "?"
		}
		return strconv.FormatFloat(*p, 'g', -1, 64)
	}
	return v + " (" + f(minV) + " to " + f(maxV) + ")"
}

func writeExplainEntity(w io.Writer, r *webapi.ExplainEntityResponse) {
	s := r.GetSubject()
	switch s.GetKind() {
	case "pin":
		fmt.Fprintf(w, "%s pin %s\n", s.GetRef(), s.GetPin())
	default:
		fmt.Fprintf(w, "%s, a %s\n", s.GetRef(), s.GetKind())
	}
	for _, role := range r.GetRoles() {
		line := fmt.Sprintf("  %s (%s)", strings.ToLower(strings.TrimPrefix(role.GetRoleKind().String(), "ROLE_")), roleSourceLabel(role))
		if role.GetReason() != "" {
			line += ": " + role.GetReason()
		}
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w)
	if len(r.GetClaims()) == 0 {
		fmt.Fprintln(w, "no claims")
		return
	}
	fmt.Fprintln(w, "its claims")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, c := range r.GetClaims() {
		p := c.GetProperty()
		mark := "counts"
		switch {
		case p.GetConflictsWith() != "":
			mark = "conflicts with " + p.GetConflictsWith()
		case p.GetOverriddenBy() != "":
			mark = "beaten by " + p.GetOverriddenBy()
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\t%s\n", p.GetKey(), claimValue(p.GetValue(), p.Min, p.Max),
			sourceWord(p.GetSource().GetKind().String()), p.GetSource().GetProducer(), claimLayerLabel(c), mark)
	}
	tw.Flush()
	if len(r.GetAgreements()) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "agreement")
	for _, a := range r.GetAgreements() {
		if a.GetAgrees() {
			fmt.Fprintf(w, "  %s agrees across %d kinds of claim\n", a.GetKey(), a.GetKinds())
			continue
		}
		fmt.Fprintf(w, "  %s disagrees: %s\n", a.GetKey(), a.GetStatement())
	}
}

// sourceWord is a claim's kind as one word, "name", "declared" or "datasheet".
func sourceWord(kind string) string {
	if w := strings.ToLower(strings.TrimPrefix(kind, "PROPERTY_SOURCE_KIND_")); w != "unspecified" {
		return w
	}
	return "name"
}

func writeClaimTable(w io.Writer, t *webapi.Table) {
	if len(t.GetRows()) == 0 {
		fmt.Fprintln(w, "no claims match")
		return
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, r := range t.GetRows() {
		c := r.GetCells()
		subject := c[1]
		if c[2] != "" {
			subject += "." + c[2]
		}
		layer := c[10]
		if c[11] != "" {
			layer += " (" + c[11] + ")"
		}
		standing := "counts"
		switch {
		case c[14] != "":
			standing = "conflicts with " + c[14]
		case c[13] != "":
			standing = "beaten by " + c[13]
		}
		if c[15] != "" {
			standing += ", " + c[15]
		}
		value := c[4]
		if c[6] != "" || c[7] != "" {
			value += " (" + c[6] + " to " + c[7] + ")"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", c[0], subject, c[3], value, c[8], c[9], layer, standing)
	}
	tw.Flush()
	fmt.Fprintf(w, "\n%d claims\n", len(t.GetRows()))
}
