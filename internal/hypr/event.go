package hypr

import (
	"errors"
	"strings"
)

// Uma linha do socket2 tem o formato NOME>>DADOS, ex: "activewindow>>kitty,meu titulo"
type Event struct {
	Name string
	Data string
}

func ParseEvent(line string) (Event, error) {

	nome, dados, encontrou := strings.Cut(line, ">>")

	ev := Event{}

	if !encontrou || nome == "" {
		return ev, errors.New("string vazia ou nao formatada")
	}

	ev.Name = nome
	ev.Data = dados

	return ev, nil
}

// Args quebra o Data em exatamente n campos separados por virgula.
func (e Event) Args(n int) []string {
	partes := strings.SplitN(e.Data, ",", n)
	resultado := make([]string, n)

	for i := 0; i < len(partes); i++ {
		resultado[i] = partes[i]
	}

	return resultado
}
