package main

import (
	"fmt"
	"testing"
	"time"
)

func TestRunProbesStartsAllBeforeWaitingAndPreservesOrder(t *testing.T) {
	const n = 6
	started := make(chan int, n)
	release := make(chan struct{})
	done := make(chan []result, 1)
	probes := make([]func() result, n)
	for i := range probes {
		probes[i] = func() result {
			started <- i
			<-release
			return result{Name: fmt.Sprint(i), OK: i%2 == 0}
		}
	}
	go func() { done <- runProbes(probes...) }()

	// No probe may finish until every probe has started. This catches sequential
	// execution without relying on relative timings or live network requests.
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	seen := make(map[int]bool, n)
	for range probes {
		select {
		case i := <-started:
			seen[i] = true
		case <-timer.C:
			close(release)
			t.Fatal("probes did not all start independently")
		}
	}
	close(release)
	if len(seen) != n {
		t.Fatalf("started %d distinct probes, want %d", len(seen), n)
	}
	select {
	case checks := <-done:
		if len(checks) != n {
			t.Fatalf("got %d checks, want %d", len(checks), n)
		}
		for i, check := range checks {
			if check.Name != fmt.Sprint(i) || check.OK != (i%2 == 0) {
				t.Fatalf("check %d out of order or incorrect: %+v", i, check)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("probe results did not return after release")
	}
}
