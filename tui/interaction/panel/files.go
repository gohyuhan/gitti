package panel

import (
	"path/filepath"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	discardPopUp "github.com/gohyuhan/gitti/tui/popup/discard"
	resolvePopUp "github.com/gohyuhan/gitti/tui/popup/resolve"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

var fileActions = types.Actions{
	keymap.OpenFile:        openDetail(constant.ModifiedFilesComponentPanel, func(m *types.GittiModel) *list.Model { return &m.CurrentRepoModifiedFilesInfoList }),
	keymap.StageFile:       stageOrUnstageFile,
	keymap.DiscardFile:     discardFile,
	keymap.EditFile:        editFile,
	keymap.IgnoreFile:      ignoreFile,
	keymap.ResolveConflict: resolveConflict,
	keymap.StashFile:       stashFile,
	keymap.StashAll:        stashAllFiles,
}

func stageOrUnstageFile(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList); ok {
		services.GitStageOrUnstageService(m, file.NewFilePathname)
	}
	return nil
}

// ------------------------------------
//
//	Ask before the changes of the selected file are discarded. A file with staged and unstaged
//	changes offers a choice first. A file with a conflict is resolved, not discarded.
//
// ------------------------------------
func discardFile(m *types.GittiModel) tea.Cmd {
	file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList)
	if !ok || file.HasConflict {
		return nil
	}
	isNew := file.IndexState == "A" || file.IndexState == "C"
	isRenamed := file.IndexState == "R"
	isStaged := file.IndexState != " " && file.IndexState != "?"
	hasUnstagedChange := file.WorkTree != " "

	if isStaged && hasUnstagedChange {
		discardPopUp.InitGitDiscardTypeOptionPopUpModel(m, file.FilePathname, file.NewFilePathname, isNew, isRenamed)
		return nil
	}
	discardType := git.DISCARDWHOLE
	switch {
	case file.IndexState == "?" && file.WorkTree == "?":
		discardType = git.DISCARDUNTRACKED
	case isNew:
		discardType = git.DISCARDNEWLYADDEDORCOPIED
	case isRenamed:
		discardType = git.DISCARDANDREVERTRENAME
	}
	discardPopUp.InitGitDiscardConfirmPromptPopUpModel(m, file.FilePathname, file.NewFilePathname, discardType)
	return nil
}

func editFile(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList); ok {
		// absolute path: the editor runs in gitti's start directory (maybe a subdirectory),
		// and a name starting with "-" must not be read as an editor option
		return launchEditor(m, filepath.Join(m.RepoPath, file.NewFilePathname))
	}
	return nil
}

func ignoreFile(m *types.GittiModel) tea.Cmd {
	file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList)
	if !ok {
		return nil
	}
	if m.IgnoreInProgress {
		services.Warn(m, logging.IGNORE_FILE_OPS, i18n.LANGUAGEMAPPING.IgnoreInProgress)
		return nil
	}
	if file.IndexState != "?" || file.WorkTree != "?" {
		services.Warn(m, logging.IGNORE_FILE_OPS, i18n.LANGUAGEMAPPING.IgnoreTracked)
		return nil
	}
	gitFiles := m.GitOperations.GitFiles
	filePath := file.NewFilePathname
	m.IgnoreInProgress = true
	return func() tea.Msg {
		result, err := gitFiles.IgnoreFile(filePath)
		refreshErr := gitFiles.RefreshFilesStatus()
		return types.IgnoreFinishedMsg{GitFiles: gitFiles, FilePath: filePath, Result: result, Err: err, RefreshErr: refreshErr}
	}
}

func resolveConflict(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList); ok && file.HasConflict {
		resolvePopUp.InitGitResolveConflictOptionPopUpModel(m, file.FilePathname, file.NewFilePathname)
	}
	return nil
}

func stashFile(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList); ok && !file.HasConflict {
		stashPopUp.InitGitStashMessagePopUpModel(m, file.NewFilePathname, git.STASHFILE)
	}
	return nil
}

func stashAllFiles(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[files.GitModifiedFilesItem](&m.CurrentRepoModifiedFilesInfoList); ok {
		stashPopUp.InitGitStashMessagePopUpModel(m, file.FilePathname, git.STASHALL)
	}
	return nil
}
