package rebase

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *GitRebaseBranchInputPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitRebaseBranchInputPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	// we direclty close the pop up and trigger the branch creation operation
	validBranchName, _ := api.IsBranchNameValid(popUp.BranchNameInput.Value())
	remoteOrigin := popUp.Remote
	if utf8.RuneCountInString(validBranchName) > 0 {
		if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
			gitArgs := m.GitOperations.GitRebase.GitRebaseWithSigning(remoteOrigin, validBranchName)
			return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_REBASE_WITH_SIGNING_OPS)
		}
		return services.GitRebaseService(m, remoteOrigin, validBranchName)
	}
	return nil
}
