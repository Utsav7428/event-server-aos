package server

import "github.com/Utsav7428/event-server-aos/internal/event"

func (s *Server) Run() error {

	for {

		events, err := s.Poller.Wait()
		if err != nil {
			return err
		}

		for _, ev := range events {

			switch ev.Type {

			case event.EventRead:
				if err := s.handleRead(ev); err != nil {
					return err
				}

			case event.EventAccept:
				if err := s.handleAccept(ev); err != nil {
					return err
				}

			case event.EventWrite:
				if err := s.handleWrite(ev); err != nil {
					return err
				}

			default:
				if err := s.handleEvent(ev); err != nil {
					return err
				}
			}
		}
	}
}
