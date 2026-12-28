package tui

import (
	"errors"
	"fmt"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/motion"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	failurePopUp "github.com/gohyuhan/gitti/tui/popup/failure"

	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	branchComponent "github.com/gohyuhan/gitti/tui/component/branch"
	commitlogComponent "github.com/gohyuhan/gitti/tui/component/commitlog"
	filesComponent "github.com/gohyuhan/gitti/tui/component/files"
	logComponent "github.com/gohyuhan/gitti/tui/component/log"
	reflogComponent "github.com/gohyuhan/gitti/tui/component/reflog"
	remoteComponent "github.com/gohyuhan/gitti/tui/component/remote"
	stashComponent "github.com/gohyuhan/gitti/tui/component/stash"
	tagComponent "github.com/gohyuhan/gitti/tui/component/tag"
	worktreeComponent "github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/helper"
	"github.com/gohyuhan/gitti/tui/initialize"
	"github.com/gohyuhan/gitti/tui/interaction"
	"github.com/gohyuhan/gitti/tui/layout"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	"github.com/gohyuhan/gitti/tui/popup/copypopup"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
	coreutils "github.com/gohyuhan/gitti/utils"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

// ------------------------------------
//
//	Construct and return a new GittiAppModel. Creates the three detail viewports
//	(primary, secondary, log), two cursor viewports for line-editing mode,
//	initialises all list components, and checks whether git signing is required
//	for commit/tag/push operations.
//
// ------------------------------------
func NewGittiAppModel(tuiUpdateChannel chan interface{}, repoPath string, repoName string, gitOperations *api.GitOperations, gittiLogger *logging.GittiLogging, daemonUpdateChannel chan string, gitUpdateChannel chan string) *GittiAppModel {
	gittiModel := initialize.InitGittiModel(tuiUpdateChannel, repoPath, repoName, gitOperations, gittiLogger, daemonUpdateChannel, gitUpdateChannel)
	return &GittiAppModel{model: gittiModel}
}

// ------------------------------------
//
//	Bubble tea Init function, called once when the program starts. The size is asked for again, because
//	Bubble Tea misses a resize between its first look at the size and the start of its signal handler.
//
// ------------------------------------
func (gAM *GittiAppModel) Init() tea.Cmd {
	return tea.Batch(tea.RequestWindowSize, tea.RequestBackgroundColor, tea.RequestForegroundColor)
}

// ------------------------------------
//
//	Bubble tea Update function, handles all incoming messages and state changes
//
// ------------------------------------
func (gAM *GittiAppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	model, cmd := gAM.update(msg)
	return model, tea.Batch(cmd, motion.Next(gAM.model))
}

func (gAM *GittiAppModel) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	m := gAM.model
	defer layout.Arrange(m)
	defer failurePopUp.ShowNext(m)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		// recompute layout instantly
		layout.Arrange(m)
		// Initialize list components once, immediately after the first window resize.
		// Valid dimensions are required to calculate item layouts (specifically text truncation);
		// initializing earlier would cause the UI layout to break.
		if m.IsRenderInit.CompareAndSwap(false, true) {
			branchComponent.InitBranchList(m)
			tagComponent.InitTagList(m)
			remoteComponent.InitRemoteList(m)
			filesComponent.InitModifiedFilesList(m)
			commitlogComponent.InitGitCommitLogList(m)
			reflogComponent.InitGitRefLogList(m)
			stashComponent.InitStashList(m)
		}
	case tea.BackgroundColorMsg:
		m.Motion.Background = msg.Color
	case tea.ForegroundColorMsg:
		m.Motion.Foreground = msg.Color
	case tea.KeyPressMsg:
		selectedBranchBeforeInput := m.CurrentRepoBranchesInfoList.SelectedItem()
		model, cmd := interaction.GittiKeyInteraction(msg, m)
		gAM.model = model
		forgetPendingBranchRenameIfSelectionChanged(model, selectedBranchBeforeInput)
		return gAM, cmd
	case tea.PasteMsg:
		model, cmd := interaction.GittiPasteInteraction(msg, m)
		gAM.model = model
		return gAM, cmd
	case GitUpdateMsg:
		updateEvent := string(msg)
		switch updateEvent {
		case git.GIT_BRANCH_UPDATE:
			branchComponent.InitBranchList(m)
			if m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel && m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_LOCAL_BRANCH {
				services.FetchDetailComponentPanelInfoService(m, false)
			}
		case git.GIT_TAG_UPDATE:
			needReinit := tagComponent.InitTagList(m)
			if m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel && m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_TAG {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_REMOTE_UPDATE:
			needReinit := remoteComponent.InitRemoteList(m)
			if m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel && m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_REMOTE {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_WORKTREE_UPDATE:
			needReinit := worktreeComponent.InitWorktreeList(m)
			if m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel && m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing == constant.SHOW_WORKTREE {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_FILES_STATUS_UPDATE:
			needReinit := filesComponent.InitModifiedFilesList(m)
			if m.CurrentSelectedComponent == constant.ModifiedFilesComponentPanel || m.DetailPanelParentComponent == constant.ModifiedFilesComponentPanel {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_STATE_UPDATE:
			gAM.updateGitRepoState()
		case git.GIT_COMMITLOG_UPDATE:
			needReinit := commitlogComponent.InitGitCommitLogList(m)
			if m.CurrentSelectedComponent == constant.CommitLogOrRefLogComponentPanel && m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_COMMITLOG {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_REFLOG_UPDATE:
			needReinit := reflogComponent.InitGitRefLogList(m)
			if m.CurrentSelectedComponent == constant.CommitLogOrRefLogComponentPanel && m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_REFLOG {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_STASH_UPDATE:
			needReinit := stashComponent.InitStashList(m)
			if m.CurrentSelectedComponent == constant.StashComponentPanel {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		case git.GIT_COMMIT_OUTPUT_UPDATE:
			commitPopUp.UpdatePopUpCommitOutputViewPort(m)
		case git.GIT_AMEND_COMMIT_OUTPUT_UPDATE:
			commitPopUp.UpdatePopUpAmendCommitOutputViewPort(m)
		case git.GIT_REMOTE_PUSH_OUTPUT_UPDATE, git.GIT_PULL_OUTPUT_UPDATE, git.GIT_REBASE_OUTPUT_UPDATE,
			git.GIT_TAG_PUSH_OUTPUT_UPDATE, git.GIT_TAG_FETCH_OUTPUT_UPDATE:
			outputPopUp.UpdateOutput(m)
		case git.GIT_REMOTE_SYNC_STATUS_AND_UPSTREAM_UPDATE:
			gAM.updateGitRemoteStatusSyncLineStringAndUpStream()
		case git.GIT_EDIT_LINE_DETAILS_AND_FILES_UPDATE:
			needReinit := filesComponent.InitModifiedFilesList(m)
			services.FetchDetailComponentPanelInfoService(m, needReinit)
		case logging.NEW_LOG_UPDATE:
			content := logComponent.InitGittiLogViewport(m, true, nil)
			textview.SetText(m, &m.CurrentLogComponentViewport, content)
			m.CurrentLogComponentViewport.GotoBottom()
			if m.CurrentSelectedComponent == constant.LogComponentPanel || m.DetailPanelParentComponent == constant.LogComponentPanel {
				services.FetchDetailComponentPanelInfoService(m, true)
			}
		}
		return gAM, nil
	case types.EditorFinishedMsg:
		return gAM, nil
	case types.SaveLeftPanelRatioMsg:
		if msg.Ratio == m.WindowLeftPanelRatio && msg.Ratio != settings.GITTICONFIGSETTINGS.LeftPanelWidthRatio {
			err := settings.Update(func(s *settings.GittiConfigSettings) {
				s.LeftPanelWidthRatio, s.RightPanelWidthRatio = msg.Ratio, 1-msg.Ratio
			})
			if err != nil {
				services.Warn(m, logging.SAVE_SETTINGS_OPS, err.Error())
			}
		}
		return gAM, nil
	case types.BranchRenameFinishedMsg:
		// a rename that did not happen never shows up in the branch data, so forget it now;
		// otherwise a later deletion of the old branch could be taken for this rename.
		// A rename that happened is followed by the branch refresh (see InitBranchList).
		isThisRenamePending := m.PendingBranchRename == types.RenamedBranchInfo{OldBranchName: msg.OldBranchName, NewBranchName: msg.NewBranchName}
		if isThisRenamePending && !msg.IsRenamed {
			m.PendingBranchRename = types.RenamedBranchInfo{}
		}
		if msg.Err != nil {
			failure := types.GitOperationFailure{Err: msg.Err, PopUp: msg.PopUp}
			if msg.IsRenamed {
				failure.PopUp = nil
			}
			m.UnseenGitOperationFailures = append(m.UnseenGitOperationFailures, failure)
		}
		// fetch the branches after git ends, never rely on the file watcher alone: a fetch that
		// was running during the rename may send the branches read before it
		if api.GITDAEMON != nil {
			api.GITDAEMON.RequestBranchFetch()
		}
		return gAM, nil
	case types.CopyValueResolvedMsg:
		if popUp, ok := m.PopUp.(*copypopup.Model); ok && popUp.ID == msg.PopupID {
			popUp.Resolve(msg.Kind, msg.Value, msg.Err)
			if msg.Err != nil {
				services.Warn(m, logging.COPY_VALUE_OPS, fmt.Sprintf(i18n.LANGUAGEMAPPING.CopyLookupFailed, coreutils.EscapeControlCharacters(msg.Err.Error())))
			}
		}
		return gAM, nil
	case types.CopyFinishedMsg:
		m.CopyInProgress = false
		return gAM, services.FinishCopy(m, msg)
	case types.ClipboardReadMsg:
		if msg.Err != nil {
			reason := fmt.Sprintf(i18n.LANGUAGEMAPPING.PasteFailed, coreutils.EscapeControlCharacters(msg.Err.Error()))
			services.Warn(m, logging.COPY_VALUE_OPS, reason)
			return gAM, nil
		}
		return gAM, interaction.PasteFromClipboard(m, msg)
	case types.IgnoreFinishedMsg:
		if m.GitOperations.GitFiles != msg.GitFiles {
			return gAM, nil
		}
		m.IgnoreInProgress = false
		path := git.QuoteFilePathName(msg.FilePath)
		labels := i18n.LANGUAGEMAPPING
		switch {
		case errors.Is(msg.Err, git.ErrIgnoreTracked):
			services.Warn(m, logging.IGNORE_FILE_OPS, labels.IgnoreTracked)
		case errors.Is(msg.Err, git.ErrIgnoreNotUntracked):
			services.Warn(m, logging.IGNORE_FILE_OPS, labels.IgnoreNotUntracked)
		case msg.Err != nil && msg.Result.Wrote:
			services.Warn(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreVerifyFailed, path, coreutils.EscapeControlCharacters(msg.Err.Error())))
		case msg.Err != nil:
			services.Warn(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreFailed, path, coreutils.EscapeControlCharacters(msg.Err.Error())))
		case msg.Result.AlreadyPresent:
			services.Inform(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreAlreadyPresent, path, git.QuoteFilePathName(msg.Result.IgnorePath)))
			if msg.Result.StillVisible {
				services.Warn(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreStillVisible, path))
			}
		case msg.Result.StillVisible:
			services.Warn(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreStillVisible, path))
		default:
			services.Inform(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreSucceeded, path, git.QuoteFilePathName(msg.Result.IgnorePath)))
		}
		if msg.RefreshErr != nil {
			services.Warn(m, logging.IGNORE_FILE_OPS, fmt.Sprintf(labels.IgnoreRefreshFailed, coreutils.EscapeControlCharacters(msg.RefreshErr.Error())))
		} else {
			needReinit := filesComponent.InitModifiedFilesList(m)
			if m.CurrentSelectedComponent == constant.ModifiedFilesComponentPanel || m.DetailPanelParentComponent == constant.ModifiedFilesComponentPanel {
				services.FetchDetailComponentPanelInfoService(m, needReinit)
			}
		}
		return gAM, nil
	case types.GitOperationRequiredSigningFinishedMsg:
		if msg.Err != nil {
			m.GittiLogger.RegisterNewLog(msg.GitOperationOpsTypeForLogging, "", logging.ERROR, fmt.Sprintf("[%s ERROR] %s", msg.GitOperationOpsTypeForLogging, msg.Err.Error()), false)
			if msg.GitOperationOpsTypeForLogging != logging.COMMIT_WITH_SIGNING_OPS && msg.GitOperationOpsTypeForLogging != logging.AMEND_COMMIT_WITH_SIGNING_OPS {
				m.PopUp = nil
				utils.ReinitCherryPickedCommitInfo(m)
			}
		} else {
			m.PopUp = nil
			utils.ReinitCherryPickedCommitInfo(m)
		}

		// ensure resumed signing flow does not preserve horizontal log scroll offset
		m.CurrentLogComponentViewport.SetXOffset(0)
		return gAM, nil
	case tea.MouseMsg:
		selectedBranchBeforeInput := m.CurrentRepoBranchesInfoList.SelectedItem()
		model, cmd := interaction.GittiMouseInteraction(msg, m)
		gAM.model = model
		forgetPendingBranchRenameIfSelectionChanged(model, selectedBranchBeforeInput)
		return gAM, cmd

	case types.GittiTuiUpdateMsg:
		helper.GittiTuiUpdateEventHelper(m, msg)
	}

	// Update spinners in popups when they are processing
	cmds = helper.UpdateSpinner(m, msg, cmds)

	return gAM, tea.Batch(cmds...)
}

// ------------------------------------
//
//	Bubble tea View function, renders the UI based on the current model state
//
// ------------------------------------
func (gAM *GittiAppModel) View() tea.View {
	var v tea.View
	// names, titles and list items come from the repository too: nothing but colors gets to the terminal
	v.SetContent(coreutils.KeepColorsOnly(layout.GittiMainPageView(gAM.model)))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// ------------------------------------
//
//	Update the Git remote status, upstream branch, and sync line string in the model
//
// ------------------------------------
func (gAM *GittiAppModel) updateGitRemoteStatusSyncLineStringAndUpStream() {
	m := gAM.model
	// set branch upstream
	m.TrackedUpstreamOrBranchIcon = m.GitOperations.GitRemote.UpStreamRemoteIcon()
	m.BranchUpStream = m.GitOperations.GitRemote.CurrentBranchUpStream()

	// set remote sync status
	remoteSynsStatusInfo := m.GitOperations.GitRemote.RemoteSyncStatus()
	m.RemoteSyncLocalState = remoteSynsStatusInfo.Local
	m.RemoteSyncRemoteState = remoteSynsStatusInfo.Remote
}

// ------------------------------------
//
//	A submitted branch rename moves the cursor only while the user keeps the old branch
//	selected: key or mouse input that changes the branch selection forgets the rename,
//	so the user's own choice always wins, however long git takes
//
// ------------------------------------
func forgetPendingBranchRenameIfSelectionChanged(m *types.GittiModel, selectedBranchBeforeInput list.Item) {
	if m.CurrentRepoBranchesInfoList.SelectedItem() != selectedBranchBeforeInput {
		m.PendingBranchRename = types.RenamedBranchInfo{}
	}
}

// ------------------------------------
//
//	Update the current repository state (e.g., REBASE, MERGE, etc.) in the model
//
// ------------------------------------
func (gAM *GittiAppModel) updateGitRepoState() {
	m := gAM.model
	m.CurrentGitRepoStatus = m.GitOperations.GitStateUniversalUtils.GetCurrentGitState()
}
