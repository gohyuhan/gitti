package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/component/files"
	"github.com/gohyuhan/gitti/tui/component/stash"
	"github.com/gohyuhan/gitti/tui/constant"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle Space key interaction.
//	Responsibility: Contextual "toggle" or "apply" action.
//	- Modified / Detail Panels: Stages or unstages the selected file or specific hunk/line.
//	- Stash Panel: Triggers applying a stash (without dropping it).
//	- Cherry Pick Popup: Selects/toggles the currently highlighted commit to be added to the cherry-pick queue.
//	- Merge Popup: Toggles the currently highlighted branch between the available and selected branch lists.
//	- Interactive Rebase Fixup/Squash Popup: Toggles the highlighted commit's inclusion in the fixup/squash target set.
//	- Interactive Rebase Drop Popup: Toggles the highlighted commit's inclusion in the drop target set.
//
// ------------------------------------
func handleNonTypingSpaceKeyBindingInteraction(m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	switch m.CurrentSelectedComponent {
	case constant.ModifiedFilesComponentPanel:
		currentSelectedModifiedFile := m.CurrentRepoModifiedFilesInfoList.SelectedItem()
		var filePathName string
		if currentSelectedModifiedFile != nil {
			filePathName = currentSelectedModifiedFile.(files.GitModifiedFilesItem).NewFilePathname
			services.GitStageOrUnstageService(m, filePathName)
		}

	case constant.StashComponentPanel:
		selectedStashId := m.CurrentRepoStashInfoList.SelectedItem()
		if selectedStashId != nil {
			stashPopUp.InitGitStashConfirmPromptPopUpModel(m, git.APPLYSTASH, selectedStashId.(stash.GitStashItem).Id, selectedStashId.(stash.GitStashItem).Message)
		}
	case constant.CommitLogOrRefLogComponentPanel:
		if m.CurrentCommitLogOrRefLogComponentShowing == constant.SHOW_COMMITLOG {
			if len(m.CurrentRepoCommitLogInfoList.Items()) > 0 {
				m.CurrentSelectedComponent = constant.DetailComponentPanel
				m.DetailPanelParentComponent = constant.CommitLogOrRefLogComponentPanel
			}
		}
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		if m.IsLineEditingState.Load() {
			currentSelectedModifiedFile := m.CurrentRepoModifiedFilesInfoList.SelectedItem()
			var filePathName string
			if currentSelectedModifiedFile != nil {
				filePathName = currentSelectedModifiedFile.(files.GitModifiedFilesItem).NewFilePathname
				services.GitStageLineOrUnstageLineService(m, filePathName)
			}
		}
	}
	return m, nil
}
