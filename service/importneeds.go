package service

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// DefaultImportMaxFiles and DefaultImportMaxBytes cap one ImportDesignFiles when the server sets no
// caps of its own (agni issue 2204). A folder past either is refused before any contents go up, so
// a pick that holds build output or a node_modules fails at once.
const (
	DefaultImportMaxFiles       = 500
	DefaultImportMaxBytes int64 = 1 << 30
)

// WithImportLimits caps how many files, and how many bytes by the sizes they list, one
// ImportDesignFiles takes (agni issue 2204), and returns s. Zero lifts that cap. NewDesignService
// starts with DefaultImportMaxFiles and DefaultImportMaxBytes.
func (s *DesignService) WithImportLimits(maxFiles int, maxBytes int64) *DesignService {
	s.importMaxFiles, s.importMaxBytes = maxFiles, maxBytes
	return s
}

// checkImportSize refuses a folder past the server's caps, naming the flag that raises each.
func (s *DesignService) checkImportSize(files []*webapi.SnapshotFile) error {
	if s.importMaxFiles > 0 && len(files) > s.importMaxFiles {
		return fmt.Errorf("%w: the folder holds %d files, and this server takes at most %d in one upload; leave out build output and the like, or start the server with a higher --import-max-files", ErrInvalidArgument, len(files), s.importMaxFiles)
	}
	var total int64
	for _, f := range files {
		total += f.GetSize()
	}
	if s.importMaxBytes > 0 && total > s.importMaxBytes {
		return fmt.Errorf("%w: the folder holds %s, and this server takes at most %s in one upload; leave out build output and the like, or start the server with a higher --import-max-bytes", ErrInvalidArgument, byteWords(total), byteWords(s.importMaxBytes))
	}
	return nil
}

// byteWords says a size in the largest whole unit that fits, as "1.5 GB" or "320 KB".
func byteWords(n int64) string {
	for _, u := range []struct {
		word string
		size int64
	}{{"GB", 1 << 30}, {"MB", 1 << 20}, {"KB", 1 << 10}} {
		if n >= u.size {
			return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/float64(u.size)), ".0") + " " + u.word
		}
	}
	return fmt.Sprintf("%d bytes", n)
}

// errNotHeld is a read of a file whose contents the server does not hold yet.
var errNotHeld = errors.New("contents not held")

// importNeeds splits a folder's paths into the files an ImportDesignFiles reads or keeps, and the
// unread rest (agni issue 2204). It makes the reads PlanArtifacts and the tiers of a design.yaml make,
// through read, and counts a file as needed when one of them reads it, held or not. Every file any
// proposed design holds is needed too, with the symbol and params folders and the BOM a design.yaml
// names.
//
// A file the held contents don't reach yet comes out unread. A KiCad child sheet is one, until its
// root sheet is held and names it. So a caller asks again with what it holds after each upload, and
// the split settles once every needed file is held. The plan then reads exactly what this read.
func importNeeds(paths []string, read func(string) ([]byte, error)) (needed map[string]bool, unread []string) {
	needed = map[string]bool{}
	rec := func(p string) ([]byte, error) {
		needed[p] = true
		return read(p)
	}
	var kept []string
	for _, f := range paths {
		if b := path.Base(f); b != DesignDescriptorName && b != ProjectDescriptorName {
			kept = append(kept, f)
		}
	}
	decl, _ := readDeclared(paths, rec)
	for _, d := range ProposeFromFiles("", kept, rec).GetDesigns() {
		for _, f := range d.GetFiles() {
			needed[f] = true
		}
	}
	for _, dir := range append(slices.Clone(decl.symbols), decl.params...) {
		for _, f := range paths {
			if strings.HasPrefix(f, dir+"/") {
				needed[f] = true
			}
		}
	}
	if decl.bom != "" && slices.Contains(paths, decl.bom) {
		needed[decl.bom] = true
	}
	for _, f := range paths {
		if !needed[f] {
			unread = append(unread, f)
		}
	}
	slices.Sort(unread)
	return needed, unread
}

// filesKeeper is a DesignStore that can say whether it keeps a design's files, as a DirStore with no
// --uploads does not.
type filesKeeper interface{ KeepsFiles() bool }

// Features names the design features s has on, for ServerInfo's features (agni issue 2202). A page
// reads them to say up front what it cannot do, rather than after a form is filled:
//   - design_store: CreateDesign makes a design.
//   - design_files: a design's files can be written, by upload or by a link.
//   - design_import: ImportDesign copies a commit of a GitHub repo into a design.
func (s *DesignService) Features() []string {
	store := s.catalog.store
	if store == nil {
		return nil
	}
	out := []string{"design_store"}
	keeps := true
	if k, ok := store.(filesKeeper); ok {
		keeps = k.KeepsFiles()
	}
	if keeps {
		out = append(out, "design_files")
	}
	if s.importer != nil && s.proposer != nil {
		out = append(out, "design_import")
	}
	return out
}

// trimArtifact holds one artifact's upload to the files a reader opens, as ImportDesignFiles does
// (agni issue 2212). A folder picked to replace a schematic then keeps its sheets and leaves its
// README and build output behind. A file in a format agni reads always stays, so the store's own
// checks still see a second board or schematic. An artifact the caller says holds symbols or other files keeps
// every file, and so does one no reader opens at all, since nothing then says which files matter.
//
// The split depends on the contents held, as importNeeds says, so a file the artifact needs and the
// server lacks comes back as a BlobsMissingError, with the unread files beside it for the client to
// show. Its caps are checkImportSize's, and the caller checks them across a whole batch.
func (s *DesignService) trimArtifact(ctx context.Context, w *ArtifactWrite) error {
	switch w.Expect {
	case webapi.ArtifactType_ARTIFACT_TYPE_OTHER, webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS:
		return nil
	}
	byPath := map[string]*webapi.SnapshotFile{}
	var paths []string
	for _, f := range w.Files {
		if _, dup := byPath[f.GetPath()]; dup {
			return fmt.Errorf("%w: %q is listed twice", ErrInvalidArgument, f.GetPath())
		}
		byPath[f.GetPath()] = f
		paths = append(paths, f.GetPath())
	}
	needed, unread := importNeeds(paths, func(p string) ([]byte, error) {
		if b, ok := s.blobs(ctx, byPath[p].GetSha256()); ok {
			return b, nil
		}
		return nil, errNotHeld
	})
	if len(needed) == 0 {
		return nil
	}
	// A file in a format agni reads stays though no reader opened it, such as a .kicad_pcb beside an
	// ODB++ job. The store then refuses it by name rather than the trim dropping it unseen (agni issue
	// 2218).
	keep := func(p string) bool { return needed[p] || ArtifactTypeOf(p) != webapi.ArtifactType_ARTIFACT_TYPE_OTHER }
	var missing []string
	for _, p := range paths {
		if _, ok := s.blobs(ctx, byPath[p].GetSha256()); keep(p) && !ok {
			missing = append(missing, byPath[p].GetSha256())
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return &BlobsMissingError{Hashes: slices.Compact(missing), Unread: unread}
	}
	var kept []*webapi.SnapshotFile
	for _, f := range w.Files {
		if keep(f.GetPath()) {
			kept = append(kept, f)
		}
	}
	w.Files = kept
	return nil
}
