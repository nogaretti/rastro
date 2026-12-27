package stats

import (
	"testing"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
)

func TestCompute(t *testing.T) {
	meiaNoite := time.Date(2026, 12, 26, 0, 0, 0, 0, time.Local)
	at := func(min int) time.Time { return meiaNoite.Add(time.Duration(min) * time.Minute) }

	sessions := []focus.Session{
		// 10min antes da meia noite ficam de fora
		{Class: "brave", Start: at(-10), End: at(20), Titles: []focus.TitleChange{
			{Title: "(3) YouTube", At: at(-10)}, {Title: "video", At: at(5)}, {Title: "YouTube", At: at(15)},
		}},
		{Class: "kitty", Start: at(50), End: at(90), Titles: []focus.TitleChange{{Title: "◐ x", At: at(50)}}},
	}
	s := Compute(sessions, meiaNoite, meiaNoite.AddDate(0, 0, 1))

	if s.Total != time.Hour || s.Sessions != 2 {
		t.Errorf("total = %v em %d", s.Total, s.Sessions)
	}
	if s.Hours[0] != 30*time.Minute || s.Hours[1] != 30*time.Minute || s.Hours[23] != 0 {
		t.Errorf("horas = %v", s.Hours)
	}
	if s.Apps[0].Class != "kitty" || s.Apps[0].Duration != 40*time.Minute || s.Apps[1].Duration != 20*time.Minute {
		t.Errorf("apps = %+v", s.Apps)
	}
	got := map[string]time.Duration{}
	for _, it := range s.Titles {
		got[it.Title] = it.Duration
	}
	if len(got) != 3 || got["x"] != 40*time.Minute || got["YouTube"] != 10*time.Minute || got["video"] != 10*time.Minute {
		t.Errorf("titulos = %v", got)
	}
}
