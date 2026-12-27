package poster

import (
	"time"

	"github.com/nogaretti/rastro/internal/focus"
	"github.com/nogaretti/rastro/internal/stats"
)

const (
	maxApps = 5 // com cor própria por pôster, o resto vira "outros"

	// app com menos de 1/100 do tempo da semana não gasta uma cor
	fracaoMinima = 100
)

var paleta = [...]string{"#338ced", "#e76624", "#00a888", "#d28e05", "#e24d8b", "#0aac23", "#9887ef", "#eb6263"}

// Colors escolhe a posição na paleta dos apps principais da semana. Quem já está em
// salvas mantém a cor, os novos pegam a primeira que ninguém usa.
//
// Com mais apps do que cores, dois podem dividir a mesma. Se caírem na mesma semana,
// o menos usado pega outra só nesse pôster.
func Colors(sessions []focus.Session, from time.Time, salvas map[string]int) map[string]int {
	sum := stats.Compute(sessions, from, from.AddDate(0, 0, 7))

	var top []string
	for _, a := range sum.Apps {
		if len(top) < maxApps && a.Duration*fracaoMinima >= sum.Total {
			top = append(top, a.Class)
		}
	}

	var donos [len(paleta)]int // quantos apps já têm essa cor
	for _, slot := range salvas {
		if slot >= 0 && slot < len(paleta) {
			donos[slot]++
		}
	}

	out := map[string]int{}
	var naSemana [len(paleta)]bool
	for _, class := range top {
		if slot, ok := salvas[class]; ok && slot >= 0 && slot < len(paleta) && !naSemana[slot] {
			out[class] = slot
			naSemana[slot] = true
		}
	}
	for _, class := range top {
		if _, ok := out[class]; ok {
			continue
		}
		melhor := -1
		for slot := range paleta {
			if !naSemana[slot] && (melhor < 0 || donos[slot] < donos[melhor]) {
				melhor = slot
			}
		}
		out[class] = melhor
		naSemana[melhor] = true
		donos[melhor]++
	}
	return out
}

// Color devolve a cor do app no pôster, dado o resultado do Colors.
func Color(slots map[string]int, class string) string {
	if slot, ok := slots[class]; ok {
		return paleta[slot]
	}
	return corOutro
}

// AppName devolve o nome bonito do app.
func AppName(class string) string {
	return nome(class)
}
