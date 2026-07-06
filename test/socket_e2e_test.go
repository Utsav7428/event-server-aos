package test

import (
	"net"
	"testing"

	"github.com/Utsav7428/event-server-aos/internal/socket"
)

func TestAcceptConnection(t *testing.T) {

	l, err := socket.NewListener(0)

	if err != nil {
		t.Fatal(err)
	}

	defer l.Close()

	done := make(chan struct{})

	go func() {

		client, err := l.Accept()

		if err != nil {
			t.Error(err)
			return
		}

		client.Close()

		close(done)

	}()

	conn, err := net.Dial("tcp", l.Addr().String())

	if err != nil {
		t.Fatal(err)
	}

	defer conn.Close()

	<-done
}
