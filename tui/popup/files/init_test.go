package files

import (
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// A diff line with tabs that is wider than the popup must not add a line to the
// rendered viewport.
func TestInitGitDiscardFileLineChangeConfirmPopUpModel_TabLineKeepsHeight(t *testing.T) {
	m := &types.GittiModel{
		Width:                            100,
		CurrentSelectedComponent:         constant.DetailComponentPanel,
		DetailPanelViewportOGStringArray: []string{"+\t" + strings.Repeat("x", 200)},
	}

	InitGitDiscardFileLineChangeConfirmPopUpModel(m)

	popUp := m.PopUpModel.(*GitDiscardFileLineChangeConfirmPopUpModel)
	lines := strings.Split(popUp.DiscardFileLineChangeViewport.View(), "\n")
	if len(lines) != constant.PopUpGitDiscardFileLineChangeViewportHeight {
		t.Errorf("expected %d rendered lines, got %d", constant.PopUpGitDiscardFileLineChangeViewportHeight, len(lines))
	}
}
