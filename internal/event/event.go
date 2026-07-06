package event

import "github.com/Utsav7428/event-server-aos/internal/connection"

type Type int

const (
	EventAccept Type = iota
	EventRead
	EventWrite
	EventError
)

type Event struct {
	Type Type

	Conn *connection.Connection
}
