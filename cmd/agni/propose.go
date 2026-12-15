package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/service"
	"github.com/spf13/cobra"
)

// proposeCmd is the CLI face of WorkspaceService.ProposeDesigns (agni issue 854). It lists the
// designs that a folder or a zip of files makes, each with the design.yaml that would declare it.
// It also lists every file that no design reads, with the reason. The viewer shows the same
// proposal for a drop, so the two agree.
func proposeCmd() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "propose <folder|archive>",
		Short: "Propose the designs a folder or an archive of files makes, as design.yaml text",
		Long: "Group the files under a folder (or inside a .zip, .tar, .7z or compressed tar) into the designs they make and print the " +
			"design.yaml that would declare each, plus every file no design reads and why. A folder " +
			"already holding a design.yaml is reported as declared. --format json is the " +
			"ProposeDesignsResponse the ProposeDesigns rpc returns. The viewer shows the same proposal for " +
			"dropped files, from the same code.\n\n" +
			"- A netlist claims the .eds of its stem, or else the .kicad_sch, and the .kicad_pcb of its stem as its companions.\n" +
			"- Netlists in one folder sharing a first word (board.edn, board-rev-b.edn) are one design's revisions, never merged.\n" +
			"- A .kicad_pro makes a KiCad design with its child sheets and the board of its stem. So does a .kicad_sch that no other sheet names as a child.\n" +
			"- An unclaimed .kicad_pcb is a design of its own when no other design sits in its folder, and is unread beside one.\n\n" +
			"Save a printed proposal in the folder as its design.yaml to declare the design.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "text" && format != "json" {
				return fmt.Errorf("unknown --format %q (want: text, json)", format)
			}
			abs, err := filepath.Abs(args[0])
			if err != nil {
				return err
			}
			st, err := os.Stat(abs)
			if err != nil {
				return err
			}
			root, sub := abs, ""
			if !st.IsDir() {
				if !archivefs.Candidate(abs) {
					return fmt.Errorf("%s is a file; propose takes a folder or an archive (.zip, .tar, .7z, .tgz, .tar.xz, .tar.zst, .tar.bz2)", args[0])
				}
				root, sub = filepath.Dir(abs), filepath.Base(abs)
			}
			// Archives expand here as they do in the browser, so `agni propose drop.zip` answers what
			// the page would.
			host := fshost.New(fshost.Mount{Name: "drop", FS: fshost.ExpandArchives(os.DirFS(root))})
			svc := service.NewWorkspaceService(host.Workspace()).WithDesignFiles(nil, host.Workspace())
			resp, err := svc.ProposeDesigns(cmd.Context(), &webapi.ProposeDesignsRequest{Uri: "mount://drop/" + filepath.ToSlash(sub)})
			if err != nil {
				return rpcFailed(err)
			}
			w := cmd.OutOrStdout()
			if format == "json" {
				out, err := protoJSON(resp)
				if err != nil {
					return err
				}
				_, err = fmt.Fprint(w, out)
				return err
			}
			if len(resp.GetDesigns()) == 0 {
				fmt.Fprintf(w, "no designs under %s\n", args[0])
			}
			for _, d := range resp.GetDesigns() {
				folder := d.GetFolder()
				if folder == "" {
					folder = "."
				}
				head := "# " + filepath.Join(folder, service.DesignDescriptorName)
				if d.GetDeclared() {
					head += "  (declared)"
				}
				fmt.Fprintf(w, "%s  %d file(s)\n", head, len(d.GetFiles()))
				if d.GetNote() != "" {
					fmt.Fprintf(w, "# note: %s\n", d.GetNote())
				}
				fmt.Fprintln(w, strings.TrimRight(d.GetDesignYaml(), "\n"))
				fmt.Fprintln(w)
			}
			if len(resp.GetUnread()) > 0 {
				fmt.Fprintln(w, "# not read")
				for _, u := range resp.GetUnread() {
					fmt.Fprintf(w, "#   %s: %s\n", u.GetPath(), u.GetReason())
				}
			}
			return nil
		},
	}
	c.Flags().StringVar(&format, "format", "text", "text (each design.yaml, then what is not read) or json (the ProposeDesignsResponse)")
	return c
}
