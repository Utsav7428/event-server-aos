package event

import (
	"net"
	"testing"

	"github.com/Utsav7428/event-server-aos/internal/socket"
)

func TestRegister(t *testing.T) {

	server, client := net.Pipe()

	defer server.Close()
	defer client.Close()

	s := socket.New(server)

	p := New()

	p.Register(s)

	if len(p.sockets) != 1 {
		t.Fatal("register failed")
	}

	p.Unregister(s)

	if len(p.sockets) != 0 {
		t.Fatal("unregister failed")
	}
}
