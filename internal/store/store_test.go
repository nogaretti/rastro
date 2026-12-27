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

func TestTitulos(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	t0 := time.Date(2026, 12, 26, 23, 50, 0, 0, time.Local)
	titles := []focus.TitleChange{{Title: "a", At: t0}, {Title: "b", At: t0.Add(time.Minute)}}
	for _, s := range []focus.Session{
		{Address: "aaa", Class: "brave", Title: "a", Start: t0, End: t0.Add(20 * time.Minute), Titles: titles},
		// igual as sessões antigas, sem linha em titles
		{Address: "bbb", Class: "kitty", Title: "nvim", Start: t0.Add(20 * time.Minute), End: t0.Add(30 * time.Minute)},
	} {
		if err := st.InsertSession(s); err != nil {
			t.Fatal(err)
		}
	}

	// a primeira começou antes da meia noite e tem que vir mesmo assim
	got, err := st.Sessions(t0.Add(10*time.Minute), t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("esperava 2 sessoes, veio %d", len(got))
	}
	if len(got[0].Titles) != 2 || got[0].Titles[1].Title != "b" || !got[0].Titles[1].At.Equal(titles[1].At) {
		t.Errorf("titulos errados: %+v", got[0].Titles)
	}
	if len(got[1].Titles) != 1 || got[1].Titles[0].Title != "nvim" {
		t.Errorf("sessao antiga deveria usar o titulo inicial: %+v", got[1].Titles)
	}
}

func TestAppColors(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	for _, m := range []map[string]int{{"kitty": 0}, {"kitty": 3, "brave": 1}} {
		if err := st.SaveAppColors(m); err != nil {
			t.Fatal(err)
		}
	}
	got, err := st.AppColors()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["kitty"] != 0 || got["brave"] != 1 {
		t.Errorf("cores = %v", got)
	}
}
