package focus

import (
	"time"

	"github.com/nogaretti/rastro/internal/hypr"
)

type Tracker struct {
	current *Session // nil = nada sendo contado
	address string   // janela focada, vazio = nenhuma
	idle    bool     // usuário parado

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

	if addr == t.address {
		if t.current != nil {
			t.titleChanged(now)
		}
		return Session{}, false
	}

	fechada, ok := t.Flush(now)
	t.address = addr
	t.open(now)

	return fechada, ok
}

// open abre uma sessão pra janela focada, se tiver uma e o usuário não estiver parado.
func (t *Tracker) open(now time.Time) {
	if t.address == "" || t.idle {
		return
	}
	t.current = &Session{Address: t.address, Class: t.lastClass, Title: t.lastTitle, Start: now,
		Titles: []TitleChange{{Title: t.lastTitle, At: now}}}
}

// Idle fecha a sessão atual em since, a hora da última atividade.
// Até o Resume nenhuma sessão é aberta, mas o foco continua sendo acompanhado.
func (t *Tracker) Idle(since time.Time) (Session, bool) {
	t.idle = true

	s, ok := t.Flush(since)
	if !ok || !s.End.After(s.Start) {
		return Session{}, false
	}

	// títulos que apareceram com o usuário já parado
	for len(s.Titles) > 1 && !s.Titles[len(s.Titles)-1].At.Before(since) {
		s.Titles = s.Titles[:len(s.Titles)-1]
	}
	return s, true
}

// Resume volta a contar a janela que estiver focada.
func (t *Tracker) Resume(now time.Time) {
	if !t.idle {
		return
	}
	t.idle = false
	t.open(now)
}

// titleChanged anota o titulo novo na sessão aberta. Spinner girando não conta.
func (t *Tracker) titleChanged(now time.Time) {
	ultimo := t.current.Titles[len(t.current.Titles)-1]
	if CleanTitle(ultimo.Title) == CleanTitle(t.lastTitle) {
		return
	}
	t.current.Titles = append(t.current.Titles, TitleChange{Title: t.lastTitle, At: now})
}
