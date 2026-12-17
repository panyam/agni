package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	webapi "github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// A push saves a folder as the next revision of its series (agni issue 2432). The folder's
// design.yaml holds the series' name, written by the first push, so every clone appends to the same
// series and a rename on the server changes nothing here. Copying a folder copies that name too, so
// before it appends, push compares the folder with the series' latest revision and stops when the
// folder looks like another board.

// pushOptions are what a push was told on its command line.
type pushOptions struct {
	id, title, series, project, predecessor string
	// ruleSet, when not empty, is the rule set pushExtends keeps from the project.yaml the design
	// extends, and projectID and projectTitle are its id and title. A new series goes in the project
	// that checks under the rule set (agni issues 2451, 2599).
	ruleSet, projectID, projectTitle string
	// sections is what keep kept of the project's sections, once keep has run. The design reads under
	// them (agni issue 2692). nil keeps none.
	sections *pushedSections
	// keep keeps the project's sections and the rule set. push calls it once it knows it will not
	// refuse a new series for its project, so a refused push writes nothing (agni issue 2599). nil
	// keeps nothing.
	keep func() error
	// errw is where push writes a warning, stderr. nil writes none.
	errw io.Writer
	// yes writes the series into design.yaml without asking, and append and newSeries answer the
	// copy guard.
	yes, append, newSeries bool
	// in is where push reads an answer, and tty says a person is there to give one.
	in  io.Reader
	tty bool
}

// isTerminal reports whether a person can answer push's questions on in, a terminal. A test
// replaces it.
var isTerminal = func(in io.Reader) bool {
	f, ok := in.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

// errNeedsAnswer is a question push would ask a person when no person is there to answer it.
var errNeedsAnswer = errors.New("push needs an answer")

// push saves the folder dir as the next revision of its series.
func (c *designsClient) push(ctx context.Context, w io.Writer, dir string, o pushOptions) error {
	rels, err := walkLocal(dir)
	if err != nil {
		return err
	}
	var all fileSet
	// A design.yaml goes too. The server stores none of it, and reads its entry to pick the design
	// when the folder holds sheets its root never places.
	for _, r := range rels {
		if err := all.add(filepath.Join(dir, filepath.FromSlash(r)), r); err != nil {
			return err
		}
	}
	if len(all.files) == 0 {
		return fmt.Errorf("%s holds no files", dir)
	}
	// keep keeps what the design.yaml extends, once.
	keep := func() error {
		k := o.keep
		o.keep = nil
		if k == nil {
			return nil
		}
		return k()
	}
	yamlPath := filepath.Join(dir, service.DesignDescriptorName)
	_, statErr := os.Stat(yamlPath)
	hasYAML := statErr == nil
	declared := readLocalDescriptor(yamlPath)
	declaredIntent, err := declared.intent()
	if err != nil {
		return fmt.Errorf("%s: %w", yamlPath, err)
	}
	title := o.title
	if title == "" {
		title = declared.Title
	}
	folderTitle := title
	if folderTitle == "" {
		folderTitle = filepath.Base(filepath.Clean(dir))
	}

	// Which series: the flag, then design.yaml's, then a new one.
	var s *webapi.Series
	newTitle := folderTitle
	record := false
	switch {
	case o.series != "":
		if s, err = resolveSeries(ctx, c.projects, o.series); err != nil {
			return err
		}
	case declared.Series != "":
		s, err = resolveSeries(ctx, c.projects, declared.Series)
		switch {
		case errors.Is(err, errNoMatch):
			// A label from before series names no series yet, and becomes the new one's title.
			s, newTitle = nil, declared.Series
		case err != nil:
			return fmt.Errorf("%s names series %q: %w", yamlPath, declared.Series, err)
		}
		record = hasYAML && (s == nil || s.GetName() != declared.Series)
	case !hasYAML && !o.newSeries:
		// Nothing would remember a new series, so each push of this folder would start another.
		return fmt.Errorf("%s has no design.yaml to remember its series; pass --series to append to one, or --new-series to start one", dir)
	default:
		record = hasYAML
	}

	predecessor := o.predecessor
	if predecessor == "" {
		predecessor = declared.Predecessor
	}
	if s != nil && s.GetLatestRevision() > 0 {
		latest, err := c.latestRevision(ctx, s.GetName())
		if err != nil {
			return err
		}
		if latest != nil && !o.newSeries {
			arts, err := c.artifactsOf(ctx, latest.GetName())
			if err != nil {
				return err
			}
			planned, err := plannedHashes(rels, all)
			if err != nil {
				return err
			}
			if declared.Bom != "" {
				planned[path.Clean(declared.Bom)] = hashOfPath(all, path.Clean(declared.Bom))
			}
			if sameFiles(planned, all, arts) && sameDeclared(latest, title, declaredIntent, declared.FlattenHierarchy) {
				if err := keep(); err != nil {
					return err
				}
				fmt.Fprintf(w, "nothing changed since %s@%d (%s); nothing appended\n", s.GetName(), latest.GetRevision(), latest.GetName())
				c.noteProject(ctx, o, s, latest.GetName())
				return nil
			}
			if why := looksCopied(planned, latest, arts); why != "" && !o.append {
				if !o.tty {
					return fmt.Errorf("%s looks like another board than %s@%d, %s: %s; pass --append to append it anyway, or --new-series to start a series of its own: %w",
						dir, s.GetName(), latest.GetRevision(), latest.GetName(), why, errNeedsAnswer)
				}
				answer, err := ask(o.in, w, fmt.Sprintf("%s looks like another board than %s@%d: %s.\nAppend it to %s, or start a new series after it? [a/n] ", dir, s.GetName(), latest.GetRevision(), why, seriesLabel(s)), "a", "n")
				if err != nil {
					return err
				}
				o.newSeries = answer == "n"
			}
		}
		if latest != nil && o.newSeries && predecessor == "" {
			predecessor = latest.GetName()
		}
	}
	if o.newSeries {
		s, newTitle, record = nil, folderTitle, hasYAML
	}
	// A new series named into a project that doesn't apply the rule set the design is checked under
	// is refused before anything is written, since a check of the design would not apply it (agni
	// issue 2599).
	project := ""
	if s == nil && o.project != "" {
		if project, err = resolveProject(ctx, c.projects, o.project); err != nil {
			return err
		}
		if err := c.refuseNotApplying(ctx, project, o); err != nil {
			return err
		}
	}
	if err := keep(); err != nil {
		return err
	}

	// A new series gets its id here, so the line design.yaml gains can be shown before anything is
	// written.
	newID := ""
	if s == nil {
		newID = service.NewID(service.SeriesKind)
	}
	seriesName := s.GetName()
	if s == nil {
		seriesName = service.SeriesName(newID)
	}
	// A design.yaml push can't write, such as one in a folder mounted read-only, can't record the
	// series. The series is still made and the design stored, and a note names the --series that
	// appends to it next time (agni issue 2557).
	unrecorded := record && !canWrite(yamlPath)
	if unrecorded {
		record = false
	}
	if record && !o.yes {
		line := "series: " + seriesName
		if !o.tty {
			return fmt.Errorf("push would write %q into %s, so the next push finds the series; pass --yes to write it, or --series to name a series and write nothing: %w", line, yamlPath, errNeedsAnswer)
		}
		answer, err := ask(o.in, w, fmt.Sprintf("Write %q into %s? [y/n] ", line, yamlPath), "y", "n")
		if err != nil {
			return err
		}
		if answer != "y" {
			return fmt.Errorf("push stopped: %s is unchanged", yamlPath)
		}
	}

	made := ""
	if s == nil {
		if project == "" && o.ruleSet != "" {
			if project, err = c.projectApplying(ctx, o.ruleSet, o.projectID, o.projectTitle); err != nil {
				return err
			}
		}
		if s, err = c.projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{SeriesId: newID, Series: &webapi.Series{Title: newTitle, Project: project}}); err != nil {
			return err
		}
		made = s.GetName()
		if !hasYAML {
			fmt.Fprintf(w, "note: %s has no design.yaml to record %s in; pass --series %s to append to it next time\n", dir, made, made)
		}
	}
	unmake := func() {
		if made != "" {
			_, _ = c.projects.DeleteSeries(context.WithoutCancel(ctx), &webapi.DeleteSeriesRequest{Name: made})
		}
	}

	if predecessor != "" {
		d, err := c.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: designName(predecessor)})
		if err != nil {
			unmake()
			return fmt.Errorf("predecessor %s: %w", predecessor, err)
		}
		predecessor = d.GetName()
	}
	id := o.id
	if id == "" && declared.Name != "" {
		// design.yaml's name is the id of the first revision that can take it.
		if _, err := c.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: designName(declared.Name)}); err != nil {
			id = declared.Name
		}
	}
	inProject := s.GetProject()
	if p, err := c.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: inProject}); err == nil && p.GetTitle() != "" {
		inProject = p.GetTitle()
	}
	fmt.Fprintf(w, "append revision %d to %s (%s) in %s\n", s.GetLatestRevision()+1, seriesLabel(s), s.GetName(), inProject)

	var cfg *webapi.AnalysisConfig
	if declaredIntent != nil {
		cfg = &webapi.AnalysisConfig{Intent: declaredIntent}
	}
	created, err := c.designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id, Design: &webapi.Design{Title: title, Series: s.GetName(), Predecessor: predecessor, Config: cfg}})
	if err != nil {
		unmake()
		return err
	}
	name := created.GetName()
	// The server groups the files into artifacts (ImportDesignFiles, agni issue 1719), as the viewer's
	// upload does, so the two cannot group one folder two ways. The new revision started with its
	// predecessor's artifacts, and the import replaces each artifact the folder holds.
	// It waits for the server to make the design's parts (agni issue 2240), up to the server's
	// --prepare-wait, so the first open after a push finds them.
	req := &webapi.ImportDesignFilesRequest{Parent: name, Files: all.files, WaitPrepared: true}
	resp, err := retryUpload(ctx, c, all, func() (*webapi.ImportDesignFilesResponse, error) {
		return c.designs.ImportDesignFiles(ctx, req)
	})
	if err != nil {
		// A revision this push made and could not fill would be left half made, so it goes too.
		_, _ = c.designs.DeleteDesign(context.WithoutCancel(ctx), &webapi.DeleteDesignRequest{Name: name})
		unmake()
		return fmt.Errorf("%s: %w", dir, err)
	}
	if record {
		if err := writeSeriesLine(yamlPath, s.GetName()); err != nil {
			return err
		}
		fmt.Fprintf(w, "wrote \"series: %s\" into %s\n", s.GetName(), yamlPath)
	}
	if unrecorded {
		fmt.Fprintf(w, "note: %s can't be written, so it doesn't record %s; pass --series %s to append to it next time\n", yamlPath, s.GetName(), s.GetName())
	}
	d, err := c.designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: name})
	if err != nil {
		return err
	}
	// The design reads under the sections pushExtends kept, as AddDesigns points a design at its
	// project's (agni issues 2114, 2692). A field the design's own read config sets keeps its value.
	if d, err = c.pointAtSections(ctx, d, o.sections); err != nil {
		return err
	}
	printDesign(w, d)
	for _, a := range resp.GetArtifacts() {
		printArtifact(w, a)
	}
	if u := resp.GetUnread(); len(u) > 0 {
		fmt.Fprintf(w, "not kept, as no reader opens them: %s\n", strings.Join(u, ", "))
	}
	m := resp.GetManifest()
	// The write waited up to the server's --prepare-wait. A larger design is still being prepared
	// then, so push waits on the write's operation and reads the manifest it left (agni issue 2318).
	if op := resp.GetOperation(); op != "" && c.ops != nil {
		if done, err := waitOperation(ctx, c.ops, op, w); err != nil {
			return err
		} else if done.GetState() == webapi.OperationState_OPERATION_STATE_FAILED {
			fmt.Fprintf(w, "%s failed: %s\n", op, done.GetError())
		}
		if got, err := c.designs.GetPartsManifest(ctx, &webapi.GetPartsManifestRequest{Name: name + "/partsManifest"}); err == nil {
			m = got
		}
	}
	printManifest(w, m)
	c.noteProject(ctx, o, s, name)
	return nil
}

// refuseNotApplying refuses a new series in project when project doesn't apply o.ruleSet, the rule
// set push keeps from the project.yaml the design extends, naming the three ways on (agni issue
// 2599). A push with no rule set is never refused.
func (c *designsClient) refuseNotApplying(ctx context.Context, project string, o pushOptions) error {
	if o.ruleSet == "" {
		return nil
	}
	p, err := c.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
	if err != nil {
		return err
	}
	if slices.Contains(p.GetDefaultRuleSets(), o.ruleSet) {
		return nil
	}
	fixes := "drop --project to put the series in a project that applies it, or pass --no-project to push the design alone"
	if add := addRuleSetCommand(p, o.ruleSet); add != "" {
		fixes = "run " + add + ", " + fixes
	}
	return fmt.Errorf("%s does not apply %s, the rule set push keeps from the project.yaml the design extends, so a check of the design would not apply it, and push wrote nothing; %s", project, o.ruleSet, fixes)
}

// noteProject says on o.errw which project the series s sits in and whether it applies o.ruleSet, the
// rule set push keeps for design (agni issue 2599). A series in a project that doesn't apply it is a
// warning naming the fixes, and the push still stands, so a later push of the same board is never
// blocked.
func (c *designsClient) noteProject(ctx context.Context, o pushOptions, s *webapi.Series, design string) {
	if o.errw == nil || o.ruleSet == "" {
		return
	}
	project := s.GetProject()
	p, err := c.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
	if err == nil && slices.Contains(p.GetDefaultRuleSets(), o.ruleSet) {
		if reads := readConfigRefs(o.sections.readConfig()); len(reads) > 0 {
			fmt.Fprintf(o.errw, "note: the design reads under %s, and a check of it applies %s through %s, the project %s sits in\n", strings.Join(reads, ", "), o.ruleSet, project, s.GetName())
			return
		}
		fmt.Fprintf(o.errw, "note: a check of the design applies %s through %s, the project %s sits in\n", o.ruleSet, project, s.GetName())
		return
	}
	var fixes []string
	if add := addRuleSetCommand(p, o.ruleSet); err == nil && add != "" {
		fixes = append(fixes, "add it with "+add)
	}
	if to, _ := c.applyingProject(ctx, o.ruleSet, o.projectID); to != "" {
		fixes = append(fixes, fmt.Sprintf("move the series into %s, which applies it, with agni projects add %s %s", to, strings.TrimPrefix(to, "projects/"), design))
	}
	why := "which does not apply it"
	if err != nil {
		why = fmt.Sprintf("which push could not read (%v)", err)
	}
	fmt.Fprintf(o.errw, "warning: %s sits in %s, %s, so a check of the design does not apply %s", s.GetName(), project, why, o.ruleSet)
	if len(fixes) > 0 {
		fmt.Fprintf(o.errw, "; %s", strings.Join(fixes, ", or "))
	}
	fmt.Fprintln(o.errw)
}

// addRuleSetCommand is the agni projects rulesets command that adds set to p's default rule sets
// after the ones it has, or "" for a project a mounted folder declares, which the server refuses to
// change.
func addRuleSetCommand(p *webapi.Project, set string) string {
	if p == nil || p.GetUri() != "" {
		return ""
	}
	args := []string{"agni projects rulesets", strings.TrimPrefix(p.GetName(), "projects/")}
	for _, k := range append(slices.Clone(p.GetDefaultRuleSets()), set) {
		args = append(args, strings.TrimPrefix(k, "rulesets/"))
	}
	return strings.Join(args, " ")
}

// seriesLabel is a series' title, or its name when it has none.
func seriesLabel(s *webapi.Series) string {
	if s.GetTitle() != "" {
		return s.GetTitle()
	}
	return s.GetName()
}

// latestRevision is the series' highest revision that is not archived, or nil.
func (c *designsClient) latestRevision(ctx context.Context, series string) (*webapi.Design, error) {
	var latest *webapi.Design
	for token := ""; ; {
		resp, err := c.designs.ListDesigns(ctx, &webapi.ListDesignsRequest{Filter: fmt.Sprintf("series = %q", series), PageToken: token})
		if err != nil {
			return nil, err
		}
		for _, d := range resp.GetDesigns() {
			if latest == nil || d.GetRevision() > latest.GetRevision() {
				latest = d
			}
		}
		if token = resp.GetNextPageToken(); token == "" {
			return latest, nil
		}
	}
}

// artifactsOf lists a design's artifacts.
func (c *designsClient) artifactsOf(ctx context.Context, design string) ([]*webapi.Artifact, error) {
	resp, err := c.designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: design})
	if err != nil {
		return nil, err
	}
	return resp.GetArtifacts(), nil
}

// plannedHashes maps each file of the folder the server would keep, by its path in the folder, to
// its hash. It groups the folder as the server does, so a README or a design.yaml counts for nothing.
func plannedHashes(rels []string, all fileSet) (map[string]string, error) {
	hashOf := map[string]string{}
	for _, f := range all.files {
		hashOf[f.GetPath()] = f.GetSha256()
	}
	plan, err := service.PlanArtifacts(rels, func(r string) ([]byte, error) {
		b, ok := all.byHash[hashOf[r]]
		if !ok {
			return nil, fmt.Errorf("%w: %s", errNotInFolder, r)
		}
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, files := range plan.Files {
		for _, f := range files {
			out[f.Folder] = hashOf[f.Folder]
		}
	}
	return out, nil
}

var errNotInFolder = errors.New("no such file")

// sameFiles says whether the folder holds the latest revision's files and nothing more it would
// keep: every file the revision holds is in the folder under its name with its hash, such as a BOM
// design.yaml names, and every file the folder would keep is one of them. A README the server
// doesn't keep changes nothing, and a renamed copy of the same board is not the same folder.
func sameFiles(planned map[string]string, all fileSet, arts []*webapi.Artifact) bool {
	local := map[string]bool{}
	for _, f := range all.files {
		local[path.Base(f.GetPath())+"\x00"+f.GetSha256()] = true
	}
	stored := map[string]bool{}
	for _, x := range arts {
		for _, f := range x.GetFiles() {
			stored[path.Base(f.GetPath())+"\x00"+f.GetSha256()] = true
		}
	}
	keep := map[string]bool{}
	for p, h := range planned {
		k := path.Base(p) + "\x00" + h
		if !stored[k] {
			return false
		}
		keep[k] = true
	}
	for k := range stored {
		if !keep[k] || !local[k] {
			return false
		}
	}
	return len(stored) > 0
}

// sameDeclared says whether what design.yaml declares is what latest was saved with: its title, its
// intent and whether it reads whole.
func sameDeclared(latest *webapi.Design, title string, in *configpb.DesignIntent, flatten bool) bool {
	return (title == "" || title == latest.GetTitle()) && proto.Equal(in, latest.GetConfig().GetIntent()) && flatten == latest.GetFlattenHierarchy()
}

// hashOfPath is the hash of the folder's file at rel, or "".
func hashOfPath(all fileSet, rel string) string {
	for _, f := range all.files {
		if f.GetPath() == rel {
			return f.GetSha256()
		}
	}
	return ""
}

// looksCopied says why the folder looks like another board than latest, or "" when it doesn't: the
// file latest reads is missing from the folder, or more than half the folder's kept files have names
// latest doesn't hold. It is a heuristic, so a copy that keeps every file name passes it, and push
// prints the series it appends to as the last guard.
func looksCopied(planned map[string]string, latest *webapi.Design, arts []*webapi.Artifact) string {
	have := map[string]bool{}
	for _, x := range arts {
		for _, f := range x.GetFiles() {
			have[path.Base(f.GetPath())] = true
		}
	}
	names := map[string]bool{}
	for p := range planned {
		names[path.Base(p)] = true
	}
	if entry := path.Base(latest.GetEntryUri()); latest.GetEntryUri() != "" && !names[entry] {
		return fmt.Sprintf("it holds no %s, the file %s reads", entry, latest.GetName())
	}
	fresh := 0
	for n := range names {
		if !have[n] {
			fresh++
		}
	}
	if fresh*2 > len(names) {
		return fmt.Sprintf("%d of its %d files have names %s doesn't hold", fresh, len(names), latest.GetName())
	}
	return ""
}

// ask writes question and reads one answer from in, one of choices, asking again until it gets one.
func ask(in io.Reader, w io.Writer, question string, choices ...string) (string, error) {
	r := bufio.NewReader(in)
	for {
		fmt.Fprint(w, question)
		line, err := r.ReadString('\n')
		answer := strings.ToLower(strings.TrimSpace(line))
		if slices.Contains(choices, answer) {
			return answer, nil
		}
		if err != nil {
			return "", fmt.Errorf("no answer: %w", errNeedsAnswer)
		}
	}
}

var seriesLine = regexp.MustCompile(`(?m)^series[ \t]*:.*$`)

// writeSeriesLine sets design.yaml's top-level series line to series, replacing the one there or
// adding one at the end, and changes nothing else in the file.
func writeSeriesLine(p, series string) error {
	raw, err := os.ReadFile(p) // #nosec G304 -- the design.yaml in the folder the user pushed
	if err != nil {
		return err
	}
	fi, err := os.Stat(p)
	if err != nil {
		return err
	}
	line := "series: " + series
	var out string
	if loc := seriesLine.FindIndex(raw); loc != nil {
		out = string(raw[:loc[0]]) + line + string(raw[loc[1]:])
	} else {
		out = string(raw)
		if out != "" && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		out += line + "\n"
	}
	return os.WriteFile(p, []byte(out), fi.Mode().Perm()) // #nosec G703 -- the design.yaml in the folder the user pushed
}

// canWrite says whether push can write the file at p. It opens the file for writing and changes
// nothing, so a read-only mount or a file without write permission answers false.
func canWrite(p string) bool {
	f, err := os.OpenFile(p, os.O_WRONLY, 0) // #nosec G304 -- the design.yaml in the folder the user pushed
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

// pointAtSections sets d's read config to name what kept holds, where d's own read config names
// nothing for that field, and adds kept's modules to d's check config. It writes only a config it
// changes, and returns d as the server holds it after.
func (c *designsClient) pointAtSections(ctx context.Context, d *webapi.Design, kept *pushedSections) (*webapi.Design, error) {
	if kept == nil {
		return d, nil
	}
	have := d.GetReadConfig()
	read := &webapi.ReadConfig{Lexicon: have.GetLexicon(), BomMapping: have.GetBomMapping(), PartList: have.GetPartList(), SymbolPacks: slices.Clone(have.GetSymbolPacks())}
	if read.Lexicon == "" {
		read.Lexicon = kept.read.GetLexicon()
	}
	if read.BomMapping == "" {
		read.BomMapping = kept.read.GetBomMapping()
	}
	if read.PartList == "" {
		read.PartList = kept.read.GetPartList()
	}
	if len(read.SymbolPacks) == 0 {
		read.SymbolPacks = slices.Clone(kept.read.GetSymbolPacks())
	}
	check := &webapi.CheckConfig{RuleSets: slices.Clone(d.GetCheckConfig().GetRuleSets()), Modules: slices.Clone(d.GetCheckConfig().GetModules())}
	for _, m := range kept.modules {
		if !slices.Contains(check.Modules, m) {
			check.Modules = append(check.Modules, m)
		}
	}
	var paths []string
	if !proto.Equal(read, &webapi.ReadConfig{}) && !proto.Equal(read, have) {
		paths = append(paths, "read_config")
	}
	if len(check.Modules) != len(d.GetCheckConfig().GetModules()) {
		paths = append(paths, "check_config")
	}
	if len(paths) == 0 {
		return d, nil
	}
	return c.designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{
		Design:     &webapi.Design{Name: d.GetName(), ReadConfig: read, CheckConfig: check},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: paths},
	})
}
