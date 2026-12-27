package layout

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/viewport"
	"github.com/gohyuhan/gitti/tui/types"
)

// A diff line with tabs that is wider than the panel must not add a line to the
// rendered detail panel; an extra line shifts the whole screen while scrolling.
func TestALineWithTabsKeepsTheHeightOfTheDetailPanel(t *testing.T) {
	const height = 4
	m := &types.GittiModel{Places: types.Places{Details: types.Place{Width: 32, Height: height + borders}}}
	m.Details = [2]types.DetailPanel{{Viewport: viewport.New()}, {Viewport: viewport.New()}}

	UpdateDetailContent(m, types.DetailPanelStateAndLayoutUpdateEventDataStructure{
		Contents: [2]types.DetailContent{{Text: "a\n+\tfmt.Println(\"hello world here!!\")\nb\nc"}},
	})

	if lines := strings.Split(m.Details[0].Viewport.View(), "\n"); len(lines) != height {
		t.Errorf("expected %d rendered lines, got %d: %q", height, len(lines), lines)
	}
}
