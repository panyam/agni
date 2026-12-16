package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A pack's parts are resources under it, each kind with a service of its own: a library's BOM mapping,
// assignments and keys (agni issue 2638), and a rule set's edge classes, group kinds and asserts (agni
// issue 2647). The pack stays the versioned unit, so every write goes into one of its drafts and
// PackDraftService tries and commits it. A read names a draft to see the pack as the draft leaves it.

// sections reads and writes a pack's parts through its drafts. The services over one kind of pack
// share one, so writes to one draft from any of them take turns.
type sections struct {
	d  *PackDraftService
	mu sync.Mutex
}

func newSections(drafts *PackDraftService) *sections { return &sections{d: drafts} }

// draftOf checks that draft is one of pack's drafts.
func draftOf(pack, draft string) error {
	p, err := packOf(draft)
	if err != nil {
		return err
	}
	if p != pack {
		return fmt.Errorf("%w: draft %s is not a draft of %s", ErrInvalidArgument, draft, pack)
	}
	return nil
}

// readPack returns pack's config, as draft leaves it when draft is set.
func (s *sections) readPack(ctx context.Context, pack, draft string) (packConfig, error) {
	if !validDraftParent(pack) {
		return packConfig{}, fmt.Errorf("%w: %q is not libraries/{library} or rulesets/{rule_set}", ErrInvalidArgument, pack)
	}
	if draft == "" {
		return s.d.read(ctx, pack)
	}
	if err := draftOf(pack, draft); err != nil {
		return packConfig{}, err
	}
	d, err := s.d.drafts.Get(ctx, draft)
	if err != nil {
		return packConfig{}, err
	}
	base, err := s.d.base(ctx, pack, d.GetBaseHash())
	if err != nil {
		return packConfig{}, err
	}
	return apply(base, d.GetOperations())
}

// writePack adds the operations edit makes to draft, creating the draft from pack as it is now when it
// does not exist yet. edit reads the pack as the draft leaves it before this write. Either every
// operation applies or the draft is left as it was. It returns the pack as the draft now leaves it.
func (s *sections) writePack(ctx context.Context, pack, draft string, edit func(p packConfig) ([]*webapi.PackOperation, error)) (packConfig, error) {
	if draft == "" {
		return packConfig{}, fmt.Errorf("%w: a write to %s names no draft; name one of its drafts, %s/drafts/{draft}", ErrInvalidArgument, pack, pack)
	}
	if err := draftOf(pack, draft); err != nil {
		return packConfig{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	d, err := s.d.drafts.Get(ctx, draft)
	if errors.Is(err, ErrNotFound) {
		d, err = s.d.CreatePackDraft(ctx, &webapi.CreatePackDraftRequest{Parent: pack, DraftId: strings.TrimPrefix(draft, pack+"/drafts/")})
	}
	if err != nil {
		return packConfig{}, err
	}
	base, err := s.d.base(ctx, pack, d.GetBaseHash())
	if err != nil {
		return packConfig{}, err
	}
	cur, err := apply(base, d.GetOperations())
	if err != nil {
		return packConfig{}, err
	}
	ops, err := edit(cur)
	if err != nil {
		return packConfig{}, err
	}
	all := append(slices.Clone(d.GetOperations()), ops...)
	next, err := apply(base, all)
	if err != nil {
		return packConfig{}, err
	}
	d.Operations, d.UpdateTime = all, timestamppb.New(s.d.now())
	if err := s.d.drafts.Put(ctx, d); err != nil {
		return packConfig{}, err
	}
	return next, nil
}

// merged returns cur with the fields paths name taken from in. A path is root, which takes all of in,
// or root.<field>, which takes that field, cleared when in leaves it unset. No paths takes all of in.
func merged[M proto.Message](cur, in M, root string, paths []string) (M, error) {
	if len(paths) == 0 || slices.Contains(paths, root) {
		return proto.Clone(in).(M), nil
	}
	out := proto.Clone(cur).(M)
	src, dst := in.ProtoReflect(), out.ProtoReflect()
	for _, p := range paths {
		name, ok := strings.CutPrefix(p, root+".")
		f := dst.Descriptor().Fields().ByName(protoreflect.Name(name))
		if !ok || f == nil {
			return out, fmt.Errorf("%w: update_mask path %q; want %s or %s.<field>", ErrInvalidArgument, p, root, root)
		}
		if src.Has(f) {
			dst.Set(f, src.Get(f))
		} else {
			dst.Clear(f)
		}
	}
	return out, nil
}

// sameBatch checks that one request of a batch names a child of the batch's parent, and the batch's
// draft or none.
func sameBatch(parent, draft, name, reqDraft string) error {
	if !strings.HasPrefix(name, parent+"/") {
		return fmt.Errorf("%w: %s is not in %s", ErrInvalidArgument, name, parent)
	}
	if reqDraft != "" && reqDraft != draft {
		return fmt.Errorf("%w: a request names draft %s in a batch writing %s", ErrInvalidArgument, reqDraft, draft)
	}
	return nil
}
