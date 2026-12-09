package main

import (
	"context"
	"os"
	"time"

	h "retries-with-backoff-and-jitter/internal/handlers"
	"retries-with-backoff-and-jitter/internal/jobs"
	l "retries-with-backoff-and-jitter/internal/limiter"
	w "retries-with-backoff-and-jitter/workers"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
)

func main() {
	godotenv.Load()

	e := echo.New()

	l := l.NewWindow(5, 10*time.Second) // 5 requests per 10 seconds

	r := e.Group("/api")
	r.GET("/products", h.GetProducts(l))

	jobCh := make(chan jobs.Job, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for workerID := 1; workerID <= 3; workerID++ {
		go w.LogCatalogWorker(ctx, workerID, jobCh)
	}
	go w.RefreshCatalogWorker(jobCh)

	if err := e.Start(":" + os.Getenv("PORT")); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}

}
