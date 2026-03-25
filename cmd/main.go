package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"revise/config"
	"revise/internal/app"
)

func main() {
	cfg := config.MustLoad()

	serverErrors := make(chan error, 1)

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("Starting server on port: %s", cfg.HTTPServer.Port)
		serverErrors <- app.New(cfg).Run()
	}()

	select {
	case err := <-serverErrors:
		log.Fatalf("Critical error during server startup: %v", err)

	case sig := <-shutdown:
		log.Printf("Shutdown signal received: %v. Initiating graceful stop...", sig)

		fmt.Println("Server stopped successfully")
	}
}
