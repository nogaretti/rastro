package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func usage() {
	fmt.Fprintln(os.Stderr, `uso: rastro <comando>

comandos:
  daemon   grava as sessoes de foco no banco
  stats    mostra o tempo por app, titulo e hora (stats [hoje|semana])
  poster   desenha a semana em svg (poster [passada])
  json     dados do painel do quickshell
  debug    mostra os eventos do hyprland ao vivo`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch os.Args[1] {
	case "daemon":
		err = runDaemon(ctx)
	case "stats":
		err = runStats(os.Args[2:])
	case "poster":
		err = runPoster(os.Args[2:])
	case "json":
		err = runJSON()
	case "debug":
		err = runDebug(ctx)
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "rastro:", err)
		os.Exit(1)
	}
}
