package workers

import "retries-with-backoff-and-jitter/internal/jobs"

func RefreshCatalogWorker(j chan<- jobs.Job) {
	defer close(j) // producer closes it when no more jobs will be sent
	j <- jobs.Job{Name: "refresh catalog"}
}
