// Package sqlschema creates agni's tables in a SQL database without racing other servers that
// start at the same moment (agni issue 2369).
//
// Imagine three replicas starting together on a fresh postgres database. Each runs GORM's
// AutoMigrate, which sends CREATE TABLE IF NOT EXISTS. Postgres checks "if not exists" before it
// takes any lock, so two replicas both go on to create the table. The slower one fails with
// SQLSTATE 23505 on pg_type_typname_nsp_index and exits, and Kubernetes restarts it. Lock makes
// the replicas take turns: each holds one postgres advisory lock while it creates its tables, so
// the second one finds them made.
package sqlschema

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"

	"gorm.io/gorm"
)

// lockKey names agni's schema lock among the database's advisory locks. Any int64 works, as long
// as every agni server uses the same one.
const lockKey int64 = 0x61676e6973636865 // "agnische"

// Lock runs fn while it holds agni's schema lock in db, and returns fn's error. On postgres the lock
// is a session advisory lock on one connection, held apart from the pool, so fn may use db and
// its other connections freely. A second Lock, from this process or another server on the same
// database, waits until fn returns. On any other database, such as sqlite, Lock just calls fn.
//
// db's pool needs room for one connection besides the one Lock holds, or fn waits forever.
func Lock(db *gorm.DB, fn func() error) error {
	if db.Dialector.Name() != "postgres" {
		return fn()
	}
	ctx := context.Background()
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("schema lock: %w", err)
	}
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return fmt.Errorf("schema lock: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", lockKey); err != nil {
		return fmt.Errorf("schema lock: %w", err)
	}
	defer unlock(ctx, conn)
	return fn()
}

// unlock lets go of the schema lock. If that fails, it drops the connection rather than return it
// to the pool, since a pooled connection that still held the lock would block every later Lock.
func unlock(ctx context.Context, conn *sql.Conn) {
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_unlock($1)", lockKey); err != nil {
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	}
}

// Migrate runs db.AutoMigrate on models under Lock.
func Migrate(db *gorm.DB, models ...any) error {
	return Lock(db, func() error { return db.AutoMigrate(models...) })
}
