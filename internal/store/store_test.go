package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
)

func TestInsertAndQuery(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	t0 := time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)
	sessions := []focus.Session{
		{Address: "aaa", Class: "kitty", Title: "nvim", Start: t0, End: t0.Add(5 * time.Minute)},
		{Address: "bbb", Class: "firefox", Title: "Go docs", Start: t0.Add(5 * time.Minute), End: t0.Add(20 * time.Minute)},
		{Address: "aaa", Class: "kitty", Title: "nvim", Start: t0.Add(24 * time.Hour), End: t0.Add(25 * time.Hour)},
	}
	for _, s := range sessions {
		if err := st.InsertSession(s); err != nil {
			t.Fatal(err)
		}
	}

	got, err := st.Sessions(t0, t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("esperava 2 sessoes, veio %d", len(got))
	}
	if got[1].Class != "firefox" || got[1].Duration() != 15*time.Minute {
		t.Errorf("sessao errada: %+v", got[1])
	}
}
