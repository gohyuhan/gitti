package confirm

import (
	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	ConfirmPopUpModel asks the user before an action that loses work. Question says what will
//	happen, Details lists what is affected (one line each, may be empty). Confirm runs the
//	action. Cancelling brings back the popup that was open before, if any.
//
// ------------------------------------
type ConfirmPopUpModel struct {
	Question string
	Details  []string
	Confirm  func(m *types.GittiModel) (*types.GittiModel, tea.Cmd)

	previousPopUp types.PopUpState
}

// MAX_SHOWN_DETAILS limits the listed details, so the popup fits on a small terminal.
const MAX_SHOWN_DETAILS = 10

// ------------------------------------
//
//	Open the confirmation popup over the open popup, if any
//
// ------------------------------------
func Open(m *types.GittiModel, question string, details []string, confirm func(m *types.GittiModel) (*types.GittiModel, tea.Cmd)) {
	popUp := &ConfirmPopUpModel{Question: question, Details: details, Confirm: confirm, previousPopUp: utils.CurrentPopUp(m)}
	utils.RestorePopUp(m, types.PopUpState{Type: constant.ConfirmPopUp, Model: popUp})
}

// ------------------------------------
//
//	Close the confirmation popup and show the popup that was open before, if any
//
// ------------------------------------
func Close(m *types.GittiModel) {
	if popUp, ok := m.PopUpModel.(*ConfirmPopUpModel); ok {
		utils.RestorePopUp(m, popUp.previousPopUp)
	}
}

// ------------------------------------
//
//	Render the question and the details of the confirmation popup
//
// ------------------------------------
func Render(m *types.GittiModel) string {
	popUp, ok := m.PopUpModel.(*ConfirmPopUpModel)
	if !ok {
		return ""
	}
	popUpWidth := min(constant.MaxConfirmPopUpWidth, int(float64(m.Width)*0.8))
	lines := []string{lipgloss.NewStyle().Width(popUpWidth - 2).Render(popUp.Question)}
	if len(popUp.Details) > 0 {
		lines = append(lines, "")
	}
	for index, detail := range popUp.Details {
		if index == MAX_SHOWN_DETAILS {
			lines = append(lines, "  ...")
			break
		}
		lines = append(lines, style.StashMessageStyle.Render(utils.TruncateString("  "+detail, popUpWidth-2)))
	}
	return style.PopUpBorderStyle.Width(popUpWidth).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
