package typing

import (
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	interactiverebasePopUp "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	rebasePopUp "github.com/gohyuhan/gitti/tui/popup/rebase"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	stashPopUp "github.com/gohyuhan/gitti/tui/popup/stash"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	worktreePopUp "github.com/gohyuhan/gitti/tui/popup/worktree"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the input of the open popup that the user types into: a single line input or a text
//	area. Both are nil if the popup has none.
//
// ------------------------------------
func activeInput(m *types.GittiModel) (*textinput.Model, *textarea.Model) {
	switch popUp := m.PopUpModel.(type) {
	case *commitPopUp.GitCommitPopUpModel:
		return titleOrDescription(popUp.CurrentActiveInputIndex, &popUp.MessageTextInput, &popUp.DescriptionTextAreaInput)
	case *commitPopUp.GitAmendCommitPopUpModel:
		return titleOrDescription(popUp.CurrentActiveInputIndex, &popUp.MessageTextInput, &popUp.DescriptionTextAreaInput)
	case *interactiverebasePopUp.InteractiveRebaseFixupSquashCommitPopUpModel:
		return titleOrDescription(popUp.CurrentActiveInputIndex, &popUp.MessageTextInput, &popUp.DescriptionTextAreaInput)
	case *interactiverebasePopUp.InteractiveRebaseRewordCommitPopUpModel:
		return titleOrDescription(popUp.CurrentActiveInputIndex, &popUp.MessageTextInput, &popUp.DescriptionTextAreaInput)
	case *tagPopUp.CreateTagPopUpModel:
		return titleOrDescription(popUp.CurrentActiveInputIndex, &popUp.TagNameInput, &popUp.TagMessageTextAreaInput)
	case *remotePopUp.AddRemotePromptPopUpModel:
		return firstOrSecond(popUp.CurrentActiveInputIndex, &popUp.RemoteNameTextInput, &popUp.RemoteUrlTextInput), nil
	case *remotePopUp.EditRemotePromptPopUpModel:
		return firstOrSecond(popUp.CurrentActiveInputIndex, &popUp.NewRemoteNameTextInput, &popUp.NewRemoteUrlTextInput), nil
	case *worktreePopUp.WorktreeAddNewWorktreePopUpModel:
		return firstOrSecond(popUp.CurrentActiveInputIndex, &popUp.WorktreeNameTextInput, &popUp.WorktreeBranchNameTextInput), nil
	case *worktreePopUp.WorktreeLockReasonInputPopUpModel:
		return &popUp.WorktreeLockReasonTextInput, nil
	case *branchPopUp.CreateNewBranchPopUpModel:
		return &popUp.NewBranchNameInput, nil
	case *branchPopUp.CreateBranchBasedOnRemotePopUpModel:
		return &popUp.RemoteBranchNameInput, nil
	case *branchPopUp.ChooseRemoteBranchOptionPopUpModel:
		return &popUp.FilteringInput, nil
	case *stashPopUp.GitStashMessagePopUpModel:
		return &popUp.StashMessageInput, nil
	case *rebasePopUp.GitRebaseBranchInputPopUpModel:
		return &popUp.BranchNameInput, nil
	case *blamePopUp.BlamePopUpModel:
		if !popUp.ShowingBlameInfo {
			return &popUp.FilterInput, nil
		}
	}
	return nil, nil
}

// the active input index of a popup starts at 1
func titleOrDescription(activeIndex int, title *textinput.Model, description *textarea.Model) (*textinput.Model, *textarea.Model) {
	switch activeIndex {
	case 1:
		return title, nil
	case 2:
		return nil, description
	}
	return nil, nil
}

func firstOrSecond(activeIndex int, first *textinput.Model, second *textinput.Model) *textinput.Model {
	switch activeIndex {
	case 1:
		return first
	case 2:
		return second
	}
	return nil
}

// ------------------------------------
//
//	Deliver a message to the active input, and apply the new text if the input filters a list
//
// ------------------------------------
func updateActiveInput(m *types.GittiModel, msg tea.Msg) (*types.GittiModel, tea.Cmd) {
	var cmd tea.Cmd
	input, textArea := activeInput(m)
	switch {
	case input != nil:
		*input, cmd = input.Update(msg)
	case textArea != nil:
		*textArea, cmd = textArea.Update(msg)
	default:
		return m, nil
	}

	switch popUp := m.PopUpModel.(type) {
	case *blamePopUp.BlamePopUpModel:
		popUp.FilterValue = popUp.FilterInput.Value()
		popUp.CurrentGitTrackedFilesPathList.SetFilterText(popUp.FilterValue)
	case *branchPopUp.ChooseRemoteBranchOptionPopUpModel:
		popUp.RemoteBranchOptionList.SetFilterText(popUp.FilteringInput.Value())
	}
	return m, cmd
}

// ------------------------------------
//
//	Insert pasted text at the cursor of the active input. A line break at the end is dropped for a
//	single line input, where it would become a space.
//
// ------------------------------------
func Paste(m *types.GittiModel, content string) (*types.GittiModel, tea.Cmd) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if input, _ := activeInput(m); input != nil {
		content = strings.TrimRight(content, "\r\n")
	}
	return updateActiveInput(m, tea.PasteMsg{Content: content})
}
