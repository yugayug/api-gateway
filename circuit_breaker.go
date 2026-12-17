package main

import (
	"sync"
	"time"
)

type CircuitBreaker struct {
	mu               sync.Mutex
	state            string
	failureCount     int
	failureThreshold int
	openedAt         time.Time
	cooldown         time.Duration
}

func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:            "closed",
		failureThreshold: threshold,
		cooldown:         cooldown,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case "open":
		if time.Since(cb.openedAt) > cb.cooldown {
			cb.state = "half_open"
			return true
		}
		return false
	default:
		return true
	}
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failureCount = 0
	cb.state = "closed"
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failureCount++
	if cb.state == "half_open" || cb.failureCount >= cb.failureThreshold {
		cb.state = "open"
		cb.openedAt = time.Now()
	}
}