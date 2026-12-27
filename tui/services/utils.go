package services

import (
	"charm.land/bubbles/v2/list"
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/component/branch"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/component/commitlog"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/component/log"
	"github.com/gohyuhan/gitti/tui/component/reflog"
	"github.com/gohyuhan/gitti/tui/component/remote"
	"github.com/gohyuhan/gitti/tui/component/stash"
	"github.com/gohyuhan/gitti/tui/component/tag"
	"github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/utils"
)

// services was to bridge api and the needs of the terminal interface logic so that it can be compatible and feels smooth and not clunky
// While the selection moves, e.g. with a held arrow key, only the item where it rests is read.
const (
	selectionMovingInterval = 150 * time.Millisecond // between two items, longer than a key takes to repeat
	selectionRestTime       = 80 * time.Millisecond
)

// ------------------------------------
//
//		For fetching detail component panel info
//	  * it can be for stash info, commit info etc
//
// ------------------------------------
func FetchDetailComponentPanelInfoService(m *types.GittiModel, reinit bool) {
	// For non-reinit calls (refreshing current view), abort if already processing.
	// This avoids looping a cancel and execution cycle which would end up blocking
	// a slightly longer processing process.
	//
	// If not processing, we proceed to fetch to ensure we capture any updates (e.g., file changes,
	// amends), as we lack specific context on whether the underlying data has changed.
	//
	// If `reinit` is true (context switch), we bypass this check to cancel the active fetch
	// and start the new one immediately.
	if !reinit && m.IsDetailComponentPanelInfoFetchProcessing.Load() {
		// neither the shown diff nor the one being fetched is sure to include the change that caused this call
		m.ShownDiffSource = git.DiffSource{}
		m.IsShownDiffSourceOutdated = true
		return
	}

	// Cancel any existing operation first
	if m.DetailComponentPanelInfoFetchCancelFunc != nil {
		m.DetailComponentPanelInfoFetchCancelFunc()
	}

	ctx, cancel := context.WithCancel(context.Background())
	m.DetailComponentPanelInfoFetchCancelFunc = cancel

	// snapshot which panel the content is for while still on the bubbletea goroutine;
	// the UI keeps changing these fields (e.g. a click into the detail panel) while the fetch runs
	theCurrentSelectedComponent := m.CurrentSelectedComponent
	if theCurrentSelectedComponent == constant.DetailComponentPanel || theCurrentSelectedComponent == constant.DetailComponentPanelTwo {
		// if the current selected one is the detail component itself, the current selected one will be its parent (the component that led into the detail component)
		theCurrentSelectedComponent = m.DetailPanelParentComponent
	}
	currentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing := m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing
	currentCommitLogOrRefLogComponentShowing := m.CurrentCommitLogOrRefLogComponentShowing
	// the selected item too: file and log refreshes rebuild these lists while the fetch runs
	selectedItem := detailPanelSelectedItem(m, theCurrentSelectedComponent, currentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing, currentCommitLogOrRefLogComponentShowing)

	shownDiffSource := m.ShownDiffSource

	isSelectionMoving := reinit && time.Since(m.LastDetailPanelReinit) < selectionMovingInterval
	if reinit {
		m.LastDetailPanelReinit = time.Now()
	}

	go func(ctx context.Context) {
		defer cancel()

		// Wait for the previous goroutine to finish (its defer will set processing to false),
		// then atomically set it to true before starting a new one.

		// this is the only place for something in a bubbletea model gets modified directly in a goroutine.
		// As this is a flagging, we will allowed this, all other update must go thru channel event
		for !m.IsDetailComponentPanelInfoFetchProcessing.CompareAndSwap(false, true) {
			select {
			case <-ctx.Done():
				return
			default:
				// The previous goroutine is still running, wait a bit
				time.Sleep(10 * time.Millisecond)
			}
		}
		defer m.IsDetailComponentPanelInfoFetchProcessing.Store(false)
		// superseded before it got its turn: skip the work instead of fetching for a stale selection
		if ctx.Err() != nil {
			return
		}

		var diffSource git.DiffSource
		if file, ok := selectedItem.(files.GitModifiedFilesItem); ok && theCurrentSelectedComponent == constant.ModifiedFilesComponentPanel {
			diffSource = m.GitOperations.GitFiles.DiffSource(git.FileStatus(file))
			if !reinit && shownDiffSource.IsCurrent(diffSource) {
				return
			}
		}

		var contentLine string
		var contentLine2 string // fro detail panel 2nd (only used for files changes to show staged and unstaged diff in seperated panel)
		var ogDiffLine1 []string
		var ogDiffLine2 []string
		setForDetailComponentTwo := false
		// reinit and render detail component panel viewport
		if reinit {
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
				Event: constant.DETAIL_COMPONENT_PANEL_LAYOUT_STATE_REINIT_EVENT,
			}
		}
		if isSelectionMoving {
			select {
			case <-ctx.Done():
				return
			case <-time.After(selectionRestTime):
			}
		}
		switch theCurrentSelectedComponent {
		case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
			switch currentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
			case constant.SHOW_LOCAL_BRANCH:
				contentLine = generateBranchDetailPanelContent(ctx, m, selectedItem)
			case constant.SHOW_TAG:
				contentLine = generateTagDetailPanelContent(ctx, m, selectedItem)
			case constant.SHOW_REMOTE:
				contentLine = generateRemoteDetailPanelContent(m, selectedItem)
			case constant.SHOW_WORKTREE:
				contentLine = generateWorktreeDetailPanelContent(m, selectedItem)
			}
		case constant.ModifiedFilesComponentPanel:
			contentLine, contentLine2, ogDiffLine1, ogDiffLine2, setForDetailComponentTwo = generateBothModifiedFileDetailPanelContent(ctx, m, selectedItem)
			if ogDiffLine1 == nil || (setForDetailComponentTwo && ogDiffLine2 == nil) {
				// a diff that failed is tried again at the next refresh
				diffSource = git.DiffSource{}
			}
		case constant.CommitLogOrRefLogComponentPanel:
			contentLine = generateCommitLogOrRefLogDetailPanelContent(ctx, m, currentCommitLogOrRefLogComponentShowing, selectedItem)
		case constant.CommitFilesComponentPanel:
			contentLine, ogDiffLine1 = generateCommitFilesDetailPanelContent(ctx, m, selectedItem)
		case constant.StashComponentPanel:
			contentLine = generateStashDetailPanelContent(ctx, m, selectedItem)
		case constant.LogComponentPanel:
			contentLine = generateLogDetailPanelContent(ctx, m)
		default:
			contentLine = generateAboutGittiContent()
		}

		select {
		case <-ctx.Done():
			return
		default:
			if contentLine == "" {
				contentLine = generateAboutGittiContent()
			}
			DataStructure := types.DetailPanelStateAndLayoutUpdateEventDataStructure{
				ContentLine:              contentLine,
				ContentLine2:             contentLine2,
				OgLineDiff1:              ogDiffLine1,
				OgLineDiff2:              ogDiffLine2,
				SetForDetailComponentTwo: setForDetailComponentTwo,
				DiffSource:               diffSource,
			}
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
				Event: constant.DETAIL_COMPONENT_PANEL_LAYOUT_STATE_UPDATED_EVENT,
				Data:  DataStructure,
			}
			return
		}
	}(ctx)
}

// ------------------------------------
//
//	Generate the detail panel content of a branch: its latest commits, one per line
//
// ------------------------------------
func generateBranchDetailPanelContent(ctx context.Context, m *types.GittiModel, selectedItem list.Item) string {
	branchItem, ok := selectedItem.(branch.GitBranchItem)
	if !ok {
		return ""
	}
	revision := "refs/heads/" + branchItem.BranchName
	if branchItem.IsDetached {
		revision = "HEAD"
	}
	commits := m.GitOperations.GitCommitLog.LatestCommits(ctx, revision, constant.BranchDetailCommitCount)
	if len(commits) == 0 {
		return ""
	}

	hashStyle := style.NewStyle.Foreground(style.ColorYellowWarm)
	refsStyle := style.NewStyle.Foreground(style.ColorBlueSoft)
	faintStyle := style.NewStyle.Faint(true)
	var content strings.Builder
	fmt.Fprintf(&content, "[ %s ]\n\n", branchItem.BranchName)
	for _, commit := range commits {
		content.WriteString(hashStyle.Render(commit.Hash) + " ")
		if commit.Refs != "" {
			content.WriteString(refsStyle.Render("("+commit.Refs+")") + " ")
		}
		content.WriteString(utils.EscapeControlCharacters(commit.Subject) + " ")
		content.WriteString(faintStyle.Render(utils.EscapeControlCharacters(commit.Author)+", "+commit.Age) + "\n")
	}
	return content.String()
}

// ------------------------------------
//
//	for tag detail panel view
//
// ------------------------------------
func generateTagDetailPanelContent(ctx context.Context, m *types.GittiModel, selectedItem list.Item) string {
	currentSelectedTag := selectedItem
	var tagItem tag.GitTagItem
	if currentSelectedTag != nil {
		tagItem = currentSelectedTag.(tag.GitTagItem)
	} else {
		return ""
	}

	var vpLine strings.Builder

	tagDetail := m.GitOperations.GitTag.ShowGitTagDetail(ctx, tagItem.TagName)
	if len(tagDetail) < 1 {
		return ""
	}

	for _, Line := range tagDetail {
		line := style.NewStyle.Render(Line)
		vpLine.WriteString(line)

		vpLine.WriteRune('\n')
	}
	return vpLine.String()
}

// ------------------------------------
//
//	Generate remote detail panel content
//
// ------------------------------------
func generateRemoteDetailPanelContent(m *types.GittiModel, selectedItem list.Item) string {
	currentSelectedRemote := selectedItem
	var remoteItem remote.GitRemoteItem
	if currentSelectedRemote != nil {
		remoteItem = currentSelectedRemote.(remote.GitRemoteItem)
	} else {
		return ""
	}

	var vpLine strings.Builder

	vpLine.WriteString("[")
	vpLine.WriteString(style.NewStyle.Foreground(style.ColorYellowWarm).Render(remoteItem.Name))
	vpLine.WriteString("]")
	vpLine.WriteRune('\n')
	vpLine.WriteRune('\n')
	urlLabel := "URL:"
	fetchLabel := i18n.LANGUAGEMAPPING.Fetch
	pushLabel := i18n.LANGUAGEMAPPING.Push

	writeCheckBox := func(isChecked bool) {
		if isChecked {
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("["))
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render("X"))
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("]"))
		} else {
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("[ ]"))
		}
		vpLine.WriteString(" ")
	}

	// URL has no checkbox; indent 4 to align with labels after the "[X] " prefix
	vpLine.WriteString("    ")
	vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(urlLabel))
	vpLine.WriteString(" ")
	vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render(remoteItem.Url))
	vpLine.WriteRune('\n')

	writeCheckBox(remoteItem.Fetch)
	vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(fetchLabel))
	vpLine.WriteRune('\n')

	writeCheckBox(remoteItem.Push)
	vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(pushLabel))
	vpLine.WriteRune('\n')

	return vpLine.String()
}

// ------------------------------------
//
//	Generate worktree detail panel content
//
// ------------------------------------
func generateWorktreeDetailPanelContent(m *types.GittiModel, selectedItem list.Item) string {
	currentSelectedWorktree := selectedItem
	var worktreeItem worktree.GitWorktreeItem
	if currentSelectedWorktree != nil {
		worktreeItem = currentSelectedWorktree.(worktree.GitWorktreeItem)
	} else {
		return ""
	}

	var vpLine strings.Builder

	vpLine.WriteRune('[')
	vpLine.WriteString(style.NewStyle.Foreground(style.ColorYellowWarm).Render(worktreeItem.WorktreePath))
	vpLine.WriteRune(']')
	vpLine.WriteRune('\n')
	vpLine.WriteRune('\n')

	if utf8.RuneCountInString(worktreeItem.WorktreeHead) > 0 {
		vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("HEAD "))
		vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render(worktreeItem.WorktreeHead))
		vpLine.WriteRune('\n')
	}

	if utf8.RuneCountInString(worktreeItem.WorktreeBranch) > 0 {
		vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("branch "))
		vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render(worktreeItem.WorktreeBranch))
		vpLine.WriteRune('\n')
	}

	vpLine.WriteRune('\n')

	mainLabel := i18n.LANGUAGEMAPPING.WorktreeIsMain
	currentLabel := i18n.LANGUAGEMAPPING.WorktreeIsCurrent
	lockedLabel := i18n.LANGUAGEMAPPING.WorktreeIsLocked + " \uf456"
	prunableLabel := i18n.LANGUAGEMAPPING.WorktreeIsPrunable + " \uea81"
	lockedReasonLabel := i18n.LANGUAGEMAPPING.WorktreeLockedReason

	writeLabel := func(label string) {
		vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render(label))
	}

	writeCheckBox := func(isChecked bool) {
		if isChecked {
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("["))
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render("X"))
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("]"))
		} else {
			vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleVibrant).Render("[ ]"))
		}
		vpLine.WriteString(" ")
	}

	writeCheckBox(worktreeItem.IsMain)
	writeLabel(mainLabel)
	vpLine.WriteRune('\n')

	writeCheckBox(worktreeItem.IsInCurrentWorktree)
	writeLabel(currentLabel)
	vpLine.WriteRune('\n')

	writeCheckBox(worktreeItem.IsLocked)
	writeLabel(lockedLabel)
	vpLine.WriteRune('\n')

	if worktreeItem.IsLocked && utf8.RuneCountInString(worktreeItem.LockReason) > 0 {
		// indent 4 to align with labels that follow the "[X] " checkbox prefix
		vpLine.WriteString("    ")
		writeLabel(lockedReasonLabel + ":")
		vpLine.WriteString(" ")
		vpLine.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Render(worktreeItem.LockReason))
		vpLine.WriteRune('\n')
	}

	writeCheckBox(worktreeItem.IsPrunable)
	writeLabel(prunableLabel)
	vpLine.WriteRune('\n')

	return vpLine.String()
}

// ------------------------------------
//
//	for modified file detail panel view
//
// ------------------------------------
func generateBothModifiedFileDetailPanelContent(ctx context.Context, m *types.GittiModel, selectedItem list.Item) (string, string, []string, []string, bool) {
	shouldRenderDetailComponentPanelTwo := false
	var fileDiffLines1 []string
	var fileDiffLines2 []string
	currentSelectedModifiedFile := selectedItem
	var fileStatus git.FileStatus
	if currentSelectedModifiedFile != nil {
		fileStatus = git.FileStatus(currentSelectedModifiedFile.(files.GitModifiedFilesItem))
	} else {
		return "", "", fileDiffLines1, fileDiffLines2, shouldRenderDetailComponentPanelTwo
	}

	var vpLine1 strings.Builder
	vpLine1.WriteString(fmt.Sprintf("[ %s ]\n\n", fileStatus.FilePathname))

	var vpLine2 strings.Builder
	getDiffTypeForVpLine1 := git.GETCOMBINEDDIFF

	// indicating that the file is not in conflict state and have both staged and unstaged changes and they are not in "?" for both index and worktree
	if !fileStatus.HasConflict && fileStatus.IndexState != " " && fileStatus.WorkTree != " " && fileStatus.IndexState != "?" && fileStatus.WorkTree != "?" {
		shouldRenderDetailComponentPanelTwo = true
		vpLine2.WriteString(fmt.Sprintf("%s\n[ %s ]\n\n", i18n.LANGUAGEMAPPING.UnstagedTitle, fileStatus.FilePathname))
		fileDiffLines2 = m.GitOperations.GitFiles.GetFilesDiffInfo(ctx, fileStatus, git.GETUNSTAGEDDIFF)

		if fileDiffLines2 == nil {
			vpLine2.WriteString(i18n.LANGUAGEMAPPING.FileTypeUnSupportedPreview)
		} else {
			for _, line := range fileDiffLines2 {
				line = style.NewStyle.Render(line)
				vpLine2.WriteString(line)
				vpLine2.WriteRune('\n')
			}
		}

		getDiffTypeForVpLine1 = git.GETSTAGEDDIFF
		vpLine1.Reset()
		vpLine1.WriteString(fmt.Sprintf("%s\n[ %s ]\n\n", i18n.LANGUAGEMAPPING.StagedTitle, fileStatus.FilePathname))
	} else if !fileStatus.HasConflict && fileStatus.IndexState != " " && fileStatus.WorkTree == " " && fileStatus.IndexState != "?" && fileStatus.WorkTree != "?" {
		getDiffTypeForVpLine1 = git.GETSTAGEDDIFF
	} else if !fileStatus.HasConflict && fileStatus.IndexState == " " && fileStatus.WorkTree != " " && fileStatus.IndexState != "?" && fileStatus.WorkTree != "?" {
		getDiffTypeForVpLine1 = git.GETUNSTAGEDDIFF
	}

	fileDiffLines1 = m.GitOperations.GitFiles.GetFilesDiffInfo(ctx, fileStatus, getDiffTypeForVpLine1)
	if fileDiffLines1 == nil {
		vpLine1.WriteString(i18n.LANGUAGEMAPPING.FileTypeUnSupportedPreview)
	} else {
		for _, line := range fileDiffLines1 {
			line = style.NewStyle.Render(line)
			vpLine1.WriteString(line)
			vpLine1.WriteRune('\n')
		}
	}

	return vpLine1.String(), vpLine2.String(), fileDiffLines1, fileDiffLines2, shouldRenderDetailComponentPanelTwo
}

// ------------------------------------
//
//	for commit log detail panel view
//
// ------------------------------------
func generateCommitLogOrRefLogDetailPanelContent(ctx context.Context, m *types.GittiModel, commitLogOrRefLogShowing string, selectedItem list.Item) string {
	var hash string

	switch commitLogOrRefLogShowing {
	case constant.SHOW_COMMITLOG:
		currentSelectedCommitLog := selectedItem
		if currentSelectedCommitLog != nil {
			hash = currentSelectedCommitLog.(commitlog.GitCommitLogItem).Hash
		} else {
			return ""
		}
	case constant.SHOW_REFLOG:
		currentSelectedRefLog := selectedItem
		if currentSelectedRefLog != nil {
			item := currentSelectedRefLog.(reflog.GitRefLogItem)
			hash = item.Hash
		} else {
			return ""
		}
	}

	var vpLine strings.Builder
	commitLogDetail := m.GitOperations.GitCommitLog.GitCommitLogDetail(ctx, hash)
	if len(commitLogDetail) < 1 {
		return ""
	}

	for _, Line := range commitLogDetail {
		line := style.NewStyle.Render(Line)
		vpLine.WriteString(line)
		vpLine.WriteRune('\n')
	}
	return vpLine.String()
}

// ------------------------------------
//
//	for commit files detail panel view (file-by-file diff)
//
// ------------------------------------
func generateCommitFilesDetailPanelContent(ctx context.Context, m *types.GittiModel, selectedItem list.Item) (string, []string) {
	currentSelectedFile := selectedItem
	if currentSelectedFile == nil {
		return "", nil
	}
	item, ok := currentSelectedFile.(commitfiles.GitCommitFileItem)
	if !ok {
		return "", nil
	}

	diffLines := m.GitOperations.GitCommitLog.GetCommitFileDiff(ctx, item.CommitHash, item.FilePathname, item.OldPathname)
	if len(diffLines) < 1 {
		return "", nil
	}

	var vpLine strings.Builder
	for _, line := range diffLines {
		styledLine := style.NewStyle.Render(line)
		vpLine.WriteString(styledLine)
		vpLine.WriteRune('\n')
	}
	return vpLine.String(), diffLines
}

// ------------------------------------
//
//	for stash detail panel view
//
// ------------------------------------
func generateStashDetailPanelContent(ctx context.Context, m *types.GittiModel, selectedItem list.Item) string {
	currentSelectedStash := selectedItem
	var stashItem stash.GitStashItem
	if currentSelectedStash != nil {
		stashItem = currentSelectedStash.(stash.GitStashItem)
	} else {
		return ""
	}

	var vpLine strings.Builder

	stashDetail := m.GitOperations.GitStash.GitStashDetail(ctx, stashItem.Id)
	if len(stashDetail) < 1 {
		return ""
	}

	vpLine.WriteString(fmt.Sprintf(
		"[%s]\n[%s]\n\n",
		style.StashIdStyle.Render(stashItem.Id),
		style.StashMessageStyle.Render(stashItem.Message),
	))

	for _, Line := range stashDetail {
		line := style.NewStyle.Render(Line)
		vpLine.WriteString(line)
		vpLine.WriteRune('\n')
	}
	return vpLine.String()
}

// ------------------------------------
//
//	Generate log detail panel content
//
// ------------------------------------
func generateLogDetailPanelContent(ctx context.Context, m *types.GittiModel) string {
	vpLine := log.InitGittiLogViewport(m, false, ctx)
	return vpLine
}

// ------------------------------------
//
//	Return the item the detail panel shows for the given panel, read on the bubbletea goroutine
//
// ------------------------------------
func detailPanelSelectedItem(m *types.GittiModel, component string, localBranchOrTagOrRemoteOrWorktreeShowing string, commitLogOrRefLogShowing string) list.Item {
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch localBranchOrTagOrRemoteOrWorktreeShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return m.CurrentRepoBranchesInfoList.SelectedItem()
		case constant.SHOW_TAG:
			return m.CurrentRepoTagInfoList.SelectedItem()
		case constant.SHOW_REMOTE:
			return m.CurrentRepoRemoteInfoList.SelectedItem()
		case constant.SHOW_WORKTREE:
			return m.CurrentRepoWorktreeInfoList.SelectedItem()
		}
	case constant.ModifiedFilesComponentPanel:
		return m.CurrentRepoModifiedFilesInfoList.SelectedItem()
	case constant.CommitLogOrRefLogComponentPanel:
		if commitLogOrRefLogShowing == constant.SHOW_REFLOG {
			return m.CurrentRepoRefLogInfoList.SelectedItem()
		}
		return m.CurrentRepoCommitLogInfoList.SelectedItem()
	case constant.CommitFilesComponentPanel:
		return m.CurrentRepoCommitFilesList.SelectedItem()
	case constant.StashComponentPanel:
		return m.CurrentRepoStashInfoList.SelectedItem()
	}
	return nil
}

// ------------------------------------
//
//	for about gitti content
//
// ------------------------------------
func generateAboutGittiContent() string {
	var vpLine strings.Builder

	logoLineArray := style.GradientLines(constant.GittiAsciiArtLogo)
	aboutLines := i18n.LANGUAGEMAPPING.AboutGitti

	vpLine.WriteString(strings.Join(logoLineArray, "\n"))
	vpLine.WriteRune('\n')
	vpLine.WriteString(strings.Join(aboutLines, "\n"))

	return vpLine.String()
}

// ------------------------------------
//
//	Trigger async git fetch operation via daemon update channel
//
// ------------------------------------
func GitFetchService(m *types.GittiModel) {
	go func() {
		m.DaemonUpdateChannel <- git.GIT_FETCH
	}()
}
