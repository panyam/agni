package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// boardClassParts makes the board's class layer, each part body's class and colour, as a producer of
// its own (agni issue 2501). The board's geometry reads the board file alone. The class layer reads
// the design's classes, which follow a datasheet corpus that can move while a server runs. So the
// geometry is prepared once, and only this small layer is made again when the corpus moves.
//
// Its catalog is a BoardPartCatalog holding stack_keys and keys_key alone. boardPartCatalog joins it
// with the board's, so GetBoardCatalog, GetBoardKeys and GetParts answer as one catalog did.
type boardClassParts struct{}

// boardClassVersion changes whenever the class layer is made differently from the same inputs.
const boardClassVersion = "1"

func (boardClassParts) name() string { return "boardclasses" }

func (boardClassParts) version() string { return boardClassVersion }

func (boardClassParts) tiers(snap Snap) []mounts.URI {
	return []mounts.URI{snap.BoardRead(), snap.Netlist}
}

func (boardClassParts) prepare(snap Snap) []string { return boardParts{}.prepare(snap) }

func (boardClassParts) key(s *DesignViewService, snap Snap, _ string) string {
	return cacheKey(snap.BoardRead().String(), snap.Netlist.String(), styleKey(s.styleOrDefault()), packedBoardVersion, boardClassVersion, param.VersionOf(s.corpusOf(snap)))
}

func (boardClassParts) newCatalog() proto.Message { return &webapi.BoardPartCatalog{} }

// produce reads the board's stack and its keys without classes from the board's own parts, so it
// reads no board file, and joins each body's class as the design and its corpus give it now. The
// drills' nets come from the files and stay as the board producer wrote them. A board whose file
// states no stack has no class layer, and answers an empty catalog, so the design's preparing is done
// rather than failed.
func (boardClassParts) produce(ctx context.Context, s *DesignViewService, snap Snap, _ string, emit func(designPart) error) (proto.Message, error) {
	board, err := s.boardGeometryCatalog(ctx, snap)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if board.GetStack() == nil || board.GetStackKeys() == nil {
		return &webapi.BoardPartCatalog{}, nil
	}
	stack, base := &geom.BoardStackView{}, &geom.BoardStackKeys{}
	if err := s.readPart(ctx, snap, boardParts{}, "", board.GetStack(), stack); err != nil {
		return nil, err
	}
	if err := s.readPart(ctx, snap, boardParts{}, "", board.GetStackKeys(), base); err != nil {
		return nil, err
	}
	classes, err := s.boardPartClasses(ctx, snap)
	if err != nil {
		return nil, err
	}
	bodies := render.StackKeys(stack, nil, render.WithStyle(s.styleOrDefault()), classes).GetBodies()
	keys := &geom.BoardStackKeys{Bodies: bodies, Drills: base.GetDrills()}
	if len(keys.GetBodies()) == 0 && len(keys.GetDrills()) == 0 {
		return &webapi.BoardPartCatalog{}, nil
	}
	ref, err := partEmitter(emit)(keys)
	if err != nil {
		return nil, err
	}
	return &webapi.BoardPartCatalog{StackKeys: ref, KeysKey: ref.GetHash()}, nil
}

func (boardClassParts) refs(cat proto.Message) []*webapi.PartRef {
	if r := cat.(*webapi.BoardPartCatalog).GetStackKeys(); r != nil {
		return []*webapi.PartRef{r}
	}
	return nil
}

func (boardClassParts) sources(snap Snap, _ string) (string, []string) {
	return snap.BoardRead().String(), nil
}

// corpusInputs names what the class layer read from datasheet corpora: the params of each rule set it
// read under, and the version of every corpus that can move. A serve role leaves it out when it asks
// whether a manifest is current (followsCorpus), and ingest makes the layer again when it moves.
func (boardClassParts) corpusInputs(s *DesignViewService, snap Snap) string {
	h := sha256.New()
	for _, p := range snap.Packs {
		if strings.HasPrefix(p.GetName(), ruleSetsKind.prefix) {
			if params := ruleSetParams(p); params != "" {
				fmt.Fprintf(h, "pack\x00%s\x00%s\x00", p.GetName(), params)
			}
		}
	}
	fmt.Fprintf(h, "corpus\x00%s\x00", param.VersionOf(s.corpusOf(snap)))
	return hex.EncodeToString(h.Sum(nil))
}

// A corpusFollower is a producer whose parts follow a datasheet corpus as well as the design's files.
// Its manifest inputs are the files' inputs, then corpusSep, then corpusInputs. A serve role compares
// the files' half alone. So a corpus publish leaves it serving the last layer it has, rather than
// refusing the design, until ingest makes the new one.
type corpusFollower interface {
	corpusInputs(s *DesignViewService, snap Snap) string
}

const corpusSep = "+"

// filesInputs is the half of a manifest's inputs that names the design's files.
func filesInputs(inputs string) string {
	files, _, _ := strings.Cut(inputs, corpusSep)
	return files
}

// joinBoardCatalogs is the board's catalog with its class layer, as one catalog. keys_key joins the
// board's layer keys and the class layer (joinKeysKey), so a client holding the old keys asks again
// when either moves. A board with no class layer answers its own catalog, with no stack keys.
func joinBoardCatalogs(board, classes *webapi.BoardPartCatalog) *webapi.BoardPartCatalog {
	out := proto.Clone(board).(*webapi.BoardPartCatalog)
	out.StackKeys = classes.GetStackKeys()
	out.KeysKey = joinKeysKey(board.GetKeysKey(), classes.GetKeysKey())
	return out
}

// joinKeysKey is keys_key over a board's layer keys and its class layer's hash, "" for a board with
// no class layer. GetBoardCatalog answers the same key whether it reads parts or the kept board.
func joinKeysKey(layers, classes string) string {
	if classes == "" {
		return layers
	}
	sum := sha256.Sum256([]byte(layers + "\x00" + classes))
	return hex.EncodeToString(sum[:])
}

// boardClassCatalog is the board's class layer, read as a serve role reads it: never from the cache,
// since the cache keys it on the corpus version a serve role may be ahead of ingest on. It answers
// nil, with no error, when the design has no class layer yet.
func (s *DesignViewService) boardClassCatalog(ctx context.Context, snap Snap) (*webapi.BoardPartCatalog, error) {
	cat, err := s.partCatalog(ctx, snap, boardClassParts{}, "")
	if err != nil {
		if errors.Is(err, errNoCatalog) || errors.Is(err, ErrFailedPrecondition) {
			return nil, nil
		}
		return nil, err
	}
	return cat.(*webapi.BoardPartCatalog), nil
}
