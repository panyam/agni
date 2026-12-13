package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// A pinned version keeps one version of a library or a rule set past the startup sweep (agni issue
// 2434). It is named by the record's id and the start of its hash, "libraries/mb@3f2a9c1b7d0e", and
// it reads as the record read when it was pinned. A frozen design reads its libraries this way, and a
// check can name a pinned rule set to run the rules a board shipped with. A version takes no write.

// versionLen is how many hex digits of a hash name a version, as a view's folder does.
const versionLen = 12

var versionPattern = regexp.MustCompile(`^[0-9a-f]{12}$`)

// PackVersion is the version a record's hash names, "3f2a9c1b7d0e" for "sha256:3f2a9c1b7d0e...".
func PackVersion(hash string) string {
	h := strings.TrimPrefix(hash, "sha256:")
	if len(h) > versionLen {
		h = h[:versionLen]
	}
	return h
}

// SplitVersion splits an id naming a pinned version, "mb@3f2a9c1b7d0e", into the record's id and
// the version. An id naming the record itself returns an empty version.
func SplitVersion(id string) (base, version string) {
	base, version, _ = strings.Cut(id, "@")
	return base, version
}

// ValidVersion reports whether v can name a version: twelve lowercase hex digits.
func ValidVersion(v string) bool { return versionPattern.MatchString(v) }

// Pin keeps the version of the record name names that hash names, and returns the version's name,
// "libraries/mb@3f2a9c1b7d0e". Pinning a version already kept returns it. The record must hold that
// version now, since an earlier one's config is gone: a record that moved on is
// FAILED_PRECONDITION. A name that already names a version returns itself once it is found.
func (s *KeptService) Pin(ctx context.Context, name, hash string) (string, error) {
	id, ok := s.kind.id(name)
	if !ok {
		return "", s.kind.badName(name)
	}
	if s.store == nil {
		return "", s.kind.noStore()
	}
	if _, v := SplitVersion(id); v != "" {
		if _, err := s.store.Record(ctx, id); err != nil {
			return "", err
		}
		return name, nil
	}
	p, err := s.store.Pin(ctx, id, PackVersion(hash))
	if err != nil {
		return "", fmt.Errorf("pinning %s: %w", name, err)
	}
	return p.GetName(), nil
}
