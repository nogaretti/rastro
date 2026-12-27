package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/nogaretti/rastro/internal/focus"
	"github.com/nogaretti/rastro/internal/hypr"
	"github.com/nogaretti/rastro/internal/idle"
	"github.com/nogaretti/rastro/internal/store"
)

// sessões menores que isso são só alt-tab passando pelas janelas
const minSession = time.Second

// tempo sem mexer em nada até contar como parado
const idleTimeout = 2 * time.Minute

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

	// o foco e a inatividade chegam de goroutines diferentes
	var mu sync.Mutex

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	wg.Go(func() {
		err := idle.Watch(ctx, idleTimeout, func(parado bool) {
			mu.Lock()
			defer mu.Unlock()
			if parado {
				save(tr.Idle(time.Now().Add(-idleTimeout)))
			} else {
				tr.Resume(time.Now())
			}
		})
		if err != nil {
			log.Println("sem detectar inatividade:", err)
		}
		// se a conexão caiu com o usuário parado, ninguém mais avisaria da volta
		mu.Lock()
		defer mu.Unlock()
		tr.Resume(time.Now())
	})

	err = hypr.Listen(ctx, func(ev hypr.Event) {
		mu.Lock()
		defer mu.Unlock()
		save(tr.Handle(ev, time.Now()))
	})

	cancel()
	wg.Wait()

	// fecha a sessão aberta antes de sair, senão perde o último pedaço
	save(tr.Flush(time.Now()))
	return err
}
