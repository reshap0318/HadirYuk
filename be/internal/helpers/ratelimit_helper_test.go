package helpers

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	rl := NewRateLimiter(2, 60)
	use := func(key string, want ...bool) {
		t.Helper()
		for i, w := range want {
			if got := rl.Allow(key).Allowed; got != w {
				t.Fatalf("%s, request %d: allowed=%v, want %v", key, i+1, got, w)
			}
		}
	}
	use("a", true, true, false, false)
	use("b", true)

	rl.Refund("a")
	use("a", true, false)
	rl.Clear("a")
	use("a", true, true, false)
	rl.Clear("c")
	for range 5 {
		rl.Refund("c")
		rl.Refund("b")
	}
	use("b", true, true, false) // a refund never gives more than the limit
	use("c", true, true, false)

	if reset := rl.Allow("a").Reset; reset != now.Add(time.Minute).Unix() {
		t.Errorf("reset %d", reset)
	}
	now = now.Add(59 * time.Second)
	use("a", false)
	now = now.Add(time.Second)
	use("a", true, true, false)
}

func TestRateLimiterDoesNotGrow(t *testing.T) {
	now := time.Date(2026, 12, 28, 8, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return now }
	defer func() { nowFunc = time.Now }()

	rl := NewRateLimiter(1, 60)
	for i := range maxRateLimitBuckets + 500 {
		rl.Allow(fmt.Sprint(i))
	}
	if n := len(rl.buckets); n != maxRateLimitBuckets {
		t.Errorf("%d buckets, want at most %d", n, maxRateLimitBuckets)
	}
	now = now.Add(time.Minute)
	rl.Allow("new")
	if n := len(rl.buckets); n != 1 {
		t.Errorf("%d buckets left after their window", n)
	}
}

func TestRateLimiterFirstUseIsNotARace(t *testing.T) {
	rl := NewRateLimiter(5, 60)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if rl.Allow("same").Allowed {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 5 {
		t.Errorf("%d of 200 parallel requests allowed, want 5", allowed.Load())
	}
}
