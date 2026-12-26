package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/nogaretti/rastro/internal/hypr"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	lines := make(chan string)
	errc := make(chan error, 1)

	go func() {
		errc <- hypr.Listen(ctx, lines)
	}()

	for {
		select {
		case line := <-lines:
			fmt.Println(line)
		case err := <-errc:
			if err != nil {
				fmt.Fprintln(os.Stderr, "erro:", err)
				os.Exit(1)
			}
			return
		}
	}
}
