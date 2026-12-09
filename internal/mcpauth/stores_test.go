package mcpauth

import (
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/internal/records"
)

// A token one replica revokes is refused by another over the same store, until the token would have
// expired anyway (agni issue 2272).
func TestARevokedTokenIsRefusedOnEveryReplicaUntilItExpires(t *testing.T) {
	dir, err := records.NewDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	one, other := (&Stores{Records: dir}).Revoked(), (&Stores{Records: dir}).Revoked()
	if other.IsRevoked("jti-a") {
		t.Fatal("a token nobody revoked reads as revoked")
	}
	if err := one.Revoke("jti-a", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if !other.IsRevoked("jti-a") {
		t.Error("a token one replica revoked passes on another")
	}
	if err := one.Revoke("jti/b", time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if other.IsRevoked("jti/b") {
		t.Error("a revocation past the token's expiry still refuses it")
	}
}

// A record's name holds no character a file name refuses, such as a subject's colon on Windows, and
// two ids never share one (agni issue 2272).
func TestRecordNamesAreFileNamesAndDistinct(t *testing.T) {
	seen := map[string]string{}
	for _, id := range []string{"oidc:ada@example.com", "oidc_ada@example.com", "a/b", "a_b", "a.b", `a\b`} {
		k := recordKey(id)
		if strings.ContainsAny(k, `:/\*?"<>|.`) {
			t.Errorf("%q names its record %q, which a file name refuses", id, k)
		}
		if other, ok := seen[k]; ok {
			t.Errorf("%q and %q share the record %q", id, other, k)
		}
		seen[k] = id
	}
}
