# ⚡ API Gateway

**Rate limiting. Circuit breaking. Live traffic, visualized.**

A lightweight API gateway built from scratch in Go. It sits in front of a backend service and makes one decision for every request: let it through, or don't. The rate limiters, the circuit breaker, and the proxy layer are all hand-built rather than pulled from a framework.

[→ Live demo](https://api-gateway-main-jy08.onrender.com)

`Go` `net/http` `WebSockets` `Render`

---

## Why this exists

Every API you've ever called (Stripe, GitHub, your bank's app) sits behind something like this. Its entire job is to make that one decision, fast, for every request that arrives.

This project is that infrastructure layer specifically: concurrency, state machines, and failure handling.

---

## Features

| | Feature | What it does |
|---|---|---|
| 🪣 | **Dual rate limiting** | Token Bucket allows controlled bursts and refills gradually over time. Sliding Window enforces a hard cap with no burst forgiveness. Both sit behind one shared interface, so the active strategy can be swapped live with no downtime. |
| 🔌 | **Circuit breaker** | A full closed, open, half-open state machine. After repeated backend failures, the gateway stops calling the dead service and fails fast. Recovery starts with exactly one cautious probe request before traffic fully reopens. |
| 🔁 | **Reverse proxy** | Every allowed request is forwarded to a real backend service using Go's `httputil.ReverseProxy`. The gateway itself never answers on the backend's behalf. |
| 📡 | **Live event stream** | Every allow, block, and breaker-trip decision is pushed to connected clients over a WebSocket the instant it happens. No polling. |
| 📊 | **Live dashboard** | A dark-themed control panel with an animated request-rate chart, a color-coded event feed, a breaker state badge, and a burst simulator to watch the system throttle itself on demand. |
| ⚙️ | **Live config** | Rate limiter parameters (capacity, refill rate, window size) can be adjusted from the dashboard itself. No restart, no redeploy. |

---

## Architecture

```
                  ┌──────────────────────────────────────────┐
                  │                 Gateway                   │
  Client ──────▶  │                                            │
                  │  Rate Limiter → Circuit Breaker → Proxy    │──▶  Backend Service
                  │  (token bucket /   (closed / open /         │
                  │   sliding window)    half-open)             │
                  │                                            │
                  │           ↓ broadcasts every decision       │
                  │              WebSocket Hub                  │
                  └──────────────────────────────────────────┘
                                     │
                                     ▼
                          Live Dashboard (browser)
```

Middleware is composed the same way production Go services typically do it: each layer wraps the next, with the cheapest check placed first.

```go
handler := rateLimitMiddleware(limiter, hub,
              circuitBreakerMiddleware(cb, hub,
                  ordersProxy))
```

### Project structure

```
api-gateway/
├── main.go               Server setup, middleware chaining, routes
├── limiter.go             Limiter, TokenBucket, RateLimiterStrategy interface
├── sliding_window.go       SlidingWindow strategy
├── circuit_breaker.go      CircuitBreaker state machine
├── hub.go                  WebSocket hub: connection management and broadcast
├── dashboard.html           Single-file live dashboard (vanilla JS, no framework)
└── backend-orders/          Standalone dummy backend service
    └── main.go              Simulates a real upstream API
```

---

## Design decisions that matter

- **Lazy token refill, no background timers.** Every `Allow()` call computes elapsed time since the last check and credits tokens proportionally. No goroutine sits idly ticking for clients that aren't even making requests.
- **Half-open is not optional.** Skipping straight from open to closed after a cooldown would re-flood a barely-recovered backend the instant the timer expires, so one cautious probe request always comes first.
- **Dashboard events never block the request path.** Every broadcast runs on its own goroutine. A slow or dead WebSocket connection can never stall an actual API request moving through the gateway.
- **One interface, two algorithms, zero coupling.** `TokenBucket` and `SlidingWindow` both satisfy `RateLimiterStrategy`. Swapping the active strategy touches zero request-handling code, since the middleware doesn't know or care which one is plugged in.

---

## Tech stack

| Layer | Choice | Why |
|---|---|---|
| Backend | Go | A goroutine-per-request concurrency model fits this workload well |
| Routing | `net/http` + `ServeMux` | No framework needed at this scope |
| Proxying | `httputil.ReverseProxy` | Standard library, production-grade |
| Real-time | `gorilla/websocket` | The most widely used Go WebSocket library |
| Frontend | Vanilla JS + Canvas API | Kept deliberately thin for a single live view |
| Deployment | Render, 2 independent services | Free-tier hosting, gateway and backend deployed separately |

---

## Try it live

1. Open the [live demo](https://api-gateway-main-jy08.onrender.com)
2. Click **Simulate Burst** and watch the token bucket throttle requests in real time
3. Switch the strategy to **Sliding Window** in the config panel and run it again. Same traffic pattern, visibly different throttling behavior.

*(Free-tier hosting, so the first load may take a few seconds to wake up.)*

---

## Running locally

**Prerequisites:** Go 1.21+

**1. Start the backend**
```
cd backend-orders
go run .          # :9001
```

**2. Start the gateway** (new terminal)
```
go run .          # :8080
```

**3. Open the dashboard**
```
http://localhost:8080
```

---

## Environment variables

| Variable | Purpose | Default |
|---|---|---|
| `BACKEND_URL` | URL of the upstream service to proxy to | `http://localhost:9001` |
| `PORT` | Port the gateway listens on | `8080` |

---

## Roadmap

- [x] Token bucket rate limiter
- [x] Sliding window rate limiter, swappable via a shared interface
- [x] Reverse proxy to a real backend service
- [x] Circuit breaker with half-open recovery
- [x] Live WebSocket event stream
- [x] Real-time dashboard with an animated traffic chart
- [x] Live rate-limiter reconfiguration from the dashboard
- [x] Deployed as two independent services (Render)
- [ ] Distributed rate limiting across multiple gateway instances (Redis-backed)
- [ ] Per-route rate limit configuration
- [ ] Structured request logging and metrics export

---

Built by Yug Agarwal, a systems-focused portfolio project on the part of infrastructure most people never see.
