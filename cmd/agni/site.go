package main

import (
	"bytes"
	"context"
	"fmt"
	"github.com/panyam/agni/readers/formats"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/agni/service"
	goal "github.com/panyam/goapplib"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/proto"
)

// siteCmd writes the public demo as plain files for a static host (agni issue 856). It writes a
// landing page listing seeded example boards, the viewer shell at each seeded design's address and
// at the drop page, the built viewer and wasm engine, and each seed's files with a listing of them.
// Nothing in it needs an agni server. Every page runs the engine in the visitor's browser.
func siteCmd() *cobra.Command {
	var base, webDir, socialImage string
	var seeds []string
	c := &cobra.Command{
		Use:   "site <outdir>",
		Short: "Write the browser-only demo as static files for a static host",
		Long: "Write the public demo as plain files: a landing page listing the seeded boards, the viewer " +
			"at each seeded design and at the drop page, the built viewer and wasm engine (run `make ui " +
			"wasm` first), and each seed's files with a listing of them. Every page runs the engine in the " +
			"visitor's browser, so no agni server is involved and any static host can serve the output " +
			"under --base. `make demo-site` builds the assets and runs it over the shipped seeds.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(seeds) == 0 {
				return fmt.Errorf("name at least one --seed name=folder")
			}
			return writeSite(args[0], webDir, base, socialImage, seeds, cmd.ErrOrStderr())
		},
	}
	c.Flags().StringVar(&base, "base", "/", "the path the site is served under, such as /agni/demo/; every asset and link goes through it")
	c.Flags().StringVar(&webDir, "web-dir", defaultWebDir, "the viewer's own assets (templates/ and the built static/)")
	c.Flags().StringVar(&socialImage, "social-image", "", "an absolute image URL for the landing page's link card (og:image), since a card needs the host the site is served from")
	c.Flags().StringArrayVar(&seeds, "seed", nil, "an example board, as name=folder (repeatable); the folder becomes mount <name>, and the landing page shows the first line of its LICENSE file beside it")
	return c
}

// siteSeed is one example board as the landing page lists it.
type siteSeed struct {
	Title, Href, Format, Size, Licence, Note string
}

// SitePage is the static demo's landing page. goapplib maps it to SitePage.html by name.
type SitePage struct {
	Title       string
	Description string
	SocialImage string
	Base        string
	Seeds       []siteSeed
	// Branding is agni's own, since the static demo is agni's site. BasePage reads it.
	Branding
}

// Load fills the page from the site being written.
func (p *SitePage) Load(r *http.Request, w http.ResponseWriter, app *goal.App[*serveApp]) (error, bool) {
	p.Title = "Agni: open a design in your browser"
	p.Description = "Check a KiCad or EDIF design for mistakes in your browser, with every finding located on the schematic. Nothing is installed and the design is never uploaded."
	p.SocialImage = app.Context.socialImage
	p.Base = app.Context.basePath()
	p.Seeds = app.Context.siteSeeds
	p.Branding = app.Context.branding()
	return nil, false
}

func writeSite(out, webDir, base, socialImage string, seeds []string, notes interface{ Write([]byte) (int, error) }) error {
	if _, err := os.Stat(filepath.Join(webDir, "templates", "ViewerPage.html")); err != nil {
		return fmt.Errorf("--web-dir %q has no templates/ViewerPage.html", webDir)
	}
	for _, need := range []string{"app.js", "load.js", "agni.wasm", "wasm_exec.js", "agni-worker.js"} {
		if _, err := os.Stat(filepath.Join(webDir, "static", need)); err != nil {
			return fmt.Errorf("--web-dir %q has no static/%s; run `make ui wasm` first", webDir, need)
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil { // #nosec G301 -- a static site a web server serves to anyone
		return err
	}
	if err := copyTree(filepath.Join(webDir, "static"), filepath.Join(out, "static")); err != nil {
		return err
	}

	sa := &serveApp{engine: engineWasm, base: base, static: true, socialImage: socialImage}
	var pages []string // design addresses, relative to the base
	mounts := &webapi.ListMountsResponse{}
	for _, spec := range seeds {
		name, dir, ok := strings.Cut(spec, "=")
		if !ok || name == "" || dir == "" || strings.ContainsAny(name, "/ ") {
			return fmt.Errorf("--seed %q must be name=folder, the name one path element", spec)
		}
		// A seed folder that declares a design at its own root goes one folder down in its mount, since a
		// design is addressed by its path within the mount and the mount root has none (agni 857).
		under := ""
		if _, err := os.Stat(filepath.Join(dir, "design.yaml")); err == nil {
			under = filepath.Base(filepath.Clean(dir))
		}
		root := filepath.Join(out, "raw", name)
		listing, err := copySeed(dir, filepath.Join(root, under), name, under)
		if err != nil {
			return fmt.Errorf("--seed %s: %w", name, err)
		}
		designs, err := seedDesigns(root, name)
		if err != nil {
			return fmt.Errorf("--seed %s: %w", name, err)
		}
		if err := markBoards(listing, root, name, designs); err != nil {
			return fmt.Errorf("--seed %s: %w", name, err)
		}
		b, err := protoJSON(listing)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(out, "files"), 0o755); err != nil { // #nosec G301 -- a static site a web server serves to anyone
			return err
		}
		if err := os.WriteFile(filepath.Join(out, "files", name+".json"), []byte(b), 0o644); err != nil { // #nosec G306 -- a static site a web server serves to anyone
			return err
		}
		if err := writeSiteSpecs(context.Background(), out, root, name); err != nil {
			return fmt.Errorf("--seed %s: %w", name, err)
		}
		mount, tree, err := siteDir(root, name)
		if err != nil {
			return fmt.Errorf("--seed %s: %w", name, err)
		}
		mounts.Mounts = append(mounts.Mounts, mount)
		if err := writeProto(filepath.Join(out, "dirs", name+".json"), tree); err != nil {
			return err
		}
		for _, d := range designs {
			pages = append(pages, d.addr)
			// A seed is opened through its Load page, which reads it before the viewer opens it (agni
			// issue 1072).
			sa.siteSeeds = append(sa.siteSeeds, siteSeed{
				Title: d.title, Href: loadAddr(d.addr) + "/", Format: d.format,
				Size: humanBytes(listing.GetTotalSize()), Licence: licenceOf(dir), Note: d.note,
			})
		}
	}
	if err := writeProto(filepath.Join(out, "mounts.json"), mounts); err != nil {
		return err
	}
	// The browser mount has one viewer page and one Load page, and a dropped design names its path
	// in their query, since a static host serves only the pages written here.
	pages = append(pages, "mounts/"+wasmengine.BrowserMount+"/view")

	app := newPageApp(webDir, sa)
	viewer, err := renderPage(pageHandler[*ViewerPage](app))
	if err != nil {
		return err
	}
	load, err := renderPage(pageHandler[*LoadPage](app))
	if err != nil {
		return err
	}
	write := func(addr string, page []byte) error {
		dst := filepath.Join(out, filepath.FromSlash(addr), "index.html")
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil { // #nosec G301 -- a static site a web server serves to anyone
			return err
		}
		return os.WriteFile(dst, page, 0o644) // #nosec G306 -- a static site a web server serves to anyone
	}
	for _, p := range pages {
		if err := write(p, viewer); err != nil {
			return err
		}
		if err := write(loadAddr(p), load); err != nil {
			return err
		}
	}
	landing, err := renderPage(goal.Register[*SitePage](app, nil, "/"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "index.html"), landing, 0o644); err != nil { // #nosec G306 -- a static site a web server serves to anyone
		return err
	}
	fmt.Fprintf(notes, "wrote %s: %d example design(s) and the drop page, under %s\n", out, len(sa.siteSeeds), sa.basePath())
	return nil
}

// loadAddr is the Load page's address beside a viewer address.
func loadAddr(viewAddr string) string {
	return strings.TrimSuffix(viewAddr, "/view") + "/load"
}

// renderPage renders a page handler's output as the static file a host will serve.
func renderPage(h http.Handler) ([]byte, error) {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		return nil, fmt.Errorf("rendering a page: %d %s", rec.Code, rec.Body.String())
	}
	return bytes.Clone(rec.Body.Bytes()), nil
}

// copySeed copies a seed folder's files, skipping dotfiles. It returns their listing in the shape
// that ListDesignFiles answers, and the page reads that listing on a static host. under is dst's
// folder within the mount, "" for its root. It prefixes every listed path.
func copySeed(src, dst, mount, under string) (*webapi.ListDesignFilesResponse, error) {
	resp := &webapi.ListDesignFilesResponse{Mount: mount}
	fsys := os.DirFS(src)
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasPrefix(d.Name(), ".") && p != "." {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { // #nosec G301 -- a static site a web server serves to anyone
			return err
		}
		if err := os.WriteFile(target, b, 0o644); err != nil { // #nosec G306 -- a static site a web server serves to anyone
			return err
		}
		resp.Files = append(resp.Files, &webapi.DesignFile{Path: path.Join(under, p), Size: int64(len(b)), Sha256: fshost.ContentHash(fsys, p)})
		resp.TotalSize += int64(len(b))
		return nil
	})
	sort.Slice(resp.Files, func(i, j int) bool { return resp.Files[i].GetPath() < resp.Files[j].GetPath() })
	return resp, err
}

// siteDir holds a seed's mount as ListMounts names it. It also holds every entry under that mount as
// ListDir answers for each folder. They form one listing, where each folder's entries follow their
// parent's. A static host has no server to list a mount, and the page's engine holds only the files
// it was given. So the page answers its file trees from these (agni issue 978). The browser engine
// gives the same answers over the same files, and they name the mount as its root rather than a
// host path.
func siteDir(root, mount string) (*webapi.Mount, *webapi.ListDirResponse, error) {
	host := fshost.New(fshost.Mount{Name: mount, FS: os.DirFS(root)})
	svc := service.NewWorkspaceService(host.Workspace())
	ctx := context.Background()
	ms, err := svc.ListMounts(ctx, &webapi.ListMountsRequest{})
	if err != nil {
		return nil, nil, err
	}
	if len(ms.GetMounts()) != 1 {
		return nil, nil, fmt.Errorf("listing mount %s answered %d mounts", mount, len(ms.GetMounts()))
	}
	m := ms.GetMounts()[0]
	out := &webapi.ListDirResponse{}
	var walk func(uri string) error
	walk = func(uri string) error {
		resp, err := svc.ListDir(ctx, &webapi.ListDirRequest{Uri: uri})
		if err != nil {
			return err
		}
		out.Entries = append(out.Entries, resp.GetEntries()...)
		for _, e := range resp.GetEntries() {
			if e.GetIsDir() {
				if err := walk(e.GetUri()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return m, out, walk(m.GetUri())
}

// writeProto writes a message as the protojson a page reads, making its folder.
func writeProto(dst string, m proto.Message) error {
	b, err := protoJSON(m)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil { // #nosec G301 -- a static site a web server serves to anyone
		return err
	}
	return os.WriteFile(dst, []byte(b), 0o644) // #nosec G306 -- a static site a web server serves to anyone
}

type seededDesign struct{ uri, addr, title, format, note string }

// markBoards flags each seeded design's board file in the mount's listing, as ListDesignFiles would.
// Nobody can ask a static host ListDesignFiles. With these flags the page holds a board back from its
// serve worker on a static host, as it does on a server (agni issue 992).
func markBoards(listing *webapi.ListDesignFilesResponse, root, mount string, designs []seededDesign) error {
	m := fshost.Mount{Name: mount, FS: os.DirFS(root)}
	host := fshost.New(m)
	resolver := &service.ProjectResolver{Store: projects.NewFSStore(projects.Tree{Mount: m.Name, FS: m.FS}), Config: &fshost.ConfigResolver{Mounts: []fshost.Mount{m}}}
	svc := service.NewWorkspaceService(host.Workspace()).WithDesignFiles(resolver, host.Workspace())
	boards := map[string]bool{}
	for _, d := range designs {
		resp, err := svc.ListDesignFiles(context.Background(), &webapi.ListDesignFilesRequest{Uri: d.uri})
		if err != nil {
			return err
		}
		if resp.GetOverCap() {
			// A static site has no server engine to send it to (agni issue 1998).
			return fmt.Errorf("%s: its files are over the %d MB a page may fetch, so a static site cannot serve it", d.uri, resp.GetMaxBytes()>>20)
		}
		for _, f := range resp.GetFiles() {
			if f.GetBoard() {
				boards[f.GetPath()] = true
			}
		}
	}
	for _, f := range listing.GetFiles() {
		f.Board = boards[f.GetPath()]
	}
	return nil
}

// seedDesigns are the designs a seed folder makes, as ProposeDesigns groups them, each with the
// address its viewer page is written at.
func seedDesigns(dir, mount string) ([]seededDesign, error) {
	host := fshost.New(fshost.Mount{Name: mount, FS: os.DirFS(dir)})
	svc := service.NewWorkspaceService(host.Workspace()).WithDesignFiles(nil, host.Workspace())
	resp, err := svc.ProposeDesigns(context.Background(), &webapi.ProposeDesignsRequest{Uri: "mount://" + mount})
	if err != nil {
		return nil, err
	}
	var out []seededDesign
	// One example per folder, the design that folder's design.yaml would declare. A KiCad project
	// folder often holds sheets that nothing references. Each would propose as a design of its own,
	// and they would crowd the list with fragments of the board. An archive is the exception. The
	// proposer keeps only an archive holding an ODB++ job, which is a whole design in one file, so a
	// folder of jobs lists every one, as `agni serve` does (agni issue 1342).
	listed := map[string]bool{}
	for _, pd := range resp.GetDesigns() {
		target := pd.GetDesign().GetEntryUri()
		if target == "" {
			target = pd.GetDesign().GetUri()
		}
		if listed[pd.GetFolder()] && !formats.IsArchive(target) {
			continue
		}
		listed[pd.GetFolder()] = true
		rel := strings.TrimPrefix(target, "mount://"+mount)
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			continue
		}
		// The title a person gave the design, else the entry file's own name, rather than the id.
		title := yamlField(pd.GetDesignYaml(), "title")
		entry := yamlField(pd.GetDesignYaml(), "entry")
		if entry == "" {
			entry = path.Base(rel)
		}
		if title == "" {
			title = strings.TrimSuffix(path.Base(entry), path.Ext(entry))
		}
		format := service.FormatForExt(entry)
		if format == "" {
			format = "design folder"
		}
		out = append(out, seededDesign{
			uri:    "mount://" + mount + "/" + rel,
			addr:   path.Join("mounts", mount, rel, "view"),
			title:  fmt.Sprintf("%s (%s)", title, mount),
			format: format,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s makes no design", dir)
	}
	return out, nil
}

// yamlField reads a top-level scalar out of a descriptor's text, enough for a title or an entry
// without binding the whole document.
func yamlField(text, key string) string {
	for _, line := range strings.Split(text, "\n") {
		if v, ok := strings.CutPrefix(line, key+":"); ok {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

// licenceOf returns the first line of a seed's LICENSE file. That line names the licence of the
// seed's files.
func licenceOf(dir string) string {
	for _, n := range []string{"LICENSE", "LICENSE.txt", "LICENSE.md", "LICENCE"} {
		b, err := os.ReadFile(filepath.Join(dir, n)) // #nosec G304 -- reads the built viewer bundle the site is assembled from
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			if t := strings.TrimSpace(line); t != "" {
				return t
			}
		}
	}
	return ""
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", (n+1023)/1024)
	}
	return fmt.Sprintf("%d bytes", n)
}

// copyTree copies a folder's files into dst.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755) // #nosec G301 -- a static site a web server serves to anyone
		}
		return copyFile(p, target)
	})
}

// writeSiteSpecs writes, for each datasheet folder a project in the seed names, the snapshot its
// service lists, at the path the server answers it on (agni issue 2542). A static site has no server
// to ask, so the browser engine reads these instead. root is the seed's copy under raw/, so each
// snapshot lists exactly the files the page can fetch. A project naming a service URL is left as it
// is, and the page leaves that service out and says so.
func writeSiteSpecs(ctx context.Context, out, root, mount string) error {
	fsys := os.DirFS(root)
	return fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Base(p) != projects.ProjectDescriptor {
			return err
		}
		f, err := fsys.Open(p)
		if err != nil {
			return err
		}
		_, _, src, err := projects.ParseProject(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		for _, ref := range src.Datasheets {
			rel, ok := projects.DatasheetFolder(ref)
			if !ok {
				continue
			}
			folder := path.Join(path.Dir(p), rel)
			if folder == ".." || strings.HasPrefix(folder, "../") {
				return fmt.Errorf("%s names datasheets %s, outside the seed", p, ref)
			}
			abs := filepath.Join(root, filepath.FromSlash(folder))
			if !holdsSpecs(abs) {
				continue
			}
			snap, err := datasheetPool().Snapshot(ctx, fileurl.FromPath(abs))
			if err != nil {
				return fmt.Errorf("%s datasheets %s: %w", p, ref, err)
			}
			u, err := mounts.NewURI(mount, folder)
			if err != nil {
				return err
			}
			if err := writeProto(filepath.Join(out, filepath.FromSlash(specsPath(u))), snap); err != nil {
				return err
			}
		}
		return nil
	})
}
