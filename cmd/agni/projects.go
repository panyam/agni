package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// projectsCmd groups the commands that keep projects on a server (agni issue 1696). A project holds
// series, and each series names its project (agni issue 2441).
// Every command takes a project by its name, its id or its title (agni issue 2432).
func projectsCmd() *cobra.Command {
	var remoteURL string
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Create projects on an agni server, and move series into them",
		Long: `projects creates projects on an agni serve started with --store, and moves series into them. A
project holds series, and each series names its project (agni issue 2441). Every subcommand takes a
project by its name, projects/<id>, by its id, or by its title (agni issue 2432). A title two
projects hold is refused, naming both.`,
	}
	cmd.PersistentFlags().StringVar(&remoteURL, "remote", "", "the agni serve that keeps the projects, such as http://localhost:8080 (required)")
	dial := func(cmd *cobra.Command) (*remoteServer, error) {
		if remoteURL == "" {
			return nil, fmt.Errorf("agni projects needs --remote, the URL of an agni serve started with --store")
		}
		return dialRemote(cmd.Context(), remoteURL)
	}
	client := func(cmd *cobra.Command) (webapiconnect.ProjectServiceClient, error) {
		r, err := dial(cmd)
		if err != nil {
			return nil, err
		}
		return webapiconnect.NewProjectServiceClient(r.http, r.url), nil
	}

	var title string
	create := &cobra.Command{
		Use:   "create [<id>]",
		Short: "Make a project listing no designs; the server assigns its id when none is given",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			p, err := c.CreateProject(cmd.Context(), &webapi.CreateProjectRequest{ProjectId: id, Project: &webapi.Project{Title: title}})
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), p.GetName())
			return nil
		},
	}
	create.Flags().StringVar(&title, "title", "", "the project's title; the id when empty")

	add := &cobra.Command{
		Use:   "add <project> <design>...",
		Short: "Move the series of each design into a project, each design as <id>, designs/<id> or series/<id>@<n>",
		Long: `Move the series holding each design into a project. A series names its project, so every
revision in it moves along (agni issue 2441). It prints each series and the project it is in.`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := dial(cmd)
			if err != nil {
				return err
			}
			c := webapiconnect.NewProjectServiceClient(r.http, r.url)
			dc := webapiconnect.NewDesignServiceClient(r.http, r.url)
			name, err := resolveProject(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			for _, arg := range args[1:] {
				d, err := dc.GetDesign(cmd.Context(), &webapi.GetDesignRequest{Name: designName(arg)})
				if err != nil {
					return err
				}
				s, err := c.GetSeries(cmd.Context(), &webapi.GetSeriesRequest{Name: d.GetSeries()})
				if err != nil {
					return err
				}
				if s.GetProject() != name {
					if s, err = c.UpdateSeries(cmd.Context(), &webapi.UpdateSeriesRequest{
						Series:     &webapi.Series{Name: s.GetName(), Project: name},
						UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"project"}},
					}); err != nil {
						return err
					}
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", s.GetProject(), s.GetName())
			}
			return nil
		},
	}
	ruleSets := &cobra.Command{
		Use:   "rulesets <project> [<rule set>...]",
		Short: "Set the rule sets a check of the project's designs applies first, in order",
		Long: `rulesets replaces the project's default rule sets with the ones named, each as <id> or
rulesets/<id>, in the order they layer (agni issues 1704, 2451). A check, a review or a report of one
of the project's designs applies them after the design's libraries, before the rule sets it names.
Naming none clears the list.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			name, err := resolveProject(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			p, err := c.UpdateProject(cmd.Context(), &webapi.UpdateProjectRequest{
				Project:    &webapi.Project{Name: name, DefaultRuleSets: ruleSetNames(args[1:])},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_rule_sets"}},
			})
			if err != nil {
				return err
			}
			for _, k := range p.GetDefaultRuleSets() {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", p.GetName(), k)
			}
			return nil
		},
	}
	libraries := &cobra.Command{
		Use:   "libraries <project> [<library>...]",
		Short: "Set the libraries every design in the project reads under, in order",
		Long: `libraries replaces the project's default libraries with the ones named, each as <id> or
libraries/<id>, in the order they layer (agni issue 2607). Every design in the project reads under
them, before its own libraries, so a design's own library wins where the two set the same thing.
Naming none clears the list, and the project's designs then read under the server's default
libraries, agni serve --default-library.`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			name, err := resolveProject(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			p, err := c.UpdateProject(cmd.Context(), &webapi.UpdateProjectRequest{
				Project:    &webapi.Project{Name: name, DefaultLibraries: libraryNames(args[1:])},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"default_libraries"}},
			})
			if err != nil {
				return err
			}
			for _, k := range p.GetDefaultLibraries() {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", p.GetName(), k)
			}
			return nil
		},
	}
	var cfgFlags configFlags
	config := &cobra.Command{
		Use:   "config <project>",
		Short: "Set what the project's designs read and are checked under, by kind",
		Long: `config sets the project's read config and check config, the lexicon, BOM mapping, part list and
symbol packs its designs read under and the rule sets and modules a check of them applies (agni issue
2678). A flag not given leaves its field alone, and an empty one clears it. A design that names a
field itself replaces the project's. With no flags it prints them. agni config push prints the
references to give.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			name, err := resolveProject(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			p, err := c.GetProject(cmd.Context(), &webapi.GetProjectRequest{Name: name})
			if err != nil {
				return err
			}
			read, check, paths := cfgFlags.apply(cmd, p.GetReadConfig(), p.GetCheckConfig())
			if len(paths) > 0 {
				if p, err = c.UpdateProject(cmd.Context(), &webapi.UpdateProjectRequest{
					Project:    &webapi.Project{Name: name, ReadConfig: read, CheckConfig: check},
					UpdateMask: &fieldmaskpb.FieldMask{Paths: paths},
				}); err != nil {
					return err
				}
			}
			printConfig(cmd.OutOrStdout(), p.GetName(), p.GetReadConfig(), p.GetCheckConfig())
			return nil
		},
	}
	cfgFlags.add(config)
	get := &cobra.Command{
		Use:   "get <project>",
		Short: "Print a project's series, default libraries and default rule sets, one per line",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			name, err := resolveProject(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			p, err := c.GetProject(cmd.Context(), &webapi.GetProjectRequest{Name: name})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%q\n", p.GetName(), p.GetTitle())
			series, err := c.ListSeries(cmd.Context(), &webapi.ListSeriesRequest{Filter: fmt.Sprintf("project = %q", p.GetName())})
			if err != nil {
				return err
			}
			for _, s := range series.GetSeries() {
				fmt.Fprintf(cmd.OutOrStdout(), "  series\t%s\t%q\n", s.GetName(), s.GetTitle())
			}
			for _, k := range p.GetDefaultLibraries() {
				fmt.Fprintf(cmd.OutOrStdout(), "  library\t%s\n", k)
			}
			for _, k := range p.GetDefaultRuleSets() {
				fmt.Fprintf(cmd.OutOrStdout(), "  rule set\t%s\n", k)
			}
			printConfig(cmd.OutOrStdout(), "", p.GetReadConfig(), p.GetCheckConfig())
			return nil
		},
	}
	cmd.AddCommand(create, add, ruleSets, libraries, config, get)
	return cmd
}
