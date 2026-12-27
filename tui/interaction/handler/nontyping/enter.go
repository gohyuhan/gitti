package nontyping

import (
	"context"
	"fmt"
	"slices"

	filesPopUp "github.com/gohyuhan/gitti/tui/popup/files"

	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/component/branch"
	"github.com/gohyuhan/gitti/tui/component/commitlog"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/component/remote"
	"github.com/gohyuhan/gitti/tui/component/tag"
	"github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	commitfilesPopUp "github.com/gohyuhan/gitti/tui/popup/commitfiles"
	commitLogPopUp "github.com/gohyuhan/gitti/tui/popup/commitlog"
	confirmPopUp "github.com/gohyuhan/gitti/tui/popup/confirm"
	"github.com/gohyuhan/gitti/tui/popup/copypopup"
	discardPopUp "github.com/gohyuhan/gitti/tui/popup/discard"
	failurePopUp "github.com/gohyuhan/gitti/tui/popup/failure"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	pullPopUp "github.com/gohyuhan/gitti/tui/popup/pull"
	pushPopUp "github.com/gohyuhan/gitti/tui/popup/push"
	rebasePopUp "github.com/gohyuhan/gitti/tui/popup/rebase"
	reflogPopUp "github.com/gohyuhan/gitti/tui/popup/reflog"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	resolvePopUp "github.com/gohyuhan/gitti/tui/popup/resolve"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Handle Enter key interaction.
//	Responsibility: Core confirmation and drill-down action. Depends heavily on context:
//	- Active Popup (e.g., choosing remote, selecting branch type, confirming discard): Executes the chosen workflow or triggers git commands (push, pull, reset, discard, tag operations, etc.).
//	- Interactive Rebase Option Popup: Confirms the selected operation type and navigates to the next popup (fixup/squash, reword, or drop selection).
//	- Interactive Rebase Selection Popups: Validates selection and transitions to the output popup; forks into signing or async service path.
//	- Component Panels (when no popup active): Typically drills down into a "detail view" for the selected item (e.g., viewing diffs for a file, showing commit details), or triggers context menus like switching branches.
//
// ------------------------------------
func handleNonTypingEnterKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.PopUp == nil {
		switch m.CurrentSelectedComponent {
		case constant.ModifiedFilesComponentPanel:
			if len(m.CurrentRepoModifiedFilesInfoList.Items()) > 0 {
				m.CurrentSelectedComponent = constant.DetailComponentPanel
				m.DetailPanelParentComponent = constant.ModifiedFilesComponentPanel
			}
		case constant.CommitLogOrRefLogComponentPanel:
			switch m.CurrentCommitLogOrRefLogComponentShowing {
			case constant.SHOW_COMMITLOG:
				selectedItem := m.CurrentRepoCommitLogInfoList.SelectedItem()
				if selectedItem != nil {
					commitItem, ok := selectedItem.(commitlog.GitCommitLogItem)
					if ok {
						m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
						services.ShowCommitFilesService(m, commitItem.Hash)
						return m, nil
					}
				}
			case constant.SHOW_REFLOG:
				if len(m.CurrentRepoRefLogInfoList.Items()) > 0 {
					m.CurrentSelectedComponent = constant.DetailComponentPanel
					m.DetailPanelParentComponent = constant.CommitLogOrRefLogComponentPanel
				}
			}
		case constant.CommitFilesComponentPanel:
			if len(m.CurrentRepoCommitFilesList.Items()) > 0 {
				m.CurrentSelectedComponent = constant.DetailComponentPanel
				m.DetailPanelParentComponent = constant.CommitFilesComponentPanel
			}
		case constant.StashComponentPanel:
			if len(m.CurrentRepoStashInfoList.Items()) > 0 {
				m.CurrentSelectedComponent = constant.DetailComponentPanel
				m.DetailPanelParentComponent = constant.StashComponentPanel
			}
		case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
			switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
			case constant.SHOW_LOCAL_BRANCH:
				selectedLocalBranchItem := m.CurrentRepoBranchesInfoList.SelectedItem()
				if selectedLocalBranchItem != nil {
					currentSelectedLocalBranch := selectedLocalBranchItem.(branch.GitBranchItem)
					// only proceed if the local branch selected is not current checkedout branch
					// we can't switch from current checkout branch to current checkout branch, do we
					if !currentSelectedLocalBranch.IsCheckedOut {
						branchPopUp.InitChooseSwitchBranchTypePopUpModel(m, currentSelectedLocalBranch.BranchName, false)
					}
				}
			case constant.SHOW_TAG:
				currentSelectedTag := m.CurrentRepoTagInfoList.SelectedItem()
				if currentSelectedTag != nil {
					selectedTag := currentSelectedTag.(tag.GitTagItem)
					tagPopUp.InitChooseTagActionPopUpModel(m, selectedTag.TagName)
				}
			case constant.SHOW_REMOTE:
				currentSelectedRemote := m.CurrentRepoRemoteInfoList.SelectedItem()
				if currentSelectedRemote != nil {
					selectedRemote := currentSelectedRemote.(remote.GitRemoteItem)
					remotePopUp.InitRemoteAsTrackingUpstreamConfirmationPopUpModel(m, selectedRemote.Name, selectedRemote.Url)
				}
			case constant.SHOW_WORKTREE:
				currentSelectedWorktree := m.CurrentRepoWorktreeInfoList.SelectedItem()
				if currentSelectedWorktree != nil {
					selectedWorktree := currentSelectedWorktree.(worktree.GitWorktreeItem)
					// can't switch into the worktree we're already in, and a prunable
					// (stale/missing) worktree is not a valid switch target
					if selectedWorktree.IsInCurrentWorktree || selectedWorktree.IsPrunable {
						return m, nil
					}
					services.SwitchWorktreeService(m, selectedWorktree.WorktreePath)
				}

			}
		case constant.LogComponentPanel:
			m.CurrentSelectedComponent = constant.DetailComponentPanel
			m.DetailPanelParentComponent = constant.LogComponentPanel
		}
	} else {
		switch m.PopUp.(type) {
		case *copypopup.Model:
			popUp, ok := m.PopUp.(*copypopup.Model)
			if !ok {
				return m, nil
			}
			option, ok := popUp.Options.SelectedItem().(copypopup.Option)
			if !ok {
				return m, nil
			}
			if !option.Ready {
				message := i18n.LANGUAGEMAPPING.CopyLoading
				if option.Failed {
					message = i18n.LANGUAGEMAPPING.CopyUnavailable
				}
				services.Warn(m, logging.COPY_VALUE_OPS, message)
				return m, nil
			}
			cmd, started := services.StartCopy(m, option.Value)
			if started {
				m.PopUp = nil
			}
			return m, cmd
		case *remotePopUp.ChooseRemotePopUpModel:
			popUp, ok := m.PopUp.(*remotePopUp.ChooseRemotePopUpModel)
			if ok {
				remote := popUp.RemoteList.SelectedItem()
				if remote != nil {
					remoteName := remote.(remotePopUp.GitRemoteItem).Name
					switch popUp.Action {
					case constant.PUSHACTION:
						pushPopUp.InitChoosePushTypePopUpModel(m, m.GitOperations.GitCommit.PushTargets(remoteName, m.CheckOutBranch))
					case constant.CREATEBRANCHBASEDONREMOTE:
						// only one remote found so, we will default to that remote
						branchPopUp.InitCreateBranchBasedOnRemotePopUpModel(m, remoteName)
					case constant.TAGPUSHACTION:
						selectedTag := m.CurrentRepoTagInfoList.SelectedItem()
						if selectedTag != nil {
							tagPopUp.InitChoosePushTagOptionPopUpModel(m, remoteName, selectedTag.(tag.GitTagItem).TagName)
						} else {
							m.PopUp = nil
						}
					case constant.TAGFETCHACTION:
						tagPopUp.InitChooseFetchTagOptionPopUpModel(m, remoteName)
					case constant.REBASEACTION:
						rebasePopUp.InitGitRebaseBranchInputPopUpModel(m, remoteName)
					}
				}
			}

		case *pushPopUp.ChoosePushTypePopUpModel:
			popUp, ok := m.PopUp.(*pushPopUp.ChoosePushTypePopUpModel)
			if ok {
				pushOption, ok := popUp.PushOptionList.SelectedItem().(pushPopUp.GitPushOptionItem)
				if !ok {
					return m, nil
				}
				if pushOption.PushType == "" {
					// the target is chosen, next is how to push
					pushPopUp.InitChoosePushTypePopUpModel(m, []git.PushTarget{pushOption.Target})
					return m, nil
				}
				if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
					gitArgs, canPush := m.GitOperations.GitCommit.GitPushWithSigning(popUp.Target, pushOption.PushType, m.CheckOutBranch)
					if !canPush {
						services.ShowPushProblem(m, m.GitOperations.GitCommit.GitRemotePushOutput())
						return m, nil
					}
					return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_PUSH_WITH_SIGNING_OPS)
				}
				return m, services.GitRemotePushService(m, popUp.Target, pushOption.PushType)
			}

		case *branchPopUp.ChooseNewBranchTypeOptionPopUpModel:
			popUp, ok := m.PopUp.(*branchPopUp.ChooseNewBranchTypeOptionPopUpModel)
			if ok {
				selectedOption := popUp.NewBranchTypeOptionList.SelectedItem()
				if selectedOption == nil {
					return m, nil
				}
				newBranchType := selectedOption.(branchPopUp.GitNewBranchTypeOptionItem).NewBranchType
				switch newBranchType {
				case git.NEWBRANCHBASEDONREMOTEUSERINPUT:
					if !m.GitOperations.GitRemote.CheckRemoteExist(false) {
						// if no remote found, we add one
						showAddRemotePromptPopUp(m)
					} else {
						remotes := m.GitOperations.GitRemote.FetchRemote()
						if len(remotes) == 1 {
							// only one remote found so, we will default to that remote
							branchPopUp.InitCreateBranchBasedOnRemotePopUpModel(m, remotes[0].Name)
						} else if len(remotes) > 1 {
							// if remote is more than 1 let user choose which remote
							remotePopUp.InitChooseRemotePopUpModel(m, remotes, constant.CREATEBRANCHBASEDONREMOTE)
						}
					}
				case git.NEWBRANCHBASEDONREMOTEUSERSELECT:
					branchPopUp.InitChooseRemoteBranchOptionPopUpModel(m)
				default:
					branchPopUp.InitCreateNewBranchPopUpModel(m, newBranchType, "")
				}
			}

		case *branchPopUp.ChooseSwitchBranchTypePopUpModel:
			popUp, ok := m.PopUp.(*branchPopUp.ChooseSwitchBranchTypePopUpModel)
			if ok {
				selectedSwitchItem := popUp.SwitchTypeOptionList.SelectedItem()
				if selectedSwitchItem == nil {
					return m, nil
				}
				selectedOption := selectedSwitchItem.(branchPopUp.GitSwitchBranchTypeOptionItem)
				return m, services.GitSwitchBranchService(m, popUp.BranchName, selectedOption.SwitchBranchType, popUp.IsTag)
			}

		case *pullPopUp.ChooseGitPullTypePopUpModel:
			popUp, ok := m.PopUp.(*pullPopUp.ChooseGitPullTypePopUpModel)
			if ok {
				selectedPullItem := popUp.PullTypeOptionList.SelectedItem()
				if selectedPullItem == nil {
					return m, nil
				}
				selectedOption := selectedPullItem.(pullPopUp.GitPullTypeOptionItem)

				if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
					gitArgs := m.GitOperations.GitPull.GitPullWithSigning(selectedOption.PullType)
					return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_PULL_WITH_SIGNING_OPS)
				}
				return m, services.GitPullService(m, selectedOption.PullType)
			}
		case *discardPopUp.GitDiscardTypeOptionPopUpModel:
			popUp, ok := m.PopUp.(*discardPopUp.GitDiscardTypeOptionPopUpModel)
			if ok {
				selectedDiscardItem := popUp.DiscardTypeOptionList.SelectedItem()
				if selectedDiscardItem == nil {
					return m, nil
				}
				selectedOption := selectedDiscardItem.(discardPopUp.GitDiscardTypeOptionItem)
				discardPopUp.InitGitDiscardConfirmPromptPopUpModel(m, popUp.FileDisplayName, popUp.FilePathName, selectedOption.DiscardType)
			}
		case *discardPopUp.GitDiscardConfirmPromptPopUpModel:
			popUp, ok := m.PopUp.(*discardPopUp.GitDiscardConfirmPromptPopUpModel)
			if ok {
				if popUp.DiscardType == git.DISCARDCOMMITFILE {
					services.DiscardCommitFileService(m, popUp.CommitHash, popUp.FilePathName, popUp.OldFilePathName)
				} else {
					services.GitDiscardFileChangesService(m, popUp.FilePathName, popUp.DiscardType)
				}
				m.PopUp = nil
			}
		case *commitfilesPopUp.GitCheckoutCommitFileConfirmPromptPopUpModel:
			popUp, ok := m.PopUp.(*commitfilesPopUp.GitCheckoutCommitFileConfirmPromptPopUpModel)
			if ok {
				services.CheckoutCommitFileService(m, popUp.CommitHash, popUp.FilePathName)
				m.PopUp = nil
			}
		case *failurePopUp.GitOperationFailedPopUpModel:
			failurePopUp.Close(m)
		case *confirmPopUp.ConfirmPopUpModel:
			popUp, ok := m.PopUp.(*confirmPopUp.ConfirmPopUpModel)
			if ok {
				confirmPopUp.Close(m)
				return popUp.Confirm(m)
			}
		case *stashPopUp.GitStashConfirmPromptPopUpModel:
			popUp, ok := m.PopUp.(*stashPopUp.GitStashConfirmPromptPopUpModel)
			if ok {
				return services.StartGitStashOperation(m, popUp.StashOperationType, "", popUp.StashId, popUp.StashMessage)
			}
		case *resolvePopUp.GitResolveConflictOptionPopUpModel:
			popUp, ok := m.PopUp.(*resolvePopUp.GitResolveConflictOptionPopUpModel)
			if ok {
				selectedResolveItem := popUp.ResolveConflictOptionList.SelectedItem()
				if selectedResolveItem == nil {
					return m, nil
				}
				selectedResolveType := selectedResolveItem.(resolvePopUp.GitResolveConflictOptionItem)
				services.GitResolveConflictService(m, popUp.FilePathName, selectedResolveType.ResolveType)
				m.PopUp = nil
			}
		case *branchPopUp.GitDeleteBranchConfirmPromptPopUpModel:
			popUp, ok := m.PopUp.(*branchPopUp.GitDeleteBranchConfirmPromptPopUpModel)
			if ok {
				return m, services.GitDeleteBranchService(m, popUp.BranchName)
			}
		case *commitPopUp.GitResetLatestCommitTypeOptionPopUpModel:
			popUp, ok := m.PopUp.(*commitPopUp.GitResetLatestCommitTypeOptionPopUpModel)
			if ok {
				selectedResetLatestCommitType := popUp.ResetLatestCommitTypeOptionList.SelectedItem()
				if selectedResetLatestCommitType != nil {
					resetType := selectedResetLatestCommitType.(commitPopUp.GitResetLatestCommitTypeOptionItem).ResetType
					commitPopUp.InitGitResetLatestCommitConfirmPromptPopUpModel(m, resetType)
				}
			}
		case *commitPopUp.GitResetLatestCommitConfirmPromptPopUpModel:
			popUp, ok := m.PopUp.(*commitPopUp.GitResetLatestCommitConfirmPromptPopUpModel)
			if ok {
				selectedResetLatestCommitType := popUp.GitResetLatestCommitType
				services.GitResetLatestCommitService(m, selectedResetLatestCommitType)
				m.PopUp = nil
			}
		case *commitPopUp.GitResetToSelectedCommitTypeOptionPopUpModel:
			popUp, ok := m.PopUp.(*commitPopUp.GitResetToSelectedCommitTypeOptionPopUpModel)
			if ok {
				selectedResetToSelectedCommitType := popUp.ResetToSelectedCommitTypeOptionList.SelectedItem()
				if selectedResetToSelectedCommitType != nil {
					resetType := selectedResetToSelectedCommitType.(commitPopUp.GitResetToSelectedCommitTypeOptionItem).ResetType
					commitPopUp.InitGitResetToSelectedCommitConfirmPromptPopUpModel(m, resetType, popUp.SelectedCommitHash, popUp.CommitInfoMessage, popUp.CommitInfoAuthor)
				}
			}
		case *commitPopUp.GitResetToSelectedCommitConfirmPromptPopUpModel:
			popUp, ok := m.PopUp.(*commitPopUp.GitResetToSelectedCommitConfirmPromptPopUpModel)
			if ok {
				selectedResetToSelectedCommitType := popUp.GitResetToSelectedCommitType
				services.GitResetToSelectedCommitService(m, selectedResetToSelectedCommitType, popUp.SelectedCommitHash)
				m.PopUp = nil
			}
		case *commitLogPopUp.GitCherryPickOptionSelectionPopUpModel:
			popUp, ok := m.PopUp.(*commitLogPopUp.GitCherryPickOptionSelectionPopUpModel)
			if ok {
				selectedCherryPickType := popUp.CherryPickedOpsOption.SelectedItem()
				if selectedCherryPickType != nil {
					cherryPickType := selectedCherryPickType.(commitLogPopUp.CherryPickOpsOptionItem).CherryPickOpsType
					switch cherryPickType {
					case constant.CHERRYPICK:
						commitLogPopUp.InitGitCherryPickPopUpModel(m, m.CheckOutBranch)
					case constant.EDITCHERRYPICK:
						commitLogPopUp.InitGitEditCherryPickPopUpModel(m, 0)
					case constant.APPLYCHERRYPICK:
						m.PopUp = &commitLogPopUp.GitCherryPickApplyConfirmPopUpModel{}
					}
				}
			}
		case *commitLogPopUp.GitCherryPickApplyConfirmPopUpModel:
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
			} else {
				copiedCherryPickedHashmap := make(map[string]git.CherryPickedCommitLog)
				for k, v := range m.CherryPickedCommitInfo.CherryPickedCommitMap {
					copiedCherryPickedHashmap[k] = v
				}
				services.GitCherryPickService(m, copiedCherryPickedHashmap)
				m.PopUp = nil
				return m, nil
			}
		case *filesPopUp.GitDiscardFileLineChangeConfirmPopUpModel:
			if m.IsLineEditingState.Load() {
				currentSelectedModifiedFile := m.CurrentRepoModifiedFilesInfoList.SelectedItem()
				var filePathName string
				if currentSelectedModifiedFile != nil {
					filePathName = currentSelectedModifiedFile.(files.GitModifiedFilesItem).NewFilePathname
					services.GitDiscardLineFileChangeService(m, filePathName)
					m.PopUp = nil
				}
			}
		case *tagPopUp.CreateTagConfirmationPopUpModel:
			popUp, ok := m.PopUp.(*tagPopUp.CreateTagConfirmationPopUpModel)
			if ok {
				if m.GitTagRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
					gitArgs := m.GitOperations.GitTag.CreateNewTagWithSigning(popUp.CommitHash, popUp.TagName, popUp.TagMessage)
					return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.CREATE_NEW_TAG_WITH_SIGNING_OPS)
				} else {
					services.CreateNewTagService(m, popUp.Input, popUp.CommitHash, popUp.TagName, popUp.TagMessage)
					m.PopUp = nil
					return m, nil
				}
			}
		case *tagPopUp.ChooseTagActionPopUpModel:
			popUp, ok := m.PopUp.(*tagPopUp.ChooseTagActionPopUpModel)
			if ok {
				selectedAction := popUp.TagActionList.SelectedItem()
				if selectedAction != nil {
					actionType := selectedAction.(tagPopUp.TagActionOptionItem).TagActionType
					switch actionType {
					case git.TAGACTIONCHECKOUT:
						branchPopUp.InitChooseSwitchBranchTypePopUpModel(m, popUp.TagName, true)
						return m, nil
					case git.TAGACTIONCREATEBRANCH:
						branchPopUp.InitCreateNewBranchBasedOnTagPopUpModel(m, popUp.TagName)
						return m, nil
					}
				}
			}
		case *tagPopUp.ChooseDeleteTagOptionPopUpModel:
			popUp, ok := m.PopUp.(*tagPopUp.ChooseDeleteTagOptionPopUpModel)
			if ok {
				selectedDeleteType := popUp.DeleteOptionList.SelectedItem()
				if selectedDeleteType != nil {
					deleteType := selectedDeleteType.(tagPopUp.DeleteTagOptionItem).DeleteTagType
					switch deleteType {
					case git.TAGDELETELOCAL:
						return m, services.DeleteTagService(m, "", popUp.TagName, git.TAGDELETELOCAL)
					case git.TAGDELETEREMOTE:
						// first we need to check if there are any origin for this repo
						// if not we prompt the user to add a new remote origin
						if !m.GitOperations.GitRemote.CheckRemoteExist(false) {
							showAddRemotePromptPopUp(m)
						} else {
							remotes := m.GitOperations.GitRemote.PushRemote()
							if len(remotes) == 1 {
								if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
									gitArgs := m.GitOperations.GitTag.GitDeleteRemoteTagWithSigning(remotes[0].Name, popUp.TagName)
									return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.TAG_REMOTE_DELETE_WITH_SIGNING_OPS)
								}
								return m, services.DeleteTagService(m, remotes[0].Name, popUp.TagName, git.TAGDELETEREMOTE)
							} else if len(remotes) > 1 {
								tagPopUp.InitChooseRemoteForDeleteRemoteTagPopUpModel(m, remotes, popUp.TagName, deleteType)
							}
						}
					}
				}
			}
		case *tagPopUp.ChooseRemoteForDeleteRemoteTagPopUpModel:
			popUp, ok := m.PopUp.(*tagPopUp.ChooseRemoteForDeleteRemoteTagPopUpModel)
			if ok {
				selectedRemote := popUp.RemoteList.SelectedItem()
				if selectedRemote != nil {
					remote := selectedRemote.(tagPopUp.GitRemoteForDeleteRemoteTagItem)
					if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
						gitArgs := m.GitOperations.GitTag.GitDeleteRemoteTagWithSigning(remote.Name, popUp.TagName)
						return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.TAG_REMOTE_DELETE_WITH_SIGNING_OPS)
					}
					return m, services.DeleteTagService(m, remote.Name, popUp.TagName, git.TAGDELETEREMOTE)
				}
			}
		case *tagPopUp.ChoosePushTagOptionPopUpModel:
			popUp, ok := m.PopUp.(*tagPopUp.ChoosePushTagOptionPopUpModel)
			if ok {
				selectedPushType := popUp.PushOptionList.SelectedItem()
				originName := popUp.RemoteName
				tagName := popUp.TagName
				if selectedPushType != nil {
					if m.GitPushRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
						gitArgs := m.GitOperations.GitTag.GitPushTagWithSigning(originName, tagName, selectedPushType.(tagPopUp.PushTagOptionItem).PushTagType)
						return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.TAG_PUSH_WITH_SIGNING_OPS)
					}
					return m, services.GitPushTagService(m, originName, tagName, selectedPushType.(tagPopUp.PushTagOptionItem).PushTagType)
				} else {
					m.PopUp = nil
					return m, nil
				}
			}
		case *tagPopUp.ChooseFetchTagOptionPopUpModel:
			popUp, ok := m.PopUp.(*tagPopUp.ChooseFetchTagOptionPopUpModel)
			if ok {
				selectedFetchType := popUp.FetchOptionList.SelectedItem()
				originName := popUp.RemoteName
				if selectedFetchType != nil {
					return m, services.GitFetchTagService(m, originName, selectedFetchType.(tagPopUp.FetchTagOptionItem).FetchTagType)
				} else {
					m.PopUp = nil
					return m, nil
				}
			}
		case *remotePopUp.RemoveRemoteConfirmationPopUpModel:
			popUp, ok := m.PopUp.(*remotePopUp.RemoveRemoteConfirmationPopUpModel)
			if ok {
				services.GitRemoveRemoteService(m, popUp.RemoteName)
				m.PopUp = nil
				return m, nil
			}
		case *remotePopUp.RemoteAsTrackingUpstreamConfirmationPopUpModel:
			popUp, ok := m.PopUp.(*remotePopUp.RemoteAsTrackingUpstreamConfirmationPopUpModel)
			if ok {
				services.GitSetRemoteAsTrackingUpstreamService(m, popUp.RemoteName)
				m.PopUp = nil
				return m, nil
			}
		case *commitLogPopUp.GitRevertParentOptionSelectionPopUpModel:
			popUp, ok := m.PopUp.(*commitLogPopUp.GitRevertParentOptionSelectionPopUpModel)
			if ok {
				selectedParent := popUp.GitRevertParentOption.SelectedItem()
				if selectedParent != nil {
					parsedSelectedParent := selectedParent.(commitLogPopUp.GitRevertParentOptionItem)
					commitLogPopUp.InitGitRevertConfirmationPopUpModel(m, popUp.CommitHash, parsedSelectedParent.ParentOrder)
				} else {
					commitLogPopUp.InitGitRevertConfirmationPopUpModel(m, popUp.CommitHash, 1)
				}
				return m, nil
			}
		case *commitLogPopUp.GitRevertConfirmationPopUpModel:
			popUp, ok := m.PopUp.(*commitLogPopUp.GitRevertConfirmationPopUpModel)
			if ok {
				if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
					gitArgs := m.GitOperations.GitCommitLog.GitRevertCommitWithSigning(popUp.CommitHash, popUp.ParentOrder)
					return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.REVERT_COMMIT_WITH_SIGNING_OPS)
				} else {
					services.GitRevertCommitService(m, popUp.CommitHash, popUp.ParentOrder)
					// the operation runs in the background; close the confirmation so another
					// enter does not run it a second time
					m.PopUp = nil
					return m, nil
				}
			}
		case *reflogPopUp.GitCherryPickFromRefLogApplyConfirmationPopUpModel:
			popUp, ok := m.PopUp.(*reflogPopUp.GitCherryPickFromRefLogApplyConfirmationPopUpModel)
			if ok {
				if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
					gitArgs := m.GitOperations.GitCommitLog.GitCherryPickWithSigning([]string{popUp.Hash})
					return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.CHERRY_PICK_WITH_SIGNING_OPS)
				} else {
					services.GitCherryPickReflogHashService(m, popUp.Hash)
					// the operation runs in the background; close the confirmation so another
					// enter does not run it a second time
					m.PopUp = nil
					return m, nil
				}
			}
		case *branchPopUp.ChooseBranchOptionForMergePopUpModel:
			popUp, ok := m.PopUp.(*branchPopUp.ChooseBranchOptionForMergePopUpModel)
			if ok {
				var branchesNames []string
				for _, branch := range popUp.SelectedBranchList.Items() {
					branchesNames = append(branchesNames, branch.(branchPopUp.GitMergeBranchOptionItem).BranchName)
				}
				if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
					gitArgs := m.GitOperations.GitBranch.GitMergeWithSigning(branchesNames)
					return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.GIT_MERGE_WITH_SIGNING_OPS)
				}
				return m, services.GitMergeService(m, branchesNames)
			}
		case *interactiverebasePopUp.InteractiveRebaseOptionPopUpModel:
			popUp, ok := m.PopUp.(*interactiverebasePopUp.InteractiveRebaseOptionPopUpModel)
			if ok {
				selectedInteractiveRebaseOption := popUp.InteractiveRebaseOptionList.SelectedItem()
				if selectedInteractiveRebaseOption != nil {
					parsedSelected := selectedInteractiveRebaseOption.(interactiverebasePopUp.InteractiveRebaseOptionItem)
					switch parsedSelected.InteractiveRebaseType {
					case git.FIXUPSQUASH:
						interactiverebasePopUp.InitInteractiveRebaseFixupSquashSelectionPopUpModel(m)
					case git.REWORD:
						interactiverebasePopUp.InitInteractiveRebaseRewordSelectionPopUpModel(m)
					case git.DROP:
						interactiverebasePopUp.InitInteractiveRebaseDropSelectionPopUpModel(m)
					}
				}
			}
		case *interactiverebasePopUp.InteractiveRebaseFixupSquashSelectionPopUpModel:
			popUp, ok := m.PopUp.(*interactiverebasePopUp.InteractiveRebaseFixupSquashSelectionPopUpModel)
			if ok {
				if popUp.SelectionError == nil {
					interactiverebasePopUp.InitInteractiveRebaseFixupSquashCommitPopUp(m, popUp.OriginalRetrievedCommitList, popUp.SortedSelectedCommits)
				}
			}

		case *interactiverebasePopUp.InteractiveRebaseRewordSelectionPopUpModel:
			popUp, ok := m.PopUp.(*interactiverebasePopUp.InteractiveRebaseRewordSelectionPopUpModel)
			if ok {
				selectedItem := popUp.CommitList.SelectedItem()
				// return early is none
				if selectedItem == nil {
					return m, nil
				}
				parsedSelectedItem := selectedItem.(interactiverebasePopUp.InteractiveRebaseRewordSelectionItem)
				selectedCommit := git.CommitInfo(parsedSelectedItem)
				interactiverebasePopUp.InteractiveRebaseRewordSelectionValidation(m, selectedCommit)

				if popUp.SelectionError == nil {
					interactiverebasePopUp.InitInteractiveRebaseRewordCommitPopUp(m, popUp.OriginalRetrievedCommitList, selectedCommit)
				}
			}
		case *interactiverebasePopUp.InteractiveRebaseDropSelectionPopUpModel:
			popUp, ok := m.PopUp.(*interactiverebasePopUp.InteractiveRebaseDropSelectionPopUpModel)
			if ok {
				ogRetrievedCommitsList := popUp.OriginalRetrievedCommitList
				sortedSelectedCommits := popUp.SortedSelectedCommits
				if len(ogRetrievedCommitsList) > 1 && len(sortedSelectedCommits) > 0 && popUp.SelectionError == nil {
					commits := make([]string, 0, len(sortedSelectedCommits))
					for _, commit := range sortedSelectedCommits {
						commits = append(commits, commit.Hash[:min(7, len(commit.Hash))]+" "+commit.Message)
					}
					question := fmt.Sprintf(i18n.LANGUAGEMAPPING.InteractiveRebaseDropConfirmation, len(commits))
					confirmPopUp.Open(m, question, commits, func(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
						return startInteractiveRebaseDrop(m, ogRetrievedCommitsList, sortedSelectedCommits)
					})
				}
			}
		case *worktreePopUp.WorktreeRemoveWorktreeConfirmationPopUpModel:
			popUp, ok := m.PopUp.(*worktreePopUp.WorktreeRemoveWorktreeConfirmationPopUpModel)
			if ok {
				m.PopUp = nil
				services.RemoveWorktreeService(m, popUp.WorktreePath)
			}
		}
	}
	return m, nil
}

// ------------------------------------
//
//	Open the output popup and drop the selected commits with an interactive rebase
//
// ------------------------------------
func startInteractiveRebaseDrop(m *types.GittiModel, ogRetrievedCommitsList []git.CommitInfo, sortedSelectedCommits []git.CommitInfo) (*types.GittiModel, tea.Cmd) {
	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		executor, cleanupCallbackFunc, dropErr := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseDropWithSigning(context.TODO(), ogRetrievedCommitsList, sortedSelectedCommits)
		if dropErr != nil {
			outputPopUp.OpenFailed(m, i18n.LANGUAGEMAPPING.InteractiveRebaseDropOutputPopUpTitle, []string{dropErr.Error()})
			return m, nil
		}
		return utils.SuspendGittiUIForGitOperationRequireSigningWithExecAndCleanUp(m, executor, cleanupCallbackFunc, logging.INTERACTIVE_REBASE_DROP)
	}
	return m, services.InteractiveRebaseDropService(m, ogRetrievedCommitsList, sortedSelectedCommits)
}
