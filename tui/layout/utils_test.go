package layout

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	"github.com/gohyuhan/gitti/tui/types"
)

// A diff line with tabs that is wider than the panel must not add a line to the
// rendered detail panel; an extra line shifts the whole screen while scrolling.
func TestUpdateDetailComponentViewportContent_TabLineKeepsPanelHeight(t *testing.T) {
	const height = 4
	m := &types.GittiModel{}
	m.DetailPanelViewport = viewport.New(viewport.WithWidth(30), viewport.WithHeight(height))

	UpdateDetailComponentViewportContentAndState(m, types.DetailPanelStateAndLayoutUpdateEventDataStructure{
		ContentLine: "a\n+\tfmt.Println(\"hello world here!!\")\nb\nc",
	})

	if lines := strings.Split(m.DetailPanelViewport.View(), "\n"); len(lines) != height {
		t.Errorf("expected %d rendered lines, got %d: %q", height, len(lines), lines)
	}
}
