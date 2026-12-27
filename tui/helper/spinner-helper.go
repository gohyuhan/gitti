package helper

import (
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/types"

	tea "charm.land/bubbletea/v2"
)

// ------------------------------------
//
//	Tick the spinner for every popup that is currently processing. Dispatches
//	to the correct popup model type based on m.PopUpType, calls Spinner.Update,
//	and appends the resulting Cmd to cmds.
//
// ------------------------------------
func UpdateSpinner(m *types.GittiModel, msg tea.Msg, cmds []tea.Cmd) []tea.Cmd {
	if m.ShowPopUp.Load() && settings.GITTICONFIGSETTINGS.Animation {
		switch m.PopUpType {
		case constant.CommitPopUp:
			if commitPopup, ok := m.PopUpModel.(*commitPopUp.GitCommitPopUpModel); ok && commitPopup.IsProcessing.Load() {
				var cmd tea.Cmd
				commitPopup.Spinner, cmd = commitPopup.Spinner.Update(msg)
				cmds = append(cmds, cmd)
			}
		case constant.OutputPopUp:
			cmds = append(cmds, outputPopUp.UpdateSpinner(m, msg))
		case constant.AmendCommitPopUp:
			if amendCommitPopup, ok := m.PopUpModel.(*commitPopUp.GitAmendCommitPopUpModel); ok && amendCommitPopup.IsProcessing.Load() {
				var cmd tea.Cmd
				amendCommitPopup.Spinner, cmd = amendCommitPopup.Spinner.Update(msg)
				cmds = append(cmds, cmd)
			}
		}
	}

	return cmds
}
