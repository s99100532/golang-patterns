package main

import (
	"log"
	"os"
	"strings"

	"svc-repo/internal/app"
)

func main() {
	a, err := app.Build()
	if err != nil {
		log.Fatal(err)
	}

	if err := a.Router.Run(listenAddr()); err != nil {
		log.Fatal(err)
	}
}

func listenAddr() string {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	return ":" + port
}
