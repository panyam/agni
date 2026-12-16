package main

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/check/naming"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// lexiconAPI is what `agni lexicon` asks, in process or of a --remote server.
type lexiconAPI interface {
	GetEffectiveLexicon(context.Context, *webapi.GetEffectiveLexiconRequest) (*webapi.GetEffectiveLexiconResponse, error)
	ExplainNet(context.Context, *webapi.ExplainNetRequest) (*webapi.ExplainNetResponse, error)
	CompareLexicons(context.Context, *webapi.CompareLexiconsRequest) (*webapi.CompareLexiconsResponse, error)
}

func lexiconCmd() *cobra.Command {
	var netName, tryPath, format, remoteURL, outPath string
	var makers bool
	var sheets []string
	cmd := &cobra.Command{
		Use:   "lexicon <design>",
		Short: "Show the naming vocabulary a design is read with, why a net has its roles, and what a convention would change",
		Long: "lexicon prints the effective naming lexicon of a design's read: every pattern of every vocabulary, " +
			"and where it came from (built-in, the server's --conventions, the project, the design, or the request). " +
			"--net explains one net's roles, each with its reason, and lists every pattern its name matches, " +
			"exclusions included. --try reads the design again with a candidate conventions file in place of the " +
			"one it uses, runs the checks under both, and lists the nets whose roles change and the findings " +
			"that appear or disappear (agni issue 1266). --makers lists the makers the design names for a part number " +
			"that the datasheets have only from other makers, and the manufacturer entries that would join them (agni issue 2551).\n\n" +
			"The listing covers every pattern, exclusion, ref-des prefix and part-number family, under its vocabulary " +
			"(net.rail, pin.supply, class.tvs). When a convention switches a built-in off with replace: true, the " +
			"built-in is still listed, marked replaced. --net looks a name up by its hierarchy leaf when no net " +
			"carries it exactly, so SCL finds /SCL when only one net ends that way.\n\n" +
			"A --try file stating no lexicon: reads names with the built-ins alone. --try writes each role with its " +
			"evidence, as rail (convention), so a rail with datasheet backing too does not change when its name " +
			"pattern goes.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if asked := countTrue(netName != "", tryPath != "", makers); asked > 1 {
				return fmt.Errorf("--net, --try and --makers ask different questions; pass one")
			}
			switch {
			case format == "yaml" && (netName != "" || tryPath != "" || makers):
				return fmt.Errorf("--format yaml writes the lexicon itself, so it takes none of --net, --try and --makers")
			case format != "text" && format != "json" && format != "yaml":
				return fmt.Errorf("--format %s: want text, json or yaml", format)
			}
			var candidate *configpb.NamingConvention
			if tryPath != "" {
				c, err := naming.Load(tryPath)
				if err != nil {
					return fmt.Errorf("--try %s: %w", tryPath, err)
				}
				candidate = c
			}
			closeOut, err := redirectOut(cmd, outPath)
			if err != nil {
				return err
			}
			defer closeOut()

			specs, _, err := flagDatasheets(cmd.Context(), sheets)
			if err != nil {
				return err
			}
			ll := &localLoader{loader: newLoader()}
			checks := service.NewCheckService(ll, check.DefaultCatalog(), specs, "", nil, cliProjects())
			var svc lexiconAPI = service.NewLexiconService(checks)
			var snaps snapshotAPI = checks.Snapshots()
			addr := cliArgURI
			if remoteURL != "" {
				if err := refuseLocalOnly(cmd, "datasheets"); err != nil {
					return err
				}
				r, err := dialRemote(cmd.Context(), remoteURL)
				if err != nil {
					return err
				}
				svc, snaps, addr = r.lexicon(), r.snapshots(), r.uri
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
			switch {
			case netName != "":
				r, err := svc.ExplainNet(ctx, &webapi.ExplainNetRequest{Snapshot: snap, Net: netName})
				if err != nil {
					return rpcFailed(err)
				}
				resp = r
				if format == "text" {
					writeExplainNet(out, r)
				}
			case candidate != nil:
				r, err := svc.CompareLexicons(ctx, &webapi.CompareLexiconsRequest{Snapshot: snap, Conventions: candidate})
				if err != nil {
					return rpcFailed(err)
				}
				resp = r
				if format == "text" {
					writeLexiconChanges(out, r)
				}
			case makers:
				r, err := svc.GetEffectiveLexicon(ctx, &webapi.GetEffectiveLexiconRequest{Snapshot: snap, MakerMisses: true})
				if err != nil {
					return rpcFailed(err)
				}
				resp = &webapi.GetEffectiveLexiconResponse{MakerMisses: r.GetMakerMisses()}
				if format == "text" {
					writeMakerMisses(out, r.GetMakerMisses())
				}
			default:
				r, err := svc.GetEffectiveLexicon(ctx, &webapi.GetEffectiveLexiconRequest{Snapshot: snap})
				if err != nil {
					return rpcFailed(err)
				}
				resp = r
				switch format {
				case "text":
					writeLexicon(out, r)
				case "yaml":
					name := strings.TrimSuffix(filepath.Base(args[0]), filepath.Ext(args[0])) + "-lexicon"
					b, err := lexiconYAML(name, r.GetEffective())
					if err != nil {
						return err
					}
					_, err = out.Write(b)
					return err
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
	cmd.Flags().StringVar(&netName, "net", "", "explain this net's roles, by its name or a hierarchy leaf only one net has")
	cmd.Flags().StringVar(&tryPath, "try", "", "a conventions YAML to compare against the one the design is read with")
	cmd.Flags().BoolVar(&makers, "makers", false, "list the makers the design names for a part number the datasheets have only from other makers, with the lexicon entry that joins each pair")
	cmd.Flags().StringArrayVar(&sheets, "datasheets", nil, datasheetsFlagHelp+". --makers compares the design's makers with theirs")
	cmd.Flags().StringVar(&format, "format", "text", "text | json (the wire message) | yaml (the effective lexicon as a conventions file, every list stated whole with replace: true, so a project carrying it reads the design as this run did)")
	remoteFlag(cmd, &remoteURL)
	outFileFlag(cmd, &outPath)
	return cmd
}

// sourceLabel names where an entry came from, with the convention's name when it has one.
func sourceLabel(e *webapi.LexiconEntry) string {
	s := strings.ToLower(strings.TrimPrefix(e.GetSource().String(), "LEXICON_SOURCE_"))
	if s == "builtin" {
		s = "built-in"
	}
	if e.GetConvention() != "" {
		s += " (" + e.GetConvention() + ")"
	}
	if e.GetReplaced() {
		s += ", replaced"
	}
	return s
}

func writeLexicon(w io.Writer, r *webapi.GetEffectiveLexiconResponse) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	last := ""
	for _, e := range r.GetEntries() {
		if e.GetVocabulary() != last {
			if last != "" {
				fmt.Fprintln(tw)
			}
			fmt.Fprintln(tw, e.GetVocabulary())
			last = e.GetVocabulary()
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\n", e.GetKind(), e.GetValue(), sourceLabel(e))
	}
	tw.Flush()
}

func roleSourceLabel(r *ir.NetRole) string {
	return strings.ToLower(strings.TrimPrefix(r.GetSource().String(), "ROLE_SOURCE_"))
}

func writeExplainNet(w io.Writer, r *webapi.ExplainNetResponse) {
	fmt.Fprintln(w, r.GetNet())
	if len(r.GetRoles()) == 0 {
		fmt.Fprintln(w, "  no roles")
	}
	for _, role := range r.GetRoles() {
		line := fmt.Sprintf("  %s (%s)", strings.ToLower(strings.TrimPrefix(role.GetRoleKind().String(), "ROLE_")), roleSourceLabel(role))
		if role.GetReason() != "" {
			line += ": " + role.GetReason()
		}
		fmt.Fprintln(w, line)
	}
	fmt.Fprintln(w)
	writeClaims(w, r.GetClaims())
	if len(r.GetMatches()) == 0 {
		if len(r.GetRoles()) > 0 {
			fmt.Fprintln(w, "no net-name pattern matches it, so these roles come from the evidence above")
		} else {
			fmt.Fprintln(w, "no net-name pattern matches it")
		}
		return
	}
	fmt.Fprintln(w, "its name matches")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, e := range r.GetMatches() {
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", e.GetVocabulary(), e.GetKind(), e.GetValue(), sourceLabel(e))
	}
	tw.Flush()
}

func writeLexiconChanges(w io.Writer, r *webapi.CompareLexiconsResponse) {
	for i, t := range r.GetTables() {
		if i > 0 {
			fmt.Fprintln(w)
		}
		switch t.GetName() {
		case "role_changes":
			fmt.Fprintf(w, "%d net(s) change roles\n", len(t.GetRows()))
		case "finding_changes":
			fmt.Fprintf(w, "%d finding(s) change\n", len(t.GetRows()))
		}
		if len(t.GetRows()) == 0 {
			continue
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		cols := make([]string, len(t.GetColumns()))
		for j, c := range t.GetColumns() {
			cols[j] = c.GetName()
		}
		fmt.Fprintln(tw, "  "+strings.Join(cols, "\t"))
		for _, row := range t.GetRows() {
			cells := make([]string, len(row.GetCells()))
			for j, c := range row.GetCells() {
				if c == "" {
					c = "-"
				}
				cells[j] = c
			}
			fmt.Fprintln(tw, "  "+strings.Join(cells, "\t"))
		}
		tw.Flush()
	}
}

// lexiconYAML writes lx as a conventions file. naming.Parse reads that file back to the same
// lexicon.
func lexiconYAML(name string, lx *configpb.NamingLexicon) ([]byte, error) {
	body, err := service.ConventionYAML(&configpb.NamingConvention{Name: name, Lexicon: lx})
	if err != nil {
		return nil, err
	}
	header := "# The effective naming lexicon, every list stated whole with replace: true, so a design read\n" +
		"# with this file as its conventions is read exactly as this one was. Written by agni lexicon.\n"
	return append([]byte(header), body...), nil
}

// writeClaims lists a net's claims, one per line, with the mark of a claim that does not count: an
// override that beat it, or the claim it is in an unresolved overlap with (agni 2415).
func writeClaims(w io.Writer, claims []*ir.Property) {
	if len(claims) == 0 {
		return
	}
	fmt.Fprintln(w, "its claims")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, p := range claims {
		mark := "counts"
		switch {
		case p.GetConflictsWith() != "":
			mark = "conflicts with " + p.GetConflictsWith()
		case p.GetOverriddenBy() != "":
			mark = "beaten by " + p.GetOverriddenBy()
		}
		fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", p.GetKey(), p.GetValue(), p.GetSource().GetProducer(), mark)
	}
	tw.Flush()
	fmt.Fprintln(w)
}

func countTrue(bs ...bool) int {
	n := 0
	for _, b := range bs {
		if b {
			n++
		}
	}
	return n
}

// writeMakerMisses prints a note per maker pair, then the manufacturer entries that would join each
// pair whose datasheets name one maker (agni issue 2551). With two or more, which maker the design
// meant is a person's call, so the note names them and no entry is offered.
func writeMakerMisses(w io.Writer, ms []*webapi.MakerMiss) {
	if len(ms) == 0 {
		fmt.Fprintln(w, "every part that names a maker matches a datasheet entry for its part number, or the datasheets lack the part number")
		return
	}
	join := map[string][]string{}
	var canon []string
	for _, m := range ms {
		have := "no maker"
		if len(m.GetDatasheetMakers()) > 0 {
			have = strings.Join(m.GetDatasheetMakers(), ", ")
		}
		fmt.Fprintf(w, "note: %d part(s) (%s) name maker %q for %s; the datasheets have it only from %s\n",
			len(m.GetRefDes()), strings.Join(m.GetRefDes(), ", "), m.GetPartMaker(), m.GetMpn(), have)
		if len(m.GetDatasheetMakers()) != 1 {
			continue
		}
		c := m.GetDatasheetMakers()[0]
		if _, ok := join[c]; !ok {
			canon = append(canon, c)
		}
		if !slices.Contains(join[c], m.GetPartMaker()) {
			join[c] = append(join[c], m.GetPartMaker())
		}
	}
	if len(canon) == 0 {
		return
	}
	slices.Sort(canon)
	fmt.Fprintln(w, "\nTo join them, add to the conventions file's lexicon:\n\nlexicon:\n  manufacturer:")
	for _, c := range canon {
		keys := make([]string, len(join[c]))
		for i, k := range join[c] {
			keys[i] = strconv.Quote(k)
		}
		fmt.Fprintf(w, "    %s: { keys: [%s] }\n", strconv.Quote(c), strings.Join(keys, ", "))
	}
}
