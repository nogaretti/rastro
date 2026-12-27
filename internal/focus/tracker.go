package focus

import (
	"time"

	"github.com/nogaretti/rastro/internal/hypr"
)

type Tracker struct {
	current *Session // nil = nenhuma janela focada

	// o activewindow (classe e titulo) chega antes do activewindowv2 (endereço)
	lastClass string
	lastTitle string
}

// Handle processa um evento. Quando uma sessão termina, ela é devolvida com ok = true.
func (t *Tracker) Handle(ev hypr.Event, now time.Time) (Session, bool) {
	switch ev.Name {
	case "activewindow":
		args := ev.Args(2)
		t.lastClass, t.lastTitle = args[0], args[1]
	case "activewindowv2":
		return t.focusChanged(ev.Data, now)
	}
	return Session{}, false
}

// Flush fecha a sessão atual, se tiver uma.
func (t *Tracker) Flush(now time.Time) (Session, bool) {
	if t.current == nil {
		return Session{}, false
	}

	s := *t.current
	s.End = now
	t.current = nil
	return s, true
}

func (t *Tracker) focusChanged(addr string, now time.Time) (Session, bool) {

	if t.current != nil && t.current.Address == addr {
		t.titleChanged(now)
		return Session{}, false
	}

	fechada, ok := t.Flush(now)

	if addr != "" {
		t.current = &Session{Address: addr, Class: t.lastClass, Title: t.lastTitle, Start: now,
			Titles: []TitleChange{{Title: t.lastTitle, At: now}}}
	}

	return fechada, ok
}

// titleChanged anota o titulo novo na sessão aberta. Spinner girando não conta.
func (t *Tracker) titleChanged(now time.Time) {
	ultimo := t.current.Titles[len(t.current.Titles)-1]
	if CleanTitle(ultimo.Title) == CleanTitle(t.lastTitle) {
		return
	}
	t.current.Titles = append(t.current.Titles, TitleChange{Title: t.lastTitle, At: now})
}
