package hypr

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
)

// socket2 é o socket de eventos (o .socket.sock é o de comandos, usado pelo hyprctl)
func EventSocketPath() (string, error) {
	sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if sig == "" {
		return "", errors.New("HYPRLAND_INSTANCE_SIGNATURE vazia, o hyprland ta rodando?")
	}

	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", os.Getuid())
	}

	return filepath.Join(runtimeDir, "hypr", sig, ".socket2.sock"), nil
}

// Listen chama fn pra cada evento recebido, até o ctx ser cancelado ou a conexão cair.
func Listen(ctx context.Context, fn func(Event)) error {
	path, err := EventSocketPath()
	if err != nil {
		return err
	}

	conn, err := net.Dial("unix", path)
	if err != nil {
		return fmt.Errorf("conectando em %s: %w", path, err)
	}
	defer conn.Close()

	go func() {
		<-ctx.Done()
		conn.Close()
	}()

	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		ev, err := ParseEvent(sc.Text())
		if err != nil {
			continue
		}
		fn(ev)
	}

	if ctx.Err() != nil {
		return nil
	}
	return sc.Err()
}
