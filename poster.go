package main

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"github.com/nogaretti/rastro/internal/poster"
	"github.com/nogaretti/rastro/internal/store"
)

// runPoster grava rastro-<segunda-feira>.svg na pasta atual.
func runPoster(args []string) error {
	from := poster.WeekStart(time.Now())
	switch {
	case len(args) == 0:
	case len(args) == 1 && args[0] == "passada":
		from = from.AddDate(0, 0, -7)
	default:
		return fmt.Errorf("uso: rastro poster [passada]")
	}

	st, err := store.Open(store.DefaultPath())
	if err != nil {
		return err
	}
	defer st.Close()

	sessions, err := st.Sessions(from, from.AddDate(0, 0, 7))
	if err != nil {
		return err
	}
	if len(sessions) == 0 {
		return fmt.Errorf("nada gravado na semana de %s", from.Format("02/01"))
	}

	salvas, err := st.AppColors()
	if err != nil {
		return err
	}
	slots := poster.Colors(sessions, from, salvas)
	if err := st.SaveAppColors(slots); err != nil {
		return err
	}

	var b bytes.Buffer
	if err := poster.Render(&b, sessions, from, slots); err != nil {
		return err
	}
	arquivo := "rastro-" + from.Format("2006-01-02") + ".svg"
	if err := os.WriteFile(arquivo, b.Bytes(), 0o644); err != nil {
		return err
	}
	fmt.Println(arquivo)
	return nil
}
