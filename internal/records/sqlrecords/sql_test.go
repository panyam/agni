package sqlrecords_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/records/sqlrecords"
)

func TestSQLContract(t *testing.T) {
	recordstest.Run(t, func(t *testing.T) records.Store {
		return recordstest.NewSQL(t, filepath.Join(t.TempDir(), "agni.db"))
	})
}

// Two servers opening one database file see each other's records, and a create stays exclusive
// across them.
func TestSQLShared(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agni.db")
	a, b := recordstest.NewSQL(t, path), recordstest.NewSQL(t, path)
	ctx := context.Background()
	if err := a.Create(ctx, "p/x.json", []byte("from a")); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Get(ctx, "p/x.json"); err != nil || string(got) != "from a" {
		t.Fatalf("b reads %q, %v", got, err)
	}
	if err := b.Create(ctx, "p/x.json", nil); err == nil {
		t.Fatal("b created a key a holds")
	}
}

// OpenSQLite's pragmas reach the driver. A DSN parameter the driver doesn't know is dropped
// silently, and concurrent writers then fail with "database is locked".
func TestOpenSQLitePragmas(t *testing.T) {
	dir := t.TempDir()
	db, err := sqlrecords.OpenSQLite(filepath.Join(dir, "sub", "agni.db"))
	if err != nil {
		t.Fatal(err)
	}
	// Closed before t.TempDir's cleanup, since Windows can't delete an open file.
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	})
	var mode string
	var busy int
	db.Raw("PRAGMA journal_mode").Scan(&mode)
	db.Raw("PRAGMA busy_timeout").Scan(&busy)
	if mode != "wal" || busy != 10000 {
		t.Fatalf("journal_mode %q, busy_timeout %d; want wal, 10000", mode, busy)
	}
	if err := db.Exec("CREATE TABLE t (x)").Error; err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		for _, f := range []string{"agni.db", "agni.db-wal"} {
			info, err := os.Stat(filepath.Join(dir, "sub", f))
			if err != nil {
				t.Fatal(err)
			}
			if m := info.Mode().Perm(); m != 0o600 {
				t.Errorf("%s has mode %v; want 0600, since it holds token hashes", f, m)
			}
		}
	}
}

// The same contract on postgres, when AGNI_TEST_POSTGRES names one (make test-stores starts it).
func TestPostgresContract(t *testing.T) {
	if os.Getenv(recordstest.PostgresEnv) == "" {
		t.Skipf("%s names no postgres; make test-stores runs this", recordstest.PostgresEnv)
	}
	t.Setenv(recordstest.BackendEnv, "postgres")
	recordstest.Run(t, func(t *testing.T) records.Store { return recordstest.New(t) })
}

// A pool opened WithPassword signs each new connection in with the password fetched at that moment,
// so it keeps working after the server stops taking the first one, as when an Entra ID token
// expires (agni issue 2031).
func TestPostgresPasswordPerConnection(t *testing.T) {
	base := os.Getenv(recordstest.PostgresEnv)
	if base == "" {
		t.Skipf("%s names no postgres; make test-stores runs this", recordstest.PostgresEnv)
	}
	admin, err := sqlrecords.OpenPostgres(base)
	if err != nil {
		t.Fatal(err)
	}
	role := fmt.Sprintf("agni_pw_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE ROLE " + role + " LOGIN PASSWORD 'token-1'").Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		admin.Exec("DROP ROLE IF EXISTS " + role)
		if sqlDB, err := admin.DB(); err == nil {
			sqlDB.Close()
		}
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.User(role)
	dsn := u.String()
	t.Setenv("PGPASSWORD", "")

	var mu sync.Mutex
	current, fetches := "token-1", 0
	db, err := sqlrecords.OpenPostgres(dsn, sqlrecords.WithPassword(func(context.Context) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		fetches++
		return current, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("first connection: %v", err)
	}

	if err := admin.Exec("ALTER ROLE " + role + " PASSWORD 'token-2'").Error; err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	current = "token-2"
	mu.Unlock()
	// No idle connections, so the next query dials a new one.
	sqlDB.SetMaxIdleConns(0)
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("a new connection after the password changed: %v", err)
	}
	mu.Lock()
	n := fetches
	mu.Unlock()
	if n < 2 {
		t.Fatalf("fetched the password %d times; want one per new connection", n)
	}

	// The positive control: the server refuses the old password, so the ping above signed in with
	// the new one.
	if _, err := sqlrecords.OpenPostgres(dsn, sqlrecords.WithPassword(func(context.Context) (string, error) {
		return "token-1", nil
	})); err == nil {
		t.Fatal("the server took the old password; this test can't tell a fetch per connection from one at start")
	}
}
