package socket

import (
	"io"
	"net"
)

type Socket struct {
	Conn net.Conn
}

func New(conn net.Conn) *Socket {
	return &Socket{
		Conn: conn,
	}
}

func (s *Socket) Read(buf []byte) (int, error) {
	return s.Conn.Read(buf)
}

func (s *Socket) Write(buf []byte) (int, error) {
	return s.Conn.Write(buf)
}

func (s *Socket) Close() error {
	return s.Conn.Close()
}

func (s *Socket) RemoteAddr() net.Addr {
	return s.Conn.RemoteAddr()
}

func (s *Socket) LocalAddr() net.Addr {
	return s.Conn.LocalAddr()
}

func (s *Socket) IsClosed(err error) bool {
	return err == io.EOF
}
