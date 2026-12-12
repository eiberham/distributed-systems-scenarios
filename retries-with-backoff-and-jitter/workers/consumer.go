package workers

import (
	"context"
	"encoding/json"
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
	// products url is the endpoint for fetching products from the api.
	url = "http://localhost:8080/api/products"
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

func fetch[T any](ctx context.Context, client *http.Client, url string) (T, error) {
	var zero T
	var lastErr error

	for attempt := 0; attempt < maxAttempts; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return zero, err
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
				var result T
				if err := json.Unmarshal(body, &result); err != nil {
					return zero, fmt.Errorf("decode response from %s: %w", url, err)
				}
				return result, nil
			} else {
				lastErr = fmt.Errorf("request to %s returned %s", url, resp.Status)
				retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
				retryable = resp.StatusCode == http.StatusTooManyRequests ||
					resp.StatusCode >= http.StatusInternalServerError
			}
		}

		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		if !retryable {
			return zero, lastErr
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
		fmt.Printf("request to %s attempt %d/%d failed (%v); retrying in %s\n",
			url, attempt+1, maxAttempts, lastErr, delay)

		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
		case <-ctx.Done():
			timer.Stop()
			return zero, ctx.Err()
		}
	}

	return zero, fmt.Errorf("retry budget exhausted after %d attempts: %w", maxAttempts, lastErr)
}

func LogCatalogWorker(ctx context.Context, workerID int, jobCh <-chan jobs.Job) {
	client := &http.Client{Timeout: 3 * time.Second}
	// The worker waits for either a cancellation signal or a job.
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobCh:
			if !ok {
				return
			}

			products, err := fetch[[]map[string]any](ctx, client, url)
			if err != nil {
				fmt.Printf("worker %d: job %q failed: %v\n", workerID, job.Name, err)
				continue
			}
			fmt.Printf("worker %d: job %q completed; fetched products: %v\n", workerID, job.Name, products)
		}
	}
}
