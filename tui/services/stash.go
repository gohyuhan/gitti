package services

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Open the stash output popup and run the stash operation. filePathName is the file for a
//	stash of one file, stashId the entry for apply, pop and drop.
//
// ------------------------------------
func StartGitStashOperation(m *types.GittiModel, stashOperationType string, filePathName string, stashId string, stashMessage string) (*types.GittiModel, tea.Cmd) {
	stash, text := m.GitOperations.GitStash, i18n.LANGUAGEMAPPING
	var popUp outputPopUp.PopUp
	var operation func() ([]string, int)
	switch stashOperationType {
	case git.STASHALL:
		popUp.Title, popUp.Waiting = text.GitStashAllTitle, text.GitStashAllProcessing
		operation = func() ([]string, int) { return stash.GitStashAll(stashMessage) }
	case git.STASHFILE:
		popUp.Title, popUp.Waiting = text.GitStashFileTitle, text.GitStashFileProcessing
		operation = func() ([]string, int) {
			return stash.GitStashFile(filePathName, m.GitOperations.GitFiles.RenamedFrom(filePathName), stashMessage)
		}
	case git.APPLYSTASH:
		popUp.Title, popUp.Waiting = text.GitStashApplyTitle, text.GitStashApplyProcessing
		operation = func() ([]string, int) { return stash.GitStashApply(stashId) }
	case git.POPSTASH:
		popUp.Title, popUp.Waiting = text.GitStashPopTitle, text.GitStashPopProcessing
		operation = func() ([]string, int) { return stash.GitStashPop(stashId) }
	case git.DROPSTASH:
		popUp.Title, popUp.Waiting = text.GitStashDropTitle, text.GitStashDropProcessing
		operation = func() ([]string, int) { return stash.GitStashDrop(stashId) }
	default:
		return m, nil
	}
	return m, showGitOperation(m, &popUp, func(context.Context) ([]string, bool) {
		output, exitCode := operation()
		return output, exitCode == 0
	})
}
