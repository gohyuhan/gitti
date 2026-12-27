package tui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTheWindowSizeIsAskedForAtTheStart(t *testing.T) {
	batch, _ := newTestApp(t, manyCommits).Init()().(tea.BatchMsg)
	for _, cmd := range batch {
		if fmt.Sprintf("%T", cmd()) == fmt.Sprintf("%T", tea.RequestWindowSize()) {
			return
		}
	}
	t.Error("a resize during the start is missed")
}
