package idle

import (
	"encoding/binary"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
)

// finge ser o compositor do outro lado de um pipe
func rodar(t *testing.T, servidor func(net.Conn)) ([]bool, error) {
	t.Helper()
	cliente, srv := net.Pipe()
	defer cliente.Close()
	prazo := time.Now().Add(5 * time.Second)
	cliente.SetDeadline(prazo)
	srv.SetDeadline(prazo)

	go func() {
		defer srv.Close()
		recv(srv) // get_registry
		recv(srv) // sync
		servidor(srv)
	}()

	var got []bool
	err := watch(cliente, 2*time.Minute, func(idle bool) { got = append(got, idle) })
	return got, err
}

func TestWatch(t *testing.T) {
	pedido := make(chan []byte, 1)
	got, _ := rodar(t, func(c net.Conn) {
		send(c, idRegistry, 0, arg(7), str(ifaceSeat), arg(9))
		send(c, idRegistry, 0, arg(8), str("outra_coisa"), arg(1))
		send(c, idRegistry, 0, arg(9), str(ifaceNotifier), arg(2))
		send(c, idSync, 0, arg(0))
		for _, name := range []uint32{7, 9} {
			obj, op, body, _ := recv(c)
			if obj != idRegistry || op != 0 || binary.NativeEndian.Uint32(body) != name {
				t.Errorf("bind errado: obj=%d op=%d body=%v", obj, op, body)
			}
		}
		_, _, body, _ := recv(c)
		pedido <- body
		send(c, idNotification, 0)
		send(c, idNotification, 1)
	})

	if !slices.Equal(got, []bool{true, false}) {
		t.Errorf("avisos = %v, esperava [true false]", got)
	}
	want := slices.Concat(arg(idNotification), arg(120000), arg(idSeat))
	if body := <-pedido; !slices.Equal(body, want) {
		t.Errorf("get_idle_notification = %v, esperava %v", body, want)
	}
}

func TestCompositorSemSuporte(t *testing.T) {
	_, err := rodar(t, func(c net.Conn) {
		send(c, idRegistry, 0, arg(7), str(ifaceSeat), arg(9))
		send(c, idSync, 0, arg(0))
		recv(c) // bind do seat
	})
	if err == nil || !strings.Contains(err.Error(), ifaceNotifier) {
		t.Errorf("err = %v", err)
	}
}

func TestErroDoCompositor(t *testing.T) {
	_, err := rodar(t, func(c net.Conn) {
		send(c, idDisplay, 0, arg(1), arg(0), str("deu ruim"))
	})
	if err == nil || !strings.Contains(err.Error(), "deu ruim") {
		t.Errorf("err = %v", err)
	}
}
