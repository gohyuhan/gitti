package panel

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/component/stash"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	"github.com/gohyuhan/gitti/tui/types"
)

var stashActions = types.Actions{
	keymap.OpenStash:  openDetail(constant.StashComponentPanel, func(m *types.GittiModel) *list.Model { return &m.CurrentRepoStashInfoList }),
	keymap.ApplyStash: askBeforeStashOperation(git.APPLYSTASH),
	keymap.PopStash:   askBeforeStashOperation(git.POPSTASH),
	keymap.DropStash:  askBeforeStashOperation(git.DROPSTASH),
}

func askBeforeStashOperation(operation string) func(m *types.GittiModel) tea.Cmd {
	return func(m *types.GittiModel) tea.Cmd {
		if item, ok := selected[stash.GitStashItem](&m.CurrentRepoStashInfoList); ok {
			stashPopUp.InitGitStashConfirmPromptPopUpModel(m, operation, item.Id, item.Message)
		}
		return nil
	}
}
