package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/spf13/cobra"

	"github.com/panyam/oneauth/core"

	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/storeurl"
)

// tokenCmd makes, lists and revokes the tokens an `agni serve --auth tokens` checks (agni issue
// 1627). It works on the --store directly rather than through the server, so making a token
// takes access to the server's machine, and no API call can make one.
func tokenCmd() *cobra.Command {
	var storeURL string
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Make, list and revoke the tokens an agni serve --auth tokens accepts",
		Long: `token manages the tokens a shared agni serve checks, kept in its --store. Run it on the
server's machine, with the same --store the server was started with. A token's name is who it is
for, a person or a tool, and the server records it as the caller on what it stores, such as a
review run.

  agni token create alice --store file:///srv/agni/meta
  agni token ls --store file:///srv/agni/meta
  agni token revoke oa_3f2c... --store file:///srv/agni/meta

create prints the token once. The store keeps only its hash. A revoked token stops working within
a minute, since the server trusts a token it checked for that long.

A command with --remote sends the token in AGNI_TOKEN. Without it, the command sends the token agni
login kept for that server.`,
	}
	cmd.PersistentFlags().StringVar(&storeURL, "store", "", "the --store of the agni serve these tokens are for, such as file:///srv/agni/meta, sqlite:///srv/agni.db, postgres://agni@db/agni or datastore://project?namespace=agni (required)")
	// store opens --store's tokens, and closes the store when cmd ends, so a database connection or a
	// Datastore client isn't left open.
	open := func(cmd *cobra.Command) (*storeurl.Store, error) {
		if storeURL == "" {
			return nil, fmt.Errorf("agni token needs --store, the same one the server was started with")
		}
		st, _, err := storeurl.Open(storeURL, "")
		if err != nil {
			return nil, err
		}
		cmd.PostRunE = func(*cobra.Command, []string) error { return st.Close() }
		return st, nil
	}
	store := func(cmd *cobra.Command) (authgate.Keys, error) {
		st, err := open(cmd)
		if err != nil {
			return nil, err
		}
		return st.Tokens()
	}

	create := &cobra.Command{
		Use:   "create <name>",
		Short: "Make a token for a person or a tool, and print it once",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store(cmd)
			if err != nil {
				return err
			}
			resp, err := s.CreateAPIKey(cmd.Context(), &core.CreateAPIKeyRequest{Subject: args[0], Name: args[0]})
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), resp.FullKey)
			fmt.Fprintf(cmd.ErrOrStderr(), "made token %s for %s; it is shown only this once\n", resp.APIKey.KeyID, args[0])
			return nil
		},
	}

	var person string
	ls := &cobra.Command{
		Use:   "ls",
		Short: "List the tokens, newest first, each with its id, who it is for, and when it was made",
		Long: `ls lists the tokens, newest first, each with its id, who it is for, when it was made and
whether it is revoked. With --person it lists that person's tokens alone, then each MCP client they
signed in, with when its access ends unless they sign in again (agni issue 2272).`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			st, err := open(cmd)
			if err != nil {
				return err
			}
			s, err := st.Tokens()
			if err != nil {
				return err
			}
			keys, err := authgate.List(cmd.Context(), s)
			if err != nil {
				return err
			}
			if person != "" {
				keys = slices.DeleteFunc(keys, func(k *core.APIKey) bool { return k.Subject != person })
				defer func() {
					auth, err := st.MCPAuth()
					if err != nil {
						return
					}
					sessions, _ := auth.Sessions(cmd.Context(), person)
					for _, x := range sessions {
						fmt.Fprintf(cmd.OutOrStdout(), "mcp\t%s\t%s\tuntil %s\n", x.ClientID, x.CreatedAt.UTC().Format(time.RFC3339), x.ExpiresAt.UTC().Format(time.RFC3339))
					}
				}()
			}
			for _, k := range keys {
				state := "active"
				if k.Revoked {
					state = "revoked"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", k.KeyID, k.Subject, k.CreatedAt.UTC().Format(time.RFC3339), state)
			}
			return nil
		},
	}

	var revokePerson string
	revoke := &cobra.Command{
		Use:   "revoke <id> | --person <subject>",
		Short: "Revoke a token by the id agni token ls shows, or everything a person holds",
		Long: `revoke revokes one token by the id agni token ls shows. With --person it revokes every token
the person holds, their sign-in sessions included, and ends every MCP client's access for them: the
client's refresh tokens stop working, and its access tokens are refused at once (agni issue 2272).
The person can sign in again, and a client must ask them again.`,
		Args: func(cmd *cobra.Command, args []string) error {
			if revokePerson != "" {
				return cobra.NoArgs(cmd, args)
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if revokePerson != "" {
				return revokeAPerson(cmd, open, revokePerson)
			}
			s, err := store(cmd)
			if err != nil {
				return err
			}
			if _, err := s.RevokeAPIKey(cmd.Context(), &core.RevokeAPIKeyRequest{KeyID: args[0]}); err != nil {
				return fmt.Errorf("revoke %s: %w", args[0], err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "revoked %s\n", args[0])
			return nil
		},
	}

	ls.Flags().StringVar(&person, "person", "", "list only this person's tokens, such as oidc:ada@example.com, then the MCP clients they signed in")
	revoke.Flags().StringVar(&revokePerson, "person", "", "revoke every token this person holds, such as oidc:ada@example.com, and every MCP client's access for them")
	cmd.AddCommand(create, ls, revoke)
	return cmd
}

// revokeAPerson revokes every token subject holds and every MCP client's access for them.
func revokeAPerson(cmd *cobra.Command, open func(*cobra.Command) (*storeurl.Store, error), subject string) error {
	st, err := open(cmd)
	if err != nil {
		return err
	}
	keys, err := st.Tokens()
	if err != nil {
		return err
	}
	held, err := keys.ListSubjectAPIKeys(cmd.Context(), &core.ListSubjectAPIKeysRequest{Subject: subject})
	if err != nil {
		return err
	}
	tokens := 0
	for _, k := range held.APIKeys {
		if k.Revoked {
			continue
		}
		if _, err := keys.RevokeAPIKey(cmd.Context(), &core.RevokeAPIKeyRequest{KeyID: k.KeyID}); err != nil {
			return fmt.Errorf("revoke %s: %w", k.KeyID, err)
		}
		tokens++
	}
	auth, err := st.MCPAuth()
	if err != nil {
		return err
	}
	access, err := auth.RevokePerson(cmd.Context(), subject)
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "revoked %d token(s) and %d MCP access token(s) of %s\n", tokens, access, subject)
	return nil
}
