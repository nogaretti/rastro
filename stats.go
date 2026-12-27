package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nogaretti/rastro/internal/stats"
	"github.com/nogaretti/rastro/internal/store"
)

const (
	maxTitulos   = 10
	larguraBarra = 24
)

func runStats(args []string) error {
	periodo := "hoje"
	if len(args) > 0 {
		periodo = args[0]
	}
	from, to, err := intervalo(periodo, time.Now())
	if err != nil || len(args) > 1 {
		return fmt.Errorf("uso: rastro stats [hoje|semana]")
	}

	st, err := store.Open(store.DefaultPath())
	if err != nil {
		return err
	}
	defer st.Close()

	sessions, err := st.Sessions(from, to)
	if err != nil {
		return err
	}
	printStats(os.Stdout, periodo, stats.Compute(sessions, from, to))
	return nil
}

// intervalo devolve [from, to). "semana" são os últimos 7 dias, contando hoje.
func intervalo(periodo string, now time.Time) (time.Time, time.Time, error) {
	y, m, d := now.Date()
	dia := func(n int) time.Time { return time.Date(y, m, d+n, 0, 0, 0, 0, now.Location()) }

	switch periodo {
	case "hoje":
		return dia(0), dia(1), nil
	case "semana":
		return dia(-6), dia(1), nil
	}
	return time.Time{}, time.Time{}, fmt.Errorf("periodo desconhecido: %q", periodo)
}

func printStats(w io.Writer, periodo string, s stats.Summary) {
	if s.Sessions == 0 {
		fmt.Fprintf(w, "nada gravado (%s)\n", periodo)
		return
	}
	fmt.Fprintf(w, "%s: %s em %d sessoes\n", periodo, dur(s.Total), s.Sessions)

	fmt.Fprintln(w, "\npor app")
	for _, a := range s.Apps {
		fmt.Fprintf(w, "  %8s  %s  %s (%d)\n", dur(a.Duration), barra(a.Duration, s.Apps[0].Duration), a.Class, a.Sessions)
	}

	fmt.Fprintln(w, "\npor titulo")
	for i, t := range s.Titles {
		if i == maxTitulos {
			fmt.Fprintf(w, "  ... e mais %d\n", len(s.Titles)-maxTitulos)
			break
		}
		fmt.Fprintf(w, "  %8s  %s\n", dur(t.Duration), cortar(t.Title, 70))
	}

	fmt.Fprintln(w, "\npor hora")
	var maior time.Duration
	for _, d := range s.Hours {
		maior = max(maior, d)
	}
	for h, d := range s.Hours {
		if d > 0 {
			fmt.Fprintf(w, "  %02dh  %8s  %s\n", h, dur(d), barra(d, maior))
		}
	}
}

func dur(d time.Duration) string {
	s := int(d.Seconds())
	switch {
	case s >= 3600:
		return fmt.Sprintf("%dh%02dm", s/3600, s%3600/60)
	case s >= 60:
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	}
	return fmt.Sprintf("%ds", s)
}

func barra(d, maior time.Duration) string {
	n := int(d * larguraBarra / maior)
	return strings.Repeat("█", n) + strings.Repeat("░", larguraBarra-n)
}

func cortar(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
