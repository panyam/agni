package sqlschema_test

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/records/sqlrecords"
	"github.com/panyam/agni/internal/sqlschema"
)

func TestLockOnSQLiteJustRunsFn(t *testing.T) {
	db, err := sqlrecords.OpenSQLite(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	// Windows can't remove the test's folder while the database file is open.
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			s.Close()
		}
	})
	want := errors.New("from fn")
	if err := sqlschema.Lock(db, func() error { return want }); err != want {
		t.Fatalf("Lock = %v, want fn's error", err)
	}
}

// postgres makes a fresh schema in AGNI_TEST_POSTGRES and returns the URL that reads it.
func postgres(t *testing.T) string {
	t.Helper()
	if os.Getenv(recordstest.PostgresEnv) == "" {
		t.Skipf("%s names no postgres; make test-stores runs this", recordstest.PostgresEnv)
	}
	t.Setenv(recordstest.BackendEnv, "postgres")
	return recordstest.StoreURL(t, t.TempDir())
}

// open gives each caller its own pool on one schema, as each server would have.
func open(t *testing.T, url string) *gorm.DB {
	t.Helper()
	db, err := sqlrecords.OpenPostgres(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if s, err := db.DB(); err == nil {
			s.Close()
		}
	})
	return db
}

func TestLockOnPostgresWaitsForTheHolder(t *testing.T) {
	url := postgres(t)
	a, b := open(t, url), open(t, url)

	held, release := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = sqlschema.Lock(a, func() error { close(held); <-release; return nil })
	}()
	<-held

	entered := make(chan struct{})
	go func() { _ = sqlschema.Lock(b, func() error { close(entered); return nil }) }()
	select {
	case <-entered:
		t.Fatal("a second Lock ran while the first still held it")
	case <-time.After(300 * time.Millisecond):
	}
	close(release)
	wg.Wait()
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("a second Lock never ran after the first let go")
	}
}

type widget struct {
	ID   string `gorm:"primaryKey"`
	Name string
}

// Eight servers migrating one fresh schema at once all succeed. Without the lock, most runs see
// SQLSTATE 23505 on pg_type_typname_nsp_index.
func TestMigrateOnPostgresFromManyServersAtOnce(t *testing.T) {
	url := postgres(t)
	const servers = 8
	dbs := make([]*gorm.DB, servers)
	for i := range dbs {
		dbs[i] = open(t, url)
	}
	start := make(chan struct{})
	errs := make(chan error, servers)
	for _, db := range dbs {
		go func() { <-start; errs <- sqlschema.Migrate(db, &widget{}) }()
	}
	close(start)
	for range servers {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}
