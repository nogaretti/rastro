package poster

import (
	"maps"
	"testing"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
)

var seg = time.Date(2026, 12, 21, 0, 0, 0, 0, time.Local)

// uma sessão por app, na ordem, cada uma menor que a anterior
func semana(apps ...string) []focus.Session {
	var out []focus.Session
	t := seg
	for i, a := range apps {
		fim := t.Add(time.Duration(100-i) * time.Minute)
		out = append(out, focus.Session{Class: a, Start: t, End: fim})
		t = fim
	}
	return out
}

func TestCorNaoSegueORanking(t *testing.T) {
	antes := Colors(semana("kitty", "brave", "code"), seg, nil)
	depois := Colors(semana("novo", "brave", "kitty"), seg, antes)
	if depois["kitty"] != antes["kitty"] || depois["brave"] != antes["brave"] {
		t.Errorf("cor mudou: antes %v, depois %v", antes, depois)
	}
	// o code nao apareceu, mas a cor continua sendo dele
	if depois["novo"] == antes["code"] {
		t.Errorf("app novo pegou a cor do code: %v", depois)
	}
}

func TestCorRepetidaNaMesmaSemana(t *testing.T) {
	got := Colors(semana("a", "b"), seg, map[string]int{"a": 2, "b": 2})
	if got["a"] != 2 || got["b"] == 2 {
		t.Errorf("a mais usada fica com a cor e a outra muda: %v", got)
	}
}

func TestQuemGanhaCor(t *testing.T) {
	got := Colors(semana("a", "b", "c", "d", "e", "f"), seg, nil)
	if _, ok := got["f"]; ok || len(got) != maxApps {
		t.Errorf("so os %d primeiros ganham cor: %v", maxApps, got)
	}

	ss := append(semana("a"), focus.Session{Class: "rapidinho", Start: seg.Add(5 * time.Hour), End: seg.Add(5*time.Hour + 10*time.Second)})
	if got := Colors(ss, seg, nil); !maps.Equal(got, map[string]int{"a": 0}) {
		t.Errorf("app de segundos nao ganha cor: %v", got)
	}
}
