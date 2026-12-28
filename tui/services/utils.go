package services

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/list"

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
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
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

		var contents [2]types.DetailContent
		isSplit := false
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
				contents[0] = branchDetail(ctx, m, selectedItem)
			case constant.SHOW_TAG:
				contents[0] = tagDetail(ctx, m, selectedItem)
			case constant.SHOW_REMOTE:
				contents[0] = remoteDetail(selectedItem)
			case constant.SHOW_WORKTREE:
				contents[0] = worktreeDetail(selectedItem)
			}
		case constant.ModifiedFilesComponentPanel:
			contents, isSplit = fileDetails(ctx, m, selectedItem)
			if contents[0].Diff == nil || (isSplit && contents[1].Diff == nil) {
				// a diff that failed is tried again at the next refresh
				diffSource = git.DiffSource{}
			}
		case constant.CommitLogOrRefLogComponentPanel:
			contents[0] = commitDetail(ctx, m, selectedItem)
		case constant.CommitFilesComponentPanel:
			contents[0] = commitFileDetail(ctx, m, selectedItem)
		case constant.StashComponentPanel:
			contents[0] = stashDetail(ctx, m, selectedItem)
		case constant.LogComponentPanel:
			contents[0] = types.DetailContent{Title: i18n.LANGUAGEMAPPING.LogTitle, Text: log.InitGittiLogViewport(m, false, ctx)}
		}

		if ctx.Err() != nil {
			return
		}
		if contents[0].Title == "" {
			contents[0].Text = generateAboutGittiContent()
		}
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.DETAIL_COMPONENT_PANEL_LAYOUT_STATE_UPDATED_EVENT,
			Data:  types.DetailPanelStateAndLayoutUpdateEventDataStructure{Contents: contents, IsSplit: isSplit, DiffSource: diffSource},
		}
	}(ctx)
}

// ------------------------------------
//
//	Generate the detail panel content of a branch: its latest commits, one per line
//
// ------------------------------------
func branchDetail(ctx context.Context, m *types.GittiModel, selectedItem list.Item) types.DetailContent {
	branchItem, ok := selectedItem.(branch.GitBranchItem)
	if !ok {
		return types.DetailContent{}
	}
	revision := "refs/heads/" + branchItem.BranchName
	if branchItem.IsDetached {
		revision = "HEAD"
	}
	commits := m.GitOperations.GitCommitLog.LatestCommits(ctx, revision, constant.BranchDetailCommitCount)
	if len(commits) == 0 {
		return types.DetailContent{}
	}

	hashStyle := style.NewStyle.Foreground(style.ColorYellowWarm)
	refsStyle := style.NewStyle.Foreground(style.ColorBlueSoft)
	faintStyle := style.NewStyle.Faint(true)
	var content strings.Builder
	for _, commit := range commits {
		content.WriteString(hashStyle.Render(commit.Hash) + " ")
		if commit.Refs != "" {
			content.WriteString(refsStyle.Render("("+commit.Refs+")") + " ")
		}
		content.WriteString(utils.EscapeControlCharacters(commit.Subject) + " ")
		content.WriteString(faintStyle.Render(utils.EscapeControlCharacters(commit.Author)+", "+commit.Age) + "\n")
	}
	return types.DetailContent{Title: branchItem.BranchName, Text: content.String()}
}

// ------------------------------------
//
//	Return what the detail panel shows for a tag
//
// ------------------------------------
func tagDetail(ctx context.Context, m *types.GittiModel, selectedItem list.Item) types.DetailContent {
	item, ok := selectedItem.(tag.GitTagItem)
	if !ok {
		return types.DetailContent{}
	}
	return gitOutputDetail(item.TagName, m.GitOperations.GitTag.ShowGitTagDetail(ctx, item.TagName))
}

// ------------------------------------
//
//	Return a detail panel with the output of a git command, or none when there is no output
//
// ------------------------------------
func gitOutputDetail(title string, output []string) types.DetailContent {
	if len(output) == 0 {
		return types.DetailContent{}
	}
	return types.DetailContent{Title: title, Text: strings.Join(textview.HighlightChangedWords(output), "\n")}
}

// ------------------------------------
//
//	Return what the detail panel shows for a remote
//
// ------------------------------------
func remoteDetail(selectedItem list.Item) types.DetailContent {
	remoteItem, ok := selectedItem.(remote.GitRemoteItem)
	if !ok {
		return types.DetailContent{}
	}
	var vpLine strings.Builder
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

	return types.DetailContent{Title: remoteItem.Name, Text: vpLine.String()}
}

// ------------------------------------
//
//	Return what the detail panel shows for a worktree
//
// ------------------------------------
func worktreeDetail(selectedItem list.Item) types.DetailContent {
	worktreeItem, ok := selectedItem.(worktree.GitWorktreeItem)
	if !ok {
		return types.DetailContent{}
	}
	var vpLine strings.Builder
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

	return types.DetailContent{Title: worktreeItem.WorktreePath, Text: vpLine.String()}
}

// ------------------------------------
//
//	Return the diff of a changed file. A file with staged and unstaged changes has both, in separate
//	panels.
//
// ------------------------------------
func fileDetails(ctx context.Context, m *types.GittiModel, selectedItem list.Item) (details [2]types.DetailContent, isSplit bool) {
	item, ok := selectedItem.(files.GitModifiedFilesItem)
	if !ok {
		return details, false
	}
	file := git.FileStatus(item)
	diff := func(diffType string, stageType string) types.DetailContent {
		detail := types.DetailContent{Title: file.FilePathname, StageType: stageType}
		detail.Diff = m.GitOperations.GitFiles.GetFilesDiffInfo(ctx, file, diffType)
		switch {
		case detail.Diff == nil:
			detail.Text = i18n.LANGUAGEMAPPING.FileTypeUnSupportedPreview
		case stageType == constant.STAGE:
			detail.Label = i18n.LANGUAGEMAPPING.StagedTitle
		case stageType == constant.UNSTAGE:
			detail.Label = i18n.LANGUAGEMAPPING.UnstagedTitle
		}
		if detail.Diff != nil {
			detail.Text = strings.Join(textview.HighlightChangedWords(detail.Diff), "\n")
		}
		return detail
	}

	isUntracked := file.IndexState == "?" || file.WorkTree == "?"
	switch {
	case file.HasConflict:
		details[0] = diff(git.GETCOMBINEDDIFF, "")
	case isUntracked:
		details[0] = diff(git.GETCOMBINEDDIFF, constant.UNSTAGE)
	case file.IndexState != " " && file.WorkTree != " ":
		details[0], details[1] = diff(git.GETSTAGEDDIFF, constant.STAGE), diff(git.GETUNSTAGEDDIFF, constant.UNSTAGE)
		isSplit = true
	case file.IndexState != " ":
		details[0] = diff(git.GETSTAGEDDIFF, constant.STAGE)
	default:
		details[0] = diff(git.GETUNSTAGEDDIFF, constant.UNSTAGE)
	}
	return details, isSplit
}

// ------------------------------------
//
//	Return what the detail panel shows for a commit of the commit log or the reflog
//
// ------------------------------------
func commitDetail(ctx context.Context, m *types.GittiModel, selectedItem list.Item) types.DetailContent {
	var hash string
	switch item := selectedItem.(type) {
	case commitlog.GitCommitLogItem:
		hash = item.Hash
	case reflog.GitRefLogItem:
		hash = item.Hash
	default:
		return types.DetailContent{}
	}
	return gitOutputDetail(hash[:min(7, len(hash))], m.GitOperations.GitCommitLog.GitCommitLogDetail(ctx, hash))
}

// ------------------------------------
//
//	Return the changes of one file of a commit
//
// ------------------------------------
func commitFileDetail(ctx context.Context, m *types.GittiModel, selectedItem list.Item) types.DetailContent {
	item, ok := selectedItem.(commitfiles.GitCommitFileItem)
	if !ok {
		return types.DetailContent{}
	}
	diff := m.GitOperations.GitCommitLog.GetCommitFileDiff(ctx, item.CommitHash, item.FilePathname, item.OldPathname)
	detail := gitOutputDetail(item.FilePathname, diff)
	detail.Diff = diff
	return detail
}

// ------------------------------------
//
//	Return what the detail panel shows for a stash
//
// ------------------------------------
func stashDetail(ctx context.Context, m *types.GittiModel, selectedItem list.Item) types.DetailContent {
	item, ok := selectedItem.(stash.GitStashItem)
	if !ok {
		return types.DetailContent{}
	}
	detail := gitOutputDetail(item.Message, m.GitOperations.GitStash.GitStashDetail(ctx, item.Id))
	if detail.Title != "" {
		detail.Label = item.Id
	}
	return detail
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
	vpLine.WriteString(keymap.Current.Fill(strings.Join(aboutLines, "\n"), i18n.LANGUAGEMAPPING.KeyNotSet))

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
