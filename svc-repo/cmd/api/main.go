package main

import (
	"log"
	"os"
	"strings"

	"svc-repo/internal/app"
)

func main() {
	router, err := app.BuildRouterFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	if err := router.Run(listenAddr()); err != nil {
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
