package main

import (
	"context"
	"log"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
	"github.com/nogaretti/rastro/internal/hypr"
	"github.com/nogaretti/rastro/internal/store"
)

// sessões menores que isso são só alt-tab passando pelas janelas
const minSession = time.Second

func runDaemon(ctx context.Context) error {
	path := store.DefaultPath()
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()
	log.Println("gravando em", path)

	var tr focus.Tracker
	save := func(s focus.Session, ok bool) {
		if !ok || s.Duration() < minSession {
			return
		}
		if err := st.InsertSession(s); err != nil {
			log.Println("erro salvando sessao:", err)
		}
	}

	err = hypr.Listen(ctx, func(ev hypr.Event) {
		save(tr.Handle(ev, time.Now()))
	})

	// fecha a sessão aberta antes de sair, senão perde o último pedaço
	save(tr.Flush(time.Now()))
	return err
}
