// Package idle avisa quando o usuário para de mexer no pc e quando volta.
//
// Fala o protocolo do wayland direto no socket, só o pedaço do ext-idle-notify-v1.
// O compositor já respeita os inibidores: com um player pedindo pra tela não apagar,
// o aviso de inatividade não chega.
package idle

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

// ids dos objetos, escolhidos por nós. O 1 é sempre o wl_display.
const (
	idDisplay = iota + 1
	idRegistry
	idSync
	idSeat
	idNotifier
	idNotification
)

const (
	ifaceSeat     = "wl_seat"
	ifaceNotifier = "ext_idle_notifier_v1"
)

// SocketPath devolve o socket do compositor.
func SocketPath() (string, error) {
	display := os.Getenv("WAYLAND_DISPLAY")
	if display == "" {
		return "", errors.New("WAYLAND_DISPLAY vazia")
	}
	if filepath.IsAbs(display) {
		return display, nil
	}
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", os.Getuid())
	}
	return filepath.Join(runtimeDir, display), nil
}

// Watch chama fn(true) depois de timeout sem atividade e fn(false) na volta,
// até o ctx ser cancelado ou a conexão cair.
func Watch(ctx context.Context, timeout time.Duration, fn func(idle bool)) error {
	path, err := SocketPath()
	if err != nil {
		return err
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer conn.Close()

	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()

	err = watch(conn, timeout, fn)
	if ctx.Err() != nil {
		return nil
	}
	return err
}

func watch(conn io.ReadWriter, timeout time.Duration, fn func(bool)) error {
	// get_registry lista os globais, e o sync avisa quando a lista acabou
	if err := send(conn, idDisplay, 1, arg(idRegistry)); err != nil {
		return err
	}
	if err := send(conn, idDisplay, 0, arg(idSync)); err != nil {
		return err
	}

	globais := map[string]uint32{}
	for {
		obj, op, body, err := recv(conn)
		if err != nil {
			return err
		}

		switch {
		case obj == idDisplay && op == 0: // error
			return displayError(body)

		case obj == idRegistry && op == 0: // global: name, interface, version
			if len(body) < 8 {
				return errors.New("wayland: mensagem curta demais")
			}
			iface, err := readString(body[4:])
			if err != nil {
				return err
			}
			if _, ok := globais[iface]; !ok {
				globais[iface] = binary.NativeEndian.Uint32(body)
			}

		case obj == idSync && op == 0: // done
			if err := subscribe(conn, globais, timeout); err != nil {
				return err
			}

		case obj == idNotification && op == 0:
			fn(true)
		case obj == idNotification && op == 1:
			fn(false)
		}
	}
}

func subscribe(w io.Writer, globais map[string]uint32, timeout time.Duration) error {
	for _, g := range []struct {
		iface string
		id    uint32
	}{{ifaceSeat, idSeat}, {ifaceNotifier, idNotifier}} {
		name, ok := globais[g.iface]
		if !ok {
			return fmt.Errorf("o compositor não tem %s", g.iface)
		}
		// bind: name, interface, version, id novo
		if err := send(w, idRegistry, 0, arg(name), str(g.iface), arg(1), arg(g.id)); err != nil {
			return err
		}
	}
	// get_idle_notification: id novo, timeout em ms, seat
	return send(w, idNotifier, 1, arg(idNotification), arg(uint32(timeout.Milliseconds())), arg(idSeat))
}

// Mensagem: id do objeto, tamanho total<<16 | opcode, argumentos alinhados em 4 bytes.
func send(w io.Writer, obj uint32, op uint16, args ...[]byte) error {
	msg := append(arg(obj), 0, 0, 0, 0)
	for _, a := range args {
		msg = append(msg, a...)
	}
	binary.NativeEndian.PutUint32(msg[4:], uint32(len(msg))<<16|uint32(op))
	_, err := w.Write(msg)
	return err
}

func recv(r io.Reader) (obj uint32, op uint16, body []byte, err error) {
	var h [8]byte
	if _, err = io.ReadFull(r, h[:]); err != nil {
		return
	}
	obj = binary.NativeEndian.Uint32(h[:])
	x := binary.NativeEndian.Uint32(h[4:])
	op = uint16(x)
	n := int(x >> 16)
	if n < len(h) {
		return 0, 0, nil, errors.New("wayland: tamanho de mensagem invalido")
	}
	body = make([]byte, n-len(h))
	_, err = io.ReadFull(r, body)
	return
}

func arg(v uint32) []byte {
	return binary.NativeEndian.AppendUint32(nil, v)
}

// str: tamanho contando o \0, bytes, \0 e enchimento até múltiplo de 4
func str(s string) []byte {
	b := append(arg(uint32(len(s)+1)), s...)
	b = append(b, 0)
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func readString(b []byte) (string, error) {
	if len(b) < 4 {
		return "", errors.New("wayland: string invalida")
	}
	n := uint64(binary.NativeEndian.Uint32(b))
	if n == 0 || n > uint64(len(b)-4) {
		return "", errors.New("wayland: string invalida")
	}
	return string(b[4 : 4+n-1]), nil
}

func displayError(body []byte) error {
	if len(body) >= 8 {
		if msg, err := readString(body[8:]); err == nil {
			return fmt.Errorf("wayland: %s", msg)
		}
	}
	return errors.New("wayland: erro do compositor")
}
