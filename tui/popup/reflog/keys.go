package reflog

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *GitCherryPickFromRefLogApplyConfirmationPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitCherryPickFromRefLogApplyConfirmationPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs := m.GitOperations.GitCommitLog.GitCherryPickWithSigning([]string{popUp.Hash})
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.CHERRY_PICK_WITH_SIGNING_OPS)
	}
	services.GitCherryPickReflogHashService(m, popUp.Hash)
	// the operation runs in the background; close the confirmation so another
	// enter does not run it a second time
	m.PopUp = nil
	return nil
}
