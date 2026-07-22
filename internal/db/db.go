// Package db owns the SQLite connection, the schema, and the demo seed data.
package db

import (
	"database/sql"
	"fmt"
	"time"

	"usercounter/internal/flags"

	// Pure-Go SQLite driver: registers the "sqlite" driver name. No CGO, no C
	// compiler, no external database server -- the whole DB is one file.
	_ "modernc.org/sqlite"
)

// DefaultFlagKey is the flag driving the whole feature-flag demo. The canonical
// definition lives in the flags package; re-exported here for convenience.
var DefaultFlagKey = flags.DefaultFlagKey

// DemoUsers are pre-seeded counters so the presenter has known users to click
// through. Each user id also doubles as its feature-flag bucketing key.
//
// These names were hand-picked so their fixed buckets spread evenly across
// 0..99, which makes the live rollout demo predictable:
//
//	bucket:  steve 7 | amy 13 | quinn 25 | chris 35 | wendy 45 |
//	         ivan 56 | sam 63 | bob 75 | uma 85 | carol 97
//
//	at 30% rollout -> steve, amy, quinn are ON            (3/10)
//	at 60% rollout -> + chris, wendy, ivan flip ON        (6/10)  <- nobody flips back
//	kill switch    -> everyone OFF
var DemoUsers = []string{
	"steve", "amy", "quinn", "chris", "wendy",
	"ivan", "sam", "bob", "uma", "carol",
}

// Open opens (creating if needed) the SQLite database at path.
func Open(path string) (*sql.DB, error) {
	// busy_timeout: wait instead of erroring if the file is briefly locked.
	// journal_mode=WAL: better read/write concurrency.
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", path)
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite is happiest with a single writer. Serializing access through one
	// connection keeps the demo simple and lock-free. (Under load testing this
	// single connection becomes the bottleneck -- a great thing to point out!)
	database.SetMaxOpenConns(1)
	if err := database.Ping(); err != nil {
		return nil, err
	}
	return database, nil
}

// Migrate creates the tables if they don't exist.
func Migrate(database *sql.DB) error {
	_, err := database.Exec(`
CREATE TABLE IF NOT EXISTS counters (
  id         TEXT PRIMARY KEY,
  value      INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS feature_flags (
  key                TEXT PRIMARY KEY,
  description        TEXT NOT NULL DEFAULT '',
  enabled            INTEGER NOT NULL DEFAULT 0,
  rollout_percentage INTEGER NOT NULL DEFAULT 0,
  allowlist          TEXT NOT NULL DEFAULT '',
  blocklist          TEXT NOT NULL DEFAULT '',
  updated_at         TEXT NOT NULL
);

-- Audit log: one row per configuration change (for history + one-click restore).
CREATE TABLE IF NOT EXISTS flag_changes (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  flag_key   TEXT NOT NULL,
  actor      TEXT NOT NULL,
  summary    TEXT NOT NULL,
  snapshot   TEXT NOT NULL,
  changed_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_changes_flag ON flag_changes(flag_key);

CREATE TABLE IF NOT EXISTS flag_evaluations (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  flag_key     TEXT NOT NULL,
  user_id      TEXT NOT NULL,
  variant      TEXT NOT NULL,
  evaluated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_eval_flag ON flag_evaluations(flag_key);

-- One row per simulated user in an A/B experiment.
CREATE TABLE IF NOT EXISTS experiment_events (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  flag_key  TEXT NOT NULL,
  variant   TEXT NOT NULL,
  converted INTEGER NOT NULL DEFAULT 0,
  ts        TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_exp_flag ON experiment_events(flag_key);
`)
	if err != nil {
		return err
	}

	// Add targeting columns to databases created before this feature existed.
	// SQLite has no "ADD COLUMN IF NOT EXISTS", so we just try and ignore the
	// "duplicate column" error on databases that already have them.
	for _, col := range []string{"allowlist", "blocklist"} {
		database.Exec(fmt.Sprintf(
			`ALTER TABLE feature_flags ADD COLUMN %s TEXT NOT NULL DEFAULT ''`, col))
	}
	return nil
}

// Seed inserts the demo flag and demo users if they aren't there yet. It is
// safe to call on every startup (INSERT OR IGNORE never overwrites live edits).
func Seed(database *sql.DB) error {
	now := time.Now().UTC().Format(time.RFC3339)

	// The demo flag starts ON at a 30% rollout, matching the presentation.
	if _, err := database.Exec(
		`INSERT OR IGNORE INTO feature_flags
		   (key, description, enabled, rollout_percentage, updated_at)
		 VALUES (?, ?, 1, 30, ?)`,
		DefaultFlagKey, "Show the new button color to a percentage of users", now,
	); err != nil {
		return err
	}

	for _, u := range DemoUsers {
		if _, err := database.Exec(
			`INSERT OR IGNORE INTO counters (id, value, created_at) VALUES (?, 0, ?)`,
			u, now,
		); err != nil {
			return err
		}
	}
	return nil
}
