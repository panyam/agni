package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design's data is kept as parts (agni issues 2196 and 2240). A part is one message's bytes, named
// by their SHA-256 and never changed. A producer turns one kind of a design's data into parts: the
// board's layers, or each schematic sheet. It hands each part to the pipeline as it makes it, and
// answers a small catalog that names them all by hash. The pipeline below writes the parts and their
// brotli copies, keeps the catalog, puts back any part the store has lost, and opens parts for the
// rpcs that answer from them. docsite/content/architecture/parts.md has the contract.

// WithParts keeps the service's parts in store rather than in a blobs.Memory.
func (s *DesignViewService) WithParts(store PartStore) *DesignViewService {
	s.parts = store
	return s
}

// Parts is the store the service keeps its parts in, which a host serves /parts/{hash} from.
func (s *DesignViewService) Parts() PartStore {
	s.partsOnce.Do(func() {
		if s.parts == nil {
			s.parts = blobs.NewMemory()
		}
	})
	return s.parts
}

// WithPartTokens makes GetParts hand out a token for each part, signed with
// key and good for between half of ttl and all of it, as blobs.MintToken mints them. The host serves
// /parts/{hash} with blobs.AllowToken(key), so only a caller GetParts answered can fetch a part.
// key needs at least 16 bytes. With no key, it hands out none.
func (s *DesignViewService) WithPartTokens(key []byte, ttl time.Duration) *DesignViewService {
	s.partTokenKey, s.partTokenTTL = key, ttl
	return s
}

// ServeFromParts makes the rpcs a producer's parts hold answer from the parts rather than from the
// reads the cache keeps (agni issue 2237). The answers are the same bytes either way, which
// TestTheBoardRpcsAnswerTheSameFromParts holds, so a host can measure the two paths against each
// other in one build. `agni serve --parts` sets it.
func (s *DesignViewService) ServeFromParts(on bool) *DesignViewService {
	s.fromParts = on
	return s
}

// BuildsNoParts makes the service answer only from parts already made, as agni serve's serve role
// does (agni issue 2331). A catalog, or a part, the store lacks is FAILED_PRECONDITION naming the
// design, rather than read from the design's files, so a serve replica never holds a build. The
// ingest role prepares the design, and the design's operations say how that stands.
func (s *DesignViewService) BuildsNoParts(on bool) *DesignViewService {
	s.noBuild = on
	return s
}

// WithManifests gives the service the parts manifests ingest writes, and stored, which answers a
// stored design's record and artifacts. Under BuildsNoParts, a catalog the cache's persisted tier
// lacks is then read from the parts store when the design's manifest names one made from the design
// as it stands, as after an upgrade to a build that keys the tier anew (agni issue 2380).
func (s *DesignViewService) WithManifests(m ManifestStore, stored func(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error)) *DesignViewService {
	s.manifests, s.stored = m, stored
	return s
}

// manifestCatalog reads p's catalog for snap from the parts store, when the stored design's manifest
// names one made by this producer version from the design as it stands. It answers nil, with no
// error, when there's none to read, so the caller goes on as without a manifest. partCatalog keeps
// what it returns in the persisted tier under this build's key, so the next open hits there.
func (s *DesignViewService) manifestCatalog(ctx context.Context, snap Snap, p partProducer, variant string) (proto.Message, error) {
	if s.manifests == nil || s.stored == nil || s.parts == nil || snap.Name == "" {
		return nil, nil
	}
	name := s.projects.SnapshotDesign(ctx, snap.Name)
	if name == "" {
		return nil, nil
	}
	m, _, err := s.manifests.Get(ctx, name)
	if err != nil || m == nil {
		return nil, err
	}
	var e *webapi.PartsEntry
	for _, x := range m.GetEntries() {
		if x.GetProducer() == p.name() && x.GetVariant() == variant {
			e = x
		}
	}
	if e.GetState() != webapi.PartsState_PARTS_STATE_DONE || e.GetVersion() != p.version() || e.GetCatalog() == nil {
		return nil, nil
	}
	rec, arts, err := s.stored(ctx, name)
	if err != nil {
		return nil, err
	}
	if !inputsCurrent(p, e.GetInputs(), partInputs(s, snap, p, variant, rec, arts), s.noBuild) {
		return nil, nil
	}
	cat, err := readCatalog(ctx, s.parts, e.GetCatalog(), p)
	if err != nil || proto.Size(cat) == 0 {
		// A catalog the store lost reads as empty, and the design waits for ingest as without one.
		return nil, err
	}
	return cat, nil
}

// PrepareSnapshot makes the parts a viewer's open reads for the snapshot name: the board's parts and
// the sheets' parts in their default variant, as the Preparer makes them for a stored design. Parts
// already written are restored rather than built. It does nothing on a service that does not serve
// from parts. SnapshotService.PreparesWith takes it, so ingesting a design prepares it (agni issue
// 2509). A design with no board or no drawing makes no parts of that kind, and that is no error.
func (s *DesignViewService) PrepareSnapshot(ctx context.Context, name string) error {
	if !s.fromParts {
		return nil
	}
	ctx, snap, err := s.projects.Snapshot(ctx, name)
	if err != nil {
		return err
	}
	for _, p := range partProducers {
		for _, v := range p.prepare(snap) {
			if _, err := s.partCatalog(ctx, snap, p, v); err != nil && !errors.Is(err, ErrNotFound) {
				return err
			}
		}
	}
	return nil
}

// mayBuild refuses a build of p's parts for snap under BuildsNoParts.
func (s *DesignViewService) mayBuild(snap Snap, p partProducer) error {
	if !s.noBuild {
		return nil
	}
	what := snap.Design.String()
	if snap.Name != "" {
		what = snap.Name
	}
	return &PartsUnpreparedError{What: what, Snapshot: snap.Name, Producer: p.name()}
}

// PartsUnpreparedError is a --role serve replica's refusal of a question whose snapshot has no
// prepared parts of one kind (agni issue 2628). It wraps ErrFailedPrecondition, and a transport
// carries it as a webapi.PartsUnprepared detail, so a client can offer to prepare the snapshot with
// PrepareSnapshot and ask again.
type PartsUnpreparedError struct {
	// What names what was asked about: the snapshot's name, or its design's URI when the question
	// named no snapshot.
	What string
	// Snapshot is the snapshot's name, "snapshots/{snapshot}", or "".
	Snapshot string
	// Producer names the parts it lacked, such as "sheets" or "board".
	Producer string
}

func (e *PartsUnpreparedError) Error() string {
	return fmt.Sprintf("%s: %s's %s parts aren't prepared yet, and this replica serves only prepared designs; its operations say how preparing it stands", ErrFailedPrecondition, e.What, e.Producer)
}

func (e *PartsUnpreparedError) Unwrap() error { return ErrFailedPrecondition }

// Detail is the error as the wire carries it.
func (e *PartsUnpreparedError) Detail() *webapi.PartsUnprepared {
	return &webapi.PartsUnprepared{Snapshot: e.Snapshot, Producer: e.Producer}
}

// partKey is a part's hash, as PartRef.hash and goapplib's blobs.HashOf give it.
func partKey(b []byte) string {
	return string(blobs.HashOf(b))
}

// partTypePrefix starts a part's media type. The full name of the message the bytes decode as
// follows it.
const partTypePrefix = "application/x-protobuf; messageType="

func partMessage(ref *webapi.PartRef) string {
	return strings.TrimPrefix(ref.GetType(), partTypePrefix)
}

// designPart is one part's bytes and the ref a catalog names it by.
type designPart struct {
	ref   *webapi.PartRef
	bytes []byte
}

// newPart marshals m deterministically, so the same message makes the same part on any server.
func newPart(m proto.Message) (designPart, error) {
	bs, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		return designPart{}, err
	}
	ref := &webapi.PartRef{Hash: partKey(bs), Size: int64(len(bs)), Type: partTypePrefix + string(m.ProtoReflect().Descriptor().FullName())}
	if len(bs) >= partEncodeMin {
		ref.Encodings = []string{partEncoding}
	}
	return designPart{ref: ref, bytes: bs}, nil
}

// MakePart marshals m into a part's bytes and the ref that names them, as a design's producers make
// theirs. A module that keeps parts in the same store, such as the datasheet module's pages (agni
// issue 2577), makes them with it, so a hash names the same bytes everywhere.
func MakePart(m proto.Message) (*webapi.PartRef, []byte, error) {
	p, err := newPart(m)
	return p.ref, p.bytes, err
}

// PartType is the media type of a part that decodes as the message named full.
func PartType(full string) string { return partTypePrefix + full }

// PutPart writes a part MakePart made to store, and its brotli copy when ref lists one, through
// stage under encoding. A nil stage uses one of one worker with CopyEncoder under "br". Bytes that
// don't hash to ref's hash are refused.
func PutPart(ctx context.Context, store PartStore, stage *compress.Stage, encoding string, ref *webapi.PartRef, b []byte) error {
	if stage == nil {
		stage, encoding = defaultCopies(), partEncoding
	}
	h, err := store.Put(ctx, bytes.NewReader(b))
	if err != nil {
		return err
	}
	if string(h) != ref.GetHash() {
		return fmt.Errorf("the part store keyed a %s part %s, want %s", partMessage(ref), h, ref.GetHash())
	}
	if len(ref.GetEncodings()) == 0 {
		return nil
	}
	out, err := stage.Compress(ctx, encoding, b)
	if err != nil {
		return err
	}
	return store.PutEncoded(ctx, h, partEncoding, bytes.NewReader(out))
}

var (
	copiesOnce sync.Once
	copies     *compress.Stage
)

// defaultCopies is PutPart's stage when its caller has none.
func defaultCopies() *compress.Stage {
	copiesOnce.Do(func() {
		copies = compress.NewStage(compress.StageOptions{Workers: 1, Encoders: []compress.Encoder{CopyEncoder()}})
	})
	return copies
}

// partEmitter makes parts from messages and hands each to emit, for a producer.
func partEmitter(emit func(designPart) error) func(proto.Message) (*webapi.PartRef, error) {
	return func(m proto.Message) (*webapi.PartRef, error) {
		p, err := newPart(m)
		if err != nil {
			return nil, err
		}
		return p.ref, emit(p)
	}
}

// A partProducer turns one kind of a design's data into parts (agni issue 2240). The pipeline runs
// it when a catalog is first asked for, and the Preparer runs it when a design is written.
type partProducer interface {
	// name names the producer in a manifest, such as "board". The catalog's cache layer is name
	// followed by "parts".
	name() string
	// version changes whenever the producer makes other parts from the same files. A manifest
	// records it, so a server with another version makes the parts again.
	version() string
	// tiers are the snapshot's tiers the producer reads, for a manifest's inputs.
	tiers(snap Snap) []mounts.URI
	// prepare are the variants the Preparer makes when a design is written, none when snap has
	// nothing for the producer, such as a schematic with no board.
	prepare(snap Snap) []string
	// key is what the catalog's cache key holds besides the layer and the read options: the tiers
	// the producer reads, the variant, the style, and a version that changes whenever the parts
	// change for the same files.
	key(s *DesignViewService, snap Snap, variant string) string
	// newCatalog is an empty catalog, to decode a kept one into.
	newCatalog() proto.Message
	// produce makes variant's parts for snap, hands each to emit as it makes it, and answers the
	// catalog that names them. It keeps no part once it has handed it on.
	produce(ctx context.Context, s *DesignViewService, snap Snap, variant string, emit func(designPart) error) (proto.Message, error)
	// refs is every part cat names.
	refs(cat proto.Message) []*webapi.PartRef
	// sources are the cache's entries a built catalog makes unneeded when the service serves from
	// parts: the URI they are kept on, and their layers.
	sources(snap Snap, variant string) (string, []string)
}

// partEncoding is the copy a partWriter writes beside a part, for a browser that accepts it. A part
// under partEncodeMin goes without one, since brotli saves less there than the copy costs to keep.
const (
	partEncoding  = "br"
	partEncodeMin = 1 << 10
)

// partCatalog keeps p's catalog for variant of snap, on the tiers, the variant and the read options
// as p's key names them, and writes its parts to the store when it builds it. The persistent tier
// keeps the catalog too, so a restart answers it without reading the design. A restored catalog may
// name a part the store no longer holds, as when the store was a folder that has gone, or a sweep
// removed it. ensureParts puts any such part back before a catalog is handed out.
//
// When the service serves from parts, a catalog it built drops p's sources from the cache, since
// the rpcs then read the parts.
func (s *DesignViewService) partCatalog(ctx context.Context, snap Snap, p partProducer, variant string) (proto.Message, error) {
	built := false
	build := func(ctx context.Context) (any, error) {
		if s.noBuild {
			if cat, err := s.manifestCatalog(ctx, snap, p, variant); cat != nil || err != nil {
				return cat, err
			}
		}
		if err := s.mayBuild(snap, p); err != nil {
			return nil, err
		}
		w := s.writeParts(ctx, nil)
		cat, err := p.produce(ctx, s, snap, variant, w.put)
		if err := errors.Join(err, w.wait()); err != nil {
			return nil, err
		}
		built = true
		return cat, nil
	}
	l, ok := LoaderOr(snap, s.loader).(*CachingLoader)
	var key string
	if ok {
		ok, key = l.key(p.name()+"parts", p.key(s, snap, variant), snap.Overlay.ReadOptions())
	}
	// A serve role may hold a corpus version ingest has not made a corpusFollower's parts at yet. It
	// serves the last ones the manifest names, and keeps none, so the cache never files them under the
	// newer version (agni issue 2501).
	if _, follows := p.(corpusFollower); follows && s.noBuild {
		ok = false
	}
	var v any
	var err error
	if ok {
		v, err = l.cache.getPersisted(ctx, key, &protoCodec{empty: p.newCatalog}, build)
	} else {
		v, err = build(ctx)
	}
	if err != nil {
		return nil, err
	}
	cat, _ := v.(proto.Message)
	if cat == nil {
		return nil, fmt.Errorf("%w: %w: %s", ErrNotFound, errNoCatalog, p.name())
	}
	if built && ok && s.fromParts {
		uri, layers := p.sources(snap, variant)
		l.cache.dropLayers(uri, layers...)
		if r, isR := p.(restorableSource); isR {
			if layer, src := r.restorable(snap); l.persisted(layer, src) {
				l.cache.dropLayers(src.String(), layer)
			}
		}
	}
	return cat, nil
}

// A restorableSource is a producer whose source the cache's persistent tier can restore, such as the
// parsed board. partCatalog drops the source too once the parts are written, but only when it is
// persisted, so the next reader restores it rather than parsing it again (agni issue 2297).
type restorableSource interface {
	restorable(snap Snap) (layer string, uri mounts.URI)
}

// errNoCatalog is partCatalog's answer for a design with nothing for the producer to read, such as a
// schematic with no board.
var errNoCatalog = errors.New("nothing to make parts from")

// DefaultPartCopyLevel is the brotli quality of a part's copy unless the host picks another
// (--part-copy-level, agni issue 2279). On the full pour board's 49 MB of parts, level 5 writes the
// same 6.2 MB as level 6 in three quarters of the time, about a second on one core.
const DefaultPartCopyLevel = 5

// partCopyWindow is the base-2 log of the copies' brotli window, 256 KiB. At brotli's own window for
// quality 5, 4 MiB, an encoder sets up about 150 MiB to compress a 4 MiB part, and over 256 KiB
// about 14 MiB. A part's repeats sit close together, so the pour board's 49 MB of parts compress to
// 5.77 MiB rather than 5.82, and the parts build peaks about 65 MiB lower (agni issue 2258).
const partCopyWindow = 18

// CopyEncoder is the brotli encoding the parts' copies are written in at DefaultPartCopyLevel,
// named "br". A host that hands the service a stage with WithCompressStage gives the stage this
// encoder, and may compress its other copies, such as cached answers, with the same one, so each
// worker keeps one encoder for both.
func CopyEncoder() compress.Encoder { return compress.Brotli(DefaultPartCopyLevel, partCopyWindow) }

// PartCopyEncoding is the name PartCopyEncoder gives its encoder on a compress.Stage. It is a lookup
// key on the stage alone: the copy is still stored and sent as the Content-Encoding "br".
const PartCopyEncoding = "br-parts"

// PartCopyEncoder is CopyEncoder at level, named PartCopyEncoding, for a host that puts the parts'
// copies on a stage beside an answer cache whose "br" encoder works at another level (agni issue
// 2279).
func PartCopyEncoder(level int) compress.Encoder {
	e := compress.Brotli(level, partCopyWindow)
	e.Name = PartCopyEncoding
	return e
}

// WithCompressStage has the service write its parts' brotli copies through stage, with the encoder
// stage holds under encoding. A host shares stage with anything else that compresses and sizes by
// how many encoders it may hold at once (agni issue 2258). The encoder must write brotli, since each
// copy is sent as "br", such as CopyEncoder under "br" or PartCopyEncoder under PartCopyEncoding. A
// stage without it fails each copy with compress.ErrUnknownEncoding. Without a stage, the service
// makes one of one worker with CopyEncoder on first use.
func (s *DesignViewService) WithCompressStage(stage *compress.Stage, encoding string) *DesignViewService {
	s.copies, s.copyEncoding = stage, encoding
	return s
}

// compressStage is the stage the service writes copies through, and the encoder's name on it.
func (s *DesignViewService) compressStage() (*compress.Stage, string) {
	s.copiesOnce.Do(func() {
		if s.copies == nil {
			s.copies = compress.NewStage(compress.StageOptions{Workers: 1, Encoders: []compress.Encoder{CopyEncoder()}})
			s.copyEncoding = partEncoding
		}
	})
	return s.copies, s.copyEncoding
}

// partWriter writes parts to the store as a producer makes them, and sends their brotli copies to
// the service's compression stage. A part waits in memory only until its copy is written, and put
// blocks while the stage's workers each have a copy of this build's, so at most that many parts are
// held. The copies are written before wait returns, so the first fetch of a part gets its copy. One
// worker takes the full pour board's copies about half a second longer than four fresh encoders did,
// and allocates 1.1 GB less.
type partWriter struct {
	ctx    context.Context
	store  PartStore
	copies *compress.Stage
	// encoding names the encoder on copies that writes the brotli copies.
	encoding string
	g        *errgroup.Group
	// keep, when set, picks the parts to write by hash, and the rest are passed over.
	keep func(hash string) bool
	// wrote names the parts written.
	wrote map[string]bool
}

// writeParts starts a partWriter over the service's store. A nil keep writes every part.
func (s *DesignViewService) writeParts(ctx context.Context, keep func(hash string) bool) *partWriter {
	g, gctx := errgroup.WithContext(ctx)
	copies, encoding := s.compressStage()
	g.SetLimit(copies.Stats().Workers)
	return &partWriter{ctx: gctx, store: s.Parts(), copies: copies, encoding: encoding, g: g, keep: keep, wrote: map[string]bool{}}
}

// put writes p, and starts its copy when its ref lists one.
func (w *partWriter) put(p designPart) error {
	if w.keep != nil && !w.keep(p.ref.GetHash()) {
		return nil
	}
	h, err := w.store.Put(w.ctx, bytes.NewReader(p.bytes))
	if err != nil {
		return err
	}
	if string(h) != p.ref.GetHash() {
		return fmt.Errorf("the part store keyed a %s part %s, want %s", partMessage(p.ref), h, p.ref.GetHash())
	}
	w.wrote[p.ref.GetHash()] = true
	if len(p.ref.GetEncodings()) > 0 {
		w.g.Go(func() error { return w.putCopy(p) })
	}
	return nil
}

// wait waits for the copies, and answers the first error any of them met.
func (w *partWriter) wait() error { return w.g.Wait() }

// putCopy writes p's brotli copy beside it, compressed by the stage.
func (w *partWriter) putCopy(p designPart) error {
	out, err := w.copies.Compress(w.ctx, w.encoding, p.bytes)
	if err != nil {
		return err
	}
	return w.store.PutEncoded(w.ctx, blobs.Hash(p.ref.GetHash()), partEncoding, bytes.NewReader(out))
}

// ensureParts puts back any part of cat the store lacks, made again by p from snap. A part snap no
// longer makes means a file changed under a catalog the cache still held, and is refused as stale.
func (s *DesignViewService) ensureParts(ctx context.Context, snap Snap, p partProducer, variant string, cat proto.Message) error {
	store := s.Parts()
	missing := map[string]bool{}
	for _, ref := range p.refs(cat) {
		ok, err := store.Has(ctx, blobs.Hash(ref.GetHash()))
		if err != nil {
			return err
		}
		if !ok {
			missing[ref.GetHash()] = true
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := s.mayBuild(snap, p); err != nil {
		return err
	}
	w := s.writeParts(ctx, func(h string) bool { return missing[h] })
	_, err := p.produce(ctx, s, snap, variant, w.put)
	if err := errors.Join(err, w.wait()); err != nil {
		return err
	}
	for h := range w.wrote {
		delete(missing, h)
	}
	if len(missing) > 0 {
		return s.stale("part", slices.Sorted(maps.Keys(missing))[0], "gone from the "+p.name()+"'s parts")
	}
	return nil
}

// openSnapPart opens one of p's parts of snap from the store, and makes it again from snap when the
// store lacks it.
func (s *DesignViewService) openSnapPart(ctx context.Context, snap Snap, p partProducer, variant, key string) (io.ReadCloser, error) {
	store := s.Parts()
	rc, err := store.Open(ctx, blobs.Hash(key))
	if err == nil || !errors.Is(err, blobs.ErrNotFound) {
		return rc, err
	}
	if err := s.mayBuild(snap, p); err != nil {
		return nil, err
	}
	w := s.writeParts(ctx, func(h string) bool { return h == key })
	_, err = p.produce(ctx, s, snap, variant, w.put)
	if err := errors.Join(err, w.wait()); err != nil {
		return nil, err
	}
	if !w.wrote[key] {
		return nil, s.stale("part", key, "gone from the "+p.name()+"'s parts")
	}
	return store.Open(ctx, blobs.Hash(key))
}

// readPart decodes one of p's parts of snap into m.
func (s *DesignViewService) readPart(ctx context.Context, snap Snap, p partProducer, variant string, ref *webapi.PartRef, m proto.Message) error {
	rc, err := s.openSnapPart(ctx, snap, p, variant, ref.GetHash())
	if err != nil {
		return err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return err
	}
	return proto.Unmarshal(b, m)
}

// preparedCatalog builds or restores p's catalog for variant of snap, puts back any part the store
// lost, and writes the catalog itself as a part, which a manifest names. It answers the catalog's ref
// and how many parts the catalog names.
func (s *DesignViewService) preparedCatalog(ctx context.Context, snap Snap, p partProducer, variant string) (*webapi.PartRef, []partItem, error) {
	cat, err := s.partCatalog(ctx, snap, p, variant)
	if err != nil {
		return nil, nil, err
	}
	if err := s.ensureParts(ctx, snap, p, variant, cat); err != nil {
		return nil, nil, err
	}
	part, err := newPart(cat)
	if err != nil {
		return nil, nil, err
	}
	w := s.writeParts(ctx, nil)
	if err := errors.Join(w.put(part), w.wait()); err != nil {
		return nil, nil, err
	}
	return part.ref, itemsOf(cat), nil
}

// GetParts answers the catalog of parts the request's kind names, with every part in the store and,
// under WithPartTokens, a token to fetch each (agni issues 2196 and 2240). A request that names no
// kind is INVALID_ARGUMENT.
func (s *DesignViewService) GetParts(ctx context.Context, req *webapi.GetPartsRequest) (*webapi.GetPartsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	switch k := req.GetKind().(type) {
	case *webapi.GetPartsRequest_Board:
		return s.boardPartsAnswer(ctx, snap, req.GetSnapshot())
	case *webapi.GetPartsRequest_Sheets:
		return s.sheetPartsAnswer(ctx, snap, k.Sheets)
	default:
		return nil, fmt.Errorf("%w: GetParts names no kind of parts", ErrInvalidArgument)
	}
}

// partTokens mints a token for each of refs, or none under no WithPartTokens. The expiry is rounded
// to half the TTL, so every call in one window mints the same token, a part's URL stays the same,
// and the browser's cache answers a reload. A token lives between half the TTL and the whole of it.
// PartTokens is partTokens for another service that hands out part links, such as DesignService's
// ListParts (agni issue 2265).
func (s *DesignViewService) PartTokens(refs []*webapi.PartRef) (map[string]string, error) {
	return s.partTokens(refs)
}

func (s *DesignViewService) partTokens(refs []*webapi.PartRef) (map[string]string, error) {
	if len(s.partTokenKey) == 0 {
		return nil, nil
	}
	exp := time.Now().Truncate(s.partTokenTTL / 2).Add(s.partTokenTTL)
	out := map[string]string{}
	for _, ref := range refs {
		t, err := blobs.MintToken(s.partTokenKey, blobs.Hash(ref.GetHash()), "", exp)
		if err != nil {
			return nil, err
		}
		out[ref.GetHash()] = t
	}
	return out, nil
}
