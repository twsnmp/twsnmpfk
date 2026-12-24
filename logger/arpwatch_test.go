package logger

import (
	"context"
	"testing"
	"time"
)

func TestFixHostWatchStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		fixHostWatch(ctx)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("fixHostWatch did not stop promptly when context was cancelled")
	}
}
