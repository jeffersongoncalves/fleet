// Package store keeps the last synced lists in SQLite, so Fleet opens with data on screen
// and syncs in the background instead of waiting minutes for every repository.
package store

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure Go driver: no C toolchain on any platform
)

const schema = `
CREATE TABLE IF NOT EXISTS rows (
  login TEXT NOT NULL, kind TEXT NOT NULL, key TEXT NOT NULL, sort TEXT NOT NULL, data TEXT NOT NULL,
  PRIMARY KEY (login, kind, key));
CREATE TABLE IF NOT EXISTS syncs (
  login TEXT NOT NULL, kind TEXT NOT NULL, synced_at TEXT NOT NULL, full_at TEXT NOT NULL,
  PRIMARY KEY (login, kind));`

// Store holds one list per signed-in account and kind (repos, deps, prs, issues).
type Store struct{ db *sql.DB }

// Row is one stored value: Key identifies it, rows load sorted by Sort, newest first.
type Row struct {
	Key  string
	Sort time.Time
	Data any
}

// Sync says when a list was last synced, and last synced in full.
type Sync struct {
	At     time.Time
	FullAt time.Time
}

// DefaultPath is fleet.db in the user's cache folder.
func DefaultPath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Fleet", "fleet.db"), nil
}

// Open opens (or creates) the database; ":memory:" gives a throwaway one.
func Open(path string) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, err
		}
		dsn = "file:" + filepath.ToSlash(path) + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one writer; also keeps a :memory: database alive
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Load decodes a stored list into out (a pointer to a slice) and returns when it was synced.
func (s *Store) Load(login, kind string, out any) (Sync, error) {
	var sync Sync
	var at, full string
	err := s.db.QueryRow(`SELECT synced_at, full_at FROM syncs WHERE login = ? AND kind = ?`, login, kind).Scan(&at, &full)
	if err != nil && err != sql.ErrNoRows {
		return sync, err
	}
	sync.At, _ = time.Parse(time.RFC3339Nano, at)
	sync.FullAt, _ = time.Parse(time.RFC3339Nano, full)

	rows, err := s.db.Query(`SELECT data FROM rows WHERE login = ? AND kind = ? ORDER BY sort DESC, key`, login, kind)
	if err != nil {
		return sync, err
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return sync, err
		}
		parts = append(parts, d)
	}
	if err := rows.Err(); err != nil {
		return sync, err
	}
	return sync, json.Unmarshal([]byte("["+strings.Join(parts, ",")+"]"), out)
}

// Save stores a synced list. full replaces the whole list (rows not in it are gone on GitHub);
// otherwise the rows are merged into it.
func (s *Store) Save(login, kind string, list []Row, full bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if full {
		if _, err := tx.Exec(`DELETE FROM rows WHERE login = ? AND kind = ?`, login, kind); err != nil {
			return err
		}
	}
	for _, r := range list {
		d, err := json.Marshal(r.Data)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT OR REPLACE INTO rows (login, kind, key, sort, data) VALUES (?, ?, ?, ?, ?)`,
			login, kind, r.Key, r.Sort.UTC().Format("2006-01-02T15:04:05.000000000Z"), string(d)) // fixed width: sorts as text
		if err != nil {
			return err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = tx.Exec(`INSERT INTO syncs (login, kind, synced_at, full_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (login, kind) DO UPDATE SET synced_at = excluded.synced_at,
		full_at = CASE WHEN ? THEN excluded.full_at ELSE syncs.full_at END`, login, kind, now, fullAt(full, now), full)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func fullAt(full bool, now string) string {
	if full {
		return now
	}
	return ""
}

// Delete drops one row from every list, e.g. a pull request just merged or closed.
func (s *Store) Delete(login, key string) error {
	_, err := s.db.Exec(`DELETE FROM rows WHERE login = ? AND key = ?`, login, key)
	return err
}
