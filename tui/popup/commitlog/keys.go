package commitlog

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *GitCherryPickOptionSelectionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitCherryPickOptionSelectionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedCherryPickType := popUp.CherryPickedOpsOption.SelectedItem()
	if selectedCherryPickType != nil {
		cherryPickType := selectedCherryPickType.(CherryPickOpsOptionItem).CherryPickOpsType
		switch cherryPickType {
		case constant.CHERRYPICK:
			InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
		case constant.EDITCHERRYPICK:
			InitGitEditCherryPickPopUpModel(m, 0)
		case constant.APPLYCHERRYPICK:
			m.PopUp = &GitCherryPickApplyConfirmPopUpModel{}
		}
	}
	return nil
}

func (popUp *GitCherryPickApplyConfirmPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.EditCherryPicks: popUp.edit, keymap.ChooseCherryPicks: popUp.choose}
}

func (popUp *GitCherryPickApplyConfirmPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		var sortedCherryPickedCommitLogs []git.CherryPickedCommitLog
		// turn the hashmap into array first
		for _, commitLogItem := range m.CherryPickedCommitInfo.CherryPickedCommitMap {
			sortedCherryPickedCommitLogs = append(sortedCherryPickedCommitLogs, commitLogItem)
		}

		// sort the array based on user selection sequence
		slices.SortFunc(sortedCherryPickedCommitLogs, func(a, b git.CherryPickedCommitLog) int {
			return a.UserSelectedSequence - b.UserSelectedSequence
		})

		// harvest the commit hash
		var cherryPickedCommitHashes []string
		for _, commitLog := range sortedCherryPickedCommitLogs {
			cherryPickedCommitHashes = append(cherryPickedCommitHashes, commitLog.Hash)
		}

		gitArgs := m.GitOperations.GitCommitLog.GitCherryPickWithSigning(cherryPickedCommitHashes)
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.CHERRY_PICK_WITH_SIGNING_OPS)
	}
	copiedCherryPickedHashmap := make(map[string]git.CherryPickedCommitLog)
	for k, v := range m.CherryPickedCommitInfo.CherryPickedCommitMap {
		copiedCherryPickedHashmap[k] = v
	}
	services.GitCherryPickService(m, copiedCherryPickedHashmap)
	m.PopUp = nil
	return nil
}

func (popUp *GitCherryPickApplyConfirmPopUpModel) edit(m *types.GittiModel) tea.Cmd {
	InitGitEditCherryPickPopUpModel(m, 0)
	return nil
}

func (popUp *GitCherryPickApplyConfirmPopUpModel) choose(m *types.GittiModel) tea.Cmd {
	InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
	return nil
}

func (popUp *GitRevertParentOptionSelectionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitRevertParentOptionSelectionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedParent := popUp.GitRevertParentOption.SelectedItem()
	if selectedParent != nil {
		parsedSelectedParent := selectedParent.(GitRevertParentOptionItem)
		InitGitRevertConfirmationPopUpModel(m, popUp.CommitHash, parsedSelectedParent.ParentOrder)
	} else {
		InitGitRevertConfirmationPopUpModel(m, popUp.CommitHash, 1)
	}
	return nil
}

func (popUp *GitRevertConfirmationPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *GitRevertConfirmationPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		gitArgs := m.GitOperations.GitCommitLog.GitRevertCommitWithSigning(popUp.CommitHash, popUp.ParentOrder)
		return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.REVERT_COMMIT_WITH_SIGNING_OPS)
	}
	services.GitRevertCommitService(m, popUp.CommitHash, popUp.ParentOrder)
	// the operation runs in the background; close the confirmation so another
	// enter does not run it a second time
	m.PopUp = nil
	return nil
}

func (popUp *GitCherryPickPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.PickCherryCommit: popUp.pick, keymap.EditCherryPicks: popUp.edit, keymap.ApplyCherryPicks: popUp.apply}
}

func (popUp *GitCherryPickPopUpModel) pick(m *types.GittiModel) tea.Cmd {
	selectedCommitLog := popUp.CurrentBranchCherryPickCommitLog.SelectedItem()
	if selectedCommitLog != nil {
		cherryPickedCommitLog := selectedCommitLog.(GitCherryPickItem)
		CherryPickedCommitLogItem, ok := m.CherryPickedCommitInfo.CherryPickedCommitMap[cherryPickedCommitLog.Hash]
		if ok {
			delete(m.CherryPickedCommitInfo.CherryPickedCommitMap, CherryPickedCommitLogItem.Hash)
			if len(m.CherryPickedCommitInfo.CherryPickedCommitMap) < 1 {
				utils.ReinitCherryPickedCommitInfo(m)
			}
		} else {
			m.CherryPickedCommitInfo.CherryPickedCommitMap[cherryPickedCommitLog.Hash] = git.CherryPickedCommitLog{
				Hash:                 cherryPickedCommitLog.Hash,
				Message:              cherryPickedCommitLog.Message,
				Author:               cherryPickedCommitLog.Author,
				FromBranch:           cherryPickedCommitLog.FromBranch,
				UserSelectedSequence: m.CherryPickedCommitInfo.LatestSequenceCounter,
			}
			m.CherryPickedCommitInfo.LatestSequenceCounter++
		}
	}
	return nil
}

func (popUp *GitCherryPickPopUpModel) edit(m *types.GittiModel) tea.Cmd {
	InitGitEditCherryPickPopUpModel(m, 0)
	return nil
}

func (popUp *GitCherryPickPopUpModel) apply(m *types.GittiModel) tea.Cmd {
	m.PopUp = &GitCherryPickApplyConfirmPopUpModel{}
	return nil
}

func (popUp *GitEditCherryPickPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.ClearCherryPicks: popUp.clear, keymap.RemoveCherryPick: popUp.remove, keymap.ApplyCherryPicks: popUp.apply, keymap.ChooseCherryPicks: popUp.choose}
}

func (popUp *GitEditCherryPickPopUpModel) clear(m *types.GittiModel) tea.Cmd {
	utils.ReinitCherryPickedCommitInfo(m)
	m.PopUp = nil
	return nil
}

func (popUp *GitEditCherryPickPopUpModel) remove(m *types.GittiModel) tea.Cmd {
	selectedCherryPickedCommiyLogItem := popUp.CherryPickedCommitLog.SelectedItem()
	if selectedCherryPickedCommiyLogItem != nil {
		selectedCherryPickedCommiyLogHash := selectedCherryPickedCommiyLogItem.(GitEditCherryPickItem).Hash
		_, exist := m.CherryPickedCommitInfo.CherryPickedCommitMap[selectedCherryPickedCommiyLogHash]
		if exist {
			delete(m.CherryPickedCommitInfo.CherryPickedCommitMap, selectedCherryPickedCommiyLogHash)
		}
		if len(m.CherryPickedCommitInfo.CherryPickedCommitMap) < 1 {
			utils.ReinitCherryPickedCommitInfo(m)
			m.PopUp = nil
		} else {
			// reinit the list after a removal
			InitGitEditCherryPickPopUpModel(m, popUp.CherryPickedCommitLog.Index())
		}
	}
	return nil
}

func (popUp *GitEditCherryPickPopUpModel) apply(m *types.GittiModel) tea.Cmd {
	m.PopUp = &GitCherryPickApplyConfirmPopUpModel{}
	return nil
}

func (popUp *GitEditCherryPickPopUpModel) choose(m *types.GittiModel) tea.Cmd {
	InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
	return nil
}
