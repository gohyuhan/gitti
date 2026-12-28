package interactiverebase

import (
	"context"
	"fmt"
	"unicode/utf8"

	confirmPopUp "github.com/gohyuhan/gitti/tui/popup/confirm"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *InteractiveRebaseOptionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *InteractiveRebaseOptionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedInteractiveRebaseOption := popUp.InteractiveRebaseOptionList.SelectedItem()
	if selectedInteractiveRebaseOption != nil {
		parsedSelected := selectedInteractiveRebaseOption.(InteractiveRebaseOptionItem)
		switch parsedSelected.InteractiveRebaseType {
		case git.FIXUPSQUASH:
			InitInteractiveRebaseFixupSquashSelectionPopUpModel(m)
		case git.REWORD:
			InitInteractiveRebaseRewordSelectionPopUpModel(m)
		case git.DROP:
			InitInteractiveRebaseDropSelectionPopUpModel(m)
		}
	}
	return nil
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.PickCommit: popUp.pick, keymap.ShowCommitDetails: popUp.showDetails, keymap.ShowCommitList: popUp.showList}
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	if popUp.SelectionError == nil && len(popUp.SortedSelectedCommits) > 0 {
		InitInteractiveRebaseFixupSquashCommitPopUp(m, popUp.OriginalRetrievedCommitList, popUp.SortedSelectedCommits)
	}
	return nil
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) pick(m *types.GittiModel) tea.Cmd {
	if popUp.IsCommitListSelected {
		selectedItem := popUp.CommitList.SelectedItem()
		if selectedItem != nil {
			// check if the selected item is pick for selection or not
			// if not, include it for selection, else unselect it
			parsedSelectedItem := selectedItem.(InteractiveRebaseFixupSquashSelectionItem)
			_, exist := popUp.SelectedCommitHashMap[parsedSelectedItem.Hash]
			if exist {
				delete(popUp.SelectedCommitHashMap, parsedSelectedItem.Hash)
			} else {
				popUp.SelectedCommitHashMap[parsedSelectedItem.Hash] = git.CommitInfo(parsedSelectedItem)
			}
			InteractiveRebaseFixupSquashSelectionValidationAndSort(m)
			UpdateInteractiveRebaseFixupSquashViewport(m)
		}
	}
	return nil
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) showDetails(m *types.GittiModel) tea.Cmd {
	popUp.IsCommitListSelected = false
	popUp.IsCommitFixupSquashViewportSelected = true
	return nil
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) showList(m *types.GittiModel) tea.Cmd {
	popUp.IsCommitListSelected = true
	popUp.IsCommitFixupSquashViewportSelected = false
	return nil
}

func (popUp *InteractiveRebaseRewordSelectionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm}
}

func (popUp *InteractiveRebaseRewordSelectionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedItem := popUp.CommitList.SelectedItem()
	// return early is none
	if selectedItem == nil {
		return nil
	}
	parsedSelectedItem := selectedItem.(InteractiveRebaseRewordSelectionItem)
	selectedCommit := git.CommitInfo(parsedSelectedItem)
	InteractiveRebaseRewordSelectionValidation(m, selectedCommit)

	if popUp.SelectionError == nil {
		InitInteractiveRebaseRewordCommitPopUp(m, popUp.OriginalRetrievedCommitList, selectedCommit)
	}
	return nil
}

func (popUp *InteractiveRebaseDropSelectionPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.PickCommit: popUp.pick}
}

func (popUp *InteractiveRebaseDropSelectionPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	ogRetrievedCommitsList := popUp.OriginalRetrievedCommitList
	sortedSelectedCommits := popUp.SortedSelectedCommits
	if len(ogRetrievedCommitsList) > 1 && len(sortedSelectedCommits) > 0 && popUp.SelectionError == nil {
		commits := make([]string, 0, len(sortedSelectedCommits))
		for _, commit := range sortedSelectedCommits {
			commits = append(commits, commit.Hash[:min(7, len(commit.Hash))]+" "+commit.Message)
		}
		question := fmt.Sprintf(i18n.LANGUAGEMAPPING.InteractiveRebaseDropConfirmation, len(commits))
		confirmPopUp.Open(m, question, commits, func(m *types.GittiModel) tea.Cmd {
			return startInteractiveRebaseDrop(m, ogRetrievedCommitsList, sortedSelectedCommits)
		})
	}
	return nil
}

func (popUp *InteractiveRebaseDropSelectionPopUpModel) pick(m *types.GittiModel) tea.Cmd {
	selectedItem := popUp.CommitList.SelectedItem()
	if selectedItem != nil {
		// check if the selected item is pick for selection or not
		// if not, include it for selection, else unselect it
		parsedSelectedItem := selectedItem.(InteractiveRebaseDropSelectionItem)
		_, exist := popUp.SelectedCommitHashMap[parsedSelectedItem.Hash]
		if exist {
			delete(popUp.SelectedCommitHashMap, parsedSelectedItem.Hash)
		} else {
			popUp.SelectedCommitHashMap[parsedSelectedItem.Hash] = git.CommitInfo(parsedSelectedItem)
		}
		InteractiveRebaseDropSelectionValidationAndSort(m)
	}
	return nil
}

func (popUp *InteractiveRebaseFixupSquashCommitPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Submit: popUp.confirm}
}

func (popUp *InteractiveRebaseFixupSquashCommitPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	ogRetrievedCommitsList := popUp.OriginalRetrievedCommitList
	sortedSelectedCommits := popUp.SortedSelectedCommits
	fixupSquashCommitMessage := popUp.MessageTextInput.Value()
	fixupSquashCommitDescription := popUp.DescriptionTextAreaInput.Value()

	if utf8.RuneCountInString(fixupSquashCommitMessage) > 0 && len(ogRetrievedCommitsList) > 1 && len(sortedSelectedCommits) > 1 {
		if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
			executor, cleanupCallbackFunc, fixupSquashErr := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseFixupSquashWithSigning(context.TODO(), ogRetrievedCommitsList, sortedSelectedCommits, fixupSquashCommitMessage, fixupSquashCommitDescription)
			if fixupSquashErr != nil {
				outputPopUp.OpenFailed(m, i18n.LANGUAGEMAPPING.InteractiveRebaseFixupSquashOutputPopUpTitle, []string{fixupSquashErr.Error()})
				return nil
			}
			return utils.SuspendGittiUIForGitOperationRequireSigningWithExecAndCleanUp(m, executor, cleanupCallbackFunc, logging.INTERACTIVE_REBASE_FIXUP_SQUASH)
		}
		return services.InteractiveRebaseFixupSquashService(m, ogRetrievedCommitsList, sortedSelectedCommits, fixupSquashCommitMessage, fixupSquashCommitDescription)
	}
	return nil
}

func (popUp *InteractiveRebaseRewordCommitPopUpModel) Actions() types.Actions {
	return types.Actions{keymap.Submit: popUp.confirm}
}

func (popUp *InteractiveRebaseRewordCommitPopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	ogRetrievedCommitsList := popUp.OriginalRetrievedCommitList
	selectedCommit := popUp.SelectedCommit
	rewordCommitMessage := popUp.MessageTextInput.Value()
	rewordCommitDescription := popUp.DescriptionTextAreaInput.Value()

	if utf8.RuneCountInString(rewordCommitMessage) > 0 && len(ogRetrievedCommitsList) > 0 {
		if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
			executor, cleanupCallbackFunc, rewordErr := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseRewordWithSigning(context.TODO(), ogRetrievedCommitsList, selectedCommit, rewordCommitMessage, rewordCommitDescription)
			if rewordErr != nil {
				outputPopUp.OpenFailed(m, i18n.LANGUAGEMAPPING.InteractiveRebaseRewordOutputPopUpTitle, []string{rewordErr.Error()})
				return nil
			}
			return utils.SuspendGittiUIForGitOperationRequireSigningWithExecAndCleanUp(m, executor, cleanupCallbackFunc, logging.INTERACTIVE_REBASE_REWORD)
		}
		return services.InteractiveRebaseRewordService(m, ogRetrievedCommitsList, selectedCommit, rewordCommitMessage, rewordCommitDescription)
	}
	return nil
}

// ------------------------------------
//
//	Open the output popup and drop the selected commits with an interactive rebase
//
// ------------------------------------
func startInteractiveRebaseDrop(m *types.GittiModel, ogRetrievedCommitsList []git.CommitInfo, sortedSelectedCommits []git.CommitInfo) tea.Cmd {
	if m.GitCommitRequireSigning && !settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		executor, cleanupCallbackFunc, dropErr := m.GitOperations.GitInteractiveRebase.GitInteractiveRebaseDropWithSigning(context.TODO(), ogRetrievedCommitsList, sortedSelectedCommits)
		if dropErr != nil {
			outputPopUp.OpenFailed(m, i18n.LANGUAGEMAPPING.InteractiveRebaseDropOutputPopUpTitle, []string{dropErr.Error()})
			return nil
		}
		return utils.SuspendGittiUIForGitOperationRequireSigningWithExecAndCleanUp(m, executor, cleanupCallbackFunc, logging.INTERACTIVE_REBASE_DROP)
	}
	return services.InteractiveRebaseDropService(m, ogRetrievedCommitsList, sortedSelectedCommits)
}
