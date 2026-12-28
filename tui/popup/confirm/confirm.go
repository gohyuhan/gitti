package confirm

import (
	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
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
	Confirm  func(m *types.GittiModel) tea.Cmd

	previousPopUp types.PopUp
}

// MAX_SHOWN_DETAILS limits the listed details, so the popup fits on a small terminal.
const MAX_SHOWN_DETAILS = 10

// ------------------------------------
//
//	Open the confirmation popup over the open popup, if any
//
// ------------------------------------
func Open(m *types.GittiModel, question string, details []string, confirm func(m *types.GittiModel) tea.Cmd) {
	popUp := &ConfirmPopUpModel{Question: question, Details: details, Confirm: confirm, previousPopUp: m.PopUp}
	m.PopUp = popUp
}

// ------------------------------------
//
//	Close the confirmation popup and show the popup that was open before, if any
//
// ------------------------------------
func Close(m *types.GittiModel) {
	if popUp, ok := m.PopUp.(*ConfirmPopUpModel); ok {
		m.PopUp = popUp.previousPopUp
	}
}

// ------------------------------------
//
//	Render the question and the details of the confirmation popup
//
// ------------------------------------
func (popUp *ConfirmPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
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

func (popUp *ConfirmPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{
		keymap.Confirm.As(i18n.LANGUAGEMAPPING.HintForConfirmPopUp),
		keymap.Close.As(i18n.LANGUAGEMAPPING.HintNo),
	}
}
