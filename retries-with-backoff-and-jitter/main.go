package main

import (
	"os"
	"time"

	h "retries-with-backoff-and-jitter/internal/handlers"
	l "retries-with-backoff-and-jitter/internal/limiter"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
)

func main() {
	godotenv.Load()

	e := echo.New()

	l := l.NewWindow(5, 10*time.Second) // 5 requests per 10 seconds

	r := e.Group("/api")
	r.GET("/products", h.GetProducts(l))

	if err := e.Start(":" + os.Getenv("PORT")); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

	// Start up the workers
}
