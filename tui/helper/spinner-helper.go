package helper

import (
	"github.com/gohyuhan/gitti/settings"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/types"

	tea "charm.land/bubbletea/v2"
)

// ------------------------------------
//
//	Tick the spinner for every popup that is currently processing. Dispatches
//	to the correct popup model type of the open popup, calls Spinner.Update,
//	and appends the resulting Cmd to cmds.
//
// ------------------------------------
func UpdateSpinner(m *types.GittiModel, msg tea.Msg, cmds []tea.Cmd) []tea.Cmd {
	if m.PopUp != nil && settings.GITTICONFIGSETTINGS.Animation {
		switch m.PopUp.(type) {
		case *commitPopUp.GitCommitPopUpModel:
			if commitPopup, ok := m.PopUp.(*commitPopUp.GitCommitPopUpModel); ok && commitPopup.IsProcessing.Load() {
				var cmd tea.Cmd
				commitPopup.Spinner, cmd = commitPopup.Spinner.Update(msg)
				cmds = append(cmds, cmd)
			}
		case *outputPopUp.PopUp:
			cmds = append(cmds, outputPopUp.UpdateSpinner(m, msg))
		case *commitPopUp.GitAmendCommitPopUpModel:
			if amendCommitPopup, ok := m.PopUp.(*commitPopUp.GitAmendCommitPopUpModel); ok && amendCommitPopup.IsProcessing.Load() {
				var cmd tea.Cmd
				amendCommitPopup.Spinner, cmd = amendCommitPopup.Spinner.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	}

	return cmds
}
