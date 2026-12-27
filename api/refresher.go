package api

import "sync/atomic"

// refresher reads one part of the repository state in the background, one read at a time. A
// request never gets lost: a running read may have started before the change that caused the
// request, so it is followed by one more.
type refresher struct {
	isRequested atomic.Bool
	isRunning   atomic.Bool
	refresh     func()
}

// ------------------------------------
//
//	Refresh once more after now. Requests made while a refresh runs are served by a single one.
//
// ------------------------------------
func (reader *refresher) request() {
	reader.isRequested.Store(true)
	go func() {
		// the goroutine that wins isRunning serves every request made before it clears isRequested
		for reader.isRequested.Load() && reader.isRunning.CompareAndSwap(false, true) {
			reader.isRequested.Store(false)
			reader.refresh()
			reader.isRunning.Store(false)
		}
	}()
}
