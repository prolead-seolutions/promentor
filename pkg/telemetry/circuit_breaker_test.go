package telemetry

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreakerTripsAndRecovers(t *testing.T) {
	cb := NewCircuitBreaker(3, 50*time.Millisecond)

	customErr := errors.New("external service error")

	// 2 failures: still closed
	for i := 0; i < 2; i++ {
		err := cb.Execute(func() error { return customErr })
		if err != customErr {
			t.Fatalf("expected customErr, got %v", err)
		}
	}
	if cb.GetState() != StateClosed {
		t.Fatalf("expected StateClosed, got %v", cb.GetState())
	}

	// 3rd failure: trips to StateOpen
	_ = cb.Execute(func() error { return customErr })
	if cb.GetState() != StateOpen {
		t.Fatalf("expected StateOpen after 3 failures, got %v", cb.GetState())
	}

	// Subsequent call is rejected fast with ErrCircuitOpen
	err := cb.Execute(func() error { return nil })
	if err != ErrCircuitOpen {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}

	// Wait for cooldown
	time.Sleep(70 * time.Millisecond)

	// Next call tests probe and succeeds, resetting state to closed
	err = cb.Execute(func() error { return nil })
	if err != nil {
		t.Fatalf("expected probe to succeed, got %v", err)
	}
	if cb.GetState() != StateClosed {
		t.Fatalf("expected StateClosed after recovery, got %v", cb.GetState())
	}
}
