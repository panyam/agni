package service

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/goapplib/storage/mounts"
)

// DesignDescriptorName is the file that declares a folder's design. internal/projects owns the name
// and a test there holds this copy to it.
const DesignDescriptorName = "design.yaml"

// ProposeDesigns groups the files under a folder into the designs they make (agni issue 854). It
// lists the folder through the Workspace port and reads KiCad sheets through the FileReader, so it
// needs WithDesignFiles. Paths in the answer are mount-relative.
func (s *WorkspaceService) ProposeDesigns(ctx context.Context, req *webapi.ProposeDesignsRequest) (*webapi.ProposeDesignsResponse, error) {
	if s.files == nil {
		return nil, fmt.Errorf("%w: this host does not propose designs", ErrInvalidArgument)
	}
	u, err := ParseArtifactURI(req.GetUri())
	if err != nil {
		return nil, err
	}
	if err := s.guard.URI(ctx, u); err != nil {
		return nil, err
	}
	var files []string
	budget := designFilesMaxDirs
	if err := s.walkFiles(ctx, u.Mount, u.Path, func(p string) { files = append(files, p) }, &budget); err != nil {
		return nil, err
	}
	read := func(p string) ([]byte, error) {
		fu, err := mounts.NewURI(u.Mount, p)
		if err != nil {
			return nil, err
		}
		return s.files.ReadFile(ctx, fu)
	}
	return ProposeFromFiles(u.Mount, files, read), nil
}

// ProposeFromFiles applies the grouping rules to a list of mount-relative file paths. read returns a
// file's bytes, and is used only to find a KiCad sheet's child sheets and a Capture design's block
// files.
//
// The rules, in the order they claim files:
//
//   - A folder holding a `design.yaml` is DECLARED, and every file under it belongs to that design.
//     The proposal reports the descriptor rather than guessing over it.
//   - A `project.yaml` and the files it names (profiles, params, symbols, lib, queries) are support
//     files, not unread ones, and a design proposed under it extends it.
//   - (Netlists go first, so a netlist claims the KiCad schematic and board of its own name as its
//     views before either can become a design of its own; see the netlist rule below.)
//   - A `.kicad_pro` claims the `.kicad_sch` of its stem as the entry, that sheet's child sheets, and
//     the `.kicad_pcb` of its stem as the board companion. With no sheet of its stem, the board is
//     the entry. With neither, the project is unread.
//   - A `.kicad_sch` that no other sheet names as a child is a root, and makes a design the same way.
//   - In each folder, netlists whose names share a first word (board.edn, board-rev-b.edn) are ONE
//     design's revisions, never merged. The entry is the first with a `.eds` of its stem, or else
//     the first. Each `.eds` of a netlist's stem is that netlist's schematic companion, and every
//     other netlist is a revision. A netlist's companions are one drawing of its own stem, the
//     `.eds` or else the `.kicad_sch`, and the `.kicad_pcb`. A design reads one schematic, so a
//     `.kicad_sch` beside the `.eds` is unread. Netlists with different first words are separate designs.
//     Inferring this is safe here because the visitor sees the proposal and edits it first. On a
//     server it is not safe (agni 528).
//   - A `.eds` with no netlist of its stem is a design of its own, with a note, since a drawing's
//     counts are not a netlist's.
//   - A file whose format places blocks from other files (an OrCAD `.DSN`, `formats.Format.Blocks`)
//     that no other such file places is a root. It claims every block file it reaches, matched
//     without case as the reader opens them, so a dropped Clay folder is one design, not eleven.
//   - Any other file a reader opens is a design of its own. KiCad libraries belong to the KiCad
//     design beside or above them.
//   - A `.kicad_pcb` nothing claimed is a design of its own when no other design sits in its folder.
//     Beside another design it is unread.
//   - Everything left is unread, with the reason.
func ProposeFromFiles(mount string, files []string, read func(string) ([]byte, error)) *webapi.ProposeDesignsResponse {
	p := &proposer{mount: mount, have: map[string]bool{}, claimed: map[string]bool{}, read: read}
	for _, f := range files {
		p.have[f] = true
	}
	sorted := append([]string(nil), files...)
	sort.Strings(sorted)
	p.files = sorted

	p.declared()
	p.projects()
	p.kicadDirs = map[string]*webapi.ProposedDesign{}
	p.edif()
	p.kicad()
	p.odbJobs()
	p.blockDesigns()
	p.loose()
	p.strayBoards()
	p.libraries()
	p.leftovers()

	sort.SliceStable(p.resp.Designs, func(i, j int) bool {
		return p.resp.Designs[i].GetFolder() < p.resp.Designs[j].GetFolder()
	})
	p.noteSharedFolders()
	return &p.resp
}

type proposer struct {
	mount   string
	files   []string
	have    map[string]bool
	claimed map[string]bool
	read    func(string) ([]byte, error)
	resp    webapi.ProposeDesignsResponse
	// kicadDirs are the folders holding a KiCad design, for its libraries to attach to.
	kicadDirs map[string]*webapi.ProposedDesign
	// projectDirs are the folders holding a project descriptor, which a proposal under one extends.
	projectDirs []string
}

func (p *proposer) claim(f string) { p.claimed[f] = true }
func (p *proposer) free(f string) bool {
	return p.have[f] && !p.claimed[f]
}

func (p *proposer) uri(f string) string {
	u, err := mounts.NewURI(p.mount, f)
	if err != nil {
		return f
	}
	return u.String()
}

func under(dir, f string) bool { return dir == "" || strings.HasPrefix(f, dir+"/") }
func dirOf(f string) string    { return parentPath(f) }
func stemOf(f string) string   { return strings.TrimSuffix(path.Base(f), path.Ext(f)) }
func sibling(f, ext string) string {
	return joinPath(dirOf(f), stemOf(f)+ext)
}
func ext(f string) string { return strings.ToLower(path.Ext(f)) }

func (p *proposer) declared() {
	var dirs []string
	for _, f := range p.files {
		if path.Base(f) == DesignDescriptorName {
			dirs = append(dirs, dirOf(f))
		}
	}
	for _, d := range dirs {
		var owned []string
		for _, f := range p.files {
			if under(d, f) && p.free(f) {
				owned = append(owned, f)
				p.claim(f)
			}
		}
		text, _ := p.read(joinPath(d, DesignDescriptorName))
		p.resp.Designs = append(p.resp.Designs, &webapi.ProposedDesign{
			Folder:     d,
			Design:     &webapi.Design{Name: path.Base(d), Uri: p.uri(d)},
			DesignYaml: string(text),
			Files:      owned,
			Declared:   true,
			Note:       "declared by its design.yaml",
		})
	}
}

// projectSources is the part of a project descriptor that propose reads, which is the files the
// descriptor names. Those are support files rather than designs or unread ones. internal/projects
// owns the descriptor's schema and checks it strictly. This reads it loosely, since a proposal only
// sorts files.
type projectSources struct {
	Profiles []string `yaml:"profiles"`
	// Datasheets names folders as file://./params, and services by URL, which name no file here.
	Datasheets []string `yaml:"datasheets"`
	Symbols    []string `yaml:"symbols"`
	Lib        []string `yaml:"lib"`
	Queries    []string `yaml:"queries"`
	Rules      []string `yaml:"rules"`
}

func (p *proposer) projects() {
	for _, f := range p.files {
		if path.Base(f) != ProjectDescriptorName || !p.free(f) {
			continue
		}
		d := dirOf(f)
		p.support(f)
		p.projectDirs = append(p.projectDirs, d)
		text, err := p.read(f)
		if err != nil {
			continue
		}
		var src projectSources
		if yaml.Unmarshal(text, &src) != nil {
			continue
		}
		var folders []string
		for _, ref := range src.Datasheets {
			if dir, ok := strings.CutPrefix(strings.TrimSpace(ref), "file://"); ok {
				folders = append(folders, dir)
			}
		}
		for _, list := range [][]string{src.Profiles, folders, src.Symbols, src.Lib, src.Queries, src.Rules} {
			for _, ref := range list {
				named := path.Clean(joinPath(d, ref))
				for _, g := range p.files {
					if (g == named || under(named, g)) && p.free(g) {
						p.support(g)
					}
				}
			}
		}
	}
}

// extendsFor returns the `extends` value that a proposal in folder writes. The value names the
// nearest project descriptor at or above folder, relative to folder, or is "" when no project
// encloses it. A design is never found under its project by where it sits, so a proposal names it.
func (p *proposer) extendsFor(folder string) string {
	best := ""
	found := false
	for _, d := range p.projectDirs {
		if (d == "" || folder == d || strings.HasPrefix(folder, d+"/")) && (!found || len(d) > len(best)) {
			best, found = d, true
		}
	}
	if !found {
		return ""
	}
	rest := strings.TrimPrefix(strings.TrimPrefix(folder, best), "/")
	up := ""
	if rest != "" {
		up = strings.Repeat("../", strings.Count(rest, "/")+1)
	}
	return up + ProjectDescriptorName
}

func (p *proposer) support(f string) {
	p.claim(f)
	p.resp.Support = append(p.resp.Support, f)
}

// sheetRef finds the child sheets a KiCad schematic names.
var sheetRef = regexp.MustCompile(`\(property\s+"Sheetfile"\s+"([^"]+)"`)

// sheetClosure is root and every sheet it reaches through child-sheet references, among the files
// present.
func (p *proposer) sheetClosure(root string) []string {
	seen := map[string]bool{root: true}
	out := []string{root}
	for i := 0; i < len(out); i++ {
		b, err := p.read(out[i])
		if err != nil {
			continue
		}
		for _, m := range sheetRef.FindAllSubmatch(b, -1) {
			child := path.Clean(joinPath(dirOf(out[i]), strings.ReplaceAll(string(m[1]), "\\", "/")))
			if p.have[child] && !seen[child] {
				seen[child] = true
				out = append(out, child)
			}
		}
	}
	return out
}

func (p *proposer) kicad() {
	for _, f := range p.files {
		if ext(f) == ".kicad_pro" && p.free(f) {
			// A project with no sheet of its stem reads from its board (agni issue 2206). One with
			// neither is left for leftovers to name.
			entry := sibling(f, ".kicad_sch")
			if !p.free(entry) {
				entry = sibling(f, ".kicad_pcb")
			}
			if p.free(entry) {
				p.kicadDesign(entry, []string{f})
			}
		}
	}
	// A root among the sheets left is a sheet that no other free sheet names as a child.
	children := map[string]bool{}
	var sheets []string
	for _, f := range p.files {
		if ext(f) == ".kicad_sch" && p.free(f) {
			sheets = append(sheets, f)
		}
	}
	for _, s := range sheets {
		for _, c := range p.sheetClosure(s)[1:] {
			children[c] = true
		}
	}
	for _, s := range sheets {
		if !children[s] && p.free(s) {
			p.kicadDesign(s, nil)
		}
	}
}

func (p *proposer) kicadDesign(entry string, extra []string) {
	files := append([]string(nil), extra...)
	var companions []string
	if ext(entry) == ".kicad_sch" {
		for _, s := range p.sheetClosure(entry) {
			if p.free(s) {
				files = append(files, s)
			}
		}
		if pcb := sibling(entry, ".kicad_pcb"); p.free(pcb) {
			companions = append(companions, pcb)
			files = append(files, pcb)
		}
	} else {
		files = append(files, entry)
	}
	for _, f := range files {
		p.claim(f)
	}
	d := p.add(entry, companions, files, "")
	if _, ok := p.kicadDirs[dirOf(entry)]; !ok {
		p.kicadDirs[dirOf(entry)] = d
	}
}

func (p *proposer) edif() {
	// Netlists group by folder and by the first word of their name, so gateway.edn and
	// gateway-rev-b.edn are versions of one board while basic.edn and bus.edn beside them are not. A
	// version is a design of its own in its own folder (agni 1692), so the group proposes its entry
	// and names the other versions to move out.
	groups := map[string][]string{}
	var keys []string
	for _, f := range p.files {
		if (ext(f) == ".edn" || ext(f) == ".edf" || ext(f) == ".edif") && p.free(f) {
			k := dirOf(f) + "\x00" + firstWord(stemOf(f))
			if _, ok := groups[k]; !ok {
				keys = append(keys, k)
			}
			groups[k] = append(groups[k], f)
		}
	}
	for _, k := range keys {
		nets := groups[k]
		// A netlist's companions are the views of the same name beside it. They are a schematic
		// export, a KiCad schematic (with its child sheets, read through it) and a KiCad board.
		// A design reads one schematic, so the .eds wins over a .kicad_sch of the same stem, and
		// secondDrawing names the one left over.
		companionOf := func(n string) []string {
			var out []string
			drawn := false
			for _, e := range []string{".eds", ".kicad_sch", ".kicad_pcb"} {
				c := sibling(n, e)
				if !p.free(c) || (e != ".kicad_pcb" && drawn) {
					continue
				}
				drawn = drawn || e != ".kicad_pcb"
				out = append(out, c)
			}
			return out
		}
		secondDrawing := func(n string) string {
			if eds, sch := sibling(n, ".eds"), sibling(n, ".kicad_sch"); p.free(eds) && p.free(sch) {
				return sch
			}
			return ""
		}
		readsOf := func(n string) []string {
			out := []string{n}
			for _, c := range companionOf(n) {
				if ext(c) == ".kicad_sch" {
					out = append(out, p.sheetClosure(c)...)
				} else {
					out = append(out, c)
				}
			}
			if pro := sibling(n, ".kicad_pro"); p.free(pro) {
				out = append(out, pro)
			}
			return out
		}
		// The entry is the netlist named exactly what the group shares (board.edn among its
		// versions), else the first with a view beside it, else the first.
		entry := nets[0]
		for _, n := range nets {
			if len(companionOf(n)) > 0 {
				entry = n
				break
			}
		}
		for _, n := range nets {
			if strings.ToLower(stemOf(n)) == firstWord(stemOf(n)) {
				entry = n
				break
			}
		}
		files := readsOf(entry)
		var others []string
		for _, n := range nets {
			if n != entry {
				others = append(others, path.Base(n))
				// The other versions are claimed, so they are not proposed as designs beside this one
				// in the same folder. The note names them to move out instead.
				for _, f := range readsOf(n) {
					p.claim(f)
				}
			}
		}
		if second := secondDrawing(entry); second != "" {
			for _, f := range p.sheetClosure(second) {
				if p.free(f) {
					p.claim(f)
					p.resp.Unread = append(p.resp.Unread, &webapi.UnreadFile{Path: f, Reason: fmt.Sprintf("a second schematic of %s, beside %s; a design reads one, so give it a folder of its own", path.Base(entry), path.Base(sibling(entry, ".eds")))})
				}
			}
		}
		companions := companionOf(entry)
		for _, f := range files {
			p.claim(f)
		}
		files = dedupe(files)
		note := ""
		if len(others) > 0 {
			note = fmt.Sprintf("%s look like other versions of %s, so this proposal leaves them out. Give each its own folder with its own design.yaml, naming the same series", strings.Join(others, ", "), path.Base(entry))
		}
		d := p.add(entry, companions, files, note)
		for _, c := range companions {
			if strings.HasPrefix(ext(c), ".kicad") {
				if _, ok := p.kicadDirs[dirOf(entry)]; !ok {
					p.kicadDirs[dirOf(entry)] = d
				}
			}
		}
	}
	for _, f := range p.files {
		if ext(f) == ".eds" && p.free(f) {
			p.claim(f)
			p.add(f, nil, []string{f}, "a schematic export with no netlist beside it: it draws and answers queries, but its counts are per drawn sheet, not a netlist's")
		}
	}
}

// odbJobs makes a design of each ODB++ job. A job is a directory entered by its matrix/matrix file,
// and its design takes every file under the job (agni issue 1250). The design sits beside the job,
// named for it.
func (p *proposer) odbJobs() {
	for _, f := range p.files {
		if !p.free(f) || formats.DesignRoot(f) == "" {
			continue
		}
		job := formats.DesignRoot(f)
		if job == "." {
			job = ""
		}
		var files []string
		for _, g := range p.files {
			if p.free(g) && under(job, g) {
				p.claim(g)
				files = append(files, g)
			}
		}
		name := "odb-job"
		if job != "" {
			name = designID(path.Base(job))
		}
		p.addIn(dirOf(job), name, f, nil, files, "")
	}
}

// blockClosure is root and every file it reaches through its format's block references, among the
// free files present. A reference matches a present file without regard to case, as the reader's
// opener matches it, since Capture records the path as the machine that saved it spelled it.
func (p *proposer) blockClosure(root string, byLower map[string]string) []string {
	seen := map[string]bool{root: true}
	out := []string{root}
	for i := 0; i < len(out); i++ {
		f := formats.ByExt(out[i])
		if f == nil || f.Blocks == nil {
			continue
		}
		b, err := p.read(out[i])
		if err != nil {
			continue
		}
		refs, err := f.Blocks(b)
		if err != nil {
			continue
		}
		for _, ref := range refs {
			rel := strings.ReplaceAll(ref, "\\", "/")
			if strings.HasPrefix(rel, "/") || (len(rel) > 1 && rel[1] == ':') {
				continue // an absolute path, which the reader does not follow either
			}
			child, ok := byLower[strings.ToLower(path.Clean(joinPath(dirOf(out[i]), rel)))]
			if ok && p.free(child) && !seen[child] {
				seen[child] = true
				out = append(out, child)
			}
		}
	}
	return out
}

// blockDesigns makes one design of each root among the files whose format places blocks from other
// files, claiming the block files it reaches. A root is such a file that no other places.
func (p *proposer) blockDesigns() {
	byLower := map[string]string{}
	var candidates []string
	for _, f := range p.files {
		byLower[strings.ToLower(f)] = f
		if fm := formats.ByExt(f); fm != nil && fm.Blocks != nil && p.free(f) {
			candidates = append(candidates, f)
		}
	}
	closures := map[string][]string{}
	placed := map[string]bool{}
	for _, f := range candidates {
		closures[f] = p.blockClosure(f, byLower)
		for _, c := range closures[f][1:] {
			placed[c] = true
		}
	}
	for _, f := range candidates {
		if placed[f] || !p.free(f) {
			continue
		}
		var files []string
		for _, c := range closures[f] {
			if p.free(c) {
				p.claim(c)
				files = append(files, c)
			}
		}
		p.add(f, nil, files, "")
	}
}

// loose makes a design of each remaining file a reader opens. A board is the exception, since it
// needs a schematic or netlist to belong to. An archive is a design only when it holds an ODB++
// job, since .zip and .tgz are registered for that alone and most archives are something else.
func (p *proposer) loose() {
	for _, f := range p.files {
		if !p.free(f) || ext(f) == ".kicad_pcb" || ext(f) == ".kicad_pro" || formats.ByExt(f) == nil {
			continue
		}
		if formats.IsArchive(f) && !p.archiveJob(f) {
			continue
		}
		p.claim(f)
		p.add(f, nil, []string{f}, "")
	}
}

// strayBoards makes a design of each board no schematic or netlist claimed, when no other design
// sits in its folder, so a board dropped on its own reads (agni issue 2205). A board beside another
// design is more likely an old copy, and stays unread so that design still uploads alone.
func (p *proposer) strayBoards() {
	taken := map[string]bool{}
	for _, d := range p.resp.Designs {
		taken[d.GetFolder()] = true
	}
	for _, f := range p.files {
		if ext(f) == ".kicad_pcb" && p.free(f) && !taken[dirOf(f)] {
			p.kicadDesign(f, nil)
		}
	}
}

func dedupe(fs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, f := range fs {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

// firstWord is a file stem up to its first separator, lowercased. In practice two revisions of one
// board share it (board.edn, board-rev-b.edn, board_v2.edn).
func firstWord(stem string) string {
	stem = strings.ToLower(stem)
	if i := strings.IndexAny(stem, "-_. "); i > 0 {
		return stem[:i]
	}
	return stem
}

// kicadLibrary is a file a KiCad design reads without being a design file.
func kicadLibrary(f string) bool {
	switch ext(f) {
	case ".kicad_sym", ".kicad_mod", ".kicad_prl", ".kicad_dru":
		return true
	}
	b := path.Base(f)
	return b == "sym-lib-table" || b == "fp-lib-table"
}

// libraries attaches each KiCad library to the KiCad design beside or above it. A folder of symbol
// libraries is named under the proposal's `symbols:`, since a design reads only the sources its
// descriptor names (agni issue 1136), and a schematic referencing external symbols would otherwise
// draw without them.
func (p *proposer) libraries() {
	symbolDirs := map[*webapi.ProposedDesign][]string{}
	for _, f := range p.files {
		if !p.free(f) || !kicadLibrary(f) {
			continue
		}
		for d := dirOf(f); ; d = parentPath(d) {
			if pd, ok := p.kicadDirs[d]; ok {
				p.claim(f)
				pd.Files = append(pd.Files, f)
				sort.Strings(pd.Files)
				if ext(f) == ".kicad_sym" && dirOf(f) != pd.GetFolder() && !slices.Contains(symbolDirs[pd], dirOf(f)) {
					symbolDirs[pd] = append(symbolDirs[pd], dirOf(f))
				}
				break
			}
			if d == "" {
				break
			}
		}
	}
	for pd, dirs := range symbolDirs {
		sort.Strings(dirs)
		var b strings.Builder
		b.WriteString("symbols:\n")
		for _, d := range dirs {
			rel := d
			if pd.GetFolder() != "" {
				rel = strings.TrimPrefix(d, pd.GetFolder()+"/")
			}
			fmt.Fprintf(&b, "  - %s\n", yamlScalar(rel))
		}
		pd.DesignYaml += b.String()
	}
}

func (p *proposer) leftovers() {
	for _, f := range p.files {
		if !p.free(f) {
			continue
		}
		reason := "not a design file"
		switch {
		case ext(f) == ".kicad_pcb":
			reason = fmt.Sprintf("a board with no schematic or netlist named %s beside it", stemOf(f))
		case ext(f) == ".kicad_pro":
			reason = fmt.Sprintf("a KiCad project with no schematic or board named %s beside it", stemOf(f))
		case kicadLibrary(f):
			reason = "a KiCad library with no KiCad design beside or above it"
		case ext(f) == ".zip":
			reason = "not a readable zip archive"
		}
		p.resp.Unread = append(p.resp.Unread, &webapi.UnreadFile{Path: f, Reason: reason})
	}
}

// add records one proposal and its descriptor.
func (p *proposer) add(entry string, companions []string, files []string, note string) *webapi.ProposedDesign {
	return p.addIn(dirOf(entry), designID(stemOf(entry)), entry, companions, files, note)
}

// addIn is add for a design whose folder and name differ from the entry's own, as an ODB++ job's do.
func (p *proposer) addIn(folder, name, entry string, companions []string, files []string, note string) *webapi.ProposedDesign {
	d := &webapi.Design{Name: name, Uri: p.uri(folder), EntryUri: p.uri(entry)}
	for _, c := range companions {
		d.CompanionUris = append(d.CompanionUris, p.uri(c))
	}
	sort.Strings(files)
	pd := &webapi.ProposedDesign{Folder: folder, Design: d, Files: files, Note: note, DesignYaml: p.descriptor(folder, name, entry, companions)}
	p.resp.Designs = append(p.resp.Designs, pd)
	return pd
}

// descriptor writes the design.yaml that declares a proposal, paths relative to its folder.
func (p *proposer) descriptor(dir, name, entry string, companions []string) string {
	rel := func(f string) string {
		if dir == "" {
			return f
		}
		return strings.TrimPrefix(f, dir+"/")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "name: %s\n", yamlScalar(name))
	if parent := p.extendsFor(dir); parent != "" {
		fmt.Fprintf(&b, "extends: %s\n", yamlScalar(parent))
	}
	fmt.Fprintf(&b, "entry: %s\n", yamlScalar(rel(entry)))
	if len(companions) > 0 {
		b.WriteString("companions:\n")
		for _, c := range companions {
			fmt.Fprintf(&b, "  - %s\n", yamlScalar(rel(c)))
		}
	}
	return b.String()
}

// designID turns a file stem into a name a descriptor accepts: lowercase letters, digits, '-', '_'
// and '.', starting with a letter or digit (internal/projects checks the same).
func designID(stem string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(stem) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	id := strings.Trim(b.String(), "-_.")
	for strings.Contains(id, "--") {
		id = strings.ReplaceAll(id, "--", "-")
	}
	if id == "" {
		return "design"
	}
	return id
}

// yamlScalar quotes a value YAML would otherwise read as something other than the string it is.
func yamlScalar(s string) string {
	if s == "" || strings.ContainsAny(s, ":#{}[],&*!|>'\"%@`") || strings.TrimSpace(s) != s {
		return fmt.Sprintf("%q", s)
	}
	return s
}

// noteSharedFolders marks every proposal past the first in a folder, since a folder holds one
// design.yaml and so can declare only one of them.
func (p *proposer) noteSharedFolders() {
	first := map[string]bool{}
	for _, d := range p.resp.Designs {
		if d.GetDeclared() {
			first[d.GetFolder()] = true
			continue
		}
		if first[d.GetFolder()] {
			msg := "another design shares this folder, and a folder declares one; open this one by its file, or move it to a folder of its own"
			if d.Note != "" {
				d.Note += ". " + strings.ToUpper(msg[:1]) + msg[1:]
			} else {
				d.Note = msg
			}
			continue
		}
		first[d.GetFolder()] = true
	}
}

// archiveJob reports whether an archive among the files holds an ODB++ job.
func (p *proposer) archiveJob(f string) bool {
	if p.read == nil {
		return false
	}
	b, err := p.read(f)
	return err == nil && formats.IsODBArchive(b)
}
