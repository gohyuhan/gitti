package tag

import (
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *CreateTagConfirmationPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *CreateTagConfirmationPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if m.GitTagRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs := m.GitOperations.GitTag.CreateNewTagWithSigning(popUp.CommitHash, popUp.TagName, popUp.TagMessage)
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.CREATE_NEW_TAG_WITH_SIGNING_OPS)
	}
	services.CreateNewTagService(m, popUp.Input, popUp.CommitHash, popUp.TagName, popUp.TagMessage)
	m.PopUp = nil
	return nil
}

func (popUp *ChooseTagActionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseTagActionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedAction := popUp.TagActionList.SelectedItem()
	if selectedAction != nil {
		actionType := selectedAction.(TagActionOptionItem).TagActionType
		switch actionType {
		case git.TAGACTIONCHECKOUT:
			branchPopUp.InitChooseSwitchBranchTypePopUpModel(m, popUp.TagName, true)
			return nil
		case git.TAGACTIONCREATEBRANCH:
			branchPopUp.InitCreateNewBranchBasedOnTagPopUpModel(m, popUp.TagName)
			return nil
		}
	}
	return nil
}

func (popUp *ChooseDeleteTagOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseDeleteTagOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedDeleteType := popUp.DeleteOptionList.SelectedItem()
	if selectedDeleteType != nil {
		deleteType := selectedDeleteType.(DeleteTagOptionItem).DeleteTagType
		switch deleteType {
		case git.TAGDELETELOCAL:
			return services.DeleteTagService(m, "", popUp.TagName, git.TAGDELETELOCAL)
		case git.TAGDELETEREMOTE:
			return remotePopUp.WithRemote(m, m.GitOperations.GitRemote.PushRemote, popUp.deleteFrom)

		}
	}
	return nil
}

func (popUp *ChooseDeleteTagOptionPopUpModel) deleteFrom(m *types.GittiModel, remoteName string) tea.Cmd {
	if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs := m.GitOperations.GitTag.GitDeleteRemoteTagWithSigning(remoteName, popUp.TagName)
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.TAG_REMOTE_DELETE_WITH_SIGNING_OPS)
	}
	return services.DeleteTagService(m, remoteName, popUp.TagName, git.TAGDELETEREMOTE)
}

func (popUp *ChoosePushTagOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChoosePushTagOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedPushType := popUp.PushOptionList.SelectedItem()
	originName := popUp.RemoteName
	tagName := popUp.TagName
	if selectedPushType != nil {
		if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
			gitArgs := m.GitOperations.GitTag.GitPushTagWithSigning(originName, tagName, selectedPushType.(PushTagOptionItem).PushTagType)
			return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.TAG_PUSH_WITH_SIGNING_OPS)
		}
		return services.GitPushTagService(m, originName, tagName, selectedPushType.(PushTagOptionItem).PushTagType)
	}
	m.PopUp = nil
	return nil
}

func (popUp *ChooseFetchTagOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *ChooseFetchTagOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedFetchType := popUp.FetchOptionList.SelectedItem()
	originName := popUp.RemoteName
	if selectedFetchType != nil {
		return services.GitFetchTagService(m, originName, selectedFetchType.(FetchTagOptionItem).FetchTagType)
	}
	m.PopUp = nil
	return nil
}

func (popUp *CreateTagPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Submit: popUp.confirm}
}

func (popUp *CreateTagPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if utf8.RuneCountInString(popUp.TagNameInput.Value()) < 1 {
		return nil
	}
	InitCreateTagConfirmationPopUpModel(m, popUp, popUp.TagNameInput.Value(), popUp.TagMessageTextAreaInput.Value(), popUp.CommitHash, popUp.CommitMessage)
	return nil
}
