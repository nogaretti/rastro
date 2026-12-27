// Package poster desenha a semana em SVG: um anel por dia, com as 24h em volta.
//
// Só entram nomes de app, nunca títulos de janela, pra dar pra compartilhar.
package poster

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"math"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
	"github.com/nogaretti/rastro/internal/stats"
)

const (
	largura = 1000
	altura  = 1414 // proporção de folha A

	cx, cy   = 500.0, 590.0
	raioFora = 400.0
	passo    = 44.0 // de um anel pro outro
	grossura = 28.0

	// abertura no topo, onde ficam os nomes dos dias
	abertura = 24.0 // graus

	fundo    = "#101014"
	trilho   = "#1c1c22"
	texto    = "#efefef"
	apagado  = "#9c9c9c"
	corOutro = "#6b6b73"
)

var (
	dias  = [...]string{"dom", "seg", "ter", "qua", "qui", "sex", "sáb"}
	meses = [...]string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}
	nomes = map[string]string{
		"brave-browser":          "Brave",
		"code":                   "VS Code",
		"Ebitengine-Application": "Ebitengine",
	}
)

// WeekStart devolve a meia noite da segunda-feira da semana de t.
func WeekStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d-(int(t.Weekday())+6)%7, 0, 0, 0, 0, t.Location())
}

// Render desenha os 7 dias a partir de from. O anel de fora é o primeiro dia.
// slots vem do Colors, e app que não está nele entra em "outros".
func Render(w io.Writer, sessions []focus.Session, from time.Time, slots map[string]int) error {
	to := from.AddDate(0, 0, 7)
	sum := stats.Compute(sessions, from, to)

	cor := map[string]string{}
	for _, a := range sum.Apps {
		cor[a.Class] = corOutro
		if slot, ok := slots[a.Class]; ok {
			cor[a.Class] = paleta[slot]
		}
	}

	var b bytes.Buffer
	p := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }

	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" font-family="'JetBrains Mono','JetBrainsMono Nerd Font',monospace">`, largura, altura, largura, altura)
	p(`<rect width="100%%" height="100%%" fill="%s"/>`, fundo)

	p(`<text x="80" y="108" font-size="44" font-weight="700" fill="%s">rastro</text>`, texto)
	p(`<text x="920" y="108" font-size="22" text-anchor="end" fill="%s">%s</text>`, apagado, periodo(from, to.AddDate(0, 0, -1)))

	// horas em volta
	for h := 0; h <= 24; h += 3 {
		a := angulo(time.Duration(h) * time.Hour)
		x1, y1 := ponto(raioFora+20, a)
		x2, y2 := ponto(raioFora+27, a)
		p(`<path d="M%.1f %.1fL%.1f %.1f" stroke="%s" stroke-width="1.5"/>`, x1, y1, x2, y2, apagado)
		x, y := ponto(raioFora+44, a)
		p(`<text x="%.1f" y="%.1f" font-size="15" text-anchor="middle" fill="%s">%02d</text>`, x, y+5, apagado, h)
	}

	for i := range 7 {
		dia, fim := from.AddDate(0, 0, i), from.AddDate(0, 0, i+1)
		r := raioFora - float64(i)*passo

		p(`<path d="%s" fill="%s"/>`, setor(r, angulo(0), angulo(24*time.Hour)), trilho)
		p(`<text x="%.0f" y="%.1f" font-size="13" text-anchor="middle" fill="%s">%s</text>`, cx, cy-r+4.5, apagado, dias[dia.Weekday()])

		var trocas bytes.Buffer
		for _, s := range sessions {
			ini, end := s.Start, s.End
			if ini.Before(dia) {
				ini = dia
			}
			if end.After(fim) {
				end = fim
			}
			if !end.After(ini) {
				continue
			}
			a0 := angulo(relogio(ini))
			a1 := angulo(24 * time.Hour)
			if end.Before(fim) {
				a1 = angulo(relogio(end))
			}
			if a1 <= a0 { // relógio voltou (horário de verão)
				continue
			}
			p(`<path d="%s" fill="%s"><title>%s, %s às %s</title></path>`,
				setor(r, a0, a1), cor[s.Class], html.EscapeString(nome(s.Class)), ini.Format("15:04"), end.Format("15:04"))

			// risquinho pra fora em cada troca: muitas juntas viram uma franja
			x1, y1 := ponto(r+grossura/2+2, a0)
			x2, y2 := ponto(r+grossura/2+10, a0)
			fmt.Fprintf(&trocas, "M%.1f %.1fL%.1f %.1f", x1, y1, x2, y2)
		}
		if trocas.Len() > 0 {
			p(`<path d="%s" stroke="%s" stroke-width="0.9" stroke-opacity="0.75"/>`, trocas.String(), texto)
		}
	}

	p(`<text x="%.0f" y="%.0f" font-size="34" font-weight="700" text-anchor="middle" fill="%s">%s</text>`, cx, cy+8, texto, dur(sum.Total))
	p(`<text x="%.0f" y="%.0f" font-size="14" text-anchor="middle" fill="%s">em foco</text>`, cx, cy+32, apagado)

	legenda(p, sum, cor)
	numeros(p, sessions, sum, from, to)

	p(`</svg>`)
	_, err := w.Write(b.Bytes())
	return err
}

func legenda(p func(string, ...any), sum stats.Summary, cor map[string]string) {
	var itens []stats.Item
	outros := stats.Item{Class: "outros"}
	for _, a := range sum.Apps {
		if cor[a.Class] == corOutro {
			outros.Duration += a.Duration
		} else {
			itens = append(itens, a)
		}
	}
	if outros.Duration > 0 {
		itens = append(itens, outros)
	}
	var maior time.Duration
	for _, a := range itens {
		maior = max(maior, a.Duration)
	}
	for i, a := range itens {
		y := 1108 + float64(i)*36
		c := corOutro
		if a != outros {
			c = cor[a.Class]
		}
		barra := 300 * float64(a.Duration) / float64(maior)
		p(`<text x="80" y="%.0f" font-size="18" fill="%s">%s</text>`, y+6, texto, html.EscapeString(cortar(nome(a.Class), 16)))
		p(`<rect x="270" y="%.0f" width="%.1f" height="14" rx="3" fill="%s"/>`, y-7, max(barra, 2), c)
		p(`<text x="%.0f" y="%.0f" font-size="16" fill="%s">%s</text>`, 270+max(barra, 2)+12, y+6, apagado, dur(a.Duration))
	}
}

func numeros(p func(string, ...any), sessions []focus.Session, sum stats.Summary, from, to time.Time) {
	var maior focus.Session
	for _, s := range sessions {
		if s.Start.Before(from) || !s.Start.Before(to) {
			continue
		}
		if s.Duration() > maior.Duration() {
			maior = s
		}
	}
	pico := 0
	for h, d := range sum.Hours {
		if d > sum.Hours[pico] {
			pico = h
		}
	}
	bloco := func(i int, valor, rotulo string) {
		y := 1118 + i*74
		p(`<text x="920" y="%d" font-size="28" font-weight="700" text-anchor="end" fill="%s">%s</text>`, y, texto, valor)
		p(`<text x="920" y="%d" font-size="14" text-anchor="end" fill="%s">%s</text>`, y+22, apagado, rotulo)
	}
	if sum.Sessions == 0 {
		return
	}
	bloco(0, fmt.Sprint(sum.Sessions), "sessões de foco")
	bloco(1, dur(maior.Duration()), "sessão mais longa ("+html.EscapeString(cortar(nome(maior.Class), 16))+")")
	bloco(2, fmt.Sprintf("%02dh", pico), "hora com mais foco")
}

func relogio(t time.Time) time.Duration {
	h, m, s := t.Clock()
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(s)*time.Second + time.Duration(t.Nanosecond())
}

// angulo em graus, no sentido horário a partir do topo
func angulo(d time.Duration) float64 {
	return abertura/2 + (360-abertura)*d.Hours()/24
}

func ponto(r, graus float64) (float64, float64) {
	rad := graus * math.Pi / 180
	return cx + r*math.Sin(rad), cy - r*math.Cos(rad)
}

// setor é o pedaço do anel de raio médio r entre dois ângulos. É preenchido em vez de
// traçado porque sessão de segundos dá um traço curto demais, que sai torto.
func setor(r, a0, a1 float64) string {
	fora, dentro := r+grossura/2, r-grossura/2
	x0, y0 := ponto(fora, a0)
	x1, y1 := ponto(fora, a1)
	x2, y2 := ponto(dentro, a1)
	x3, y3 := ponto(dentro, a0)
	grande := 0
	if a1-a0 > 180 {
		grande = 1
	}
	return fmt.Sprintf("M%.3f %.3fA%.0f %.0f 0 %d 1 %.3f %.3fL%.3f %.3fA%.0f %.0f 0 %d 0 %.3f %.3fZ",
		x0, y0, fora, fora, grande, x1, y1, x2, y2, dentro, dentro, grande, x3, y3)
}

func periodo(a, b time.Time) string {
	if a.Month() == b.Month() {
		return fmt.Sprintf("%d a %d %s %d", a.Day(), b.Day(), meses[b.Month()-1], b.Year())
	}
	return fmt.Sprintf("%d %s a %d %s %d", a.Day(), meses[a.Month()-1], b.Day(), meses[b.Month()-1], b.Year())
}

func nome(class string) string {
	if n, ok := nomes[class]; ok {
		return n
	}
	if class == "" {
		return "sem nome"
	}
	return class
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func dur(d time.Duration) string {
	m := int(d.Minutes())
	if m >= 60 {
		return fmt.Sprintf("%dh%02d", m/60, m%60)
	}
	return fmt.Sprintf("%dmin", m)
}
