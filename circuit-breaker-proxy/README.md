Circuit Breaker Proxy

The circuit breaker pattern is a resilience and fault-tolerance design pattern in distributed systems. Modeled after an electrical circuit breaker, it wraps calls to a remote service, database, or external API, monitors failures, and stops sending traffic to a degraded dependency so the calling service does not exhaust threads, connections, or latency budgets waiting on doomed requests.

In this example we've got a proxy, a products service and a cart service.

The cart service failure can be simulated by passing in a X-Simulate-Failure Header to the GET /api/cart endpoint defined in the gateway, it would forward this header to the cart service and return a 503 Service Unavailable error:

```shell
curl -i -H 'X-Simulate-Failure: true' http://localhost:8081/api/cart
```

The first failures return 503; after five, the breaker opens and rejects requests until its reset timeout expires.

In order to start it up it simply run docker compose up --build in the console. 
