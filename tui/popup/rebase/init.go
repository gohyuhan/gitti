package rebase

import (
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Initialize the rebase branch-name input popup model. If remoteName is non-empty
//	the input is pre-labeled for a remote-branch rebase; otherwise it targets a local
//	branch. The text input is focused and sized to fit the current terminal width.
//
// ------------------------------------
func InitGitRebaseBranchInputPopUpModel(m *types.GittiModel, remoteName string) {
	rebaseBranchNameInput := textinput.New()
	rebaseBranchNameInput.Placeholder = i18n.LANGUAGEMAPPING.RebaseBranchNameInputPlaceholder
	rebaseBranchNameInput.Focus()
	rebaseBranchNameInput.SetVirtualCursor(true)

	rebaseBranchNameInput.SetWidth(min(constant.MaxGitRebaseBranchInputPopUpWidth, int(float64(m.Width)*0.8)) - 6)
	m.PopUpModel = &GitRebaseBranchInputPopUpModel{
		BranchNameInput: rebaseBranchNameInput,
		Remote:          remoteName,
	}
}
