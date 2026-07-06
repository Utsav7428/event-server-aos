package server

import "github.com/Utsav7428/event-server-aos/internal/event"

func (s *Server) handleAccept(ev event.Event) error {
	// TODO: create connection from socket
	// conn := connection.New(ev.Conn.Socket)
	// s.register(conn)

	return nil
}

func (s *Server) handleRead(ev event.Event) error {
	// TODO:
	// 1. read from socket
	// 2. feed connection buffer
	// 3. run parser
	// 4. if done → move to handler

	return nil
}

func (s *Server) handleWrite(ev event.Event) error {
	// TODO:
	// flush response buffer to socket

	return nil
}

func (s *Server) handleEvent(ev event.Event) error {
	// optional logging / cleanup
	return nil
}
