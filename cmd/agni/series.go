package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A person names a project or a series by its name, its id or its title (agni issue 2432). A name
// or an id is found at once. A title is a search: it finds the one record holding it, and a title
// two records hold is refused with both named, since picking either could write to the wrong board.

// resolveProject returns the name of the project arg names: "projects/{id}", a bare id, or a title.
func resolveProject(ctx context.Context, c webapiconnect.ProjectServiceClient, arg string) (string, error) {
	if strings.HasPrefix(arg, "projects/") {
		p, err := unary(ctx, c.GetProject, &webapi.GetProjectRequest{Name: arg})
		if err != nil {
			return "", err
		}
		return p.GetName(), nil
	}
	if p, err := unary(ctx, c.GetProject, &webapi.GetProjectRequest{Name: "projects/" + arg}); err == nil {
		return p.GetName(), nil
	} else if code := connect.CodeOf(err); code != connect.CodeNotFound && code != connect.CodeInvalidArgument {
		return "", err
	}
	var matches []string
	err := byTitle(arg, func(filter, token string) (string, error) {
		resp, err := unary(ctx, c.ListProjects, &webapi.ListProjectsRequest{Filter: filter, PageToken: token})
		for _, p := range resp.GetProjects() {
			matches = append(matches, p.GetName())
		}
		return resp.GetNextPageToken(), err
	})
	if err != nil {
		return "", err
	}
	return oneMatch("project", arg, matches)
}

// resolveSeries returns the series arg names: "series/{id}", a bare id, or a title. A title finds
// an archived series too, so it can be unarchived by its title.
func resolveSeries(ctx context.Context, c webapiconnect.ProjectServiceClient, arg string) (*webapi.Series, error) {
	if strings.HasPrefix(arg, "series/") {
		return unary(ctx, c.GetSeries, &webapi.GetSeriesRequest{Name: arg})
	}
	if s, err := unary(ctx, c.GetSeries, &webapi.GetSeriesRequest{Name: "series/" + arg}); err == nil {
		return s, nil
	} else if code := connect.CodeOf(err); code != connect.CodeNotFound && code != connect.CodeInvalidArgument {
		return nil, err
	}
	found := map[string]*webapi.Series{}
	var matches []string
	err := byTitle(arg, func(filter, token string) (string, error) {
		resp, err := unary(ctx, c.ListSeries, &webapi.ListSeriesRequest{Filter: filter, PageToken: token, ShowArchived: true})
		for _, s := range resp.GetSeries() {
			found[s.GetName()] = s
			matches = append(matches, s.GetName())
		}
		return resp.GetNextPageToken(), err
	})
	if err != nil {
		return nil, err
	}
	name, err := oneMatch("series", arg, matches)
	if err != nil {
		return nil, err
	}
	return found[name], nil
}

// byTitle pages a list filtered to title, handing list each filter and page token.
func byTitle(title string, list func(filter, token string) (string, error)) error {
	if strings.Contains(title, `"`) {
		return fmt.Errorf("%q: a title holding a double quote can't be searched; name it by its id", title)
	}
	filter := fmt.Sprintf("title = %q", title)
	for token, pages := "", 0; ; pages++ {
		next, err := list(filter, token)
		if err != nil {
			return err
		}
		if token = next; token == "" {
			return nil
		}
		if pages > 1000 {
			return fmt.Errorf("the server's listing of %s has not ended", filter)
		}
	}
}

// errNoMatch is a name, id or title that finds nothing.
var errNoMatch = errors.New("names nothing")

// oneMatch is the one name a title search found, or an error naming none or every match.
func oneMatch(kind, arg string, matches []string) (string, error) {
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("%s %q: no %s has that name, id or title: %w", kind, arg, kind, errNoMatch)
	case 1:
		return matches[0], nil
	}
	return "", fmt.Errorf("%s %q: the title names %d of them, %s; name one by its id", kind, arg, len(matches), strings.Join(matches, ", "))
}

// printSeries writes a series on one line: its name, title, project and latest revision.
func printSeries(w io.Writer, s *webapi.Series) {
	line := fmt.Sprintf("%s\t%q\t%s\t@%d", s.GetName(), s.GetTitle(), s.GetProject(), s.GetLatestRevision())
	if s.GetArchived() {
		line += "\tarchived"
	}
	fmt.Fprintln(w, line)
}

// seriesCmd groups the commands that keep series on a server (agni issue 2432). A series is the
// ordered list of one board's revisions, such as a generation called DV0, and names its project.
func seriesCmd() *cobra.Command {
	var remoteURL string
	cmd := &cobra.Command{
		Use:   "series",
		Short: "Make, list, rename and archive the series of revisions an agni server keeps",
		Long: `series manages the series an agni serve started with --store keeps. A series, series/<id>,
is one board's revisions in order, such as a generation called DV0, and belongs to one project.
agni designs push appends a folder to a series as its next revision.

Wherever a command takes a series or a project, it takes its name, its id or its title. A title
two records hold is refused, naming both.

  agni series create --title DV0 --project MotherBoard --remote http://localhost:8080
  agni series list --project MotherBoard --remote http://localhost:8080
  agni series get DV0 --remote http://localhost:8080`,
	}
	cmd.PersistentFlags().StringVar(&remoteURL, "remote", "", "the agni serve that keeps the series, such as http://localhost:8080 (required)")
	clients := func(cmd *cobra.Command) (webapiconnect.ProjectServiceClient, webapiconnect.DesignServiceClient, error) {
		if remoteURL == "" {
			return nil, nil, fmt.Errorf("agni series needs --remote, the URL of an agni serve started with --store")
		}
		r, err := dialRemote(cmd.Context(), remoteURL)
		if err != nil {
			return nil, nil, err
		}
		return webapiconnect.NewProjectServiceClient(r.http, r.url), webapiconnect.NewDesignServiceClient(r.http, r.url), nil
	}

	var createTitle, createProject, createID string
	create := &cobra.Command{
		Use:   "create",
		Short: "Make a series in a project, or in the project global",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := clients(cmd)
			if err != nil {
				return err
			}
			project := ""
			if createProject != "" {
				if project, err = resolveProject(cmd.Context(), c, createProject); err != nil {
					return err
				}
			}
			s, err := unary(cmd.Context(), c.CreateSeries, &webapi.CreateSeriesRequest{SeriesId: createID, Series: &webapi.Series{Title: createTitle, Project: project}})
			if err != nil {
				return err
			}
			printSeries(cmd.OutOrStdout(), s)
			return nil
		},
	}
	create.Flags().StringVar(&createTitle, "title", "", "the series' title, such as DV0")
	create.Flags().StringVar(&createProject, "project", "", "the project it belongs to, by name, id or title; the project global when empty")
	create.Flags().StringVar(&createID, "id", "", "the series' id; the server assigns one when empty")

	var listProject string
	var listArchived bool
	list := &cobra.Command{
		Use:   "list",
		Short: "List the series, one a line: name, title, project and latest revision",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, _, err := clients(cmd)
			if err != nil {
				return err
			}
			filter := ""
			if listProject != "" {
				p, err := resolveProject(cmd.Context(), c, listProject)
				if err != nil {
					return err
				}
				filter = fmt.Sprintf("project = %q", p)
			}
			for token, pages := "", 0; ; pages++ {
				resp, err := unary(cmd.Context(), c.ListSeries, &webapi.ListSeriesRequest{Filter: filter, PageToken: token, ShowArchived: listArchived})
				if err != nil {
					return err
				}
				for _, s := range resp.GetSeries() {
					printSeries(cmd.OutOrStdout(), s)
				}
				if token = resp.GetNextPageToken(); token == "" {
					return nil
				}
				if pages > 10000 {
					return fmt.Errorf("the server's listing has not ended after %d pages", pages)
				}
			}
		},
	}
	list.Flags().StringVar(&listProject, "project", "", "list only this project's series, by name, id or title")
	list.Flags().BoolVar(&listArchived, "archived", false, "list archived series too")

	get := &cobra.Command{
		Use:   "get <series>",
		Short: "Print a series and its revisions, archived ones included",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, d, err := clients(cmd)
			if err != nil {
				return err
			}
			s, err := resolveSeries(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			printSeries(cmd.OutOrStdout(), s)
			for token := ""; ; {
				resp, err := unary(cmd.Context(), d.ListDesigns, &webapi.ListDesignsRequest{Filter: fmt.Sprintf("series = %q", s.GetName()), PageToken: token, ShowArchived: true})
				if err != nil {
					return err
				}
				for _, x := range resp.GetDesigns() {
					printDesign(cmd.OutOrStdout(), x)
				}
				if token = resp.GetNextPageToken(); token == "" {
					return nil
				}
			}
		},
	}

	rename := &cobra.Command{
		Use:   "rename <series> <title>",
		Short: "Change a series' title; its name and every link to it stay",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateSeries(cmd, clients, args[0], &webapi.Series{Title: args[1]}, "title")
		},
	}
	archive := &cobra.Command{
		Use:   "archive <series>",
		Short: "Hide a series from listings; it keeps its revisions and takes no new one",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateSeries(cmd, clients, args[0], &webapi.Series{Archived: true}, "archived")
		},
	}
	unarchive := &cobra.Command{
		Use:   "unarchive <series>",
		Short: "Bring an archived series back",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return updateSeries(cmd, clients, args[0], &webapi.Series{Archived: false}, "archived")
		},
	}

	var rmForce bool
	rm := &cobra.Command{
		Use:   "rm <series>",
		Short: "Delete a series that holds no designs; --force archives one that does, and its designs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, _, err := clients(cmd)
			if err != nil {
				return err
			}
			s, err := resolveSeries(cmd.Context(), c, args[0])
			if err != nil {
				return err
			}
			_, err = unary(cmd.Context(), c.DeleteSeries, &webapi.DeleteSeriesRequest{Name: s.GetName(), Force: rmForce})
			return err
		},
	}
	rm.Flags().BoolVar(&rmForce, "force", false, "archive a series that holds designs, and every design in it, rather than refuse")

	cmd.AddCommand(create, list, get, rename, archive, unarchive, rm)
	return cmd
}

// updateSeries changes one field of the series arg names, and prints the series.
func updateSeries(cmd *cobra.Command, clients func(*cobra.Command) (webapiconnect.ProjectServiceClient, webapiconnect.DesignServiceClient, error), arg string, in *webapi.Series, path string) error {
	c, _, err := clients(cmd)
	if err != nil {
		return err
	}
	s, err := resolveSeries(cmd.Context(), c, arg)
	if err != nil {
		return err
	}
	in.Name = s.GetName()
	s, err = unary(cmd.Context(), c.UpdateSeries, &webapi.UpdateSeriesRequest{Series: in, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{path}}})
	if err != nil {
		return err
	}
	printSeries(cmd.OutOrStdout(), s)
	return nil
}
