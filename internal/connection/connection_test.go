package connection

import (
	"net"
	"testing"

	"github.com/Utsav7428/event-server-aos/internal/socket"
)

func TestConnection(t *testing.T) {

	server, client := net.Pipe()

	defer server.Close()
	defer client.Close()

	s := socket.New(server)

	conn := New(s)

	if conn.Socket == nil {
		t.Fatal("socket nil")
	}

	if conn.ReadBuffer == nil {
		t.Fatal("read buffer nil")
	}

	if conn.WriteBuffer == nil {
		t.Fatal("write buffer nil")
	}
	if conn.Parser == nil {
		t.Fatal("parser is nil")
	}
	if conn.Closed {
		t.Fatal("connection should be open")
	}

	err := conn.Close()

	if err != nil {
		t.Fatal(err)
	}

	if !conn.Closed {
		t.Fatal("connection should be closed")
	}

}
