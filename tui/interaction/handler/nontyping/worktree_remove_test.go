package nontyping

import (
	"testing"

	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"

	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

func newWorktreePanelModel(item worktree.GitWorktreeItem) *types.GittiModel {
	i18n.InitGittiLanguageMapping("en")
	m := &types.GittiModel{
		CurrentSelectedComponent:                                  constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel,
		CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing: constant.SHOW_WORKTREE,
		CurrentRepoWorktreeInfoList:                               list.New([]list.Item{item}, worktree.GitWorktreeItemDelegate{}, 60, 20),
		Width:                                                     120,
		Height:                                                    40,
	}
	return m
}

// Removing the worktree gitti runs in (or the main one) must not even be offered.
func TestBackspaceDoesNotRemoveMainOrCurrentWorktree(t *testing.T) {
	for name, item := range map[string]worktree.GitWorktreeItem{
		"main":    {WorktreePath: "/repo", IsMain: true},
		"current": {WorktreePath: "/repo-wt", IsInCurrentWorktree: true},
	} {
		m, _ := handleNonTypingBackspaceKeyBindingInteraction(newWorktreePanelModel(item))
		if m.PopUp != nil {
			t.Errorf("%s worktree: expected no remove confirmation popup", name)
		}
	}

	m, _ := handleNonTypingBackspaceKeyBindingInteraction(newWorktreePanelModel(worktree.GitWorktreeItem{WorktreePath: "/other-wt"}))
	if _, ok := m.PopUp.(*worktreePopUp.WorktreeRemoveWorktreeConfirmationPopUpModel); !ok {
		t.Errorf("expected remove confirmation popup for another worktree, got %T", m.PopUp)
	}
}
