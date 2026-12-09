package workers

import (
	"fmt"
	"retries-with-backoff-and-jitter/internal/jobs"
)

func RefreshCatalogWorker(j chan<- jobs.Job) {
	defer close(j) // producer closes it when no more jobs will be sent
	for i := 1; i <= 10; i++ {
		j <- jobs.Job{Name: fmt.Sprintf("refresh catalog #%d", i)}
	}
}
