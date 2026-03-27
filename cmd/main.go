package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	mux := server.Init(logger)
	err := mux.Server.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
