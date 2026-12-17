package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing/fstest"

	"github.com/panyam/goapplib/storage/mounts"
	"github.com/spf13/cobra"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/lib"
)

// keepers are the kernels of the kinds `agni serve` keeps (agni issue 2451). Each kind is linked,
// synced and swept the same way, so a push webhook, a poll or a mount's deletion asks each.
type keepers struct {
	// libraries reads the libraries an older server kept, for the startup conversion and a bootstrap
	// plan's libraries (agni issue 2692). It is in no list all returns.
	libraries *service.KeptService
	ruleSets  *service.KeptService
	// symbolPacks and modules keep "symbolPacks/{pack}" and "modules/{module}" (agni issue 2644).
	symbolPacks, modules *service.KeptService
	// lexicons, bomMappings and partLists keep the three kinds a read changes the model with beside
	// symbol packs (agni issue 2677).
	lexicons, bomMappings, partLists *service.KeptService
	// writes hears each write to the store's projects, series and rule sets, or is nil without a
	// store.
	writes *packWrites
}

func (k *keepers) all() []*service.KeptService {
	return []*service.KeptService{k.ruleSets, k.symbolPacks, k.modules, k.lexicons, k.bomMappings, k.partLists}
}

// sections is the conversion that keeps a project folder's reading sections as the kinds a read
// config names (agni issue 2692). blobs reads the folder's files.
func (k *keepers) sections(blobs service.BlobSource, logf func(string, ...any)) service.LibraryConversion {
	return service.LibraryConversion{
		Blobs:    blobs,
		Lexicons: k.lexicons, BomMappings: k.bomMappings, PartLists: k.partLists, SymbolPacks: k.symbolPacks, Modules: k.modules,
		Log: logf, ReadLib: readLib,
	}
}

// readLib reads a lib folder's Datalog files into modules, for the library conversion (agni issue
// 2692).
func readLib(files map[string][]byte) ([]*webapi.LibraryModule, int, error) {
	fsys := fstest.MapFS{}
	for p, b := range files {
		fsys[p] = &fstest.MapFile{Data: b}
	}
	read, docs, err := lib.Read(fsys)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*webapi.LibraryModule, 0, len(read))
	for _, m := range read {
		out = append(out, &webapi.LibraryModule{Path: m.Path, Text: m.Text})
	}
	return out, len(docs), nil
}

// lookup finds a kept record of any kind by its name.
func (k *keepers) lookup() service.Keepers { return service.Keepers(k.all()) }

// WithLinks links each kind, and the libraries reader, to project folders in mounts.
func (k *keepers) WithLinks(readers service.MountReaders, uploads string, src service.SourceAccess, mountsOf service.MountsOf) {
	for _, s := range k.all() {
		s.WithLinks(readers, uploads, src, mountsOf)
	}
	// A bootstrap plan's libraries read their folders from mounts too (agni issue 2692).
	if k.libraries != nil {
		k.libraries.WithLinks(readers, uploads, src, mountsOf)
	}
}

// SourceChanged moves every linked record that follows c.
func (k *keepers) SourceChanged(ctx context.Context, c mounts.Change) ([]service.KeptMove, error) {
	var out []service.KeptMove
	for _, s := range k.all() {
		moves, err := s.SourceChanged(ctx, c)
		if err != nil {
			return out, err
		}
		out = append(out, moves...)
	}
	return out, nil
}

// PollSources makes one pass over every linked record.
func (k *keepers) PollSources(ctx context.Context) ([]service.KeptMove, error) {
	var out []service.KeptMove
	for _, s := range k.all() {
		moves, err := s.PollSources(ctx)
		if err != nil {
			return out, err
		}
		out = append(out, moves...)
	}
	return out, nil
}

// LinkedTo names the records linked to mount.
func (k *keepers) LinkedTo(ctx context.Context, mount string) ([]string, error) {
	var out []string
	for _, s := range k.all() {
		names, err := s.LinkedTo(ctx, mount)
		if err != nil {
			return nil, err
		}
		out = append(out, names...)
	}
	return out, nil
}

// keptView is a rule set as the CLI prints it.
type keptView struct {
	name, title, hash string
	files             int
	source            *webapi.ArtifactSource
	// tiers are the config's sections, one "name: value" line each.
	tiers []string
}

func ruleSetView(r *webapi.RuleSet) keptView {
	v := keptView{name: r.GetName(), title: r.GetTitle(), hash: r.GetHash(), files: len(r.GetFiles()), source: r.GetSource()}
	c := r.GetConfig()
	if c.GetNamingNamespace() != "" || len(c.GetNamingRules()) > 0 {
		v.tiers = append(v.tiers, fmt.Sprintf("conventions: %s, %d naming rules", c.GetNamingNamespace(), len(c.GetNamingRules())))
	}
	for _, cl := range c.GetChecklists() {
		v.tiers = append(v.tiers, "checklist: "+cl.GetName())
	}
	for _, t := range []struct {
		name string
		refs []string
	}{{"profiles", c.GetProfileUris()}, {"datasheets", c.GetDatasheetUris()}, {"queries", c.GetQuerySetUris()}, {"rules", c.GetRuleUris()}} {
		for _, r := range t.refs {
			v.tiers = append(v.tiers, t.name+": "+r)
		}
	}
	return v
}

func printKept(w io.Writer, v keptView) {
	fmt.Fprintf(w, "%s\t%s\t%d files\t%s", v.name, v.title, v.files, v.hash)
	if src := v.source; src.GetReadHash() != "" {
		fmt.Fprintf(w, "\tfrom %s", service.SourceString(src))
		if ver := src.GetVersion(); ver != "" && ver != src.GetRef() {
			fmt.Fprintf(w, " at %s", ver)
		}
		if src.GetFollow() {
			fmt.Fprint(w, ", followed")
		} else {
			fmt.Fprint(w, ", pinned")
		}
	}
	fmt.Fprintln(w)
}

func printKeptDetail(w io.Writer, v keptView) {
	for _, t := range v.tiers {
		fmt.Fprintf(w, "  %s\n", t)
	}
}

// keptKind is the kind `agni rulesets` manages, as calls on a server.
type keptKind struct {
	use, noun, nouns, prefix, short, long string
	// open returns the calls on the server r.
	open func(r *remoteServer) keptCalls
}

// keptCalls are one kind's RPCs, each answering with the view the CLI prints.
type keptCalls struct {
	importFiles func(ctx context.Context, id, title string, files []*webapi.SnapshotFile) (keptView, error)
	get         func(ctx context.Context, name string) (keptView, error)
	list        func(ctx context.Context, token string) ([]keptView, string, error)
	remove      func(ctx context.Context, name string) error
	link        func(ctx context.Context, id, title string, src *webapi.ArtifactSource) (keptView, error)
	unlink      func(ctx context.Context, name string) (keptView, error)
	sync        func(ctx context.Context, name string) (v keptView, from, to string, changed bool, err error)
}

func (k keptKind) name(arg string) string { return k.prefix + strings.TrimPrefix(arg, k.prefix) }

var ruleSetsKindCLI = keptKind{
	use: "rulesets", noun: "rule set", nouns: "rule sets", prefix: "rulesets/",
	short: "Keep rule sets, what to check a design for, on an agni server",
	long: `rulesets manages the rule sets an agni serve started with --store keeps (agni issue 2451). A rule
set is named rulesets/<id> and says what to check a design for: rules, query sets, interface profiles,
datasheet parameters, review checklists and naming rules. A check, a review or a report names rule
sets, and a project names the ones its designs are checked under by default. push reads a
project.yaml's checking sections into one.

  agni rulesets push ./jetson-project --remote http://localhost:8080
  agni check designs/bb-1.1.3 --rule-set jetson --remote http://localhost:8080
  agni rulesets link house packs@main --remote http://localhost:8080`,
	open: func(r *remoteServer) keptCalls {
		c := webapiconnect.NewRuleSetServiceClient(r.http, r.url)
		return keptCalls{
			importFiles: func(ctx context.Context, id, title string, files []*webapi.SnapshotFile) (keptView, error) {
				s, err := c.ImportRuleSetFiles(ctx, &webapi.ImportRuleSetFilesRequest{RuleSetId: id, Title: title, Files: files})
				return ruleSetView(s), err
			},
			get: func(ctx context.Context, name string) (keptView, error) {
				s, err := c.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: name})
				return ruleSetView(s), err
			},
			list: func(ctx context.Context, token string) ([]keptView, string, error) {
				resp, err := c.ListRuleSets(ctx, &webapi.ListRuleSetsRequest{PageToken: token})
				var out []keptView
				for _, s := range resp.GetRuleSets() {
					out = append(out, ruleSetView(s))
				}
				return out, resp.GetNextPageToken(), err
			},
			remove: func(ctx context.Context, name string) error {
				_, err := c.DeleteRuleSet(ctx, &webapi.DeleteRuleSetRequest{Name: name})
				return err
			},
			link: func(ctx context.Context, id, title string, src *webapi.ArtifactSource) (keptView, error) {
				s, err := c.LinkRuleSet(ctx, &webapi.LinkRuleSetRequest{RuleSetId: id, Title: title, Source: src})
				return ruleSetView(s), err
			},
			unlink: func(ctx context.Context, name string) (keptView, error) {
				s, err := c.UnlinkRuleSet(ctx, &webapi.UnlinkRuleSetRequest{Name: name})
				return ruleSetView(s), err
			},
			sync: func(ctx context.Context, name string) (keptView, string, string, bool, error) {
				resp, err := c.SyncRuleSet(ctx, &webapi.SyncRuleSetRequest{Name: name})
				return ruleSetView(resp.GetRuleSet()), resp.GetFromVersion(), resp.GetToVersion(), resp.GetChanged(), err
			},
		}
	},
}

func ruleSetsCmd() *cobra.Command { return keptCmd(ruleSetsKindCLI) }

// keptCmd is `agni rulesets`, for kind k.
func keptCmd(k keptKind) *cobra.Command {
	var remoteURL string
	cmd := &cobra.Command{Use: k.use, Short: k.short, Long: k.long}
	cmd.PersistentFlags().StringVar(&remoteURL, "remote", "", "the agni serve that keeps the "+k.nouns+", such as http://localhost:8080 (required)")
	client := func(cmd *cobra.Command) (keptCalls, *designsClient, error) {
		if remoteURL == "" {
			return keptCalls{}, nil, fmt.Errorf("agni %s needs --remote, the URL of an agni serve started with --store", k.use)
		}
		r, err := dialRemote(cmd.Context(), remoteURL)
		if err != nil {
			return keptCalls{}, nil, err
		}
		return k.open(r), &designsClient{snaps: webapiconnect.NewSnapshotServiceClient(r.http, r.url)}, nil
	}

	var pushID, pushTitle string
	push := &cobra.Command{
		Use:   "push <project.yaml or its folder>",
		Short: "Keep a project.yaml's " + k.noun + " part on the server",
		Long: `push reads a project.yaml and keeps the sections a ` + k.noun + ` holds, with every file those
sections name. A path relative to the project.yaml is sent with its files, and a mount:// URI is kept
as written. A project.yaml that extends another is refused, and so is one that declares intent, which
belongs in each design's design.yaml. The ` + k.noun + ` is created when the server lacks it, and replaced
whole when it has it.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			calls, up, err := client(cmd)
			if err != nil {
				return err
			}
			p, err := readLocalProject(args[0])
			if err != nil {
				return err
			}
			if note := localUnlisted(p.descriptor); note != "" {
				fmt.Fprintln(unlistedOut, note)
			}
			if note := localDatasheets(p.descriptor); note != "" {
				fmt.Fprintln(unlistedOut, note)
			}
			id := pushID
			if id == "" {
				id = p.id
			}
			v, err := retryUpload(cmd.Context(), up, p.files, func() (keptView, error) {
				return calls.importFiles(cmd.Context(), strings.TrimPrefix(id, k.prefix), orDefault(pushTitle, p.title), p.files.files)
			})
			if err != nil {
				return fmt.Errorf("%s: %w", p.descriptor, err)
			}
			printKept(cmd.OutOrStdout(), v)
			printKeptDetail(cmd.OutOrStdout(), v)
			return nil
		},
	}
	push.Flags().StringVar(&pushID, "id", "", "the "+k.noun+"'s id on the server; the project.yaml's name when empty")
	push.Flags().StringVar(&pushTitle, "title", "", "the "+k.noun+"'s title; the project.yaml's title when empty")

	list := &cobra.Command{
		Use:   "list",
		Short: "List the " + k.nouns + " the server keeps",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			calls, _, err := client(cmd)
			if err != nil {
				return err
			}
			for token, pages := "", 0; ; pages++ {
				page, next, err := calls.list(cmd.Context(), token)
				if err != nil {
					return err
				}
				for _, v := range page {
					printKept(cmd.OutOrStdout(), v)
				}
				if token = next; token == "" {
					return nil
				}
				if pages > 10000 {
					return fmt.Errorf("the server's listing has not ended after %d pages", pages)
				}
			}
		},
	}

	get := &cobra.Command{
		Use:   "get <id>",
		Short: "Print a " + k.noun + ", its sections and its files",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			calls, _, err := client(cmd)
			if err != nil {
				return err
			}
			v, err := calls.get(cmd.Context(), k.name(args[0]))
			if err != nil {
				return err
			}
			printKept(cmd.OutOrStdout(), v)
			printKeptDetail(cmd.OutOrStdout(), v)
			return nil
		},
	}

	rm := &cobra.Command{
		Use:   "rm <id>",
		Short: "Delete a " + k.noun,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			calls, _, err := client(cmd)
			if err != nil {
				return err
			}
			return calls.remove(cmd.Context(), k.name(args[0]))
		},
	}

	var linkTitle string
	link := &cobra.Command{
		Use:   "link <id> <mount>[/<path>][@<ref>]",
		Short: "Read a " + k.noun + " from a project folder in a mount, and follow its branch",
		Long: `link points a ` + k.noun + ` at a folder holding a project.yaml in a mount, such as a github mount
made with agni mounts add, and the server reads it as push reads a local one (agni issue 1801). A ref
naming a branch, or no ref, is followed: a push webhook, --poll or sync moves it to the branch's new
commit. A tag or commit is pinned. Each report names the commit it was read at. Linking again replaces
the source.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			calls, _, err := client(cmd)
			if err != nil {
				return err
			}
			src, err := service.ParseLinkSource(args[1])
			if err != nil {
				return err
			}
			v, err := calls.link(cmd.Context(), strings.TrimPrefix(args[0], k.prefix), linkTitle, src)
			if err != nil {
				return err
			}
			printKept(cmd.OutOrStdout(), v)
			printKeptDetail(cmd.OutOrStdout(), v)
			return nil
		},
	}
	link.Flags().StringVar(&linkTitle, "title", "", "the "+k.noun+"'s title; the project.yaml's title when empty")

	unlink := &cobra.Command{
		Use:   "unlink <id>",
		Short: "Keep a linked " + k.noun + " as it is, and stop following its source",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			calls, _, err := client(cmd)
			if err != nil {
				return err
			}
			v, err := calls.unlink(cmd.Context(), k.name(args[0]))
			if err != nil {
				return err
			}
			printKept(cmd.OutOrStdout(), v)
			return nil
		},
	}

	sync := &cobra.Command{
		Use:   "sync <id>",
		Short: "Move a linked " + k.noun + " to its branch's current commit",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			calls, _, err := client(cmd)
			if err != nil {
				return err
			}
			v, from, to, changed, err := calls.sync(cmd.Context(), k.name(args[0]))
			if err != nil {
				return err
			}
			what := "unchanged"
			if changed {
				what = "changed"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s -> %s\n", v.name, what, shortVersion(from), shortVersion(to))
			return nil
		},
	}

	cmd.AddCommand(push, link, unlink, sync, list, get, rm)
	return cmd
}

func orDefault(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

// ruleSetName turns <id> or rulesets/<id> into a rule set's resource name.
func ruleSetName(arg string) string { return ruleSetsKindCLI.name(arg) }

// ruleSetNames turns each --rule-set value into a resource name.
func ruleSetNames(args []string) []string {
	var out []string
	for _, a := range args {
		out = append(out, ruleSetName(a))
	}
	return out
}

// localProject is a project.yaml on this machine as push reads it: its id and title, the record the
// server would keep from it, the files to send, project.yaml first, and the descriptor's path.
type localProject struct {
	id, title  string
	record     *storepb.KeptRecord
	files      fileSet
	descriptor string
}

// readLocalProject reads the project.yaml at arg, or in the folder arg names, as the server reads
// one (projects.KeptFromFiles). files holds project.yaml and the files its relative sections name,
// with their hashes.
func readLocalProject(arg string) (localProject, error) {
	descriptor := arg
	if fi, err := os.Stat(arg); err != nil {
		return localProject{}, err
	} else if fi.IsDir() {
		descriptor = filepath.Join(arg, projects.ProjectDescriptor)
	} else if filepath.Base(arg) != projects.ProjectDescriptor {
		return localProject{}, fmt.Errorf("%s is not a %s", arg, projects.ProjectDescriptor)
	}
	dir := filepath.Dir(descriptor)
	rels, err := walkLocal(dir)
	if err != nil {
		return localProject{}, err
	}
	declared, rec, kept, err := projects.KeptFromFiles(rels, func(rel string) ([]byte, error) {
		return os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel))) // #nosec G304 -- a file in the project folder the user named
	})
	if err != nil {
		return localProject{}, fmt.Errorf("%s: %w", descriptor, err)
	}
	var files fileSet
	for _, rel := range append([]string{projects.ProjectDescriptor}, kept...) {
		if err := files.add(filepath.Join(dir, filepath.FromSlash(rel)), rel); err != nil {
			return localProject{}, err
		}
	}
	rec.Files = files.files[1:]
	return localProject{id: declared, title: rec.GetTitle(), record: rec, files: files, descriptor: descriptor}, nil
}
