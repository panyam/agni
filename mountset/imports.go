package mountset

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/panyam/goapplib/storage/connections"
	"github.com/panyam/goapplib/storage/mounts"
	"golang.org/x/oauth2"

	"github.com/panyam/agni/service"
)

// importMountPrefix starts the name of each mount ImportMount makes.
const importMountPrefix = "import-"

// owner is the subject whose connections ctx's caller reads through: the caller's own, or
// Config.AnonymousOwner for a caller with no subject.
func (t *Table) owner(ctx context.Context) string {
	if s := service.CallerFrom(ctx).Subject; s != "" {
		return s
	}
	return t.anonymousOwner
}

// ImportMount makes a mount over source at ref for one import, for service.Importer (agni issue
// 2036). It reads through the caller's own GitHub connection that reads source, as CanRead finds
// it, and names the caller as the mount's connection owner, so no one else can open it. List leaves
// it out, and release deletes it. An operator's grant gives no token, so a caller with a grant and
// no connection of their own gets service.ErrNeedsConnection, as one with no connection does.
func (t *Table) ImportMount(ctx context.Context, source, ref string) (service.ImportedMount, func(), error) {
	owner := t.owner(ctx)
	if owner == "" || t.svc == nil || t.blobs == nil {
		return service.ImportedMount{}, nil, service.ErrNeedsConnection
	}
	vctx := connections.WithViewer(ctx, owner)
	id, err := t.svc.CanRead(vctx, source)
	switch {
	case err == nil && id == connections.GrantedBySource:
		return service.ImportedMount{}, nil, service.ErrGrantNoImport
	case errors.Is(err, connections.ErrNoAccess), errors.Is(err, connections.ErrReconnect):
		return service.ImportedMount{}, nil, service.ErrNeedsConnection
	case err != nil:
		return service.ImportedMount{}, nil, service.ConnectionErr(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := importMountPrefix + hex.EncodeToString(b)
	m, err := t.reg.Create(vctx, mounts.Mount{Name: name, Kind: mounts.KindGitHub, Source: source, Ref: ref, Mode: mounts.ModeSnapshot, Connection: id, ConnectionOwner: owner})
	if err != nil {
		return service.ImportedMount{}, nil, service.ConnectionErr(Err(err))
	}
	release := func() { _ = t.DeleteMount(context.WithoutCancel(ctx), name) }
	if !Lazy(m) {
		if _, err := t.reg.HostPath(vctx, mounts.URI{Mount: name}); err != nil {
			release()
			return service.ImportedMount{}, nil, Err(err)
		}
	}
	return service.ImportedMount{Name: name, Commit: m.Version, Reader: owner}, release, nil
}

var _ service.Importer = (*Table)(nil)

// SaveConnected keeps the token GitHub issued when ctx's caller connected GitHub as login, as their
// own connection, and returns its id (agni issue 2036). It is SaveSignedIn for a person who signed in
// some other way, or for no one on a server that signs no one in, where the connection belongs to
// Config.AnonymousOwner. A caller the server can't name is ErrFailedPrecondition.
func (t *Table) SaveConnected(ctx context.Context, login string, tok *oauth2.Token) (string, error) {
	owner := t.owner(ctx)
	if owner == "" {
		return "", fmt.Errorf("%w: sign in before connecting GitHub", service.ErrFailedPrecondition)
	}
	return t.SaveSignedIn(ctx, owner, login, tok)
}
