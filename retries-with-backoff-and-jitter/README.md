Retries with backoff and jitter

How it works

- A simulated products API enforces a small request limit in its own memory and returns 429 with Retry-After when exceeded. Because all workers call that one API instance, they share its limit.
- Multiple worker instances call the API.
- Workers retry 429 and temporary 5xx errors using capped exponential backoff with jitter.