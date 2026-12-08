package projects

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
)

// artifactRole is what one artifact holds, found by reading its files (agni issue 1696). entry and
// companions are relative to the artifact.
type artifactRole struct {
	id         string
	typ        webapi.ArtifactType
	entry      string
	companions []string
}

// classifyArtifact finds an artifact's entry, companions and type. It groups the files with the same
// rules ProposeDesigns uses on a dropped folder, so a KiCad root and its sheets read as one design and
// an ODB++ job as another. Files making two designs are an error, since the artifact would hold two
// sources. Files making none hold no design, unless there is one file a reader opens.
func classifyArtifact(id string, files []string, read func(string) ([]byte, error)) (artifactRole, error) {
	role := artifactRole{id: id, typ: webapi.ArtifactType_ARTIFACT_TYPE_OTHER}
	// A folder of symbol files alone is a symbol library the design's schematic searches (agni issue
	// 1756), and no reader opens it as a design.
	if len(files) > 0 && !slices.ContainsFunc(files, func(f string) bool { return !symbolFile(f) }) {
		role.typ = webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS
		return role, nil
	}
	// A folder of PartSpec textprotos alone is the design's datasheet facts (agni issue 1922).
	if len(files) > 0 && !slices.ContainsFunc(files, func(f string) bool { return !paramFile(f) }) {
		role.typ = webapi.ArtifactType_ARTIFACT_TYPE_PARAMS
		return role, nil
	}
	resp := service.ProposeFromFiles("", files, read)
	switch len(resp.GetDesigns()) {
	case 0:
		var readable []string
		for _, f := range files {
			if formats.ByExt(f) != nil {
				readable = append(readable, f)
			}
		}
		if len(readable) != 1 {
			return role, nil
		}
		role.entry = readable[0]
	case 1:
		d := resp.GetDesigns()[0].GetDesign()
		role.entry = d.GetEntryUri()
		role.companions = d.GetCompanionUris()
		// A board the design leaves unread, such as a .kicad_pcb beside an ODB++ job, would be kept and
		// never read, so it is refused instead.
		for _, u := range resp.GetUnread() {
			if formats.HasBoard(u.GetPath()) {
				return role, fmt.Errorf("%w: artifact %s holds %s, and its design reads %s; put the other board in a design of its own", service.ErrInvalidArgument, id, u.GetPath(), role.entry)
			}
		}
	default:
		var entries []string
		for _, d := range resp.GetDesigns() {
			entries = append(entries, d.GetDesign().GetEntryUri())
		}
		return role, fmt.Errorf("%w: artifact %s holds %d designs, read from %s; put each in an artifact of its own", service.ErrInvalidArgument, id, len(entries), strings.Join(entries, ", "))
	}
	role.typ = typeOf(role.entry)
	return role, nil
}

// typeOf names what an entry holds, as service.ArtifactTypeOf does.
func typeOf(entry string) webapi.ArtifactType { return service.ArtifactTypeOf(entry) }

// composeDesign picks the file analysis reads from a design's artifacts, and names the rest as its
// views (CONSTRAINTS C21). The artifact prefer names wins when a reader opens it, since a design.yaml
// chose it (agni issue 1858). Otherwise a netlist wins, then a schematic, then a board, and two
// artifacts of the winning type are an error. Two boards are always an error, since a design has
// one copper tier. Paths come back relative to the design, "{artifact}/{path}". No artifact a
// reader opens gives an empty entry.
func composeDesign(roles []artifactRole, prefer string) (entry string, companions []string, err error) {
	byType := map[webapi.ArtifactType][]artifactRole{}
	for _, r := range roles {
		byType[r.typ] = append(byType[r.typ], r)
	}
	var source *artifactRole
	if i := slices.IndexFunc(roles, func(r artifactRole) bool { return r.id == prefer && r.entry != "" }); prefer != "" && i >= 0 {
		source = &roles[i]
	}
	for _, t := range []webapi.ArtifactType{webapi.ArtifactType_ARTIFACT_TYPE_NETLIST, webapi.ArtifactType_ARTIFACT_TYPE_SCHEMATIC, webapi.ArtifactType_ARTIFACT_TYPE_BOARD} {
		if source != nil {
			break
		}
		rs := byType[t]
		if len(rs) > 1 {
			return "", nil, fmt.Errorf("%w: artifacts %s are each a %s, and a design reads one; delete one, or keep it in another design", service.ErrFailedPrecondition, ids(rs), typeWord(t))
		}
		if len(rs) == 1 {
			source = &rs[0]
			break
		}
	}
	if source == nil {
		return "", nil, nil
	}
	in := func(r artifactRole, p string) string { return path.Join(r.id, p) }
	entry = in(*source, source.entry)
	for _, c := range source.companions {
		companions = append(companions, in(*source, c))
	}
	for _, r := range roles {
		if r.id == source.id || r.entry == "" {
			continue
		}
		companions = append(companions, in(r, r.entry))
		for _, c := range r.companions {
			companions = append(companions, in(r, c))
		}
	}
	if err := oneOfEach(append([]string{entry}, companions...)); err != nil {
		return "", nil, fmt.Errorf("%w: %w", service.ErrFailedPrecondition, err)
	}
	slices.Sort(companions)
	return entry, companions, nil
}

// oneOfEach refuses files that would give one design two schematics or two boards (agni issue 2218).
// A design reads one of each, and a second would be left unread with nothing to say so. A design.yaml and a stored
// design's artifacts both hold to it, so the CLI and a server read one design the same way (C32).
func oneOfEach(files []string) error {
	for _, t := range []webapi.ArtifactType{webapi.ArtifactType_ARTIFACT_TYPE_SCHEMATIC, webapi.ArtifactType_ARTIFACT_TYPE_BOARD} {
		var of []string
		for _, f := range files {
			if typeOf(f) == t {
				of = append(of, f)
			}
		}
		if len(of) > 1 {
			n := fmt.Sprint(len(of))
			if len(of) == 2 {
				n = "two"
			}
			return fmt.Errorf("the design would hold %s %ss, %s, and a design reads one", n, typeWord(t), strings.Join(of, " and "))
		}
	}
	return nil
}

func ids(rs []artifactRole) string {
	var out []string
	for _, r := range rs {
		out = append(out, r.id)
	}
	return strings.Join(out, " and ")
}

func typeWord(t webapi.ArtifactType) string {
	return strings.ToLower(strings.TrimPrefix(t.String(), "ARTIFACT_TYPE_"))
}

// symbolFile reports whether f is a symbol file a schematic reads its parts from: gEDA, Lepton or
// xschem `.sym`, or KiCad `.kicad_sym`.
// paramFile reports whether f is a PartSpec textproto, the file a params folder holds.
func paramFile(f string) bool { return strings.EqualFold(path.Ext(f), ".textproto") }

func symbolFile(f string) bool {
	ext := strings.ToLower(path.Ext(f))
	return ext == ".sym" || ext == ".kicad_sym"
}
