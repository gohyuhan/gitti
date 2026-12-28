package push

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *ChoosePushTypePopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChoosePushTypePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	pushOption, ok := popUp.PushOptionList.SelectedItem().(GitPushOptionItem)
	if !ok {
		return nil
	}
	if pushOption.PushType == "" {
		// the target is chosen, next is how to push
		InitChoosePushTypePopUpModel(m, []git.PushTarget{pushOption.Target})
		return nil
	}
	if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs, canPush := m.GitOperations.GitCommit.GitPushWithSigning(popUp.Target, pushOption.PushType, m.CheckOutBranch)
		if !canPush {
			services.ShowPushProblem(m, m.GitOperations.GitCommit.GitRemotePushOutput())
			return nil
		}
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_PUSH_WITH_SIGNING_OPS)
	}
	return services.GitRemotePushService(m, popUp.Target, pushOption.PushType)
}
