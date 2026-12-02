package sqlrecords

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OpenSQLite opens the sqlite database at path, creating it (mode 0600) and its folder if absent. It uses a
// pure-Go driver, since agni builds with CGO_ENABLED=0. The database runs in WAL mode, so readers
// don't wait on a writer, and takes its write lock at BEGIN (_txlock=immediate) with a ten-second
// busy timeout, so two writers queue rather than fail with "database is locked". goapplib's GORM
// store needs the same (its storage/CLAUDE.md).
func OpenSQLite(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, err
	}
	// The database holds connection records, sealed tokens and token hashes, so a new one is the
	// owner's alone, as the folder store's files are. SQLite gives its -wal and -shm files the
	// database's mode.
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600) // #nosec G304 -- the operator's --store path
	if err != nil {
		return nil, err
	}
	f.Close()
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(10000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Set("_txlock", "immediate")
	db, err := gorm.Open(sqlite.Open("file:"+path+"?"+q.Encode()), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return nil, fmt.Errorf("sqlite %s: %w", path, err)
	}
	return db, nil
}

// OpenPostgres opens the postgres database dsn names, a postgres:// URL or a key=value string as
// pgx reads them. The password comes from PGPASSWORD or a passfile, as libpq's do, so it never
// sits on a command line. WithPassword replaces that with a password fetched for each new
// connection. The pure-Go pgx driver needs no cgo either.
func OpenPostgres(dsn string, opts ...PostgresOption) (*gorm.DB, error) {
	var o postgresOptions
	for _, f := range opts {
		f(&o)
	}
	dialector := postgres.Open(dsn)
	if o.password != nil {
		cfg, err := pgx.ParseConfig(dsn)
		if err != nil {
			return nil, fmt.Errorf("postgres: %w", err)
		}
		password := o.password
		sqlDB := stdlib.OpenDB(*cfg, stdlib.OptionBeforeConnect(func(ctx context.Context, c *pgx.ConnConfig) error {
			p, err := password(ctx)
			if err != nil {
				return fmt.Errorf("postgres password: %w", err)
			}
			c.Password = p
			return nil
		}))
		// An open connection outlives its token, and a new one needs a current token. Retiring
		// each connection before a token's hour is up keeps a long-idle pool from holding one
		// whose token the server would refuse on a reconnect.
		sqlDB.SetConnMaxLifetime(TokenConnLifetime)
		dialector = postgres.New(postgres.Config{Conn: sqlDB})
	}
	db, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	return db, nil
}

// TokenConnLifetime is how long a connection opened WithPassword lives before the pool retires
// it. An Entra ID access token lasts about an hour, so this sits under it.
const TokenConnLifetime = 45 * time.Minute

// PostgresOption sets one of OpenPostgres's optional settings.
type PostgresOption func(*postgresOptions)

type postgresOptions struct {
	password func(context.Context) (string, error)
}

// WithPassword makes every new connection in the pool sign in with the password fetch returns at
// that moment, such as a short-lived access token (agni issue 2031). It replaces PGPASSWORD and the
// passfile, and keeps the DSN's user as written. An error from fetch fails that connection.
func WithPassword(fetch func(context.Context) (string, error)) PostgresOption {
	return func(o *postgresOptions) { o.password = fetch }
}
