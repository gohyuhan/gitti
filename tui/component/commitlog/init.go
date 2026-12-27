package commitlog

import (
	"slices"

	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Rebuild the commit log list widget from the latest git log data, preserve the previously
//	selected commit by hash, and return true if the selected commit changed (signals that the
//	detail panel needs to be reinitialized).
//
// ------------------------------------
func InitGitCommitLogList(m *types.GittiModel) bool {
	latestGitCommitLog := m.GitOperations.GitCommitLog.GitCommitLogOutput()
	latestGitCommitLogItemArray := make([]list.Item, 0, len(latestGitCommitLog))

	// get the previous selected commit log and see if it was within the new list if yes get the latest position of the previous selected file
	previousSelectedCommitLog := m.CurrentRepoCommitLogInfoList.SelectedItem()
	var prevHash string
	if previousSelectedCommitLog != nil {
		prevHash = previousSelectedCommitLog.(GitCommitLogItem).Hash
	}
	selectedCommitLogPosition := -1

	// the lines of the graph would join commits that are not in a filtered list
	isFiltered := m.PanelFilterQuery[constant.SHOW_COMMITLOG] != ""
	for index, commitLog := range latestGitCommitLog {
		//  we use hash here to determine if it was the same commit log as the hash is unique
		if previousSelectedCommitLog != nil && commitLog.Hash == prevHash {
			selectedCommitLogPosition = index
		}
		graph := commitLog.LaneCharInfo
		if commit := slices.IndexFunc(graph, git.Cell.IsCommit); isFiltered && commit >= 0 {
			graph = graph[commit : commit+1]
		}
		latestGitCommitLogItemArray = append(latestGitCommitLogItemArray, GitCommitLogItem{
			Hash:    commitLog.Hash,
			Parents: commitLog.Parents,
			Message: commitLog.Message,
			Author:  commitLog.Author,
			Graph:   graph,
			ColorID: commitLog.ColorID,
		})
	}

	latestGitCommitLogItemArray, selectedCommitLogPosition = utils.FilterListItems(latestGitCommitLogItemArray, m.PanelFilterQuery[constant.SHOW_COMMITLOG], previousSelectedCommitLog, selectedCommitLogPosition)

	previousCommitLogCount := len(m.CurrentRepoCommitLogInfoList.Items())

	m.CurrentRepoCommitLogInfoList = utils.NewPanelList(&m.CurrentRepoCommitLogInfoList, latestGitCommitLogItemArray, GitCommitLogItemDelegate{})

	if len(latestGitCommitLogItemArray) < 1 {
		return len(latestGitCommitLogItemArray) != previousCommitLogCount
	}

	if selectedCommitLogPosition >= 0 {
		m.CurrentRepoCommitLogInfoList.Select(selectedCommitLogPosition)
		m.ListNavigationIndexPosition.CommitLogComponent = selectedCommitLogPosition
	} else {
		if m.ListNavigationIndexPosition.CommitLogComponent > len(m.CurrentRepoCommitLogInfoList.Items())-1 {
			m.CurrentRepoCommitLogInfoList.Select(len(m.CurrentRepoCommitLogInfoList.Items()) - 1)
			m.ListNavigationIndexPosition.CommitLogComponent = len(m.CurrentRepoCommitLogInfoList.Items()) - 1
		} else {
			m.CurrentRepoCommitLogInfoList.Select(m.ListNavigationIndexPosition.CommitLogComponent)
		}
	}

	if previousSelectedCommitLog != nil {
		curr := m.CurrentRepoCommitLogInfoList.SelectedItem()
		if curr != nil && curr.(GitCommitLogItem).Hash == prevHash {
			return false
		}
	}
	return true
}
