package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/core/stackup"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/readers/formats"
)

// stackupCmd prints a design's board stack, top to bottom, as the board file states it (agni
// 1592). Each row gives its kind, thickness, material and electrical values, and a value the file
// does not give reads as unknown or blank. A value a stackup table beside the board supplied is
// marked * (agni issue 2030). The text form ends with the board thickness the file states and
// whether the layers add up to it. --format json is the board geometry's Stackup message, and
// --format csv writes the stack as a table to fill in and save beside the board.
func stackupCmd() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "stackup <design>",
		Short: "Print a board's layer stack: each layer's kind, thickness and material",
		Long: "stackup prints a board's layer stack, top to bottom, as the board file states it. Each row\n" +
			"gives the layer's kind, thickness, material, dielectric type, εr and loss tangent. A thickness\n" +
			"the file does not give reads unknown, and the other values are left blank. The last line gives\n" +
			"the board thickness stated in the file and what the layers sum to, and says so when the two differ\n" +
			"by more than 10%. KiCad, ODB++, IPC-2581, Altium and Allegro boards carry a stack.\n\n" +
			"A stackup table saved beside the board as <board file>.stackup.csv fills the values missing\n" +
			"from the file. Each supplied value prints with a *, and a line under the table names the file.\n" +
			"--format csv writes the stack as that table, with its gaps empty.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "text" && format != "json" && format != "csv" {
				return fmt.Errorf("--format %s: want text, json or csv", format)
			}
			ws, err := workspace()
			if err != nil {
				return err
			}
			src, err := newDesignResolver(ws).Resolve(context.Background(), args[0])
			if err != nil {
				return err
			}
			noteSource(os.Stderr, src)
			b, err := newLoader().BoardGeometry(localOf(src.BoardURI))
			if err != nil {
				return err
			}
			if b == nil {
				return fmt.Errorf("%s has no board, so it has no stack", args[0])
			}
			w := cmd.OutOrStdout()
			if format == "csv" {
				return stackup.WriteTable(w, b.GetStackup(), b.GetUnitNm())
			}
			if format == "json" {
				s := b.GetStackup()
				if s == nil {
					s = &geom.Stackup{}
				}
				out, err := protojson.MarshalOptions{Multiline: true, Indent: "  ", EmitUnpopulated: true}.Marshal(s)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(w, string(out))
				return err
			}
			return writeStackup(w, b, filepath.Base(formats.StackupSidecar(localOf(src.BoardURI))))
		},
	}
	c.Flags().StringVar(&format, "format", "text", "text (a table), json (the board geometry's Stackup message) or csv (a stackup table to fill in and save as <board>"+stackup.SidecarSuffix+")")
	return c
}

// writeStackup writes the stack as a table, then one line on the board's total thickness. sidecar
// names the stackup table a supplied value came from, and each value of that table the file already
// states differently gets a line saying the file's stands.
func writeStackup(w io.Writer, b *geom.BoardGeometry, sidecar string) error {
	s, unit := b.GetStackup(), b.GetUnitNm()
	supplied := false
	if len(s.GetLayers()) == 0 && s.GetThickness() == 0 {
		_, err := fmt.Fprintln(w, "The board file states no stack.")
		return err
	}
	if len(s.GetLayers()) > 0 {
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "LAYER\tKIND\tTHICKNESS\tMATERIAL\tTYPE\tER\tTAN D")
		for _, l := range s.GetLayers() {
			thick := "unknown"
			if l.Thickness != nil {
				thick = stackup.MM(l.GetThickness(), unit) + " mm"
			}
			mark := func(field, v string) string {
				if v != "" && (slices.Contains(l.GetSupplied(), field) || slices.Contains(l.GetSupplied(), "row")) {
					supplied = true
					return v + "*"
				}
				return v
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", l.GetName(), l.GetKind(), mark("thickness", thick), mark("material", l.GetMaterial()),
				mark("dielectric_type", l.GetDielectricType()), mark("epsilon_r", optFloat(l.EpsilonR)), mark("loss_tangent", optFloat(l.LossTangent)))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if supplied {
		fmt.Fprintln(w, "\nA value marked * comes from "+sidecar+", since the file left it empty.")
	}
	for _, n := range b.GetReadNotes() {
		if strings.HasSuffix(n.GetFile(), stackup.SidecarSuffix) {
			fmt.Fprintf(w, "%s line %d gives %s as %s. The board's file states %s.\n", sidecar, n.GetLine(), n.GetField(), n.GetValue(), strings.TrimPrefix(n.GetReason(), "the board's file states "))
		}
	}
	sum, missing := stackup.Sum(s)
	line := "The file states no board thickness."
	if s.Thickness != nil {
		line = "The file states a board thickness of " + stackup.MM(s.GetThickness(), unit) + " mm."
	}
	switch {
	case len(s.GetLayers()) == 0:
	case missing > 0:
		line += fmt.Sprintf(" %d copper or dielectric layers have no thickness, so the layers have no total.", missing)
	case stackup.Check(s, unit) != "":
		line += " The layers sum to " + stackup.MM(sum, unit) + " mm, more than " +
			strconv.Itoa(int(stackup.Tolerance*100)) + "% away from it."
	default:
		line += " The layers sum to " + stackup.MM(sum, unit) + " mm."
	}
	_, err := fmt.Fprintln(w, "\n"+line)
	return err
}

func optFloat(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}
