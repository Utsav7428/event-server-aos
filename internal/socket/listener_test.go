package socket

import (
	"net"
	"testing"
)

func TestListener(t *testing.T) {

	l, err := NewListener(0)

	if err != nil {
		t.Fatal(err)
	}

	defer l.Close()

	_, port, err := net.SplitHostPort(l.Addr().String())

	if err != nil {
		t.Fatal(err)
	}

	if port == "" {
		t.Fatal("port should not be empty")
	}
}
