package main

import (
	"context"
	"fmt"
	"time"

	"github.com/nogaretti/rastro/internal/hypr"
)

func runDebug(ctx context.Context) error {
	return hypr.Listen(ctx, func(ev hypr.Event) {
		fmt.Printf("%s  %-18s %q\n", time.Now().Format("15:04:05"), ev.Name, ev.Data)
	})
}
