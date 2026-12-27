package layout

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/api/git"
	gitticonst "github.com/gohyuhan/gitti/constant"
	"github.com/gohyuhan/gitti/i18n"
	branchComponent "github.com/gohyuhan/gitti/tui/component/branch"
	filesComponent "github.com/gohyuhan/gitti/tui/component/files"
	worktreeComponent "github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the git status panel (top of the left column). Shows the repo name,
//	tracked branch with upstream icon, and remote sync counters (↑/↓). When a
//	git operation is in progress (e.g. rebase, merge), shows a warning line
//	instead.
//
// ------------------------------------
func renderGitStatusComponentPanel(m *types.GittiModel) string {
	borderStyle := style.PanelBorderStyle
	if m.CurrentSelectedComponent == constant.GitStatusComponentPanel {
		borderStyle = style.SelectedBorderStyle
	}
	if m.CurrentGitRepoStatus == "" {
		var remoteSyncStateLineString string
		additionalWidth := 0

		if m.RemoteSyncLocalState == "" || m.RemoteSyncRemoteState == "" {
			remoteSyncStateLineString = style.ErrorStyle.Render("\uf00d")
			additionalWidth += 1
		} else {
			local := style.LocalStatusStyle.Render(fmt.Sprintf("%s↑", m.RemoteSyncLocalState))
			remote := style.RemoteStatusStyle.Render(fmt.Sprintf("%s↓", m.RemoteSyncRemoteState))

			remoteSyncStateLineString = local + " " + remote
			additionalWidth += 3 + lipgloss.Width(m.RemoteSyncLocalState) + lipgloss.Width(m.RemoteSyncRemoteState)
		}

		trackedUpStreamOrBranchName := m.CheckOutBranch
		if m.BranchUpStream != "" {
			trackedUpStreamOrBranchName = m.BranchUpStream
		}

		repoTrackBranchName := fmt.Sprintf(" %s -> %s %s", m.RepoName, m.TrackedUpstreamOrBranchIcon, trackedUpStreamOrBranchName)

		// the max width is the window width - padding - the length of RemoteSyncStateLineString
		repoTrackBranchName = utils.TruncateString(repoTrackBranchName, m.WindowLeftPanelWidth-constant.ListItemOrTitleWidthPad-additionalWidth)

		return borderStyle.
			Width(m.WindowLeftPanelWidth).
			Height(1).
			Render(fmt.Sprintf("%s%s", remoteSyncStateLineString, repoTrackBranchName))
	} else {
		var gitStateInProgress string

		gitStateInProgress = utils.TruncateString(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitCertainStateStillInProgress, m.CurrentGitRepoStatus), m.WindowLeftPanelWidth-constant.ListItemOrTitleWidthPad-2)

		return borderStyle.
			Width(m.WindowLeftPanelWidth).
			Height(1).
			Render(fmt.Sprintf("%s %s", lipgloss.NewStyle().Foreground(style.ColorError).Render("!"), gitStateInProgress))
	}
}

// ------------------------------------
//
//	Render the list of a left panel. A panel with a single line shows the title and, at the right
//	edge, the position in the list and its filter.
//
// ------------------------------------
func renderPanelList(panelList *list.Model, width int, height int) string {
	if height > constant.CompactPanelHeight || panelList.AdditionalShortHelpKeys == nil {
		return panelList.View()
	}
	const borders = 2
	width -= borders
	counter := utils.TruncateString(panelList.AdditionalShortHelpKeys()[0].Help().Key, width/2)
	title := ansi.Truncate(panelList.Title, width-lipgloss.Width(counter)-1, "…")
	gap := strings.Repeat(" ", max(0, width-lipgloss.Width(title)-lipgloss.Width(counter)))
	return title + gap + panelList.Help.Styles.ShortKey.Render(counter)
}

// ------------------------------------
//
//	Render the left-column panel that switches between local branches, tags,
//	remotes, and worktrees based on m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing.
//
// ------------------------------------
func renderLocalBranchesOrTagOrRemoteOrWorktreeComponentPanel(width int, height int, m *types.GittiModel) string {
	borderStyle := style.PanelBorderStyle
	if m.CurrentSelectedComponent == constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel {
		borderStyle = style.SelectedBorderStyle
	}
	var content string
	switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
	case constant.SHOW_LOCAL_BRANCH:
		content = renderPanelList(&m.CurrentRepoBranchesInfoList, width, height)
	case constant.SHOW_TAG:
		content = renderPanelList(&m.CurrentRepoTagInfoList, width, height)
	case constant.SHOW_REMOTE:
		content = renderPanelList(&m.CurrentRepoRemoteInfoList, width, height)
	case constant.SHOW_WORKTREE:
		content = renderPanelList(&m.CurrentRepoWorktreeInfoList, width, height)
	}
	return borderStyle.
		Width(width).
		Height(height).
		Render(content)
}

// ------------------------------------
//
//	Render the modified files panel showing the list of staged/unstaged/untracked
//	and conflicted files in the working tree.
//
// ------------------------------------
func renderModifiedFilesComponentPanel(width int, height int, m *types.GittiModel) string {
	borderStyle := style.PanelBorderStyle
	if m.CurrentSelectedComponent == constant.ModifiedFilesComponentPanel {
		borderStyle = style.SelectedBorderStyle
	}
	return borderStyle.
		Width(width).
		Height(height).
		Render(renderPanelList(&m.CurrentRepoModifiedFilesInfoList, width, height))
}

// ------------------------------------
//
//	Render the commit log / reflog panel, switching between commit history and
//	reflog views based on m.CurrentCommitLogOrRefLogComponentShowing.
//
// ------------------------------------
func renderCommitLogOrRefLogComponentPanel(width int, height int, m *types.GittiModel) string {
	borderStyle := style.PanelBorderStyle
	if m.CurrentSelectedComponent == constant.CommitLogOrRefLogComponentPanel || m.CurrentSelectedComponent == constant.CommitFilesComponentPanel {
		borderStyle = style.SelectedBorderStyle
	}

	var content string
	if m.CurrentSelectedComponent == constant.CommitFilesComponentPanel ||
		(m.CurrentSelectedComponent == constant.DetailComponentPanel && m.DetailPanelParentComponent == constant.CommitFilesComponentPanel) {
		content = renderPanelList(&m.CurrentRepoCommitFilesList, width, height)
	} else {
		switch m.CurrentCommitLogOrRefLogComponentShowing {
		case constant.SHOW_COMMITLOG:
			content = renderPanelList(&m.CurrentRepoCommitLogInfoList, width, height)
		case constant.SHOW_REFLOG:
			content = renderPanelList(&m.CurrentRepoRefLogInfoList, width, height)
		}
	}

	return borderStyle.
		Width(width).
		Height(height).
		Render(content)
}

// ------------------------------------
//
//	Render the detail component panel (right side of the window).
//	Content is dynamic based on the current selected component.
//	Handles both normal mode and line-editing mode layout, including
//	the split staged/unstaged view in line-editing mode.
//
// ------------------------------------
func renderDetailComponentPanel(width int, height int, m *types.GittiModel) string {
	detailComponentBorderStyle := style.PanelBorderStyle
	detailComponentTwoBorderStyle := style.PanelBorderStyle

	// determine the border style based on the current selected component
	switch m.CurrentSelectedComponent {
	case constant.DetailComponentPanel:
		detailComponentBorderStyle = style.SelectedBorderStyle
	case constant.DetailComponentPanelTwo:
		detailComponentTwoBorderStyle = style.SelectedBorderStyle
	}

	var content string
	ogHeight := height
	ogWidth := width

	// if it is in line editing mode, we need to minus 3 for the title
	if m.IsLineEditingState.Load() {
		ogHeight = height - 3
	}

	if m.IsLineEditingState.Load() {
		// we first define the border height
		borderHeight := 2
		if m.ShowDetailPanelTwo.Load() {
			detailPanelHeight := int(ogHeight / 2)
			detailPanelWidth := int(ogWidth / 2)
			if m.DetailComponentPanelLayout == constant.HORIZONTAL {
				// Horizontal Split Layout for Line Editing
				// Join Cursor Viewport + Content Viewport for Panel 1
				detailPanelViewportContent := lipgloss.JoinHorizontal(
					lipgloss.Top,
					style.NewStyle.Width(3).Height(ogHeight-borderHeight).Render(m.LineEditingIndexCursorViewport.View()),
					style.NewStyle.Width(detailPanelWidth-3).Height(ogHeight-borderHeight).Render(m.DetailPanelViewport.View()),
				)
				// Join Cursor Viewport + Content Viewport for Panel 2
				detailPanelTwoViewportContent := lipgloss.JoinHorizontal(
					lipgloss.Top,
					style.NewStyle.Width(3).Height(ogHeight-borderHeight).Render(m.LineEditingIndexCursorTwoViewport.View()),
					style.NewStyle.Width(detailPanelWidth-3).Height(ogHeight-borderHeight).Render(m.DetailPanelTwoViewport.View()),
				)

				// Combine both panels horizontally
				content = lipgloss.JoinHorizontal(
					lipgloss.Top,
					detailComponentBorderStyle.Width(detailPanelWidth).Height(ogHeight).Render(detailPanelViewportContent),
					detailComponentTwoBorderStyle.Width(width-detailPanelWidth).Height(ogHeight).Render(detailPanelTwoViewportContent),
				)
			} else {
				// Vertical Split Layout for Line Editing
				// Join Cursor + Content for Panel 1 (Top)
				detailPanelViewportContent := lipgloss.JoinHorizontal(
					lipgloss.Top,
					style.NewStyle.Width(3).Height(detailPanelHeight-borderHeight).Render(m.LineEditingIndexCursorViewport.View()),
					style.NewStyle.Width(ogWidth-3).Height(detailPanelHeight-borderHeight).Render(m.DetailPanelViewport.View()),
				)
				// Join Cursor + Content for Panel 2 (Bottom)
				detailPanelTwoViewportContent := lipgloss.JoinHorizontal(
					lipgloss.Top,
					style.NewStyle.Width(3).Height(ogHeight-detailPanelHeight-borderHeight).Render(m.LineEditingIndexCursorTwoViewport.View()),
					style.NewStyle.Width(ogWidth-3).Height(ogHeight-detailPanelHeight-borderHeight).Render(m.DetailPanelTwoViewport.View()),
				)

				// Combine both panels vertically
				content = lipgloss.JoinVertical(
					lipgloss.Left,
					detailComponentBorderStyle.Width(ogWidth).Height(detailPanelHeight).Render(detailPanelViewportContent),
					detailComponentTwoBorderStyle.Width(ogWidth).Height(ogHeight-detailPanelHeight).Render(detailPanelTwoViewportContent),
				)
			}
		} else {
			// Single Panel Layout for Line Editing
			detailPanelViewportContent := lipgloss.JoinHorizontal(
				lipgloss.Top,
				style.NewStyle.Width(3).Height(ogHeight-borderHeight).Render(m.LineEditingIndexCursorViewport.View()),
				style.NewStyle.Width(ogWidth-3).Height(ogHeight-borderHeight).Render(m.DetailPanelViewport.View()),
			)
			content = lipgloss.JoinHorizontal(
				lipgloss.Top,
				detailComponentBorderStyle.Width(ogWidth).Height(ogHeight).Render(detailPanelViewportContent),
			)
		}
	} else {
		// Standard Rendering (Not Line Editing Mode)
		if m.ShowDetailPanelTwo.Load() {
			detailPanelHeight := int(ogHeight / 2)
			detailPanelWidth := int(ogWidth / 2)
			if m.DetailComponentPanelLayout == constant.HORIZONTAL {
				content = lipgloss.JoinHorizontal(
					lipgloss.Top,
					detailComponentBorderStyle.Width(detailPanelWidth).Height(ogHeight).Render(m.DetailPanelViewport.View()),
					detailComponentTwoBorderStyle.Width(width-detailPanelWidth).Height(ogHeight).Render(m.DetailPanelTwoViewport.View()),
				)
			} else {
				content = lipgloss.JoinVertical(
					lipgloss.Left,
					detailComponentBorderStyle.Width(ogWidth).Height(detailPanelHeight).Render(m.DetailPanelViewport.View()),
					detailComponentTwoBorderStyle.Width(ogWidth).Height(ogHeight-detailPanelHeight).Render(m.DetailPanelTwoViewport.View()),
				)
			}
		} else {
			content = lipgloss.JoinHorizontal(
				lipgloss.Top,
				detailComponentBorderStyle.Width(ogWidth).Height(ogHeight).Render(m.DetailPanelViewport.View()),
			)
		}
	}

	// Add Title Block for Line Editing Mode
	if m.IsLineEditingState.Load() {
		inLineEditingModeNotifyBlock := style.PanelBorderStyle.Width(ogWidth).Render(utils.TruncateString(i18n.LANGUAGEMAPPING.LineEditingModeTitle, ogWidth-4))
		content = lipgloss.JoinVertical(
			lipgloss.Top,
			inLineEditingModeNotifyBlock,
			content,
		)
	}

	return style.NewStyle.
		Width(width).
		Height(height).
		Render(content)
}

// ------------------------------------
//
//	Render the stash panel showing the list of git stash entries.
//
// ------------------------------------
func renderStashComponentPanel(width int, height int, m *types.GittiModel) string {
	borderStyle := style.PanelBorderStyle
	if m.CurrentSelectedComponent == constant.StashComponentPanel {
		borderStyle = style.SelectedBorderStyle
	}
	return borderStyle.
		Width(width).
		Height(height).
		Render(renderPanelList(&m.CurrentRepoStashInfoList, width, height))
}

// ------------------------------------
//
//	Render the log panel showing the gitti application log viewport at the
//	bottom of the right column.
//
// ------------------------------------
func renderLogComponentPanel(width int, height int, m *types.GittiModel) string {
	borderStyle := style.PanelBorderStyle
	if m.CurrentSelectedComponent == constant.LogComponentPanel {
		borderStyle = style.SelectedBorderStyle
	}
	return borderStyle.
		Width(width).
		Height(height).
		Render(m.CurrentLogComponentViewport.View())
}

// ------------------------------------
//
//	Join the key hints into one line of at most width cells. Hints that do not fit are left
//	out from the end, except the last one: it is the way to all keys, or out of a popup.
//
// ------------------------------------
func fitKeyBindingLine(keys []string, width int) string {
	const separator = " | "
	line := strings.Join(keys, separator)
	for shown := len(keys) - 2; lipgloss.Width(line) > width && shown >= 0; shown-- {
		line = strings.Join(append(slices.Clone(keys[:shown]), keys[len(keys)-1]), separator)
	}
	return utils.TruncateString(line, width)
}

// ------------------------------------
//
//	Render the keybinding help bar at the bottom of the screen. Shows
//	context-sensitive key hints for the currently focused panel, the most
//	useful first, with the app version right-aligned.
//
// ------------------------------------
func renderKeyBindingComponentPanel(width int, m *types.GittiModel) string {
	keys := i18n.LANGUAGEMAPPING.KeyBindingForGitStatusComponent // the hints that hold everywhere, for a panel without its own

	if m.ShowPopUp.Load() {
		//-----------------------------
		//
		// for popup keybinding render
		//
		//-----------------------------
		switch m.PopUpType {
		case constant.CommitPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCommitPopUp
		case constant.AmendCommitPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForAmendCommitPopUp
		case constant.AddRemotePromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForAddRemotePromptPopUp
		case constant.GitRemotePushPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitRemotePushPopUp
		case constant.ChooseRemotePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseRemotePopUp
		case constant.ChoosePushTypePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChoosePushTypePopUp
		case constant.ChooseCopyValuePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseCopyValuePopUp
		case constant.ChooseNewBranchTypePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseNewBranchTypePopUp
		case constant.CreateNewBranchPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCreateNewBranchPopUp
		case constant.WorktreeAddNewWorktreePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForWorktreeAddNewWorktreePopUp
		case constant.WorktreeAddNewWorktreeOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForWorktreeAddNewWorktreeOutputPopUp
		case constant.WorktreeLockReasonInputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForWorktreeLockReasonInputPopUp
		case constant.WorktreeRemoveWorktreeConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForWorktreeRemoveConfirmationPopUp
		case constant.ChooseSwitchBranchTypePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseSwitchBranchTypePopUp
		case constant.SwitchBranchOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseSwitchBranchTypePopUp
			popUp, ok := m.PopUpModel.(*branchPopUp.SwitchBranchOutputPopUpModel)
			if ok {
				if popUp.IsProcessing.Load() {
					keys = []string{"..."} // nothing can be done during switching, only force quit gitti is possible
				}
			}
		case constant.ChooseGitPullTypePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseGitPullTypePopUp
		case constant.GitPullOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitPullOutputPopUp
		case constant.GitStashMessagePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitStashMessagePopUp
		case constant.KeybindingAndFeatureInstructionsPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForKeybindingAndFeatureInstructionsPopUp
		case constant.GitDiscardTypeOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitDiscardTypeOptionPopUp
		case constant.GitResolveConflictOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitResolveConflictOptionPopUp
		case constant.GitDiscardConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitDiscardConfirmPromptPopUp
		case constant.GitCheckoutCommitFileConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitCheckoutCommitFileConfirmPromptPopUp
		case constant.GitStashOperationOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitStashOperationOutputPopUp
			popUp, ok := m.PopUpModel.(*stashPopUp.GitStashOperationOutputPopUpModel)
			if ok {
				if popUp.IsProcessing.Load() {
					keys = []string{"..."} // nothing can be done during stash operation, only force quit gitti is possible
				}
			}
		case constant.GitOperationFailedPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitOperationFailedPopUp
		case constant.ConfirmPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForConfirmPopUp
		case constant.GitStashConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitStashConfirmPromptPopUp
		case constant.GitDeleteBranchConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitDeleteBranchConfirmPromptPopUp
		case constant.GitDeleteBranchOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitDeleteBranchOutputPopUp
			popUp, ok := m.PopUpModel.(*branchPopUp.GitDeleteBranchOutputPopUpModel)
			if ok {
				if popUp.IsProcessing.Load() {
					keys = []string{"..."} // nothing can be done during stash operation, only force quit gitti is possible
				}
			}
		case constant.CreateBranchBasedOnRemotePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCreateBranchBasedOnRemotePopUp
		case constant.ChooseRemoteBranchOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseRemoteBranchOptionPopUp
		case constant.CreateBranchBasedOnRemoteOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCreateBranchBasedOnRemoteOutputPopUp
			popUp, ok := m.PopUpModel.(*branchPopUp.CreateBranchBasedOnRemoteOutputPopUpModel)
			if ok {
				if popUp.IsProcessing.Load() {
					keys = []string{"..."} // nothing can be done during stash operation, only force quit gitti is possible
				}
			}
		case constant.GitResetLatestCommitTypeOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitResetLatestCommitTypeOptionPopUp
		case constant.GitResetLatestCommitConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitResetLatestCommitConfirmPromptPopUp
		case constant.GitResetToSelectedCommitTypeOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitResetToSelectedCommitTypeOptionPopUp
		case constant.GitResetToSelectedCommitConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitResetToSelectedCommitConfirmPromptPopUp
		case constant.GitCherryPickOptionSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitCherryPickOptionSelectionPopUp
		case constant.GitCherryPickPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitCherryPickPopUp
		case constant.GitEditCherryPickPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitEditCherryPickPopUp
		case constant.GitCherryPickApplyConfirmPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitCherryPickApplyConfirmPopUp
		case constant.GitDiscardFileLineChangeConfirmPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitDiscardFileLineChangeConfirmPopUp
		case constant.CreateTagPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCreateTagPopUp
		case constant.CreateTagConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCreateTagConfirmationPopUp
		case constant.ChooseTagActionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseTagActionPopUp
		case constant.ChooseDeleteTagOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseDeleteTagOptionPopUp
		case constant.ChooseRemoteForDeleteRemoteTagPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseRemoteForDeleteRemoteTagPopUp
		case constant.DeleteTagOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForDeleteTagOutputPopUp
		case constant.ChoosePushTagOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChoosePushTagOptionPopUp
		case constant.PushTagOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForPushTagOutputPopUp
		case constant.ChooseFetchTagOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseFetchTagOptionPopUp
		case constant.FetchTagOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForFetchTagOutputPopUp
		case constant.RemoveRemoteConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForRemoveRemoteConfirmationPopUp
		case constant.RemoteAsTrackingUpstreamConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForRemoteAsTrackingUpstreamConfirmationPopUp
		case constant.EditRemotePromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForEditRemotePromptPopUp
		case constant.GitRevertParentOptionSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitRevertParentOptionSelectionPopUp
		case constant.GitRevertConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitRevertConfirmationPopUp
		case constant.GitCherryPickFromRefLogApplyConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitCherryPickFromRefLogApplyConfirmationPopUp
		case constant.GitRebaseBranchInputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitRebaseBranchInputPopUp
		case constant.GitRebaseOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitRebaseOutputPopUp
		case constant.ChooseBranchOptionForMergePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseBranchOptionForMergePopUp
		case constant.BranchMergeOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForBranchMergeOutputPopUp
		case constant.BlamePopUp:
			popUp, ok := m.PopUpModel.(*blamePopUp.BlamePopUpModel)
			if ok {
				if !popUp.ShowingBlameInfo {
					keys = i18n.LANGUAGEMAPPING.KeyBindingForBlamePopUpFilePathSelection
				} else {
					keys = i18n.LANGUAGEMAPPING.KeyBindingForBlamePopUpBlameView
				}
			}
		case constant.InteractiveRebaseOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseOptionPopUp
		case constant.InteractiveRebaseFixupSquashSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseFixupSquashSelectionPopUp
		case constant.InteractiveRebaseFixupSquashCommitPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseFixupSquashCommitPopUp
		case constant.InteractiveRebaseFixupSquashOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseFixupSquashOutputPopUp
		case constant.InteractiveRebaseRewordSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseRewordSelectionPopUp
		case constant.InteractiveRebaseRewordCommitPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseRewordCommitPopUp
		case constant.InteractiveRebaseRewordOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseRewordOutputPopUp
		case constant.InteractiveRebaseDropSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseDropSelectionPopUp
		case constant.InteractiveRebaseDropOutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseDropOutputPopUp
		}
	} else {
		//-----------------------------
		//
		// for non-popup keybinding render
		//
		//-----------------------------
		switch m.CurrentSelectedComponent {
		case constant.GitStatusComponentPanel:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitStatusComponent
		case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
			switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
			case constant.SHOW_LOCAL_BRANCH:
				currentSelectedBranch := m.CurrentRepoBranchesInfoList.SelectedItem()
				if currentSelectedBranch == nil {
					keys = i18n.LANGUAGEMAPPING.KeyBindingLocalBranchComponentNone
				} else {
					isCurrentSelectedBranchCheckedOutBranch := currentSelectedBranch.(branchComponent.GitBranchItem).IsCheckedOut
					if currentSelectedBranch.(branchComponent.GitBranchItem).IsDetached {
						keys = i18n.LANGUAGEMAPPING.KeyBindingLocalBranchComponentIsDetached
					} else if isCurrentSelectedBranchCheckedOutBranch {
						keys = i18n.LANGUAGEMAPPING.KeyBindingLocalBranchComponentIsCheckOut
					} else {
						keys = i18n.LANGUAGEMAPPING.KeyBindingLocalBranchComponentDefault
					}
				}
			case constant.SHOW_TAG:
				currentSelectedTag := m.CurrentRepoTagInfoList.SelectedItem()
				if currentSelectedTag == nil {
					keys = i18n.LANGUAGEMAPPING.KeyBindingTagComponentNone
				} else {
					keys = i18n.LANGUAGEMAPPING.KeyBindingTagComponentDefault
				}
			case constant.SHOW_REMOTE:
				currentSelectedRemote := m.CurrentRepoRemoteInfoList.SelectedItem()
				if currentSelectedRemote == nil {
					keys = i18n.LANGUAGEMAPPING.KeyBindingRemoteComponentNone
				} else {
					keys = i18n.LANGUAGEMAPPING.KeyBindingRemoteComponentDefault
				}
			case constant.SHOW_WORKTREE:
				currentSelectedWorktree := m.CurrentRepoWorktreeInfoList.SelectedItem()
				if currentSelectedWorktree != nil {
					selectedWorktree := currentSelectedWorktree.(worktreeComponent.GitWorktreeItem)
					// switchable variants append the [enter] switch hint; used only when the
					// worktree is a valid switch target (not current and not prunable). the main
					// worktree can't be removed/locked so it keeps its own reduced key set.
					if selectedWorktree.IsMain {
						if selectedWorktree.IsInCurrentWorktree {
							keys = i18n.LANGUAGEMAPPING.KeyBindingWorktreeComponentMainWorktree
						} else {
							keys = i18n.LANGUAGEMAPPING.KeyBindingWorktreeComponentMainWorktreeSwitchable
						}
					} else {
						if selectedWorktree.IsInCurrentWorktree {
							// gitti runs inside the current worktree, so it cannot be removed from here
							keys = i18n.LANGUAGEMAPPING.KeyBindingWorktreeComponentCurrentWorktree
						} else if selectedWorktree.IsPrunable {
							keys = i18n.LANGUAGEMAPPING.KeyBindingWorktreeComponent
						} else {
							keys = i18n.LANGUAGEMAPPING.KeyBindingWorktreeComponentSwitchable
						}
					}
				}
			}
		case constant.ModifiedFilesComponentPanel:
			CurrentSelectedFile := m.CurrentRepoModifiedFilesInfoList.SelectedItem()
			if CurrentSelectedFile == nil {
				keys = i18n.LANGUAGEMAPPING.KeyBindingModifiedFilesComponentNone
			} else {
				file := CurrentSelectedFile.(filesComponent.GitModifiedFilesItem)
				if file.HasConflict {
					keys = i18n.LANGUAGEMAPPING.KeyBindingModifiedFilesComponentConflict
				} else {
					if file.IndexState == "?" && file.WorkTree == "?" {
						// not tracked
						keys = i18n.LANGUAGEMAPPING.KeyBindingModifiedFilesComponentUntracked
					} else if file.IndexState != " " && file.WorkTree != " " {
						// staged but have modification later
						keys = i18n.LANGUAGEMAPPING.KeyBindingModifiedFilesComponentDefault
					} else if file.IndexState != " " && file.WorkTree == " " {
						// staged and no latest modification
						keys = i18n.LANGUAGEMAPPING.KeyBindingModifiedFilesComponentIsStaged
					} else if file.IndexState == " " && file.WorkTree != " " {
						// tracked but not staged
						keys = i18n.LANGUAGEMAPPING.KeyBindingModifiedFilesComponentDefault
					}
				}
			}
		case constant.CommitLogOrRefLogComponentPanel:
			switch m.CurrentCommitLogOrRefLogComponentShowing {
			case constant.SHOW_COMMITLOG:
				if len(m.CurrentRepoCommitLogInfoList.Items()) > 0 {
					keys = i18n.LANGUAGEMAPPING.KeyBindingCommitLogComponent
				} else {
					keys = i18n.LANGUAGEMAPPING.KeyBindingCommitLogComponentNone
				}
			case constant.SHOW_REFLOG:
				if len(m.CurrentRepoRefLogInfoList.Items()) > 0 {
					keys = i18n.LANGUAGEMAPPING.KeyBindingRefLogComponent
				} else {
					keys = i18n.LANGUAGEMAPPING.KeyBindingRefLogComponentNone
				}
			}
		case constant.CommitFilesComponentPanel:
			if len(m.CurrentRepoCommitFilesList.Items()) > 0 {
				keys = i18n.LANGUAGEMAPPING.KeyBindingCommitFilesComponent
			} else {
				keys = i18n.LANGUAGEMAPPING.KeyBindingCommitFilesComponentNone
			}
		case constant.DetailComponentPanel:
			if m.IsLineEditingState.Load() {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyDetailComponentLineEditing
			} else if m.DetailPanelParentComponent == constant.ModifiedFilesComponentPanel {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyDetailComponentLineEditingEligible
			} else {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyDetailComponent
			}

		case constant.DetailComponentPanelTwo:
			if m.IsLineEditingState.Load() {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyDetailComponentLineEditing
			} else if m.DetailPanelParentComponent == constant.ModifiedFilesComponentPanel {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyDetailComponentLineEditingEligible
			} else {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyDetailComponent
			}
		case constant.StashComponentPanel:
			if len(m.CurrentRepoStashInfoList.Items()) > 0 {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyStashComponent
			} else {
				keys = i18n.LANGUAGEMAPPING.KeyBindingKeyStashComponentNone
			}
		case constant.LogComponentPanel:
			keys = i18n.LANGUAGEMAPPING.KeyBindingLogComponent
		}
	}

	if m.CurrentGitRepoStatus != "" && !m.ShowPopUp.Load() && !m.IsLineEditingState.Load() {
		pausedOperationKeys := slices.Clone(i18n.LANGUAGEMAPPING.KeyBindingPausedOperationContinueAndAbort)
		if git.CanSkipGitState(m.CurrentGitRepoStatus) {
			pausedOperationKeys = append(pausedOperationKeys, i18n.LANGUAGEMAPPING.KeyBindingPausedOperationSkip)
		}
		keys = append(pausedOperationKeys, keys...)
	}

	processedWidth := width - lipgloss.Width(gitticonst.APPVERSION) - 3
	keyBindingLine := fitKeyBindingLine(keys, processedWidth)
	versionLine := style.NewStyle.Foreground(style.ColorYellowWarm).Render(gitticonst.APPVERSION)
	parsedKeyBindingLine := style.NewStyle.Width(processedWidth).Align(lipgloss.Left).Render(keyBindingLine)

	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		parsedKeyBindingLine,
		" ",
		versionLine,
	)

	return style.BottomKeyBindingStyle.
		Width(width).
		Height(constant.MainPageKeyBindingLayoutPanelHeight).
		Render(content)
}
