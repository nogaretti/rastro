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
CREATE TABLE IF NOT EXISTS titles (
	id         INTEGER PRIMARY KEY,
	session_id INTEGER NOT NULL REFERENCES sessions(id),
	title      TEXT NOT NULL,
	started_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS titles_session_id ON titles(session_id);
CREATE TABLE IF NOT EXISTS app_colors (
	class TEXT PRIMARY KEY,
	slot  INTEGER NOT NULL
);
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

// InsertSession grava a sessão e os títulos dela, tudo ou nada.
func (s *Store) InsertSession(sess focus.Session) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO sessions (address, class, title, started_at, ended_at) VALUES (?, ?, ?, ?, ?)`,
		sess.Address, sess.Class, sess.Title, sess.Start.UnixMilli(), sess.End.UnixMilli(),
	)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}

	for _, tc := range sess.Titles {
		if _, err := tx.Exec(
			`INSERT INTO titles (session_id, title, started_at) VALUES (?, ?, ?)`,
			id, tc.Title, tc.At.UnixMilli(),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Sessions devolve as sessões que passam pelo intervalo [from, to), em ordem.
// Elas vêm inteiras, mesmo as que começaram antes de from ou terminaram depois de to.
func (s *Store) Sessions(from, to time.Time) ([]focus.Session, error) {
	rows, err := s.db.Query(
		`SELECT id, address, class, title, started_at, ended_at FROM sessions
		 WHERE ended_at > ? AND started_at < ? ORDER BY started_at`,
		from.UnixMilli(), to.UnixMilli(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []focus.Session
	indice := map[int64]int{}
	for rows.Next() {
		var sess focus.Session
		var id, start, end int64
		if err := rows.Scan(&id, &sess.Address, &sess.Class, &sess.Title, &start, &end); err != nil {
			return nil, err
		}
		sess.Start = time.UnixMilli(start)
		sess.End = time.UnixMilli(end)
		indice[id] = len(out)
		out = append(out, sess)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := s.loadTitles(out, indice, from, to); err != nil {
		return nil, err
	}

	// sessões gravadas antes da tabela titles só têm o título inicial
	for i := range out {
		if len(out[i].Titles) == 0 {
			out[i].Titles = []focus.TitleChange{{Title: out[i].Title, At: out[i].Start}}
		}
	}
	return out, nil
}

func (s *Store) loadTitles(out []focus.Session, indice map[int64]int, from, to time.Time) error {
	rows, err := s.db.Query(
		`SELECT t.session_id, t.title, t.started_at FROM titles t
		 JOIN sessions s ON s.id = t.session_id
		 WHERE s.ended_at > ? AND s.started_at < ? ORDER BY t.id`,
		from.UnixMilli(), to.UnixMilli(),
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var id, at int64
		var title string
		if err := rows.Scan(&id, &title, &at); err != nil {
			return err
		}
		// o daemon pode ter gravado uma sessão nova entre as duas consultas
		if i, ok := indice[id]; ok {
			out[i].Titles = append(out[i].Titles, focus.TitleChange{Title: title, At: time.UnixMilli(at)})
		}
	}
	return rows.Err()
}

// AppColors devolve a posição na paleta de cada app que já apareceu num pôster.
func (s *Store) AppColors() (map[string]int, error) {
	rows, err := s.db.Query(`SELECT class, slot FROM app_colors`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var class string
		var slot int
		if err := rows.Scan(&class, &slot); err != nil {
			return nil, err
		}
		out[class] = slot
	}
	return out, rows.Err()
}

// SaveAppColors guarda as cores dos apps novos. Quem já tem cor não muda.
func (s *Store) SaveAppColors(slots map[string]int) error {
	for class, slot := range slots {
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO app_colors (class, slot) VALUES (?, ?)`, class, slot); err != nil {
			return err
		}
	}
	return nil
}
