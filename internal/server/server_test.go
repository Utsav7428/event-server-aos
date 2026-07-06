package server

import (
	"net"
	"testing"

	"github.com/Utsav7428/event-server-aos/internal/socket"
)

func TestAddRemoveConnection(t *testing.T) {
	srv, err := New(0)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Listener.Close()

	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	sock := socket.New(serverConn)

	conn := srv.AddConnection(sock)
	if conn == nil {
		t.Fatal("connection is nil")
	}

	if len(srv.Connections) != 1 {
		t.Fatalf("expected 1 connection got %d", len(srv.Connections))
	}

	if err := srv.RemoveConnection(sock); err != nil {
		t.Fatal(err)
	}

	if len(srv.Connections) != 0 {
		t.Fatal("connection was not removed")
	}
}
