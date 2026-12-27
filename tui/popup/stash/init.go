package stash

import (
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Initialize the stash message prompt popup. Creates a focused text input with
//	a localized placeholder, sized to 80% of the terminal width (minus inner
//	padding). filePathName is set when stashing a single file; stashType
//	distinguishes stash-file from stash-all operations.
//
// ------------------------------------
func InitGitStashMessagePopUpModel(m *types.GittiModel, filePathName string, stashType string) {
	stashMessageTextInput := textinput.New()
	stashMessageTextInput.Placeholder = i18n.LANGUAGEMAPPING.GitStashMessagePlaceholder
	stashMessageTextInput.Focus()
	stashMessageTextInput.SetVirtualCursor(true)
	stashMessageTextInput.SetWidth(min(constant.MaxGitStashMessagePopUpWidth, int(float64(m.Width)*0.8)) - 6)

	popUpModel := &GitStashMessagePopUpModel{
		StashMessageInput: stashMessageTextInput,
		FilePathName:      filePathName,
		StashType:         stashType,
	}

	m.PopUpModel = popUpModel
}

// ------------------------------------
//
//	Initialize the stash confirmation prompt popup with the target operation type
//	(apply, pop or drop), stash ID, and stash message. The render function uses
//	these fields to build the localized confirmation string.
//
// ------------------------------------
func InitGitStashConfirmPromptPopUpModel(m *types.GittiModel, stashOperationType string, stashId string, stashMessage string) {
	popUpModel := &GitStashConfirmPromptPopUpModel{
		StashOperationType: stashOperationType,
		StashId:            stashId,
		StashMessage:       stashMessage,
	}
	m.PopUpModel = popUpModel
}
