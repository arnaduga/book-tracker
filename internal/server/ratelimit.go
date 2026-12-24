package server

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/arnaud/book-tracker/internal/store"
)

// limiter is a per-user token bucket kept in memory (one pod, so no shared state is needed).
// It protects the endpoints that cost something: outbound lookups (and the Google quota), image
// uploads and catalog writes.
type limiter struct {
	mu      sync.Mutex
	every   time.Duration // time to earn one token
	burst   float64
	buckets map[int64]*bucket
	now     func() time.Time
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newLimiter(every time.Duration, burst int) *limiter {
	return &limiter{every: every, burst: float64(burst), buckets: map[int64]*bucket{}, now: time.Now}
}

// allow takes a token for the user. When there is none it returns how long to wait.
func (l *limiter) allow(userID int64) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.buckets) > 1000 { // forget idle users
		for id, b := range l.buckets {
			if now.Sub(b.last) > time.Hour {
				delete(l.buckets, id)
			}
		}
	}
	b := l.buckets[userID]
	if b == nil {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[userID] = b
	}
	b.tokens = min(l.burst, b.tokens+float64(now.Sub(b.last))/float64(l.every))
	b.last = now
	if b.tokens < 1 {
		return false, time.Duration((1 - b.tokens) * float64(l.every))
	}
	b.tokens--
	return true, 0
}

// limited wraps a user handler with a rate limit per user.
func limited(l *limiter, h userHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, u store.User) {
		if ok, wait := l.allow(u.ID); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			fail(w, apiError{http.StatusTooManyRequests, "rate_limited", "Too many requests: wait a moment and try again."})
			return
		}
		h(w, r, u)
	}
}
