package services

import (
	"context"
	"errors"
	"slices"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Cherry-pick selected commits in the user-specified sequence order (cherry picked from commit logs)
//
// ------------------------------------
func GitCherryPickService(m *types.GittiModel, cherryPickedCommitLogs map[string]git.CherryPickedCommitLog) {
	runAnimatedGitOperation(m, settings.AnimationCommit, func() error {
		var sortedCherryPickedCommitLogs []git.CherryPickedCommitLog
		// turn the hashmap into array first
		for _, commitLogItem := range cherryPickedCommitLogs {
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

		// keep the selection when the cherry-pick could not start (another git operation was running)
		err := m.GitOperations.GitCommitLog.GitCherryPick(cherryPickedCommitHashes)
		if !errors.Is(err, git.ErrGitBusy) {
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
				Event: constant.REINIT_CHERRY_PICKED_COMMIT_INFO_EVENT,
			}
		}
		return err
	})
}

// ------------------------------------
//
//	Cherry-pick selected reflog hash (cherry picked from reflogs)
//
// ------------------------------------
func GitCherryPickReflogHashService(m *types.GittiModel, cherryPickedRefLogHash string) {
	runAnimatedGitOperation(m, settings.AnimationCommit, func() error {
		return m.GitOperations.GitCommitLog.GitCherryPick([]string{cherryPickedRefLogHash})
	})
}

// ------------------------------------
//
//	Revert a specific commit by its hash
//
// ------------------------------------
func GitRevertCommitService(m *types.GittiModel, commitHash string, parentOrder int) {
	runAnimatedGitOperation(m, settings.AnimationReset, func() error {
		return m.GitOperations.GitCommitLog.GitRevertCommit(commitHash, parentOrder)
	})
}

// ------------------------------------
//
//	Show an empty commit files panel for the commit and read its files in the background
//
// ------------------------------------
func ShowCommitFilesService(m *types.GittiModel, commitHash string) {
	m.CommitFilesCommitHash = commitHash
	m.CommitFilesCache = nil
	m.ListNavigationIndexPosition.CommitFilesComponent = 0
	commitfiles.InitCommitFilesList(m)

	commitLog := m.GitOperations.GitCommitLog
	go func() {
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.COMMIT_FILES_READ_EVENT,
			Data: types.CommitFilesReadEventDataStructure{
				CommitHash: commitHash,
				Files:      commitfiles.ReadCommitFiles(context.Background(), commitLog, commitHash),
			},
		}
	}()
}

// ------------------------------------
//
//	Fill the commit files panel, unless it was closed or shows another commit by now
//
// ------------------------------------
func UpdateCommitFiles(m *types.GittiModel, read types.CommitFilesReadEventDataStructure) {
	if m.CommitFilesCommitHash != read.CommitHash {
		return
	}
	m.CommitFilesCache = read.Files
	commitfiles.InitCommitFilesList(m)
	if m.CurrentSelectedComponent == constant.CommitFilesComponentPanel || m.DetailPanelParentComponent == constant.CommitFilesComponentPanel {
		FetchDetailComponentPanelInfoService(m, true)
	}
}

// ------------------------------------
//
//	Return the parent info for a specific commit hash
//
// ------------------------------------
func GetCommitHashParentInfoService(m *types.GittiModel, commitHash string) []git.CommitHashParentInfo {
	return m.GitOperations.GitCommitLog.GetCommitHashParentInfo(commitHash)
}

// ------------------------------------
//
//	Checkout a single file from a commit into the working directory
//
// ------------------------------------
func CheckoutCommitFileService(m *types.GittiModel, commitHash, filePath string) {
	runGitOperation(m, func() error {
		return m.GitOperations.GitCommitLog.CheckoutFileFromCommit(context.Background(), commitHash, filePath)
	})
}

// ------------------------------------
//
//	Discard / revert changes for a file from a commit into the working directory
//
// ------------------------------------
func DiscardCommitFileService(m *types.GittiModel, commitHash, filePath, oldPath string) {
	runAnimatedGitOperation(m, settings.AnimationDelete, func() error {
		return m.GitOperations.GitCommitLog.DiscardFileFromCommit(context.Background(), commitHash, filePath, oldPath)
	})
}
