package mcpauth

import (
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
