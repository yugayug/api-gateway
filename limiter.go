package main

import (
	"sync"
	"time"
)

type RateLimiterStrategy interface {
	Allow() bool
}

type TokenBucket struct {
	mu         sync.Mutex
	tokens     float64
	capacity   float64
	refillRate float64
	lastRefill time.Time
}

func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * b.refillRate
	if b.tokens > b.capacity {
		b.tokens = b.capacity
	}
	b.lastRefill = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

type Limiter struct {
	mu       sync.Mutex
	buckets  map[string]RateLimiterStrategy
	strategy string

	tbCapacity   float64
	tbRefillRate float64
	swLimit      int
	swWindow     time.Duration
}

func NewLimiter(strategy string) *Limiter {
	return &Limiter{
		buckets:      make(map[string]RateLimiterStrategy),
		strategy:     strategy,
		tbCapacity:   5,
		tbRefillRate: 1,
		swLimit:      5,
		swWindow:     2 * time.Second,
	}
}

func (l *Limiter) SetStrategy(strategy string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.strategy = strategy
	l.buckets = make(map[string]RateLimiterStrategy)
}

func (l *Limiter) SetTokenBucketConfig(capacity, refillRate float64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tbCapacity = capacity
	l.tbRefillRate = refillRate
	l.buckets = make(map[string]RateLimiterStrategy)
}

func (l *Limiter) SetSlidingWindowConfig(limit int, windowSeconds int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.swLimit = limit
	l.swWindow = time.Duration(windowSeconds) * time.Second
	l.buckets = make(map[string]RateLimiterStrategy)
}

func (l *Limiter) GetStrategy() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.strategy
}

func (l *Limiter) newBucket() RateLimiterStrategy {
	if l.strategy == "sliding_window" {
		return &SlidingWindow{
			limit:  l.swLimit,
			window: l.swWindow,
		}
	}
	return &TokenBucket{
		tokens:     l.tbCapacity,
		capacity:   l.tbCapacity,
		refillRate: l.tbRefillRate,
		lastRefill: time.Now(),
	}
}

func (l *Limiter) getBucket(clientID string) RateLimiterStrategy {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, exists := l.buckets[clientID]
	if !exists {
		b = l.newBucket()
		l.buckets[clientID] = b
	}
	return b
}

func (l *Limiter) Allow(clientID string) bool {
	bucket := l.getBucket(clientID)
	return bucket.Allow()
}