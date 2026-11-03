package model

import (
	"testing"
	"time"
)

func TestRateArgsUnavailable(t *testing.T) {
	allowed, hitErr := RateHit(nil, "", "ada@example.com", 5, time.Minute)
	blocked, blockErr := RateBlocked(nil, "", "ada@example.com", 5, time.Minute)
	if allowed || blocked {
		t.Fatalf("allowed=%v blocked=%v", allowed, blocked)
	}
	if hitErr == nil || blockErr == nil || hitErr.Error() != blockErr.Error() {
		t.Fatalf("hit=%v blocked=%v", hitErr, blockErr)
	}
	if err := RateClear(nil, "", "ada@example.com"); err == nil || err.Error() != hitErr.Error() {
		t.Fatalf("clear=%v", err)
	}
}

func TestAdvanceCounter(t *testing.T) {
	start := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	window := 15 * time.Minute

	first, ok := advanceCounter(rateCounter{}, start, window, 5)
	if !ok || first.Count != 1 || !first.WindowStart.Equal(start) {
		t.Fatalf("first hit: %+v %v", first, ok)
	}

	fifth := rateCounter{Count: 4, WindowStart: start}
	fifth, ok = advanceCounter(fifth, start.Add(time.Minute), window, 5)
	if !ok || fifth.Count != 5 {
		t.Fatalf("fifth hit: %+v %v", fifth, ok)
	}

	blocked, ok := advanceCounter(fifth, start.Add(2*time.Minute), window, 5)
	if ok || blocked.Count != 5 {
		t.Fatalf("over limit: %+v %v", blocked, ok)
	}

	reset, ok := advanceCounter(fifth, start.Add(window), window, 5)
	if !ok || reset.Count != 1 || !reset.WindowStart.Equal(start.Add(window)) {
		t.Fatalf("new window: %+v %v", reset, ok)
	}
}

func TestCounterBlocked(t *testing.T) {
	start := time.Date(2026, 10, 30, 12, 0, 0, 0, time.UTC)
	window := 15 * time.Minute
	row := rateCounter{Count: 5, WindowStart: start}

	if !counterBlocked(row, start.Add(time.Minute), window, 5) {
		t.Fatal("expected the open window to be blocked")
	}
	if counterBlocked(row, start.Add(window), window, 5) {
		t.Fatal("expected the elapsed window to be open")
	}
	row.Count = 4
	if counterBlocked(row, start.Add(time.Minute), window, 5) {
		t.Fatal("expected four failures to stay under the limit")
	}
}
