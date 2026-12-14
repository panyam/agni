package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"sync"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/core/timing"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/geomath"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// packedBoardVersion names the layout of a kept packed board. Change it when PackBoard or
// BoardLayers writes something new, so a store written by an older build reads as a miss. Version 4
// added each row's thickness and the board's stack (agni 1603). Version 5 added the stack's drill
// spans, outline and colours (agni 1593).
// Version 6 added each body's class and colour, and the board look (agni 1653). Version 7 kept a
// board's layers one at a time, with their runs (agni 2010). Version 8 marked the rows a viewer
// opens hidden, and kept every layer's chunk in one entry (agni issue 2016). Version 9 added the
// entry's layers_key (agni issue 2044). Version 10 split the layers into the board as read and its
// keys joined with the schematic (agni issue 2048). Version 11 added each stack row's supplied
// values, epsilon_r and loss tangent (agni issue 2030). Version 12 triangulates a large plane in
// cells, with a KiCad ODB++ plane's slits read back as holes (agni issue 2014). Version 13 draws a
// slotted drill as a slot (agni issue 2068). Version 14 keeps the rows and the stack as the board
// reads apart from what the schematic adds to the stack (agni issue 2051). Version 15 carries each
// stack drill's slot and cuts a large slot from the stack's outline as a stadium (agni issue 2084).
// Version 16 adds a board's assembly, drill drawing and document rows, hidden by default (agni issue
// 2079). Version 17 draws a chamfered pad with its corners cut (agni issue 2095). Version 18 rounds a
// chamfered roundrect's other corners by its round_ratio, and fills a filled board graphic less its
// holes (agni issue 2105). Version 19 rounds a roundrect's corners and an oval's ends (agni issue
// 2114). Version 20 adds each part's courtyard to GetBoardFeatures' answer (agni issue 2177). Version
// 21 closes a KiCad poly drawn unfilled, such as a courtyard (agni issue 2213). Version 22 draws each
// pad's solder mask and paste windows as rows of their own, hidden by default (agni issue 2226).
// Version 23 draws an untented via's mask window, and reads ODB++ and IPC-2581 windows (agni issue
// 2231). Version 24 carries each board text's kind (agni issue 2251). Version 25 adds the analysis
// parts a check reads, each layer's copper, the drills, the net index and the placements (agni issue
// 2302). Version 26 writes the stack's keys with no part classes, which the board's class layer joins
// (agni issue 2501).
var packedBoardVersion = "26"

var packedBoardCodec = &protoCodec{empty: func() proto.Message { return &webapi.GetSheetResponse{} }}

// packedBoard answers GetSheet for the board in the packed format, through the design cache (agni
// issue 1522). Packing restores the board, copies it, restores the netlist's design for net ids and
// packs every primitive, about 240 ms on Jetson in wasm. The answer is kept as a layer of its own,
// persisted like the board, so a reload restores the packed answer instead.
//
// The layer is built inside the cache, so it records the board and netlist files it read through
// their own layers. A change to either makes it stale. Its key also names the render style and
// packedBoardVersion.
//
// The kept answer is shared by every request that hits it, so a caller must not change it.
func (s *DesignViewService) packedBoard(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	// The stack carries each part's class, which can follow a corpus that moves, so the answer is kept
	// per corpus version (agni issue 2501).
	return s.keptBoardAnswer(ctx, snap, "packedboard", param.VersionOf(s.corpusOf(snap)), func(ctx context.Context) (any, error) {
		b, err := s.boardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		classes, err := s.boardPartClasses(ctx, snap)
		if err != nil {
			return nil, err
		}
		style := render.WithStyle(s.styleOrDefault())
		return &webapi.GetSheetResponse{
			Content:     &webapi.GetSheetResponse_Packed{Packed: render.PackBoard(b, style, s.boardNetIDs(ctx, snap), tiledInto(ctx))},
			BoardLayers: render.BoardLayers(b, style),
			BoardStack:  render.BoardStack(b, style, classes),
		}, nil
	})
}

// tiledInto records each copper shape a pack cuts into cells in the request's timing (agni 2014), so
// the Agni-Timing record and a slow-request line name the shape a slow board spent its time on.
func tiledInto(ctx context.Context) render.Option {
	return render.WithTiled(func(t timing.TiledShape) { timing.Tiled(ctx, t) })
}

// packedBoardRows answers GetSheet's layers_only for the board: its layer rows and stack with no
// geometry (agni issue 2010). It joins packedBoardRowsRead's stack with packedBoardStackKeys on each
// answer (agni issue 2051). The join shares the kept stack's bytes and changes neither kept entry.
func (s *DesignViewService) packedBoardRows(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	rows, err := s.packedBoardRowsRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	keys, err := s.packedBoardStackKeys(ctx, snap)
	if err != nil {
		return nil, err
	}
	return &webapi.GetSheetResponse{BoardLayers: rows.GetBoardLayers(), BoardStack: render.JoinStack(rows.GetBoardStack(), keys)}, nil
}

// packedBoardRowsRead keeps the board's rows and its stack as the board file reads, on the board read
// and the style alone, as packedBoardRead keeps the geometry (agni issue 2051). The rows name no
// net, and the stack's bodies carry no class and its drills the board's own net names, so a
// schematic edit leaves the entry as it was.
func (s *DesignViewService) packedBoardRowsRead(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	return s.keptBoardReadAnswer(ctx, snap, "packedboardrows", func(ctx context.Context) (any, error) {
		b, err := s.rawBoardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		style := render.WithStyle(s.styleOrDefault())
		return &webapi.GetSheetResponse{BoardLayers: render.BoardLayers(b, style), BoardStack: render.BoardStack(b, style)}, nil
	})
}

var stackKeysCodec = &protoCodec{empty: func() proto.Message { return &geom.BoardStackKeys{} }}

// packedBoardStackKeys keeps what the schematic adds to the board's stack, each body's class and
// colour and each drill's nets under the schematic's names, on the board, the netlist, the read
// options and the corpus version (agni issues 2051, 2501). It is small next to the stack, and building it reads no geometry. A
// board that states no stack answers an empty BoardStackKeys.
func (s *DesignViewService) packedBoardStackKeys(ctx context.Context, snap Snap) (*geom.BoardStackKeys, error) {
	l, ok := LoaderOr(snap, s.loader).(*CachingLoader)
	var key string
	if ok {
		ok, key = l.key("packedboardstackkeys", cacheKey(snap.BoardRead().String(), snap.Netlist.String(), styleKey(s.styleOrDefault()), packedBoardVersion, param.VersionOf(s.corpusOf(snap))), snap.Overlay.ReadOptions())
	}
	build := func(ctx context.Context) (any, error) {
		rows, err := s.packedBoardRowsRead(ctx, snap)
		if err != nil {
			return nil, err
		}
		if rows.GetBoardStack() == nil {
			return &geom.BoardStackKeys{}, nil
		}
		renames := viewRenames(ctx, LoaderOr(snap, s.loader), snap, nil)
		classes, err := s.boardPartClasses(ctx, snap)
		if err != nil {
			return nil, err
		}
		return render.StackKeys(rows.GetBoardStack(), renames, render.WithStyle(s.styleOrDefault()), classes), nil
	}
	var v any
	var err error
	if ok {
		v, err = l.cache.getPersisted(ctx, key, stackKeysCodec, build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, err
	}
	keys, _ := v.(*geom.BoardStackKeys)
	if keys == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return keys, nil
}

// packedBoardFirst answers GetSheet's first_layers for the board: its rows, its stack and the chunks
// the viewer shows first, in one answer (agni issue 2016). It saves the viewer a round trip between
// asking for the rows and asking for the chunks they show. render.FirstChunks picks the chunks.
func (s *DesignViewService) packedBoardFirst(ctx context.Context, snap Snap, first *webapi.FirstLayers) (*webapi.GetSheetResponse, error) {
	rows, err := s.packedBoardRows(ctx, snap)
	if err != nil {
		return nil, err
	}
	chunks, err := s.packedBoardLayers(ctx, snap, render.FirstChunks(rows.GetBoardLayers(), first.GetChosen(), first.GetHidden()))
	if err != nil {
		return nil, err
	}
	return &webapi.GetSheetResponse{BoardLayers: rows.GetBoardLayers(), BoardStack: rows.GetBoardStack(), LayerSheets: chunks}, nil
}

// packedBoardLayers answers GetSheet for the board's named layers, one chunk each (agni issue 2010).
// It reads them from packedLayersAll. A layer with nothing to draw is left out, and a layer named
// twice is answered once.
func (s *DesignViewService) packedBoardLayers(ctx context.Context, snap Snap, layers []string) ([]*geom.PackedSheet, error) {
	all, err := s.packedLayersAll(ctx, snap)
	if err != nil {
		return nil, err
	}
	return pickLayers(all, layers), nil
}

// A board's packed layers come in two halves (agni issue 2048). packedBoardRead packs the board as
// its file reads, with no schematic in it, and keeps it on the board read alone, so a schematic edit
// leaves it as it was. packedBoardKeys rewrites that pack's keys for the board joined with its
// schematic, which is cheap next to packing, and keeps them on the board, the netlist and the read
// options. render.KeyJoin and its test hold that the geometry does not depend on the schematic, and
// that the rewritten keys are the bytes packing the joined board writes. The rows and the stack split
// the same way (agni issue 2051). packedBoardRowsRead keeps them as the board reads, and
// packedBoardStackKeys keeps what the schematic adds to the stack.

// packedBoardRead packs every layer of the board as read, in one pass, and keeps the chunks, raw keys
// included, as one entry on the board read and the style alone (agni issues 2016 and 2048). The
// entry carries geometry_key, a SHA-256 of the chunks with their keys left out and of the stack as
// the board reads (agni issue 2051), since GetBoardLayers answers both under that key.
func (s *DesignViewService) packedBoardRead(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	return s.keptBoardReadAnswer(ctx, snap, "packedboardread", func(ctx context.Context) (any, error) {
		b, err := s.rawBoardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		style := render.WithStyle(s.styleOrDefault())
		every := render.FirstChunks(render.BoardLayers(b, style), true, nil)
		resp := &webapi.GetSheetResponse{LayerSheets: render.PackBoardLayers(b, every, style, tiledInto(ctx))}
		rows, err := s.packedBoardRowsRead(ctx, snap)
		if err != nil {
			return nil, err
		}
		key, err := contentKey(func(add func(proto.Message) error) error {
			for _, c := range resp.GetLayerSheets() {
				if err := add(withoutKeys(c)); err != nil {
					return err
				}
			}
			if rows.GetBoardStack() != nil {
				return add(rows.GetBoardStack())
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		resp.GeometryKey = key
		return resp, nil
	})
}

// packedBoardKeys answers the board's keys joined with its schematic, one PackedKeys per chunk in
// layer_sheets' key_columns (agni issue 2048). It rewrites packedBoardRead's raw keys rather than
// packing again. The entry carries keys_key, joinKeysKey of the keys and of packedBoardStackKeys
// (agni issues 2051, 2501), since GetBoardKeys answers both under that key. It is kept per corpus
// version, since the stack keys carry each part's class.
func (s *DesignViewService) packedBoardKeys(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	return s.keptBoardAnswer(ctx, snap, "packedboardkeys", param.VersionOf(s.corpusOf(snap)), func(ctx context.Context) (any, error) {
		read, err := s.packedBoardRead(ctx, snap)
		if err != nil {
			return nil, err
		}
		b, err := s.rawBoardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		renames := viewRenames(ctx, LoaderOr(snap, s.loader), snap, b)
		style := render.WithStyle(s.styleOrDefault())
		join := render.NewKeyJoin(b, renames, style, s.boardNetIDs(ctx, snap))
		resp := &webapi.GetSheetResponse{}
		for _, c := range read.GetLayerSheets() {
			resp.LayerSheets = append(resp.LayerSheets, &geom.PackedSheet{Layer: c.GetLayer(), KeyColumns: join.Keys(c.GetKeyColumns())})
		}
		stack, err := s.packedBoardStackKeys(ctx, snap)
		if err != nil {
			return nil, err
		}
		layers, err := contentKey(func(add func(proto.Message) error) error {
			for _, c := range resp.GetLayerSheets() {
				if err := add(c); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		classes := ""
		if len(stack.GetBodies()) > 0 || len(stack.GetDrills()) > 0 {
			part, err := newPart(stack)
			if err != nil {
				return nil, err
			}
			classes = part.ref.GetHash()
		}
		resp.KeysKey = joinKeysKey(layers, classes)
		return resp, nil
	})
}

// packedLayersAll is the board's layers whole, the geometry of packedBoardRead with the keys of
// packedBoardKeys, for GetSheet's layers and first_layers and a highlight on layers. Its chunks share
// their bytes with the two entries, so it costs no copy.
func (s *DesignViewService) packedLayersAll(ctx context.Context, snap Snap) (*webapi.GetSheetResponse, error) {
	read, err := s.packedBoardRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	keys, err := s.packedBoardKeys(ctx, snap)
	if err != nil {
		return nil, err
	}
	out := &webapi.GetSheetResponse{GeometryKey: read.GetGeometryKey(), KeysKey: keys.GetKeysKey()}
	for i, c := range read.GetLayerSheets() {
		joined := withoutKeys(c)
		if i < len(keys.GetLayerSheets()) {
			joined.KeyColumns = keys.GetLayerSheets()[i].GetKeyColumns()
		}
		out.LayerSheets = append(out.LayerSheets, joined)
	}
	return out, nil
}

// withoutKeys is a shallow copy of c with no key_columns. It shares c's bytes, so it costs no copy,
// and c is not changed.
func withoutKeys(c *geom.PackedSheet) *geom.PackedSheet {
	out := &geom.PackedSheet{}
	dst := out.ProtoReflect()
	c.ProtoReflect().Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		if fd.Name() != "key_columns" {
			dst.Set(fd, v)
		}
		return true
	})
	return out
}

// contentKey is the hex SHA-256 of packedBoardVersion and the messages each marshals,
// deterministically, so the same content names the same key on any server and in the browser engine.
// GetBoardFeatures shares the key and is cached as immutable. Its answer can change while the packed
// layers stay the same, so a bump to packedBoardVersion has to change every key (agni issue 2105).
func contentKey(each func(add func(proto.Message) error) error) (string, error) {
	h := sha256.New()
	h.Write([]byte("packed/" + packedBoardVersion + "\x00"))
	opts := proto.MarshalOptions{Deterministic: true}
	err := each(func(m proto.Message) error {
		b, err := opts.Marshal(m)
		if err != nil {
			return err
		}
		h.Write(b)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// contentHash is contentKey fed one message at a time, for a caller that hands each message on
// before making the next.
type contentHash struct{ h hash.Hash }

func newContentHash() *contentHash {
	h := sha256.New()
	h.Write([]byte("packed/" + packedBoardVersion + "\x00"))
	return &contentHash{h: h}
}

func (c *contentHash) add(m proto.Message) error {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		return err
	}
	c.h.Write(b)
	return nil
}

func (c *contentHash) sum() string { return hex.EncodeToString(c.h.Sum(nil)) }

// pickLayers returns the kept answer's chunks for the named layers, in the order named.
func pickLayers(all *webapi.GetSheetResponse, layers []string) []*geom.PackedSheet {
	byLayer := map[string]*geom.PackedSheet{}
	for _, c := range all.GetLayerSheets() {
		byLayer[c.GetLayer()] = c
	}
	var out []*geom.PackedSheet
	seen := map[string]bool{}
	for _, layer := range layers {
		if c := byLayer[layer]; c != nil && !seen[layer] {
			out = append(out, c)
		}
		seen[layer] = true
	}
	return out
}

// GetBoardCatalog answers a board's rows, the keys of its geometry and its keys (agni issues 2044
// and 2048), and how much each layer's chunk holds (agni issue 2038). It packs the board and joins its keys when nothing has yet, so the keys it returns name
// answers already kept, and it remembers the snapshot it worked from under each key.
func (s *DesignViewService) GetBoardCatalog(ctx context.Context, req *webapi.GetBoardCatalogRequest) (*webapi.GetBoardCatalogResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	if s.fromParts {
		cat, err := s.boardPartCatalog(ctx, snap)
		if err != nil {
			return nil, err
		}
		s.rememberKey(ctx, "geometry", cat.GetGeometryKey(), req.GetSnapshot())
		s.rememberKey(ctx, "keys", cat.GetKeysKey(), req.GetSnapshot())
		return boardCatalogFromParts(cat), nil
	}
	rows, err := s.packedBoardRowsRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	read, err := s.packedBoardRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	keys, err := s.packedBoardKeys(ctx, snap)
	if err != nil {
		return nil, err
	}
	s.rememberKey(ctx, "geometry", read.GetGeometryKey(), req.GetSnapshot())
	s.rememberKey(ctx, "keys", keys.GetKeysKey(), req.GetSnapshot())
	stats := map[string]*geom.PayloadStats{}
	for _, c := range read.GetLayerSheets() {
		stats[c.GetLayer()] = render.PayloadStatsOf(withoutKeys(c))
	}
	return &webapi.GetBoardCatalogResponse{BoardLayers: rows.GetBoardLayers(), GeometryKey: read.GetGeometryKey(), KeysKey: keys.GetKeysKey(), LayerStats: stats}, nil
}

// heldSnapshot finds the snapshot a key GetBoardCatalog handed out came from. ErrNotFound means this
// host no longer holds the key, after a restart or an eviction, so the client asks the catalog again.
func (s *DesignViewService) heldSnapshot(ctx context.Context, kind, key string) (context.Context, Snap, error) {
	snapshot, ok := s.layerKeys.get(kind + ":" + key)
	if !ok {
		// Another replica handed the key out. It left the snapshot's definition under the key's own
		// name, so this one reads the board from the same snapshot (agni issue 2382).
		if ctx, snap, err := s.projects.Snapshot(ctx, keySnapshotName(kind, key)); err == nil && s.projects.SnapshotsPersist() {
			s.layerKeys.put(kind+":"+key, keySnapshotName(kind, key))
			return ctx, snap, nil
		}
		return ctx, Snap{}, fmt.Errorf("%w: this host holds no board %s under %q; ask GetBoardCatalog again", ErrNotFound, kind, key)
	}
	ctx, snap, err := s.projects.Snapshot(ctx, snapshot)
	if err != nil {
		// The snapshot the key came from has gone, so the key has too.
		s.layerKeys.drop(kind + ":" + key)
		return ctx, Snap{}, fmt.Errorf("%w: the board %s under %q is no longer held; ask GetBoardCatalog again", ErrNotFound, kind, key)
	}
	return ctx, snap, nil
}

// rememberKey notes that GetBoardCatalog handed out key, of kind "geometry" or "keys", from the
// snapshot named snapshot. With snapshot definitions that outlive the process, as a shared --store
// keeps them, it also stores the snapshot's definition under keySnapshotName, so another replica
// that never saw the key answers it from the same snapshot, and a route needs no design affinity
// (agni issue 2382). It writes once a key on each host. A failed write leaves the key on this host
// alone, as before.
func (s *DesignViewService) rememberKey(ctx context.Context, kind, key, snapshot string) {
	if key == "" {
		return
	}
	if held, ok := s.layerKeys.get(kind + ":" + key); ok && held == snapshot {
		return
	}
	s.layerKeys.put(kind+":"+key, snapshot)
	if s.projects == nil || !s.projects.SnapshotsPersist() {
		return
	}
	_ = s.projects.KeepSnapshotAs(ctx, snapshot, keySnapshotName(kind, key))
}

// keySnapshotName is the snapshot name a board key's snapshot is kept under for other replicas.
// The key is a content hash, so the name never moves to another board.
func keySnapshotName(kind, key string) string { return keySnapshotPrefix + kind + "-" + key }

// stale is the refusal for a key whose board changed since GetBoardCatalog handed it out.
func (s *DesignViewService) stale(kind, asked, now string) error {
	s.layerKeys.drop(kind + ":" + asked)
	return fmt.Errorf("%w: the board %s under %q has changed and is now %s; ask GetBoardCatalog again", ErrFailedPrecondition, kind, asked, now)
}

// GetBoardLayers answers the named layers' geometry and labels, with no keys, and the board's stack
// as its file reads when asked, by geometry_key (agni issues 2044, 2048 and 2051). The request names the content alone, so the same layers make the same
// request on every open, and the geometry comes from the board file alone, so a schematic edit leaves
// the request and its answer as they were. ErrNotFound and ErrFailedPrecondition are heldSnapshot's
// and stale's, and either way the client asks GetBoardCatalog again.
func (s *DesignViewService) GetBoardLayers(ctx context.Context, req *webapi.GetBoardLayersRequest) (*webapi.GetBoardLayersResponse, error) {
	ctx, snap, err := s.heldSnapshot(ctx, "geometry", req.GetGeometryKey())
	if err != nil {
		return nil, err
	}
	if s.fromParts {
		return s.boardLayersFromParts(ctx, snap, req)
	}
	read, err := s.packedBoardRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	if read.GetGeometryKey() != req.GetGeometryKey() {
		return nil, s.stale("geometry", req.GetGeometryKey(), read.GetGeometryKey())
	}
	out := &webapi.GetBoardLayersResponse{}
	for _, c := range pickLayers(read, req.GetLayers()) {
		out.LayerSheets = append(out.LayerSheets, withoutKeys(c))
	}
	if req.GetStackData() {
		rows, err := s.packedBoardRowsRead(ctx, snap)
		if err != nil {
			return nil, err
		}
		out.StackData = rows.GetBoardStack()
	}
	return out, nil
}

// GetBoardKeys answers the named layers' keys joined with the schematic, and what the schematic adds
// to the board's stack when asked, by keys_key (agni issues 2048 and 2051). Its errors are
// GetBoardLayers'.
func (s *DesignViewService) GetBoardKeys(ctx context.Context, req *webapi.GetBoardKeysRequest) (*webapi.GetBoardKeysResponse, error) {
	ctx, snap, err := s.heldSnapshot(ctx, "keys", req.GetKeysKey())
	if err != nil {
		return nil, err
	}
	if s.fromParts {
		return s.boardKeysFromParts(ctx, snap, req)
	}
	keys, err := s.packedBoardKeys(ctx, snap)
	if err != nil {
		return nil, err
	}
	if keys.GetKeysKey() != req.GetKeysKey() {
		return nil, s.stale("keys", req.GetKeysKey(), keys.GetKeysKey())
	}
	out := &webapi.GetBoardKeysResponse{}
	for _, c := range pickLayers(keys, req.GetLayers()) {
		out.LayerKeys = append(out.LayerKeys, &webapi.LayerKeys{Layer: c.GetLayer(), Keys: c.GetKeyColumns()})
	}
	if req.GetStack() {
		stack, err := s.packedBoardStackKeys(ctx, snap)
		if err != nil {
			return nil, err
		}
		if len(stack.GetBodies()) > 0 || len(stack.GetDrills()) > 0 {
			out.StackKeys = stack
		}
	}
	return out, nil
}

// GetBoardFeatures answers the copper features and part courtyards of the named layers and the
// board's outline, by geometry_key, for the measuring tool (agni issue 2027) and an area's part
// distances (agni issue 2177). The features come from the board file
// alone, as the geometry does, so they share its key, and a feature is worked out from the board as
// read each time, which is quick next to packing. Its errors are GetBoardLayers'.
func (s *DesignViewService) GetBoardFeatures(ctx context.Context, req *webapi.GetBoardFeaturesRequest) (*webapi.GetBoardFeaturesResponse, error) {
	ctx, snap, err := s.heldSnapshot(ctx, "geometry", req.GetGeometryKey())
	if err != nil {
		return nil, err
	}
	if s.fromParts {
		return s.boardFeaturesFromParts(ctx, snap, req)
	}
	read, err := s.packedBoardRead(ctx, snap)
	if err != nil {
		return nil, err
	}
	if read.GetGeometryKey() != req.GetGeometryKey() {
		return nil, s.stale("geometry", req.GetGeometryKey(), read.GetGeometryKey())
	}
	b, err := s.rawBoardFor(ctx, snap)
	if err != nil {
		return nil, err
	}
	wanted := map[string]int{}
	for i, l := range req.GetLayers() {
		if _, ok := wanted[l]; !ok {
			wanted[l] = i
		}
	}
	byLayer := make([][]*geom.BoardFeature, len(req.GetLayers()))
	features := render.BoardFeatures(b)
	for _, f := range features {
		if i, ok := wanted[f.GetLayer()]; ok {
			byLayer[i] = append(byLayer[i], f)
		}
	}
	out := &webapi.GetBoardFeaturesResponse{Outline: b.GetOutline().GetPaths(), UnitsPerMm: render.BoardUnitsPerMm(b)}
	for _, fs := range byLayer {
		out.Features = append(out.Features, fs...)
	}
	if req.GetParts() {
		out.Parts = featureParts(b, features)
	}
	return out, nil
}

// featureParts is each placed part's footprint size, side and height, for Properties (agni issue
// 2173). geomath.FootprintExtent measures it, as board.footprint_size does, so the panel and a
// query agree. Heights are in millimetres, as BoardPartBody gives them.
func featureParts(b *geom.BoardGeometry, features []*geom.BoardFeature) []*webapi.BoardFeaturePart {
	per := render.BoardUnitsPerMm(b)
	if per <= 0 {
		return nil
	}
	parts := geomath.PartsOf(features)
	out := make([]*webapi.BoardFeaturePart, 0, len(b.GetPlacements()))
	for _, pl := range b.GetPlacements() {
		part := parts[pl.GetRefDes()]
		if part == nil {
			continue
		}
		size := geomath.FootprintExtent(part, pl.GetRotationDeg(), pl.GetMirror())
		p := &webapi.BoardFeaturePart{RefDes: pl.GetRefDes(), Side: "front", LengthMm: size.Pads[0] / per, WidthMm: size.Pads[1] / per}
		if pl.GetMirror() {
			p.Side = "back"
		}
		if size.HasCourtyard {
			l, w := size.Courtyard[0]/per, size.Courtyard[1]/per
			p.CourtyardLengthMm, p.CourtyardWidthMm = &l, &w
		}
		if pl.Height != nil {
			mm := float64(pl.GetHeight()) / per
			p.HeightMm = &mm
		}
		out = append(out, p)
	}
	return out
}

// keyRegistry maps each key GetBoardCatalog handed out, as "geometry:<key>" or "keys:<key>", to the
// snapshot it came from, and forgets the oldest past keyRegistryMax. Its zero value is ready to use.
type keyRegistry struct {
	mu    sync.Mutex
	at    map[string]string
	order []string
}

// keyRegistryMax is how many keys a host remembers, many more boards than its design cache holds.
const keyRegistryMax = 1024

func (r *keyRegistry) put(key, snapshot string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.at == nil {
		r.at = map[string]string{}
	}
	if _, ok := r.at[key]; !ok {
		r.order = append(r.order, key)
	}
	r.at[key] = snapshot
	for len(r.order) > keyRegistryMax {
		delete(r.at, r.order[0])
		r.order = r.order[1:]
	}
}

func (r *keyRegistry) get(key string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.at[key]
	return s, ok
}

func (r *keyRegistry) drop(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.at, key)
}

// keptBoardAnswer builds a board answer through the design cache, persisted like the packed board,
// under kind and a key naming the board and netlist files, the style, packedBoardVersion and what.
// The kept answer is shared, so a caller must not change it.
func (s *DesignViewService) keptBoardAnswer(ctx context.Context, snap Snap, kind, what string, build func(context.Context) (any, error)) (*webapi.GetSheetResponse, error) {
	l, ok := LoaderOr(snap, s.loader).(*CachingLoader)
	var key string
	if ok {
		ok, key = l.key(kind, cacheKey(snap.BoardRead().String(), snap.Netlist.String(), styleKey(s.styleOrDefault()), packedBoardVersion, what), snap.Overlay.ReadOptions())
	}
	var v any
	var err error
	if ok {
		v, err = l.cache.getPersisted(ctx, key, packedBoardCodec, build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, err
	}
	resp, _ := v.(*webapi.GetSheetResponse)
	if resp == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return resp, nil
}

// keptBoardReadAnswer is keptBoardAnswer keyed on the board read and the style alone, with no netlist
// and no read options, for an answer the board file alone decides (agni issue 2048). The loader's
// Board takes no read options, so a board reads the same under any of them.
func (s *DesignViewService) keptBoardReadAnswer(ctx context.Context, snap Snap, kind string, build func(context.Context) (any, error)) (*webapi.GetSheetResponse, error) {
	l, ok := LoaderOr(snap, s.loader).(*CachingLoader)
	var key string
	if ok {
		ok, key = l.key(kind, cacheKey(snap.BoardRead().String(), styleKey(s.styleOrDefault()), packedBoardVersion), nil)
	}
	var v any
	var err error
	if ok {
		v, err = l.cache.getPersisted(ctx, key, packedBoardCodec, build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, err
	}
	resp, _ := v.(*webapi.GetSheetResponse)
	if resp == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return resp, nil
}

// styleKey names a render style for a cache key. A style is a comparable value, so its printed form
// names it.
func styleKey(st render.Style) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%#v", st)))
	return hex.EncodeToString(sum[:8])
}
