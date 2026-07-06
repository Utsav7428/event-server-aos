package socket

import (
	"fmt"
	"net"
)

type Listener struct {
	listener net.Listener
}

func NewListener(port int) (*Listener, error) {

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))

	if err != nil {
		return nil, err
	}

	return &Listener{
		listener: l,
	}, nil
}

func (l *Listener) Accept() (*Socket, error) {

	conn, err := l.listener.Accept()

	if err != nil {
		return nil, err
	}

	return New(conn), nil
}

func (l *Listener) Close() error {
	return l.listener.Close()
}

func (l *Listener) Addr() net.Addr {
	return l.listener.Addr()
}
