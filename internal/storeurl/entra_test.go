package storeurl

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/panyam/oneauth/core"

	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/records/sqlrecords"
)

// fakeCredential hands out token for the Postgres scope and counts the requests.
type fakeCredential struct {
	mu     sync.Mutex
	token  string
	scopes [][]string
}

func (f *fakeCredential) GetToken(_ context.Context, o policy.TokenRequestOptions) (azcore.AccessToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scopes = append(f.scopes, o.Scopes)
	return azcore.AccessToken{Token: f.token, ExpiresOn: time.Now().Add(time.Hour)}, nil
}

func TestPostgresDSNTakesAzureAuth(t *testing.T) {
	for _, tc := range []struct {
		store, dsn string
		entra      bool
	}{
		{"postgres://agni@db/agni?sslmode=require", "postgres://agni@db/agni?sslmode=require", false},
		{"postgres://grp@db:5432/agni?azure_auth=entra&search_path=agni&sslmode=require", "postgres://grp@db:5432/agni?search_path=agni&sslmode=require", true},
	} {
		dsn, entra, err := postgresDSN(tc.store)
		if err != nil || dsn != tc.dsn || entra != tc.entra {
			t.Errorf("postgresDSN(%q) = %q, %v, %v; want %q, %v", tc.store, dsn, entra, err, tc.dsn, tc.entra)
		}
	}
	for _, tc := range []struct{ store, want string }{
		{"postgres://grp@db/agni?azure_auth=workload", "azure_auth takes entra"},
		{"postgres://db/agni?azure_auth=entra", "names no user"},
		{"postgres://grp:hunter2@db/agni?azure_auth=entra", "names a password"},
	} {
		_, _, err := postgresDSN(tc.store)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("postgresDSN(%q) = %v; want an error naming %q", tc.store, err, tc.want)
		}
	}
}

// A store on a role that can create tables only in the schema its search_path names, signed in with
// an Entra ID token, opens and migrates every table agni keeps (agni issue 2031). Azure's Flexible
// Servers give an application role no CREATE on the database, and Postgres 15 and later give it
// none in public.
func TestOpenAsAnEntraRoleWithOneSchema(t *testing.T) {
	base := os.Getenv(recordstest.PostgresEnv)
	if base == "" {
		t.Skip("no postgres; make test-stores runs this")
	}
	admin, err := sqlrecords.OpenPostgres(base)
	if err != nil {
		t.Fatal(err)
	}
	// Roles belong to the whole Postgres server, and make test-stores runs each backend's tests at
	// once against one server. The process id keeps two runs started in the same microsecond apart.
	id := fmt.Sprintf("%d_%d", os.Getpid(), time.Now().UnixNano())
	role, schema, closed := "agni_entra_"+id, "agni_app_"+id, "agni_ro_"+id
	t.Cleanup(func() {
		admin.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE")
		admin.Exec("DROP SCHEMA IF EXISTS " + closed + " CASCADE")
		admin.Exec("DROP ROLE IF EXISTS " + role)
		if sqlDB, err := admin.DB(); err == nil {
			sqlDB.Close()
		}
	})
	for _, q := range []string{
		"CREATE ROLE " + role + " LOGIN PASSWORD 'entra-token'",
		"CREATE SCHEMA " + schema,
		"GRANT USAGE, CREATE ON SCHEMA " + schema + " TO " + role,
		"CREATE SCHEMA " + closed,
		"GRANT USAGE ON SCHEMA " + closed + " TO " + role,
	} {
		if err := admin.Exec(q).Error; err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	var canCreate, inPublic bool
	if err := admin.Raw("SELECT has_database_privilege(?, current_database(), 'CREATE')", role).Scan(&canCreate).Error; err != nil || canCreate {
		t.Fatalf("the role can create schemas (%v, %v); the test needs one that can't", canCreate, err)
	}
	if err := admin.Raw("SELECT has_schema_privilege(?, 'public', 'CREATE')", role).Scan(&inPublic).Error; err != nil || inPublic {
		t.Skipf("the role can create in public (%v, %v), as before Postgres 15; make test-stores runs 17", inPublic, err)
	}
	t.Setenv("PGPASSWORD", "")
	storeURL := func(searchPath string) string {
		u, err := url.Parse(base)
		if err != nil {
			t.Fatal(err)
		}
		u.User = url.User(role)
		q := u.Query()
		q.Set("search_path", searchPath)
		q.Set("azure_auth", "entra")
		u.RawQuery = q.Encode()
		return u.String()
	}

	cred := &fakeCredential{token: "entra-token"}
	st, _, err := Open(storeURL(schema), "", WithAzureCredential(cred))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.Sub("projects").Put(t.Context(), "p.json", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	if _, err := st.TableStores(); err != nil {
		t.Fatalf("TableStores: %v", err)
	}
	keys, err := st.Tokens()
	if err != nil {
		t.Fatalf("Tokens: %v", err)
	}
	if _, err := keys.ListSubjectAPIKeys(t.Context(), &core.ListSubjectAPIKeysRequest{Subject: "nobody"}); err != nil {
		t.Fatalf("tokens on a fresh store: %v", err)
	}
	if _, err := st.Accounts(); err != nil {
		t.Fatalf("Accounts: %v", err)
	}
	var tables int64
	admin.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = ?", schema).Scan(&tables)
	if tables < 6 {
		t.Errorf("%d tables in %s; want agni's records, mounts, generations, connections, user tokens, API keys and channels", tables, schema)
	}
	cred.mu.Lock()
	if len(cred.scopes) == 0 || len(cred.scopes[0]) != 1 || cred.scopes[0][0] != entraScope {
		t.Errorf("asked for tokens with scopes %v; want [%s]", cred.scopes, entraScope)
	}
	cred.mu.Unlock()

	// The positive control: a schema the role can't create in fails the open, so the open above
	// migrated into the one schema it may write.
	if st2, _, err := Open(storeURL(closed), "", WithAzureCredential(cred)); err == nil {
		st2.Close()
		t.Fatalf("Open made tables in %s, where the role has no CREATE", closed)
	}
}
