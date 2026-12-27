package helper

import (
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/motion"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Dispatch a GittiTuiUpdateMsg to the appropriate popup or layout update
//	function based on the event type constant in msg.Event. Covers detail panel
//	state/layout changes, branch/tag/stash/remote/rebase/commit/pull results,
//	and interactive-rebase events.
//
// ------------------------------------
func GittiTuiUpdateEventHelper(m *types.GittiModel, msg types.GittiTuiUpdateMsg) {
	updateMsg := msg
	updateEvent := updateMsg.Event
	switch updateEvent {
	case constant.DETAIL_COMPONENT_PANEL_LAYOUT_STATE_UPDATED_EVENT:
		layout.UpdateDetailContent(m, updateMsg.Data.(types.DetailPanelStateAndLayoutUpdateEventDataStructure))
	case constant.DETAIL_COMPONENT_PANEL_LAYOUT_STATE_REINIT_EVENT:
		layout.ClearDetailPanels(m)
	case constant.WORKTREE_READ_EVENT:
		services.FinishWorktreeSwitch(m, updateMsg.Data.(types.WorktreeReadEventDataStructure))
	case constant.LATEST_COMMIT_MESSAGE_READ_EVENT:
		commitPopUp.ShowAmendCommit(m, updateMsg.Data.(git.LatestCommitMsgAndDesc))
	case constant.COMMIT_FILES_READ_EVENT:
		services.UpdateCommitFiles(m, updateMsg.Data.(types.CommitFilesReadEventDataStructure))
	case constant.COMMITS_ONLY_ON_BRANCH_COUNTED_EVENT:
		counted := updateMsg.Data.(types.CommitsOnlyOnBranchEventDataStructure)
		popUp, ok := m.PopUp.(*branchPopUp.GitDeleteBranchConfirmPromptPopUpModel)
		if ok && popUp.BranchName == counted.BranchName {
			popUp.CommitsOnlyOnBranch = counted.Count
		}
	case constant.GIT_OPERATION_RESULT_EVENT:
		outputPopUp.ShowResult(m, updateMsg.Data.(outputPopUp.Result))
	case constant.ANIMATION_EVENT:
		motion.Play(m, updateMsg.Data.(types.Effect))
	case constant.GIT_OPERATION_FAILED_EVENT:
		m.UnseenGitOperationFailures = append(m.UnseenGitOperationFailures, updateMsg.Data.(types.GitOperationFailure))
	case constant.GIT_ADD_REMOTE_RESULT_EVENT:
		remotePopUp.UpdateAddRemoteResultEvent(m, updateMsg.Data.(types.GitAddRemoteResultEventDataStructure))
	case constant.GIT_COMMIT_RESULT_EVENT:
		result := updateMsg.Data.(types.GitCommitResultEventDataStructure)
		commitPopUp.UpdateGitCommitResultEvent(m, result)
		if result.Success {
			motion.Play(m, types.Effect{Animation: settings.AnimationCommit})
		}
	case constant.GIT_AMEND_COMMIT_RESULT_EVENT:
		result := updateMsg.Data.(types.GitAmendCommitResultEventDataStructure)
		commitPopUp.UpdateGitAmendCommitResultEvent(m, result)
		if result.Success {
			motion.Play(m, types.Effect{Animation: settings.AnimationCommit})
		}
	case constant.INTERACTIVE_REBASE_FIXUP_SQUASH_FETCH_COMMITS_INFO_EVENT:
		interactiverebasePopUp.UpdateInteractiveRebaseFixupSquashFetchedCommitInfoList(m, updateMsg.Data.(types.InteractiveRebaseFetchCommitInfoListEventDataStructure))
	case constant.INTERACTIVE_REBASE_REWORD_FETCH_COMMITS_INFO_EVENT:
		interactiverebasePopUp.UpdateInteractiveRebaseRewordFetchedCommitInfoList(m, updateMsg.Data.(types.InteractiveRebaseFetchCommitInfoListEventDataStructure))
	case constant.INTERACTIVE_REBASE_DROP_FETCH_COMMITS_INFO_EVENT:
		interactiverebasePopUp.UpdateInteractiveRebaseDropFetchedCommitInfoList(m, updateMsg.Data.(types.InteractiveRebaseFetchCommitInfoListEventDataStructure))
	case constant.REINIT_CHERRY_PICKED_COMMIT_INFO_EVENT:
		utils.ReinitCherryPickedCommitInfo(m)
	}
}
