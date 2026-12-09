package workers

import (
	"context"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"retries-with-backoff-and-jitter/internal/jobs"
	"strconv"
	"time"
)

const (
	maxAttempts = 5
	productsURL = "http://localhost:8080/api/products"
)

func backoff(attempt int) time.Duration {
	const (
		base = 100 * time.Millisecond
		max  = 5 * time.Second
	)

	delay := base
	for i := 0; i < attempt && delay < max; i++ {
		delay *= 2
	}
	if delay > max {
		return max
	}
	return delay
}

// jitter uses full jitter: choose a random delay from zero up to the
// exponential backoff cap. This spreads concurrent retries over time.
func jitter(cap time.Duration) time.Duration {
	if cap <= 0 {
		return 0
	}
	return time.Duration(rand.Int63n(int64(cap)))
}

func parseRetryAfter(value string) time.Duration {
	if d, err := time.ParseDuration(value); err == nil && d > 0 {
		return d
	}
	if seconds, err := strconv.Atoi(value); err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	if when, err := http.ParseTime(value); err == nil {
		if d := time.Until(when); d > 0 {
			return d
		}
	}
	return 0
}

func fetchProducts(ctx context.Context, client *http.Client, jobName string) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, productsURL, nil)
		if err != nil {
			return nil, err
		}

		resp, err := client.Do(req)
		var retryAfter time.Duration
		retryable := err != nil
		if err != nil {
			lastErr = err
		} else {
			body, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()

			if readErr != nil {
				lastErr = readErr
				retryable = true
			} else if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
				return body, nil
			} else {
				lastErr = fmt.Errorf("products API returned %s", resp.Status)
				retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
				retryable = resp.StatusCode == http.StatusTooManyRequests ||
					resp.StatusCode >= http.StatusInternalServerError
			}
		}

		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !retryable {
			return nil, lastErr
		}
		if attempt == maxAttempts-1 {
			break
		}

		delay := jitter(backoff(attempt))
		if retryAfter > 0 {
			// Treat Retry-After as a minimum, then add jitter so consumers
			// do not all retry at the same instant.
			delay += retryAfter
		}
		fmt.Printf("job %q attempt %d/%d failed (%v); retrying in %s\n",
			jobName, attempt+1, maxAttempts, lastErr, delay)

		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("retry budget exhausted after %d attempts: %w", maxAttempts, lastErr)
}

func LogCatalogWorker(ctx context.Context, workerID int, jobCh <-chan jobs.Job) {
	client := &http.Client{Timeout: 3 * time.Second}

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobCh:
			if !ok {
				return
			}

			body, err := fetchProducts(ctx, client, job.Name)
			if err != nil {
				fmt.Printf("worker %d: job %q failed: %v\n", workerID, job.Name, err)
				continue
			}
			fmt.Printf("worker %d: job %q completed; fetched products: %s\n", workerID, job.Name, body)
		}
	}
}
