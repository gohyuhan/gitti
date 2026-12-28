package panel

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/tag"
	"github.com/gohyuhan/gitti/tui/keymap"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/types"
)

var tagActions = types.Actions{
	keymap.OpenTagActions:   openTagActions,
	keymap.NewBranchFromTag: newBranchFromTag,
	keymap.DeleteTag:        deleteTag,
	keymap.FetchTags:        fetchTags,
	keymap.PushTag:          pushTag,
}

func openTagActions(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[tag.GitTagItem](&m.CurrentRepoTagInfoList); ok {
		tagPopUp.InitChooseTagActionPopUpModel(m, item.TagName)
	}
	return nil
}

func newBranchFromTag(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[tag.GitTagItem](&m.CurrentRepoTagInfoList); ok {
		branchPopUp.InitCreateNewBranchBasedOnTagPopUpModel(m, item.TagName)
	}
	return nil
}

func deleteTag(m *types.GittiModel) tea.Cmd {
	if item, ok := selected[tag.GitTagItem](&m.CurrentRepoTagInfoList); ok {
		tagPopUp.InitChooseDeleteTagOptionPopUpModel(m, item.TagName)
	}
	return nil
}

func fetchTags(m *types.GittiModel) tea.Cmd {
	return remotePopUp.WithRemote(m, m.GitOperations.GitRemote.FetchRemote, func(m *types.GittiModel, remoteName string) tea.Cmd {
		tagPopUp.InitChooseFetchTagOptionPopUpModel(m, remoteName)
		return nil
	})
}

func pushTag(m *types.GittiModel) tea.Cmd {
	item, ok := selected[tag.GitTagItem](&m.CurrentRepoTagInfoList)
	if !ok {
		return nil
	}
	return remotePopUp.WithRemote(m, m.GitOperations.GitRemote.PushRemote, func(m *types.GittiModel, remoteName string) tea.Cmd {
		tagPopUp.InitChoosePushTagOptionPopUpModel(m, remoteName, item.TagName)
		return nil
	})
}
