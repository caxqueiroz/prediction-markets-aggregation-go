package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestLimiter_BurstAllowsImmediate(t *testing.T) {
	l := New(10, 5) // 10 rps, burst 5
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 5; i++ {
		if err := l.Wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("burst should be immediate, took %v", elapsed)
	}
}

func TestLimiter_ThrottlesAfterBurst(t *testing.T) {
	l := New(10, 1) // 10 rps, burst 1
	ctx := context.Background()
	_ = l.Wait(ctx)
	start := time.Now()
	_ = l.Wait(ctx)
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Fatalf("second call should have waited ~100ms, took %v", elapsed)
	}
}

func TestLimiter_ContextCancel(t *testing.T) {
	l := New(0.001, 1) // basically no tokens
	_ = l.Wait(context.Background())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := l.Wait(ctx); err == nil {
		t.Fatal("expected context error")
	}
}
