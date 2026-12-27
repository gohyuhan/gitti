package files

import (
	"charm.land/bubbles/v2/viewport"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Initialize the discard-line-change confirmation popup. Creates a non-soft-wrap
//	viewport pre-filled with the diff line at the cursor position from whichever
//	detail panel is currently selected (DetailComponentPanel or DetailComponentPanelTwo).
//
// ------------------------------------
func InitGitDiscardFileLineChangeConfirmPopUpModel(m *types.GittiModel) {
	vp := viewport.New()
	vp.SoftWrap = false
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 1
	vp.SetHeight(constant.PopUpGitDiscardFileLineChangeViewportHeight)
	vp.SetWidth(utils.PopUpWidth(m) - 4)

	if detail := utils.DetailPanel(m, m.CurrentSelectedComponent); detail != nil && detail.Line < len(detail.Diff) {
		vp.SetContent(textview.ExpandTabs("  " + detail.Diff[detail.Line]))
	}

	popUpModel := &GitDiscardFileLineChangeConfirmPopUpModel{
		DiscardFileLineChangeViewport: vp,
	}
	m.PopUpModel = popUpModel
}
