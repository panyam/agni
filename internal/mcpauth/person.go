package mcpauth

import (
	"context"
	"errors"
	"io/fs"
	"sort"
	"time"

	"github.com/panyam/oneauth/core"
)

// Session is one MCP client a person signed in, as its live refresh token records it.
type Session struct {
	ClientID  string
	CreatedAt time.Time
	ExpiresAt time.Time
}

// Sessions are the MCP clients subject has signed in and not since revoked, oldest first.
func (s *Stores) Sessions(ctx context.Context, subject string) ([]Session, error) {
	got, err := s.Refresh.GetSubjectTokens(ctx, &core.GetSubjectTokensRequest{Subject: subject})
	if err != nil {
		return nil, err
	}
	var out []Session
	for _, t := range got.Tokens {
		if t.RevokedAt != nil || time.Now().After(t.ExpiresAt) {
			continue
		}
		out = append(out, Session{ClientID: t.ClientID, CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// RevokePerson ends every MCP client's access for subject: their refresh tokens stop working, the
// access tokens those issued are refused at once on every replica, their approvals of clients are
// forgotten, so a client must ask them again, and the claims kept from their last sign-in go. It
// returns how many access tokens it revoked.
func (s *Stores) RevokePerson(ctx context.Context, subject string) (int, error) {
	got, err := s.Refresh.RevokeSubjectTokens(ctx, &core.RevokeSubjectTokensRequest{Subject: subject})
	if err != nil {
		return 0, err
	}
	core.BlacklistIssuedAccessTokens(s.Revoked(), got.AccessTokens)
	if lister, ok := s.Consent.(core.ConsentLister); ok {
		grants, err := lister.ListConsents(ctx, &core.ListConsentsRequest{Subject: subject})
		if err != nil {
			return len(got.AccessTokens), err
		}
		for _, g := range grants.Grants {
			if _, err := s.Consent.RevokeConsent(ctx, &core.RevokeConsentRequest{Subject: subject, ClientID: g.ClientID}); err != nil {
				return len(got.AccessTokens), err
			}
		}
	}
	if err := s.Records.Delete(ctx, "claims/"+claimsKey(subject)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return len(got.AccessTokens), err
	}
	return len(got.AccessTokens), nil
}
