package event

import (
	"errors"

	"github.com/Utsav7428/event-server-aos/internal/socket"
)

var ErrNotImplemented = errors.New("poller not implemented on this platform")

type Poller struct {
	sockets []*socket.Socket
}

func New() *Poller {
	return &Poller{
		sockets: make([]*socket.Socket, 0),
	}
}

func (p *Poller) Register(s *socket.Socket) {
	p.sockets = append(p.sockets, s)
}

func (p *Poller) Unregister(s *socket.Socket) {

	for i := range p.sockets {

		if p.sockets[i] == s {

			p.sockets = append(
				p.sockets[:i],
				p.sockets[i+1:]...,
			)

			return
		}
	}
}

func (p *Poller) Wait() ([]Event, error) {

	return nil, ErrNotImplemented
}
