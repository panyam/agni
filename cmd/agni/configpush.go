package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/lib"
)

// configCmd is `agni config`, which keeps a project.yaml's sections on a server as the resources a
// read config and a check config name (agni issues 2677, 2678, docsite architecture/read-config.md).
func configCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Keep a project.yaml's sections on a server, each as a resource of its kind",
	}
	cmd.AddCommand(configPushCmd(), configResetLexiconCmd())
	return cmd
}

// configResetLexiconCmd is `agni config reset-lexicon`, which writes the server's built-in vocabulary
// into a draft of lexicons/default (agni issue 2679).
func configResetLexiconCmd() *cobra.Command {
	var remoteURL, draft string
	cmd := &cobra.Command{
		Use:   "reset-lexicon",
		Short: "Write the server's built-in vocabulary into a draft of lexicons/default",
		Long: `reset-lexicon writes the server's own built-in vocabulary into a draft of lexicons/default. A
release can ship a newer vocabulary, and a team may have edited lexicons/default. The draft lets
someone try the release's vocabulary on every design on the lexicon's page, then commit or discard
it. A server that holds no lexicons/default makes it at once, with no draft.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if remoteURL == "" {
				return errors.New("agni config reset-lexicon needs --remote, the URL of an agni serve started with --store")
			}
			r, err := dialRemote(cmd.Context(), remoteURL)
			if err != nil {
				return err
			}
			name := service.DefaultLexicon + "/drafts/" + draft
			l, err := webapiconnect.NewLexiconServiceClient(r.http, r.url).ResetDefaultLexicon(cmd.Context(), &webapi.ResetDefaultLexiconRequest{Draft: name})
			if err != nil {
				return err
			}
			if l.GetHash() != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "made %s from the built-in vocabulary\n", service.DefaultLexicon)
				return nil
			}
			fmt.Fprintf(cmd.OutOrStdout(), "wrote the built-in vocabulary into %s; try and commit it on %s's page\n", name, service.DefaultLexicon)
			return nil
		},
	}
	cmd.Flags().StringVar(&remoteURL, "remote", "", "the agni serve that keeps lexicons/default, such as http://localhost:8080 (required)")
	cmd.Flags().StringVar(&draft, "draft", "builtin", "the draft's id under lexicons/default/drafts/")
	return cmd
}

func configPushCmd() *cobra.Command {
	var remoteURL, id string
	cmd := &cobra.Command{
		Use:   "push <project.yaml or its folder>",
		Short: "Write each section of a project.yaml into its resource on the server",
		Long: `push reads a project.yaml and writes each section into a resource named after the project:
naming.lexicon into lexicons/{id}, bom_mapping into bomMappings/{id}, approved_parts into
partLists/{id}, each symbols folder into a symbol pack, symbolPacks/{id} then {id}-2 and on, each
module in lib into modules/{path}, and the checking sections into rulesets/{id}. A resource the
server lacks is created. A changed lexicon, BOM mapping or module is written through a draft and
committed, a changed part list is replaced, and a rule set or symbol pack is replaced whole. It
prints each reference, ready for agni projects config or agni designs config. The id is the
project.yaml's name unless --id gives one.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if remoteURL == "" {
				return errors.New("agni config push needs --remote, the URL of an agni serve started with --store")
			}
			r, err := dialRemote(cmd.Context(), remoteURL)
			if err != nil {
				return err
			}
			p, err := readLocalProject(args[0])
			if err != nil {
				return err
			}
			if id == "" {
				id = p.id
			}
			return newConfigPusher(r, cmd.OutOrStdout()).push(cmd.Context(), p, filepath.Dir(p.descriptor), id)
		},
	}
	cmd.Flags().StringVar(&remoteURL, "remote", "", "the agni serve that keeps the resources, such as http://localhost:8080 (required)")
	cmd.Flags().StringVar(&id, "id", "", "the id each resource is named by; the project.yaml's name when empty")
	return cmd
}

// configPusher writes a project's sections into their resources on one server.
type configPusher struct {
	out         io.Writer
	lexicons    webapiconnect.LexiconServiceClient
	bomMappings webapiconnect.BomMappingServiceClient
	partLists   webapiconnect.PartListServiceClient
	symbolPacks webapiconnect.SymbolPackServiceClient
	modules     webapiconnect.ModuleServiceClient
	drafts      webapiconnect.PackDraftServiceClient
	ruleSets    keptCalls
	up          *designsClient
}

func newConfigPusher(r *remoteServer, out io.Writer) *configPusher {
	return &configPusher{
		out:         out,
		lexicons:    webapiconnect.NewLexiconServiceClient(r.http, r.url),
		bomMappings: webapiconnect.NewBomMappingServiceClient(r.http, r.url),
		partLists:   webapiconnect.NewPartListServiceClient(r.http, r.url),
		symbolPacks: webapiconnect.NewSymbolPackServiceClient(r.http, r.url),
		modules:     webapiconnect.NewModuleServiceClient(r.http, r.url),
		drafts:      webapiconnect.NewPackDraftServiceClient(r.http, r.url),
		ruleSets:    ruleSetsKindCLI.open(r),
		up:          &designsClient{snaps: webapiconnect.NewSnapshotServiceClient(r.http, r.url)},
	}
}

// pushedSections names what sections kept: the read config its reading sections became and the
// modules its lib folders became.
type pushedSections struct {
	read    *webapi.ReadConfig
	modules []string
}

// readConfig is the read config p kept, or nil for a nil p.
func (p *pushedSections) readConfig() *webapi.ReadConfig {
	if p == nil {
		return nil
	}
	return p.read
}

// push writes each section p declares, in the order a read applies them, then its rule set.
func (c *configPusher) push(ctx context.Context, p localProject, dir, id string) error {
	if _, err := c.sections(ctx, p, dir, id); err != nil {
		return err
	}
	if hasRuleSetPart(p.record.GetConfig()) {
		v, err := retryUpload(ctx, c.up, p.files, func() (keptView, error) {
			return c.ruleSets.importFiles(ctx, id, p.title, p.files.files)
		})
		if err != nil {
			return fmt.Errorf("rulesets/%s: %w", id, err)
		}
		c.say("rule set", v.name, "kept")
	}
	return nil
}

// sections writes each reading section and lib folder p declares, in the order a read applies them,
// and returns what it kept (agni issue 2692).
func (c *configPusher) sections(ctx context.Context, p localProject, dir, id string) (pushedSections, error) {
	var out pushedSections
	read := &webapi.ReadConfig{}
	cfg := p.record.GetConfig()
	packs, err := c.symbolPackSections(ctx, p, id, cfg.GetSymbolPathUris())
	if err != nil {
		return out, err
	}
	read.SymbolPacks = packs
	if lex := cfg.GetConventions().GetLexicon(); lex != nil {
		if err := c.lexicon(ctx, id, p.title, lex); err != nil {
			return out, err
		}
		read.Lexicon = "lexicons/" + id
	}
	if m := cfg.GetBom(); m != nil {
		if err := c.bomMapping(ctx, id, p.title, m); err != nil {
			return out, err
		}
		read.BomMapping = "bomMappings/" + id
	}
	if parts := cfg.GetApprovedParts(); len(parts) > 0 {
		if err := c.partList(ctx, id, p.title, parts); err != nil {
			return out, err
		}
		read.PartList = "partLists/" + id
	}
	mods, err := c.moduleSections(ctx, dir, cfg.GetLibraryUris(), cfg.GetLibraryModules())
	if err != nil {
		return out, err
	}
	if !proto.Equal(read, &webapi.ReadConfig{}) {
		out.read = read
	}
	out.modules = mods
	return out, nil
}

func (c *configPusher) say(kind, name, what string) {
	fmt.Fprintf(c.out, "%s\t%s\t%s\n", kind, name, what)
}

// hasRuleSetPart reports whether cfg holds any section a rule set keeps.
func hasRuleSetPart(cfg *webapi.AnalysisConfig) bool {
	return len(cfg.GetRuleUris()) > 0 || len(cfg.GetQuerySetUris()) > 0 || len(cfg.GetProfileUris()) > 0 ||
		len(cfg.GetDatasheetUris()) > 0 || len(cfg.GetChecklists()) > 0 || cfg.GetConventions().GetName() != "" || len(cfg.GetConventions().GetRules()) > 0 ||
		len(cfg.GetEdgeClasses()) > 0 || len(cfg.GetGroupKinds()) > 0 || len(cfg.GetAsserts()) > 0
}

func isNotFound(err error) bool {
	var ce *connect.Error
	return errors.As(err, &ce) && ce.Code() == connect.CodeNotFound
}

// commitDraft commits a draft a write made.
func (c *configPusher) commitDraft(ctx context.Context, draft string) error {
	_, err := c.drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: draft})
	return err
}

// draftName is a draft of pack only config push writes to.
func draftName(pack string) string {
	return fmt.Sprintf("%s/drafts/config-push-%d", pack, time.Now().UnixNano())
}

func (c *configPusher) lexicon(ctx context.Context, id, title string, lex *configpb.NamingLexicon) error {
	name := "lexicons/" + id
	had, err := c.lexicons.GetLexicon(ctx, &webapi.GetLexiconRequest{Name: name})
	switch {
	case isNotFound(err):
		if _, err := c.lexicons.CreateLexicon(ctx, &webapi.CreateLexiconRequest{LexiconId: id, Lexicon: &webapi.Lexicon{Title: title, Lexicon: lex}}); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		c.say("lexicon", name, "created")
		return nil
	case err != nil:
		return fmt.Errorf("%s: %w", name, err)
	case proto.Equal(had.GetLexicon(), lex):
		c.say("lexicon", name, "unchanged")
		return nil
	}
	draft := draftName(name)
	if _, err := c.lexicons.UpdateLexicon(ctx, &webapi.UpdateLexiconRequest{Lexicon: &webapi.Lexicon{Name: name, Lexicon: lex}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"lexicon"}}, Draft: draft}); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := c.commitDraft(ctx, draft); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	c.say("lexicon", name, "updated")
	return nil
}

func (c *configPusher) bomMapping(ctx context.Context, id, title string, m *configpb.BomMapping) error {
	name := "bomMappings/" + id
	had, err := c.bomMappings.GetBomMapping(ctx, &webapi.GetBomMappingRequest{Name: name})
	switch {
	case isNotFound(err):
		if _, err := c.bomMappings.CreateBomMapping(ctx, &webapi.CreateBomMappingRequest{BomMappingId: id, BomMapping: &webapi.BomMapping{Title: title, Mapping: m}}); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		c.say("BOM mapping", name, "created")
		return nil
	case err != nil:
		return fmt.Errorf("%s: %w", name, err)
	case proto.Equal(had.GetMapping(), m):
		c.say("BOM mapping", name, "unchanged")
		return nil
	}
	draft := draftName(name)
	if _, err := c.bomMappings.UpdateBomMapping(ctx, &webapi.UpdateBomMappingRequest{BomMapping: &webapi.BomMapping{Name: name, Mapping: m}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"mapping"}}, Draft: draft}); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := c.commitDraft(ctx, draft); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	c.say("BOM mapping", name, "updated")
	return nil
}

// partList creates the part list, or replaces one whose parts differ, since a part's id is the
// server's and a project.yaml names none.
func (c *configPusher) partList(ctx context.Context, id, title string, parts []*ir.ApprovedPart) error {
	name := "partLists/" + id
	had, err := c.partLists.ListApprovedParts(ctx, &webapi.ListApprovedPartsRequest{Parent: name, PageSize: 10000})
	what := "created"
	switch {
	case isNotFound(err):
	case err != nil:
		return fmt.Errorf("%s: %w", name, err)
	default:
		if sameParts(had.GetApprovedParts(), parts) {
			c.say("part list", name, "unchanged")
			return nil
		}
		if _, err := c.partLists.DeletePartList(ctx, &webapi.DeletePartListRequest{Name: name}); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		what = "replaced"
	}
	if _, err := c.partLists.CreatePartList(ctx, &webapi.CreatePartListRequest{PartListId: id, PartList: &webapi.PartList{Title: title}, Parts: parts}); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	c.say("part list", name, what)
	return nil
}

func sameParts(had []*webapi.ApprovedPart, want []*ir.ApprovedPart) bool {
	if len(had) != len(want) {
		return false
	}
	for i := range had {
		if !proto.Equal(had[i].GetPart(), want[i]) {
			return false
		}
	}
	return true
}

// symbolPackSections keeps each symbols folder as a symbol pack: a folder in the project as the pack's
// own files, keyed by their path under it, and a mount:// folder as the pack's folder.
func (c *configPusher) symbolPackSections(ctx context.Context, p localProject, id string, folders []string) ([]string, error) {
	var names []string
	for i, folder := range folders {
		packID := id
		if i > 0 {
			packID = fmt.Sprintf("%s-%d", id, i+1)
		}
		name := "symbolPacks/" + packID
		names = append(names, name)
		if strings.Contains(folder, "://") {
			_, err := c.symbolPacks.GetSymbolPack(ctx, &webapi.GetSymbolPackRequest{Name: name})
			switch {
			case isNotFound(err):
				if _, err := c.symbolPacks.CreateSymbolPack(ctx, &webapi.CreateSymbolPackRequest{SymbolPackId: packID, SymbolPack: &webapi.SymbolPack{Title: p.title, Config: &webapi.SymbolPackConfig{Folder: folder}}}); err != nil {
					return nil, fmt.Errorf("%s: %w", name, err)
				}
				c.say("symbol pack", name, "created")
				continue
			case err != nil:
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			draft := draftName(name)
			if _, err := c.symbolPacks.UpdateSymbolPack(ctx, &webapi.UpdateSymbolPackRequest{SymbolPack: &webapi.SymbolPack{Name: name, Config: &webapi.SymbolPackConfig{Folder: folder}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}, Draft: draft}); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			if err := c.commitDraft(ctx, draft); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			c.say("symbol pack", name, "updated")
			continue
		}
		prefix := path.Clean(folder) + "/"
		var files fileSet
		for _, f := range p.files.files {
			key, ok := strings.CutPrefix(f.GetPath(), prefix)
			if !ok || (!strings.HasSuffix(key, ".sym") && !strings.HasSuffix(key, ".kicad_sym")) {
				continue
			}
			files.addBytes(key, p.files.byHash[f.GetSha256()])
		}
		if _, err := retryUpload(ctx, c.up, files, func() (*webapi.SymbolPack, error) {
			return c.symbolPacks.ImportSymbolPackFiles(ctx, &webapi.ImportSymbolPackFilesRequest{SymbolPackId: packID, Title: p.title, Files: files.files})
		}); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		c.say("symbol pack", name, fmt.Sprintf("kept, %d symbols", len(files.files)))
	}
	return names, nil
}

// moduleSections keeps each module the lib folders hold, and each module sent as a value, as
// modules/{path}. A module's docs have no home on the server yet (agni issue 2692), so they are
// noted and left out. It returns each module's name.
func (c *configPusher) moduleSections(ctx context.Context, dir string, folders []string, values []*webapi.LibraryModule) ([]string, error) {
	mods := append([]*webapi.LibraryModule(nil), values...)
	docs := 0
	for _, folder := range folders {
		if strings.Contains(folder, "://") {
			fmt.Fprintf(os.Stderr, "note: lib %s is a mount, and config push keeps modules from the project's own folders alone\n", folder)
			continue
		}
		read, d, err := lib.Read(os.DirFS(filepath.Join(dir, filepath.FromSlash(folder))))
		if err != nil {
			return nil, fmt.Errorf("lib %s: %w", folder, err)
		}
		docs += len(d)
		for _, m := range read {
			mods = append(mods, &webapi.LibraryModule{Path: m.Path, Text: m.Text})
		}
	}
	if docs > 0 {
		fmt.Fprintf(os.Stderr, "note: the lib folders hold %d module docs, which a module on the server does not keep yet\n", docs)
	}
	var names []string
	for _, m := range mods {
		if err := c.module(ctx, m); err != nil {
			return nil, err
		}
		names = append(names, "modules/"+m.GetPath())
	}
	return names, nil
}

func (c *configPusher) module(ctx context.Context, m *webapi.LibraryModule) error {
	name := "modules/" + m.GetPath()
	want := &webapi.ModuleConfig{Path: m.GetPath(), Language: m.GetLanguage(), Text: m.GetText()}
	had, err := c.modules.GetModule(ctx, &webapi.GetModuleRequest{Name: name})
	switch {
	case isNotFound(err):
		if _, err := c.modules.CreateModule(ctx, &webapi.CreateModuleRequest{ModuleId: m.GetPath(), Module: &webapi.Module{Config: want}}); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		c.say("module", name, "created")
		return nil
	case err != nil:
		return fmt.Errorf("%s: %w", name, err)
	case proto.Equal(had.GetConfig(), want):
		c.say("module", name, "unchanged")
		return nil
	}
	draft := draftName(name)
	if _, err := c.modules.UpdateModule(ctx, &webapi.UpdateModuleRequest{Module: &webapi.Module{Name: name, Config: want}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"config"}}, Draft: draft}); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := c.commitDraft(ctx, draft); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	c.say("module", name, "updated")
	return nil
}
