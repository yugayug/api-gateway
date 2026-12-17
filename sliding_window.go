package main

import (
	"sync"
	"time"
)

type SlidingWindow struct {
	mu       sync.Mutex
	requests []time.Time
	limit    int
	window   time.Duration
}

func (s *SlidingWindow) Allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-s.window)

	valid := s.requests[:0] // we are doing this to to avoid unnecessary allocations and reduce garbage collection 
	
	for _, t := range s.requests {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	s.requests = valid

	if len(s.requests) < s.limit {
		s.requests = append(s.requests, now)
		return true
	}
	return false
}