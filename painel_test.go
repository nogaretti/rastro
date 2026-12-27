package main

import (
	"testing"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
)

func TestMontarPainel(t *testing.T) {
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, time.Local) // sábado
	hoje := time.Date(2026, 12, 26, 0, 0, 0, 0, time.Local)
	s := func(class string, ini, fim time.Duration) focus.Session {
		a := hoje.Add(ini)
		return focus.Session{Class: class, Title: class, Start: a, End: hoje.Add(fim),
			Titles: []focus.TitleChange{{Title: class, At: a}}}
	}
	p := montarPainel([]focus.Session{
		s("kitty", -time.Hour, time.Hour), // cruza a meia noite
		s("raro", 14*time.Hour, 14*time.Hour+time.Minute),
	}, now, map[string]int{"kitty": 0})

	if p.Hoje.Total != 3660 || p.Semana.Total != 7260 {
		t.Errorf("totais: hoje %d, semana %d", p.Hoje.Total, p.Semana.Total)
	}
	if len(p.Hoje.Apps) != 2 || p.Hoje.Apps[1].Nome != "outros" || p.Hoje.Apps[1].Tempo != 60 {
		t.Errorf("apps = %+v", p.Hoje.Apps)
	}
	if len(p.Dias) != 7 || p.Dias[6].Nome != "sáb" {
		t.Fatalf("dias = %+v", p.Dias)
	}
	if ontem := p.Dias[5].Trecho; len(ontem) != 1 || ontem[0].Ini != 23*3600 || ontem[0].Fim != 24*3600 {
		t.Errorf("sexta = %+v", ontem)
	}
	if h := p.Dias[6].Trecho; len(h) != 2 || h[0].Ini != 0 || h[0].Fim != 3600 {
		t.Errorf("sabado = %+v", h)
	}
}
