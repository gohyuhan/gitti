// Package apptest has helpers for the tests of the user interface.
package apptest

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Wait at the end of a test for the goroutines of the app, which read the settings, the language
//	and the repository that the next test replaces
//
// ------------------------------------
func FinishBackgroundWork(t *testing.T, m *types.GittiModel) {
	t.Helper()
	if cancel := m.DetailComponentPanelInfoFetchCancelFunc; cancel != nil {
		cancel()
	}
	for deadline := time.Now().Add(20 * time.Second); IsWorkingInBackground(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Error("the app still works in the background")
			return
		}
	}
	// shows the race detector that the last fetch has ended
	m.IsDetailComponentPanelInfoFetchProcessing.Load()
}

// ------------------------------------
//
//	Report whether a goroutine of the app still runs
//
// ------------------------------------
func IsWorkingInBackground() bool {
	stacks := make([]byte, 1<<20)
	all := string(stacks[:runtime.Stack(stacks, true)])
	return strings.Contains(all, "gitti/tui/services.") || strings.Contains(all, "gitti/api/")
}
