// Package mcpauth makes agni the OAuth authorization server for /mcp (agni issue 2272). An MCP
// client registers itself, sends the person to agni's own sign-in, and gets a token bound to /mcp.
// oneauth does the protocol. This package wires it to agni's sign-in and stores.
package mcpauth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/panyam/oneauth/core"
	"github.com/panyam/oneauth/keys"

	"github.com/panyam/agni/internal/records"
)

// Stores are where the authorization server keeps what outlives a request. A host builds them from
// --store, so a client registered on one replica signs in on any other.
type Stores struct {
	// Apps are the clients that registered through DCR.
	Apps core.AppRegistrationStore
	// Keys holds a registered client's own keys, such as a confidential client's secret.
	Keys keys.KeyStorage
	// Codes are the authorization codes /authorize hands out, until /token redeems them.
	Codes core.AuthorizationCodeStore
	// Refresh are the refresh tokens, each in a family a reused token revokes whole.
	Refresh core.RefreshTokenStore
	// Consent remembers a person's approval of a client, so a second sign-in asks again only once it
	// lapses.
	Consent core.ConsentStore
	// Records holds the revoked access tokens and each person's sign-in claims (see Revoked and
	// Claims).
	Records records.Store
}

// Revoked is the blacklist of access tokens revoked before they expire, kept in s.Records so every
// replica refuses one at once. oneauth's own blacklist lives in one process.
func (s *Stores) Revoked() core.TokenBlacklist { return blacklist{records.Sub(s.Records, "revoked")} }

// blacklist keeps one record per revoked token, named by its jti and holding its expiry. A record
// past its expiry no longer revokes anything, and IsRevoked deletes it when it reads one.
type blacklist struct{ store records.Store }

var _ core.TokenBlacklist = blacklist{}

// Revoke records jti as revoked until expiry.
func (b blacklist) Revoke(jti string, expiry time.Time) error {
	if jti == "" {
		return errors.New("mcpauth: a token with no jti can't be revoked")
	}
	body, err := json.Marshal(expiry.UTC())
	if err != nil {
		return err
	}
	return b.store.Put(context.Background(), recordKey(jti), body)
}

// IsRevoked reports whether jti was revoked and hasn't yet expired. A store it can't read revokes
// nothing, since a refusal there would lock every client out on a store outage.
func (b blacklist) IsRevoked(jti string) bool {
	ctx := context.Background()
	body, err := b.store.Get(ctx, recordKey(jti))
	if err != nil {
		return false
	}
	var expiry time.Time
	if json.Unmarshal(body, &expiry) != nil {
		return false
	}
	if time.Now().After(expiry) {
		_ = b.store.Delete(ctx, recordKey(jti))
		return false
	}
	return true
}

// recordKey names id's record: the hex of its SHA-256. A subject such as oidc:ada@example.com or a
// jti may hold a character no file name takes, such as a colon on Windows, and a name made by
// replacing those would give two ids one record.
func recordKey(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
}
