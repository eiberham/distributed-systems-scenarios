## Retries with backoff and jitter

How it works

- A simulated products API enforces a small request limit in its own memory and returns 429 with Retry-After when exceeded. Because all workers call that one API instance, they share its limit.
- Multiple worker instances call the API.
- Workers retry 429 and temporary 5xx errors using capped exponential backoff with jitter.

#### When to use this pattern?

This is useful when a failure is likely temporary and trying again may succeed, such as a brief network interruption, a 503, or a 429 that includes a Retry-After hint (rate-limited API).

Backoff spaces out attempts; jitter varies the wait so many clients don’t all retry at once and overload the service again.