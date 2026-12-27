package services

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/i18n"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Create a new tag at the specified commit with a name and message. tagInput, the popup they
//	were typed in, is opened again after a failure.
//
// ------------------------------------
func CreateNewTagService(m *types.GittiModel, tagInput types.PopUp, commitHash string, tagName string, tagMessage string) {
	runGitOperationFromInput(m, tagInput, animatedAfter(m, settings.AnimationCreate, func() error {
		return m.GitOperations.GitTag.CreateNewTag(commitHash, tagName, tagMessage)
	}))
}

// ------------------------------------
//
//	Delete a tag here or on a remote
//
// ------------------------------------
func DeleteTagService(m *types.GittiModel, remoteName string, tagName string, deleteType string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation: settings.AnimationDelete,
		Title:     fmt.Sprintf(i18n.LANGUAGEMAPPING.DeleteTagOutputPopUpTitle, tagName),
		Waiting:   i18n.LANGUAGEMAPPING.DeleteTagDeleting,
		CanCancel: true,
	}, func(ctx context.Context) ([]string, bool) {
		return m.GitOperations.GitTag.GitDeleteTag(ctx, remoteName, tagName, deleteType)
	})
}

// ------------------------------------
//
//	Push one tag or all tags to a remote
//
// ------------------------------------
func GitPushTagService(m *types.GittiModel, originName string, tagName string, pushType string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation:  settings.AnimationPush,
		Title:      i18n.LANGUAGEMAPPING.PushTagOutputPopUpTitle,
		Waiting:    i18n.LANGUAGEMAPPING.PushTagPushing,
		CanCancel:  true,
		ReadOutput: m.GitOperations.GitTag.PushTagOutput,
	}, func(ctx context.Context) ([]string, bool) {
		return nil, m.GitOperations.GitTag.GitPushTag(ctx, originName, tagName, pushType) == 0
	})
}

// ------------------------------------
//
//	Fetch the tags of a remote
//
// ------------------------------------
func GitFetchTagService(m *types.GittiModel, originName string, fetchType string) tea.Cmd {
	return showGitOperation(m, &outputPopUp.PopUp{
		Animation:  settings.AnimationPull,
		Title:      i18n.LANGUAGEMAPPING.FetchTagOutputPopUpTitle,
		Waiting:    i18n.LANGUAGEMAPPING.FetchTagFetching,
		CanCancel:  true,
		ReadOutput: m.GitOperations.GitTag.FetchTagOutput,
	}, func(ctx context.Context) ([]string, bool) {
		return nil, m.GitOperations.GitTag.GitFetchTag(ctx, originName, fetchType) == 0
	})
}
