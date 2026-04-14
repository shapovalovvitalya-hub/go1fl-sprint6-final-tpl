package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// let's create a logger
	logger := log.New(os.Stdout, "INFO: ", log.LstdFlags)

	// let's create a server
	srv := server.New(logger)

	// let's start the server
	err := srv.HTTP.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}