package layout

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/tui/motion"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/textview"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/api/git"
	gitticonst "github.com/gohyuhan/gitti/constant"
	"github.com/gohyuhan/gitti/i18n"
	branchComponent "github.com/gohyuhan/gitti/tui/component/branch"
	filesComponent "github.com/gohyuhan/gitti/tui/component/files"
	worktreeComponent "github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Draw a frame around the content of a panel, or return the last result when nothing changed
//
// ------------------------------------
func drawPanel(m *types.GittiModel, name string, frame style.Frame, content string) string {
	input := types.DrawingInput{IsSelected: frame.IsSelected, Width: frame.Width, Height: frame.Height, Contents: [5]string{content, frame.Title, frame.Footer}}
	return m.Drawing.Part(name, input, func() string { return frame.Render(content) })
}

// ------------------------------------
//
//	Put blocks of the same width below each other. Empty ones are left out.
//
// ------------------------------------
func joinRows(blocks ...string) string {
	return strings.Join(slices.DeleteFunc(blocks, func(block string) bool { return block == "" }), "\n")
}

// ------------------------------------
//
//	Put two blocks next to each other. The lines of left all have the same width.
//
// ------------------------------------
func joinColumns(left string, right string) string {
	if strings.Count(left, "\n") != strings.Count(right, "\n") {
		return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	}
	var joined strings.Builder
	joined.Grow(len(left) + len(right) + 1)
	for leftLine := range strings.Lines(left) {
		rightLine, rest, _ := strings.Cut(right, "\n")
		right = rest
		line, isCut := strings.CutSuffix(leftLine, "\n")
		joined.WriteString(line)
		joined.WriteString(rightLine)
		if isCut {
			joined.WriteByte('\n')
		}
	}
	return joined.String()
}

// ------------------------------------
//
//	Render the git status panel (top of the left column). Shows the repo name,
//	tracked branch with upstream icon, and remote sync counters (↑/↓). When a
//	git operation is in progress (e.g. rebase, merge), shows a warning line
//	instead.
//
// ------------------------------------
func renderGitStatusComponentPanel(m *types.GittiModel, place types.Place) string {
	const corners = 2
	width := place.Width - borders - corners
	var status string
	if m.CurrentGitRepoStatus != "" {
		text := fmt.Sprintf(i18n.LANGUAGEMAPPING.GitCertainStateStillInProgress, m.CurrentGitRepoStatus)
		status = style.ErrorStyle.Render("!") + " " + utils.TruncateString(text, width-2)
	} else {
		sync := style.ErrorStyle.Render("\uf00d")
		if m.RemoteSyncLocalState != "" && m.RemoteSyncRemoteState != "" {
			sync = style.LocalStatusStyle.Render(m.RemoteSyncLocalState+"↑") + " " + style.RemoteStatusStyle.Render(m.RemoteSyncRemoteState+"↓")
		}
		branch := m.CheckOutBranch
		if m.BranchUpStream != "" {
			branch = m.BranchUpStream
		}
		text := fmt.Sprintf(" %s -> %s %s", m.RepoName, m.TrackedUpstreamOrBranchIcon, branch)
		status = sync + utils.TruncateString(text, width-lipgloss.Width(sync))
	}

	frame := style.Frame{Width: place.Width, Height: place.Height, IsSelected: m.CurrentSelectedComponent == constant.GitStatusComponentPanel}
	if place.Height == 1 {
		frame.Title = status // the only line of the panel
	}
	return drawPanel(m, "status", frame, status)
}

// ------------------------------------
//
//	Render a left panel with a list
//
// ------------------------------------
func renderListPanel(m *types.GittiModel, component string, place types.Place) string {
	if place.Height == 0 {
		return ""
	}
	panelList, _ := PanelList(m, component)
	width := titleWidth(place)
	view := panelList.View()
	if component == constant.ModifiedFilesComponentPanel {
		view = withGlowingFiles(m, view, place.Width-borders)
	}
	return drawPanel(m, component, style.Frame{
		Title:      panelTitle(m, component, width),
		Footer:     panelFooter(m, component, width),
		Width:      place.Width,
		Height:     place.Height,
		IsSelected: m.CurrentSelectedComponent == component,
	}, view)
}

// ------------------------------------
//
//	Draw the glow over the files that were just staged or unstaged
//
// ------------------------------------
func withGlowingFiles(m *types.GittiModel, view string, width int) string {
	if m.Motion.GlowingFiles == nil {
		return view
	}
	lines := strings.Split(view, "\n")
	files := &m.CurrentRepoModifiedFilesInfoList
	first, last := files.Paginator.GetSliceBounds(len(files.Items()))
	for i, item := range files.Items()[first:last] {
		file := item.(filesComponent.GitModifiedFilesItem)
		if start, isGlowing := motion.FileGlowStart(m, file.NewFilePathname, width); isGlowing && i < len(lines) {
			lines[i] = textview.Highlight(ansi.Truncate(lines[i]+strings.Repeat(" ", width), width, ""), start, width, style.GlowStyle)
		}
	}
	return strings.Join(lines, "\n")
}

// ------------------------------------
//
//	Return the commit panel, or the panel with the files of a commit that takes its place
//
// ------------------------------------
func commitPanel(m *types.GittiModel) string {
	if m.CurrentSelectedComponent == constant.CommitFilesComponentPanel ||
		(m.CurrentSelectedComponent == constant.DetailComponentPanel && m.DetailPanelParentComponent == constant.CommitFilesComponentPanel) {
		return constant.CommitFilesComponentPanel
	}
	return constant.CommitLogOrRefLogComponentPanel
}

// ------------------------------------
//
//	Render the log panel showing the gitti application log viewport at the
//	bottom of the right column.
//
// ------------------------------------
func renderLogComponentPanel(m *types.GittiModel) string {
	isSelected := m.CurrentSelectedComponent == constant.LogComponentPanel
	return drawPanel(m, "log", style.Frame{
		Title:      style.TitleCurrentComponentStyle.Render("[/] " + i18n.LANGUAGEMAPPING.LogTitle),
		Footer:     scrollPosition(&m.CurrentLogComponentViewport),
		Width:      m.Places.Log.Width,
		Height:     m.Places.Log.Height,
		IsSelected: isSelected,
	}, textview.View(m, &m.CurrentLogComponentViewport))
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

	if textview.IsTypingSearch(m) {
		keys = i18n.LANGUAGEMAPPING.KeyBindingForTypingSearch
	} else if m.Selection.State == types.SelectionByKeys && textview.HasSelection(m) {
		keys = i18n.LANGUAGEMAPPING.KeyBindingForSelection
	} else if m.ShowPopUp.Load() {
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
		case constant.WorktreeLockReasonInputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForWorktreeLockReasonInputPopUp
		case constant.WorktreeRemoveWorktreeConfirmationPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForWorktreeRemoveConfirmationPopUp
		case constant.ChooseSwitchBranchTypePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseSwitchBranchTypePopUp
		case constant.ChooseGitPullTypePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseGitPullTypePopUp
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
		case constant.GitOperationFailedPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitOperationFailedPopUp
		case constant.OutputPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForOutputPopUp
			if popUp, ok := m.PopUpModel.(*outputPopUp.PopUp); ok && popUp.State == outputPopUp.Running {
				keys = i18n.LANGUAGEMAPPING.KeyBindingForCancellableOutputPopUp
				if !popUp.CanCancel {
					keys = []string{"..."}
				}
			}
		case constant.ConfirmPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForConfirmPopUp
		case constant.GitStashConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitStashConfirmPromptPopUp
		case constant.GitDeleteBranchConfirmPromptPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForGitDeleteBranchConfirmPromptPopUp
		case constant.CreateBranchBasedOnRemotePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForCreateBranchBasedOnRemotePopUp
		case constant.ChooseRemoteBranchOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseRemoteBranchOptionPopUp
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
		case constant.ChoosePushTagOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChoosePushTagOptionPopUp
		case constant.ChooseFetchTagOptionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseFetchTagOptionPopUp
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
		case constant.ChooseBranchOptionForMergePopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForChooseBranchOptionForMergePopUp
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
		case constant.InteractiveRebaseRewordSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseRewordSelectionPopUp
		case constant.InteractiveRebaseRewordCommitPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseRewordCommitPopUp
		case constant.InteractiveRebaseDropSelectionPopUp:
			keys = i18n.LANGUAGEMAPPING.KeyBindingForInteractiveRebaseDropSelectionPopUp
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

	if m.IsZoomed && !m.ShowPopUp.Load() {
		keys = append([]string{i18n.LANGUAGEMAPPING.ShowAllPanelsHint}, keys...)
	}

	search := ""
	if text, _ := textview.Focused(m); text != nil && text == m.Search.Text && textview.HasSearch(m) {
		if !m.Search.IsTyping {
			keys = append(slices.Clone(i18n.LANGUAGEMAPPING.KeyBindingForSearch), keys...)
		}
		search = textview.SearchStatus(m, width) + "  "
	}
	right := ""
	if notice := motion.Notice(m, width*2/3); notice != "" {
		right = " " + notice
	} else if width >= minColumnsWithVersion {
		right = " " + style.NewStyle.Foreground(style.ColorYellowWarm).Render(gitticonst.APPVERSION)
	}
	return m.Drawing.Part("keys", types.DrawingInput{Width: width, Contents: [5]string{strings.Join(keys, "\x00"), search, right}}, func() string {
		line := search + fitKeyBindingLine(keys, width-ansi.StringWidth(right+search))
		return style.BottomKeyBindingStyle.Width(width).Height(hintRows).
			Render(line + strings.Repeat(" ", max(0, width-ansi.StringWidth(line+right))) + right)
	})
}
