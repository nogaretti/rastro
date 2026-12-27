// Package stats soma as sessões de foco por app, título e hora do dia.
package stats

import (
	"sort"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
)

type Item struct {
	Class    string
	Title    string // vazio no resumo por app
	Duration time.Duration
	Sessions int // só no resumo por app
}

type Summary struct {
	Total    time.Duration
	Sessions int
	Apps     []Item // do maior pro menor
	Titles   []Item // do maior pro menor
	Hours    [24]time.Duration
}

// Compute soma o que caiu dentro de [from, to). Sessão que passa da borda é cortada.
func Compute(sessions []focus.Session, from, to time.Time) Summary {
	var sum Summary
	apps := map[string]*Item{}
	titles := map[[2]string]*Item{}

	for _, s := range sessions {
		start, end := clip(s.Start, s.End, from, to)
		if !end.After(start) {
			continue
		}
		d := end.Sub(start)
		sum.Total += d
		sum.Sessions++

		app := apps[s.Class]
		if app == nil {
			app = &Item{Class: s.Class}
			apps[s.Class] = app
		}
		app.Duration += d
		app.Sessions++

		addHours(&sum.Hours, start, end)

		for i, tc := range s.Titles {
			fim := s.End
			if i+1 < len(s.Titles) {
				fim = s.Titles[i+1].At
			}
			a, b := clip(tc.At, fim, from, to)
			if !b.After(a) {
				continue
			}
			k := [2]string{s.Class, focus.CleanTitle(tc.Title)}
			if titles[k] == nil {
				titles[k] = &Item{Class: k[0], Title: k[1]}
			}
			titles[k].Duration += b.Sub(a)
		}
	}

	for _, it := range apps {
		sum.Apps = append(sum.Apps, *it)
	}
	for _, it := range titles {
		sum.Titles = append(sum.Titles, *it)
	}
	ordenar(sum.Apps)
	ordenar(sum.Titles)
	return sum
}

func clip(start, end, from, to time.Time) (time.Time, time.Time) {
	if start.Before(from) {
		start = from
	}
	if end.After(to) {
		end = to
	}
	return start, end
}

// addHours reparte o intervalo entre as horas do relógio que ele atravessa.
func addHours(hours *[24]time.Duration, start, end time.Time) {
	for start.Before(end) {
		resto := time.Hour - time.Duration(start.Minute())*time.Minute -
			time.Duration(start.Second())*time.Second - time.Duration(start.Nanosecond())
		prox := start.Add(resto)
		if prox.After(end) {
			prox = end
		}
		hours[start.Hour()] += prox.Sub(start)
		start = prox
	}
}

func ordenar(items []Item) {
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Duration != b.Duration {
			return a.Duration > b.Duration
		}
		if a.Class != b.Class {
			return a.Class < b.Class
		}
		return a.Title < b.Title
	})
}
