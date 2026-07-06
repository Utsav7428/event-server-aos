package socket

import (
	"net"
	"testing"
)

func TestSocketReadWrite(t *testing.T) {

	server, client := net.Pipe()

	defer server.Close()
	defer client.Close()

	s := New(server)

	go func() {
		client.Write([]byte("hello"))
	}()

	buf := make([]byte, 5)

	n, err := s.Read(buf)

	if err != nil {
		t.Fatal(err)
	}

	if n != 5 {
		t.Fatal("expected 5 bytes")
	}

	if string(buf) != "hello" {
		t.Fatal("unexpected data")
	}
}
