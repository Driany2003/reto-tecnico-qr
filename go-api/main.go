package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"reto-tecnico/go-api/internal/api"
)

func main() {
	port := env("PORT", "8080")
	statsURL := strings.TrimRight(env("STATS_API_URL", "http://localhost:3000"), "/")
	parsed, err := url.Parse(statsURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		log.Fatal("STATS_API_URL must be an absolute HTTP or HTTPS URL")
	}
	app := api.NewApp(api.StatisticsClient{
		URL:  statsURL,
		HTTP: &http.Client{Timeout: 5 * time.Second},
	})
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdown
		if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()
	log.Printf("Go API listening on :%s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
