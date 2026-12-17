package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"time"
)

func rateLimitMiddleware(limiter *Limiter, hub *Hub, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientID := r.Header.Get("X-Client-ID")
		if clientID == "" {
			clientID = "anonymous"
		}

		if !limiter.Allow(clientID) {
			go hub.Broadcast(Event{Type: "blocked", Client: clientID, Path: r.URL.Path})
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprintln(w, "rate limit exceeded")
			return
		}

		go hub.Broadcast(Event{Type: "allowed", Client: clientID, Path: r.URL.Path})
		next.ServeHTTP(w, r)
	})
}

func circuitBreakerMiddleware(cb *CircuitBreaker, hub *Hub, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !cb.Allow() {
			go hub.Broadcast(Event{Type: "breaker_open", Path: r.URL.Path})
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintln(w, "circuit breaker open - backend unavailable")
			return
		}

		rec := &statusRecorder{ResponseWriter: w, statusCode: 200}
		next.ServeHTTP(rec, r)

		if rec.statusCode >= 500 {
			cb.RecordFailure()
		} else {
			cb.RecordSuccess()
		}
	})
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.statusCode = code
	r.ResponseWriter.WriteHeader(code)
}

func newProxy(target string) http.Handler {
	url, err := url.Parse(target)
	if err != nil {
		panic(err)
	}
	return httputil.NewSingleHostReverseProxy(url)
}

func parseFloatOr(s string, fallback float64) float64 {
	if s == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fallback
	}
	return v
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	limiter := NewLimiter("token_bucket")
	cb := NewCircuitBreaker(3, 5*time.Second)
	hub := NewHub()
	mux := http.NewServeMux()

	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "http://localhost:9001"
	}
	ordersProxy := newProxy(backendURL)

	handler := rateLimitMiddleware(limiter, hub, circuitBreakerMiddleware(cb, hub, ordersProxy))
	mux.Handle("/orders", handler)
	mux.HandleFunc("/ws", hub.HandleConnection)

	mux.Handle("/admin/strategy", withCORS(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		strategy := q.Get("strategy")

		if strategy != "" {
			limiter.SetStrategy(strategy)
		}

		if strategy == "token_bucket" {
			cap := parseFloatOr(q.Get("capacity"), 5)
			rate := parseFloatOr(q.Get("refillRate"), 1)
			limiter.SetTokenBucketConfig(cap, rate)
		}
		if strategy == "sliding_window" {
			limit := int(parseFloatOr(q.Get("limit"), 5))
			window := int(parseFloatOr(q.Get("windowSeconds"), 2))
			limiter.SetSlidingWindowConfig(limit, window)
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"strategy":"%s"}`, limiter.GetStrategy())
	})))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "dashboard.html")
	})

	fmt.Println("Server running on http://localhost:8080")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Println("Server running on port " + port)
	http.ListenAndServe(":"+port, mux)
}
