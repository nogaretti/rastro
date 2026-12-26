package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/nogaretti/rastro/internal/focus"
)

const schema = `
CREATE TABLE IF NOT EXISTS sessions (
	id         INTEGER PRIMARY KEY,
	address    TEXT NOT NULL,
	class      TEXT NOT NULL,
	title      TEXT NOT NULL,
	started_at INTEGER NOT NULL,
	ended_at   INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_started_at ON sessions(started_at);
`

type Store struct {
	db *sql.DB
}

// DefaultPath segue o XDG: ~/.local/share/rastro/rastro.db
func DefaultPath() string {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "rastro", "rastro.db")
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	// WAL deixa ler o banco (rastro stats) enquanto o daemon escreve
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("criando schema: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) InsertSession(sess focus.Session) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (address, class, title, started_at, ended_at) VALUES (?, ?, ?, ?, ?)`,
		sess.Address, sess.Class, sess.Title, sess.Start.UnixMilli(), sess.End.UnixMilli(),
	)
	return err
}

// Sessions devolve as sessões que começaram entre from e to, em ordem.
func (s *Store) Sessions(from, to time.Time) ([]focus.Session, error) {
	rows, err := s.db.Query(
		`SELECT address, class, title, started_at, ended_at FROM sessions
		 WHERE started_at >= ? AND started_at < ? ORDER BY started_at`,
		from.UnixMilli(), to.UnixMilli(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []focus.Session
	for rows.Next() {
		var sess focus.Session
		var start, end int64
		if err := rows.Scan(&sess.Address, &sess.Class, &sess.Title, &start, &end); err != nil {
			return nil, err
		}
		sess.Start = time.UnixMilli(start)
		sess.End = time.UnixMilli(end)
		out = append(out, sess)
	}
	return out, rows.Err()
}
