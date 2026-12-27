package poster

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
)

func TestWeekStart(t *testing.T) {
	seg := time.Date(2026, 12, 21, 0, 0, 0, 0, time.Local)
	for d := range 7 {
		if got := WeekStart(seg.AddDate(0, 0, d).Add(13 * time.Hour)); !got.Equal(seg) {
			t.Errorf("dia %d: %v", d, got)
		}
	}
}

func render(t *testing.T, ss []focus.Session, from time.Time) string {
	t.Helper()
	var b bytes.Buffer
	if err := Render(&b, ss, from, Colors(ss, from, nil)); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	dec := xml.NewDecoder(&b)
	for {
		if _, err := dec.Token(); err == io.EOF {
			return out
		} else if err != nil {
			t.Fatalf("xml invalido: %v", err)
		}
	}
}

func TestRender(t *testing.T) {
	seg := time.Date(2026, 12, 21, 0, 0, 0, 0, time.Local)
	at := func(h float64) time.Time { return seg.Add(time.Duration(h * float64(time.Hour))) }
	out := render(t, []focus.Session{
		{Class: "a<b>&", Title: "titulo secreto", Start: at(23), End: at(25)}, // cruza a meia noite
		{Class: "kitty", Start: at(30), End: at(31)},
	}, seg)

	if strings.Contains(out, "secreto") {
		t.Error("titulo de janela nao pode aparecer no poster")
	}
	if n := strings.Count(out, "<title>"); n != 3 {
		t.Errorf("esperava 3 arcos (a sessao da meia noite vira dois), veio %d", n)
	}
	if strings.Contains(out, "NaN") {
		t.Error("coordenada NaN")
	}
}

func TestRenderVazio(t *testing.T) {
	if out := render(t, nil, time.Date(2026, 12, 21, 0, 0, 0, 0, time.Local)); strings.Contains(out, "NaN") {
		t.Error("coordenada NaN")
	}
}
