package main

import (
	"encoding/json"
	"os"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
	"github.com/nogaretti/rastro/internal/poster"
	"github.com/nogaretti/rastro/internal/stats"
	"github.com/nogaretti/rastro/internal/store"
)

// O que o painel do quickshell lê. Tempos em segundos.
type painel struct {
	Hoje   periodo `json:"hoje"`
	Semana periodo `json:"semana"`
	Dias   []dia   `json:"dias"` // os últimos 7, hoje por último
}

type periodo struct {
	Total   int    `json:"total"`
	Sessoes int    `json:"sessoes"`
	Pico    int    `json:"pico"` // hora com mais foco
	Apps    []item `json:"apps"`
	Titulos []item `json:"titulos"`
}

type item struct {
	Nome  string `json:"nome"`
	Cor   string `json:"cor"`
	Tempo int    `json:"tempo"`
}

type dia struct {
	Nome   string   `json:"nome"`
	Total  int      `json:"total"`
	Trecho []trecho `json:"trechos"`
}

// trecho é um pedaço do dia num app só, em segundos desde a meia noite.
type trecho struct {
	Ini int    `json:"ini"`
	Fim int    `json:"fim"`
	App string `json:"app"`
	Cor string `json:"cor"`
}

const titulosNoPainel = 6

var nomesDias = [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}

func runJSON() error {
	st, err := store.Open(store.DefaultPath())
	if err != nil {
		return err
	}
	defer st.Close()

	now := time.Now()
	from, to, err := intervalo("semana", now)
	if err != nil {
		return err
	}
	sessions, err := st.Sessions(from, to)
	if err != nil {
		return err
	}

	// as mesmas cores do pôster
	salvas, err := st.AppColors()
	if err != nil {
		return err
	}
	slots := poster.Colors(sessions, from, salvas)
	if err := st.SaveAppColors(slots); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(montarPainel(sessions, now, slots))
}

func montarPainel(sessions []focus.Session, now time.Time, slots map[string]int) painel {
	hoje, amanha, _ := intervalo("hoje", now)
	from, _, _ := intervalo("semana", now)

	p := painel{
		Hoje:   montarPeriodo(stats.Compute(sessions, hoje, amanha), slots),
		Semana: montarPeriodo(stats.Compute(sessions, from, amanha), slots),
	}
	for i := range 7 {
		ini, fim := from.AddDate(0, 0, i), from.AddDate(0, 0, i+1)
		d := dia{Nome: nomesDias[ini.Weekday()], Trecho: []trecho{}}
		var total time.Duration
		for _, s := range sessions {
			a, b := s.Start, s.End
			if a.Before(ini) {
				a = ini
			}
			if b.After(fim) {
				b = fim
			}
			if !b.After(a) {
				continue
			}
			total += b.Sub(a)
			d.Trecho = append(d.Trecho, trecho{
				Ini: int(a.Sub(ini).Seconds()), Fim: int(b.Sub(ini).Seconds()),
				App: poster.AppName(s.Class), Cor: poster.Color(slots, s.Class),
			})
		}
		d.Total = int(total.Seconds())
		p.Dias = append(p.Dias, d)
	}
	return p
}

func montarPeriodo(s stats.Summary, slots map[string]int) periodo {
	p := periodo{Total: int(s.Total.Seconds()), Sessoes: s.Sessions, Apps: []item{}, Titulos: []item{}}
	for h, d := range s.Hours {
		if d > s.Hours[p.Pico] {
			p.Pico = h
		}
	}

	var outros time.Duration
	for _, a := range s.Apps {
		if _, ok := slots[a.Class]; !ok {
			outros += a.Duration
			continue
		}
		p.Apps = append(p.Apps, item{poster.AppName(a.Class), poster.Color(slots, a.Class), int(a.Duration.Seconds())})
	}
	if outros > 0 {
		p.Apps = append(p.Apps, item{"outros", poster.Color(nil, ""), int(outros.Seconds())})
	}
	for _, t := range s.Titles[:min(titulosNoPainel, len(s.Titles))] {
		p.Titulos = append(p.Titulos, item{t.Title, poster.Color(slots, t.Class), int(t.Duration.Seconds())})
	}
	return p
}
