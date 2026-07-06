package server

import (
	"github.com/Utsav7428/event-server-aos/internal/connection"
	"github.com/Utsav7428/event-server-aos/internal/event"
	"github.com/Utsav7428/event-server-aos/internal/socket"
)

type Server struct {
	Listener *socket.Listener

	Poller *event.Poller

	Connections map[*socket.Socket]*connection.Connection
}

func New(port int) (*Server, error) {

	listener, err := socket.NewListener(port)
	if err != nil {
		return nil, err
	}

	return &Server{
		Listener:    listener,
		Poller:      event.New(),
		Connections: make(map[*socket.Socket]*connection.Connection),
	}, nil
}

func (s *Server) RemoveConnection(sock *socket.Socket) error {

	conn, ok := s.Connections[sock]
	if !ok {
		return nil
	}

	delete(s.Connections, sock)

	s.Poller.Unregister(sock)

	return conn.Close()
}
func (s *Server) AddConnection(sock *socket.Socket) *connection.Connection {

	conn := connection.New(sock)

	s.Connections[sock] = conn

	s.Poller.Register(sock)

	return conn
}
