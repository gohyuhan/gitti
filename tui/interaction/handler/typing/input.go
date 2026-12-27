package typing

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the input of the open popup that has the focus, or nil if it has none
//
// ------------------------------------
func activeInput(m *types.GittiModel) types.Input {
	if popUp, ok := m.PopUpModel.(types.InputPopUp); ok {
		for _, input := range popUp.Inputs() {
			if input.Focused() {
				return input
			}
		}
	}
	return nil
}

// ------------------------------------
//
//	Deliver a message to the active input, and apply the new text if the input filters a list
//
// ------------------------------------
func updateActiveInput(m *types.GittiModel, msg tea.Msg) (*types.GittiModel, tea.Cmd) {
	var cmd tea.Cmd
	switch input := activeInput(m).(type) {
	case *textinput.Model:
		*input, cmd = input.Update(msg)
	case *textarea.Model:
		*input, cmd = input.Update(msg)
	default:
		return m, nil
	}

	switch popUp := m.PopUpModel.(type) {
	case *blamePopUp.BlamePopUpModel:
		popUp.FilterValue = popUp.FilterInput.Value()
		popUp.CurrentGitTrackedFilesPathList.SetFilterText(popUp.FilterValue)
	case *branchPopUp.ChooseRemoteBranchOptionPopUpModel:
		popUp.RemoteBranchOptionList.SetFilterText(popUp.FilteringInput.Value())
	}
	return m, cmd
}

// ------------------------------------
//
//	Insert pasted text at the cursor of the active input. A line break at the end is dropped for a
//	single line input, where it would become a space.
//
// ------------------------------------
func Paste(m *types.GittiModel, content string) (*types.GittiModel, tea.Cmd) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if _, ok := activeInput(m).(*textinput.Model); ok {
		content = strings.TrimRight(content, "\r\n")
	}
	return updateActiveInput(m, tea.PasteMsg{Content: content})
}
