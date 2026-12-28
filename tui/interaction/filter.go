package interaction

import (
	tea "charm.land/bubbletea/v2"
	branchComponent "github.com/gohyuhan/gitti/tui/component/branch"
	commitfilesComponent "github.com/gohyuhan/gitti/tui/component/commitfiles"
	commitlogComponent "github.com/gohyuhan/gitti/tui/component/commitlog"
	filesComponent "github.com/gohyuhan/gitti/tui/component/files"
	reflogComponent "github.com/gohyuhan/gitti/tui/component/reflog"
	remoteComponent "github.com/gohyuhan/gitti/tui/component/remote"
	stashComponent "github.com/gohyuhan/gitti/tui/component/stash"
	tagComponent "github.com/gohyuhan/gitti/tui/component/tag"
	worktreeComponent "github.com/gohyuhan/gitti/tui/component/worktree"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Deliver a message to the panel filter input, and rebuild the list if the query changed
//
// ------------------------------------
func updatePanelFilterInput(msg tea.Msg, m *types.GittiModel, filterKey string) (*types.GittiModel, tea.Cmd) {
	var cmd tea.Cmd
	m.PanelFilterInput, cmd = m.PanelFilterInput.Update(msg)
	if query := m.PanelFilterInput.Value(); query != m.PanelFilterQuery[filterKey] {
		m.PanelFilterQuery[filterKey] = query
		reinitFilteredList(m, filterKey)
	}
	return m, cmd
}

// ------------------------------------
//
//	Rebuild the list identified by filterKey so the current filter query is
//	applied, then refresh the detail panel to follow the new selection. Mirrors
//	the per-event reinit calls in tui.go's GitUpdateMsg handling.
//
// ------------------------------------
func reinitFilteredList(m *types.GittiModel, filterKey string) {
	switch filterKey {
	case constant.SHOW_LOCAL_BRANCH:
		branchComponent.InitBranchList(m)
		services.FetchDetailComponentPanelInfoService(m, false)
	case constant.SHOW_TAG:
		needReinit := tagComponent.InitTagList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	case constant.SHOW_REMOTE:
		needReinit := remoteComponent.InitRemoteList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	case constant.SHOW_WORKTREE:
		needReinit := worktreeComponent.InitWorktreeList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	case constant.ModifiedFilesComponentPanel:
		needReinit := filesComponent.InitModifiedFilesList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	case constant.SHOW_COMMITLOG:
		needReinit := commitlogComponent.InitGitCommitLogList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	case constant.CommitFilesComponentPanel:
		commitfilesComponent.InitCommitFilesList(m)
		services.FetchDetailComponentPanelInfoService(m, true)
	case constant.SHOW_REFLOG:
		needReinit := reflogComponent.InitGitRefLogList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	case constant.StashComponentPanel:
		needReinit := stashComponent.InitStashList(m)
		services.FetchDetailComponentPanelInfoService(m, needReinit)
	}
}
