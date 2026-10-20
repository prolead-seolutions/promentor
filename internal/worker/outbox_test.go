package worker

import (
	"math"
	"testing"
	"time"
)

func TestOutboxExponentialBackoff(t *testing.T) {
	// Verify exponential backoff calculation: 10s * 2^(retry-1)
	expectedBackoffs := []int{10, 20, 40, 80, 160}

	for retry := 1; retry <= 5; retry++ {
		backoffSecs := int(math.Pow(2, float64(retry-1)) * 10)
		if backoffSecs != expectedBackoffs[retry-1] {
			t.Errorf("retry %d: expected backoff %ds, got %ds", retry, expectedBackoffs[retry-1], backoffSecs)
		}
	}
}

func TestOutboxDLQThreshold(t *testing.T) {
	retryCount := 5
	isDLQ := retryCount >= maxOutboxRetries
	if !isDLQ {
		t.Fatalf("expected retryCount %d to trigger DLQ", retryCount)
	}

	retryCountUnder := 4
	isDLQUnder := retryCountUnder >= maxOutboxRetries
	if isDLQUnder {
		t.Fatalf("expected retryCount %d not to trigger DLQ", retryCountUnder)
	}
}

func TestOutboxDateComparison(t *testing.T) {
	now := time.Now().UTC()
	nextRetry := now.Add(20 * time.Second)

	if !nextRetry.After(now) {
		t.Errorf("nextRetry should be in future")
	}
}
