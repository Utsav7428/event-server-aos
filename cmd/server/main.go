package main

import (
	"log"

	"github.com/Utsav7428/event-server-aos/internal/server"
)

func main() {

	srv, err := server.New(8080)

	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(srv.Run())
}
