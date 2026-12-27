package api

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestARequestDuringARefreshIsServedAfterIt(t *testing.T) {
	var state, seen, runs atomic.Int32
	started, resume := make(chan struct{}, 10), make(chan struct{})
	r := refresher{refresh: func() {
		read := state.Load()
		started <- struct{}{}
		<-resume
		seen.Store(read)
		runs.Add(1)
	}}
	r.request()
	<-started
	state.Store(7)
	for range 5 {
		r.request()
	}
	close(resume)
	waitUntil(t, "the last state is read", func() bool { return seen.Load() == 7 && !r.isRunning.Load() })
	if got := runs.Load(); got != 2 {
		t.Fatalf("5 requests during a refresh caused %d refreshes, want 2", got)
	}
}

func TestRequestsFromManyGoroutinesNeverOverlapOrGetLost(t *testing.T) {
	var state, seen, active atomic.Int64
	r := refresher{refresh: func() {
		if active.Add(1) > 1 {
			t.Error("two refreshes run at the same time")
		}
		seen.Store(state.Load())
		active.Add(-1)
	}}
	for round := range 200 {
		var group sync.WaitGroup
		for range 8 {
			group.Go(func() {
				state.Add(1)
				r.request()
			})
		}
		group.Wait()
		waitUntil(t, "the last state is read", func() bool { return seen.Load() == int64(round+1)*8 })
	}
}

func waitUntil(t *testing.T, what string, isDone func() bool) {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); !isDone(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s", what)
		}
	}
}
