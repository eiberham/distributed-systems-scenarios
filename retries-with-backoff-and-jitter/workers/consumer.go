package workers

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"retries-with-backoff-and-jitter/internal/jobs"
	"time"
)

func retry(ctx context.Context, attempts int, fn func() error) error {
	for i := 0; i < attempts; i++ {
		if err := fn(); err == nil {
			return nil
		}
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return errors.New("retry budget exhausted")
}

func backoff(attempt int) time.Duration {
	base := 100 * time.Millisecond
	max := 5 * time.Second

	d := time.Duration(1<<attempt) * base
	if d > max {
		return max
	}
	return d
}

func jitter(d time.Duration) time.Duration {
	return time.Duration(rand.Int63n(int64(d)))
}

func isRetryable(err error, resp *http.Response) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if resp == nil {
		return true // network failure
	}
	return resp.StatusCode >= 500 || resp.StatusCode == 429
}

func LogCatalogWorker(jobs <-chan jobs.Job) {
	for job := range jobs {
		fmt.Println("Logging job:", job.Name)
		// call products api and retry failures with backoff and jitter
	}
}
