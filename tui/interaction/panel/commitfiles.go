package panel

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/constant"
	commitfilesPopUp "github.com/gohyuhan/gitti/tui/popup/commitfiles"
	discardPopUp "github.com/gohyuhan/gitti/tui/popup/discard"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

var commitFileKeys = types.Keys{
	"enter": openDetail(constant.CommitFilesComponentPanel, func(m *types.GittiModel) *list.Model { return &m.CurrentRepoCommitFilesList }),
	"c":     checkoutCommitFile,
	"d":     discardCommitFile,
	"esc":   leaveCommitFiles,
}

func checkoutCommitFile(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[commitfiles.GitCommitFileItem](&m.CurrentRepoCommitFilesList); ok {
		commitfilesPopUp.InitGitCheckoutCommitFileConfirmPromptPopUpModel(m, file.FilePathname, file.FilePathname, file.CommitHash)
	}
	return nil
}

func discardCommitFile(m *types.GittiModel) tea.Cmd {
	if file, ok := selected[commitfiles.GitCommitFileItem](&m.CurrentRepoCommitFilesList); ok {
		discardPopUp.InitGitDiscardCommitFileConfirmPromptPopUpModel(m, file.FilePathname, file.FilePathname, file.OldPathname, file.CommitHash)
	}
	return nil
}

func leaveCommitFiles(m *types.GittiModel) tea.Cmd {
	delete(m.PanelFilterQuery, constant.CommitFilesComponentPanel)
	m.CurrentSelectedComponent = constant.CommitLogOrRefLogComponentPanel
	m.CurrentRepoCommitFilesList = list.New(nil, commitfiles.GitCommitFileItemDelegate{}, 0, 0)
	m.ListNavigationIndexPosition.CommitFilesComponent = 0
	commitfiles.ClearCachedCommitFiles(m)
	services.FetchDetailComponentPanelInfoService(m, true)
	return nil
}
