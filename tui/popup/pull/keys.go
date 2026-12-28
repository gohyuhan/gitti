package pull

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *ChooseGitPullTypePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseGitPullTypePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedPullItem := popUp.PullTypeOptionList.SelectedItem()
	if selectedPullItem == nil {
		return nil
	}
	selectedOption := selectedPullItem.(GitPullTypeOptionItem)

	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs := m.GitOperations.GitPull.GitPullWithSigning(selectedOption.PullType)
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_PULL_WITH_SIGNING_OPS)
	}
	return services.GitPullService(m, selectedOption.PullType)
}
