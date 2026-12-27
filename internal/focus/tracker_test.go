package focus

import (
	"slices"
	"testing"
	"time"

	"github.com/nogaretti/rastro/internal/hypr"
)

var t0 = time.Date(2026, 12, 26, 10, 0, 0, 0, time.Local)

// manda o par activewindow + activewindowv2, igual o hyprland faz
func focar(tr *Tracker, classTitle, addr string, at time.Time) (Session, bool) {
	tr.Handle(hypr.Event{Name: "activewindow", Data: classTitle}, at)
	return tr.Handle(hypr.Event{Name: "activewindowv2", Data: addr}, at)
}

func TestPrimeiroFoco(t *testing.T) {
	var tr Tracker
	if _, ok := focar(&tr, "kitty,nvim", "aaa", t0); ok {
		t.Error("o primeiro foco nao deveria fechar sessao nenhuma")
	}
}

func TestTrocarDeJanela(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,nvim", "aaa", t0)

	s, ok := focar(&tr, "firefox,Go docs", "bbb", t0.Add(5*time.Minute))
	if !ok {
		t.Fatal("trocar de janela deveria fechar a sessao do kitty")
	}
	if s.Address != "aaa" || s.Class != "kitty" || s.Title != "nvim" {
		t.Errorf("fechou a sessao errada: %+v", s)
	}
	if s.Duration() != 5*time.Minute {
		t.Errorf("duracao = %v, esperava 5m", s.Duration())
	}

	s, ok = focar(&tr, "kitty,nvim", "aaa", t0.Add(7*time.Minute))
	if !ok || s.Class != "firefox" || s.Duration() != 2*time.Minute {
		t.Errorf("voltar pro kitty deveria fechar 2m de firefox, veio %+v (ok=%v)", s, ok)
	}
}

func TestMudarTituloNaoFechaSessao(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,◐ claude", "aaa", t0)

	for i := 1; i <= 10; i++ {
		if _, ok := focar(&tr, "kitty,◑ claude", "aaa", t0.Add(time.Duration(i)*time.Second)); ok {
			t.Fatal("mudar so o titulo da mesma janela nao pode fechar a sessao")
		}
	}

	s, ok := focar(&tr, "firefox,x", "bbb", t0.Add(time.Minute))
	if !ok || !s.Start.Equal(t0) || s.Duration() != time.Minute {
		t.Errorf("deveria ser uma sessao so de 1m desde t0, veio %+v", s)
	}
}

func TestFocoVazio(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,nvim", "aaa", t0)

	// workspace vazio: o hyprland manda os eventos sem janela
	s, ok := focar(&tr, ",", "", t0.Add(3*time.Minute))
	if !ok || s.Class != "kitty" || s.Duration() != 3*time.Minute {
		t.Errorf("perder o foco deveria fechar a sessao do kitty, veio %+v (ok=%v)", s, ok)
	}

	if _, ok := focar(&tr, ",", "", t0.Add(4*time.Minute)); ok {
		t.Error("sem janela focada nao tem sessao pra fechar")
	}

	if _, ok := tr.Flush(t0.Add(5 * time.Minute)); ok {
		t.Error("foco vazio nao deveria abrir sessao")
	}
}

func TestFlush(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,nvim", "aaa", t0)

	s, ok := tr.Flush(t0.Add(time.Hour))
	if !ok || s.Duration() != time.Hour {
		t.Errorf("flush deveria devolver 1h de kitty, veio %+v", s)
	}
}

func TestGuardaTrocasDeTitulo(t *testing.T) {
	var tr Tracker
	focar(&tr, "brave,(3) YouTube", "aaa", t0)
	focar(&tr, "brave,(4) YouTube", "aaa", t0.Add(time.Minute)) // só o contador
	focar(&tr, "brave,Video, parte 1", "aaa", t0.Add(2*time.Minute))
	focar(&tr, "brave,YouTube", "aaa", t0.Add(5*time.Minute))

	s, _ := tr.Flush(t0.Add(6 * time.Minute))
	want := []TitleChange{
		{"(3) YouTube", t0},
		{"Video, parte 1", t0.Add(2 * time.Minute)},
		{"YouTube", t0.Add(5 * time.Minute)},
	}
	if !slices.Equal(s.Titles, want) {
		t.Errorf("titulos = %+v, esperava %+v", s.Titles, want)
	}
}

func TestCleanTitle(t *testing.T) {
	for in, want := range map[string]string{
		"✳ Ideias":      "Ideias",
		"◐ Ideias":      "Ideias",
		"⠂ Ideias":      "Ideias",
		"(12) YouTube":  "YouTube",
		"nvim (3) a.go": "nvim (3) a.go",
		"(3)":           "(3)",
		"":              "",
	} {
		if got := CleanTitle(in); got != want {
			t.Errorf("CleanTitle(%q) = %q, esperava %q", in, got, want)
		}
	}
}

func TestInatividade(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,a", "aaa", t0)
	focar(&tr, "kitty,b", "aaa", t0.Add(4*time.Minute))
	focar(&tr, "kitty,c", "aaa", t0.Add(6*time.Minute)) // mudou sozinho

	s, ok := tr.Idle(t0.Add(5 * time.Minute))
	if !ok || s.Duration() != 5*time.Minute || len(s.Titles) != 2 {
		t.Errorf("deveria fechar em 5m com os titulos a e b, veio %+v (ok=%v)", s, ok)
	}

	// foco mudando com o usuario parado nao abre sessao
	if _, ok := focar(&tr, "firefox,x", "bbb", t0.Add(8*time.Minute)); ok {
		t.Error("parado nao tem sessao pra fechar")
	}
	if _, ok := tr.Flush(t0.Add(9 * time.Minute)); ok {
		t.Error("parado nao deveria ter sessao aberta")
	}

	tr.Resume(t0.Add(10 * time.Minute))
	s, ok = tr.Flush(t0.Add(11 * time.Minute))
	if !ok || s.Class != "firefox" || s.Duration() != time.Minute {
		t.Errorf("a volta deveria contar a janela focada agora, veio %+v (ok=%v)", s, ok)
	}
}

func TestInatividadeDescartaSessaoSemAtividade(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,a", "aaa", t0)
	if s, ok := tr.Idle(t0.Add(-time.Minute)); ok {
		t.Errorf("a ultima atividade foi antes da sessao, veio %+v", s)
	}
}

func TestVoltarComATelaVazia(t *testing.T) {
	var tr Tracker
	focar(&tr, "kitty,a", "aaa", t0)
	tr.Idle(t0.Add(time.Minute))
	focar(&tr, ",", "", t0.Add(4*time.Minute)) // tela travou
	tr.Resume(t0.Add(5 * time.Minute))
	if _, ok := tr.Flush(t0.Add(6 * time.Minute)); ok {
		t.Error("tela travada nao deveria contar")
	}
}
