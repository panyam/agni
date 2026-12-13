package main

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// projectsCmd groups the commands that keep projects on a server (agni issue 1696). A project there
// is a list of design names, and a design can be in several. Deleting a project deletes no design.
// Every command takes a project by its name, its id or its title (agni issue 2432).
func projectsCmd() *cobra.Command {
	var remoteURL string
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Create projects on an agni server, and list designs in them",
	}
	cmd.PersistentFlags().StringVar(&remoteURL, "remote", "", "the agni serve that keeps the projects, such as http://localhost:8080 (required)")
	client := func(cmd *cobra.Command) (webapiconnect.ProjectServiceClient, error) {
		if remoteURL == "" {
			return nil, fmt.Errorf("agni projects needs --remote, the URL of an agni serve started with --store")
		}
		r, err := dialRemote(cmd.Context(), remoteURL)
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
		Short: "List designs in a project, each as <id> or designs/<id>",
		Args:  cobra.MinimumNArgs(2),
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
			designs := p.GetDesigns()
			for _, d := range args[1:] {
				if n := designName(d); !slices.Contains(designs, n) {
					designs = append(designs, n)
				}
			}
			p, err = c.UpdateProject(cmd.Context(), &webapi.UpdateProjectRequest{
				Project:    &webapi.Project{Name: name, Designs: designs},
				UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"designs"}},
			})
			if err != nil {
				return err
			}
			for _, d := range p.GetDesigns() {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", p.GetName(), d)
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
	get := &cobra.Command{
		Use:   "get <project>",
		Short: "Print a project's designs and default rule sets, one per line",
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
			for _, d := range p.GetDesigns() {
				fmt.Fprintf(cmd.OutOrStdout(), "  design\t%s\n", d)
			}
			for _, k := range p.GetDefaultRuleSets() {
				fmt.Fprintf(cmd.OutOrStdout(), "  rule set\t%s\n", k)
			}
			return nil
		},
	}
	cmd.AddCommand(create, add, ruleSets, get)
	return cmd
}
