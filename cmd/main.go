package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "[morse] ", log.LstdFlags)

	s := server.NewServer(logger)

	err := s.Srv.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
