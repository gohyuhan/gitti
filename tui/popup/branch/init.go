package branch

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Initialize the create-new-branch popup model with a focused text input sized
//	to fit the terminal width, and the given createType and commitHash stored for
//	use during branch creation.
//
// ------------------------------------
func InitCreateNewBranchPopUpModel(m *types.GittiModel, createType string, commitHash string) {
	NewBranchNameInput := textinput.New()
	NewBranchNameInput.Placeholder = i18n.LANGUAGEMAPPING.CreateNewBranchPrompt
	NewBranchNameInput.Focus()
	NewBranchNameInput.SetVirtualCursor(true)

	NewBranchNameInput.SetWidth(utils.PopUpWidth(m) - 6)
	m.PopUp = &CreateNewBranchPopUpModel{
		NewBranchNameInput: NewBranchNameInput,
		CreateType:         createType,
		CommitHash:         commitHash,
	}
}

// ------------------------------------
//
//	Initialize the rename-branch popup: the create-new-branch popup with the
//	input pre-filled with the old branch name.
//
// ------------------------------------
func InitRenameBranchPopUpModel(m *types.GittiModel, oldBranchName string) {
	InitCreateNewBranchPopUpModel(m, git.RENAMEBRANCH, "")
	popUp := m.PopUp.(*CreateNewBranchPopUpModel)
	popUp.OldBranchName = oldBranchName
	popUp.NewBranchNameInput.SetValue(oldBranchName)
}

// ------------------------------------
//
//	Initialize the create-new-branch-based-on-tag popup model with the tag name stored
//
// ------------------------------------
func InitCreateNewBranchBasedOnTagPopUpModel(m *types.GittiModel, tagName string) {
	InitCreateNewBranchPopUpModel(m, git.NEWBRANCHBASEDONTAG, "")
	popUp := m.PopUp.(*CreateNewBranchPopUpModel)
	popUp.BasedOnTagName = tagName
}

// ------------------------------------
//
//	Initialize the new-branch type selection popup, populating a list with four
//	creation options (create, create-and-switch, remote-input, remote-selection)
//	and attaching an item-count help key.
//
// ------------------------------------
func InitChooseNewBranchTypePopUpModel(m *types.GittiModel) {
	newBranchTypeOption := []GitNewBranchTypeOptionItem{
		{
			Name:          i18n.LANGUAGEMAPPING.CreateNewBranchTitle,
			Info:          i18n.LANGUAGEMAPPING.CreateNewBranchDescription,
			NewBranchType: git.NEWBRANCH,
		},
		{
			Name:          i18n.LANGUAGEMAPPING.CreateNewBranchAndSwitchTitle,
			Info:          i18n.LANGUAGEMAPPING.CreateNewBranchAndSwitchDescription,
			NewBranchType: git.NEWBRANCHANDSWITCH,
		},
		{
			Name:          i18n.LANGUAGEMAPPING.CreateNewBranchBasedOnRemoteUserInputTitle,
			Info:          i18n.LANGUAGEMAPPING.CreateNewBranchBasedOnRemoteUserInputDescription,
			NewBranchType: git.NEWBRANCHBASEDONREMOTEUSERINPUT,
		},
		{
			Name:          i18n.LANGUAGEMAPPING.CreateNewBranchBasedOnRemoteUserSelectionTitle,
			Info:          i18n.LANGUAGEMAPPING.CreateNewBranchBasedOnRemoteUserSelectionDescription,
			NewBranchType: git.NEWBRANCHBASEDONREMOTEUSERSELECT,
		},
	}

	items := make([]list.Item, 0, len(newBranchTypeOption))
	for _, newBranchOption := range newBranchTypeOption {
		items = append(items, GitNewBranchTypeOptionItem(newBranchOption))
	}
	width := utils.PopUpWidth(m) - 4
	nBTOL := list.New(items, option.Delegate{}, width, 0)
	nBTOL.SetShowPagination(false)
	nBTOL.SetShowStatusBar(false)
	nBTOL.SetFilteringEnabled(false)
	nBTOL.SetShowTitle(false)

	// Custom Help Model for Count Display
	nBTOL.SetShowHelp(true)
	nBTOL.KeyMap = list.KeyMap{} // Clear default keybindings to hide them
	nBTOL.Styles.HelpStyle = style.NewStyle.MarginTop(0).MarginBottom(0).PaddingTop(0).PaddingBottom(0)
	nBTOL.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, &nBTOL)

	m.PopUp = &ChooseNewBranchTypeOptionPopUpModel{
		NewBranchTypeOptionList: nBTOL,
	}
}

// ------------------------------------
//
//	Initialize the switch-branch type selection popup, populating a list with
//	two options (switch clean, switch-with-changes) and attaching an item-count
//	help key. The target branch name is stored in the model.
//
// ------------------------------------
func InitChooseSwitchBranchTypePopUpModel(m *types.GittiModel, branchName string, isTag bool) {
	labels := i18n.LANGUAGEMAPPING
	withoutChangesTitle, withoutChangesInfo := labels.SwitchBranchTitle, labels.SwitchBranchDescription
	withChangesTitle, withChangesInfo := labels.SwitchBranchWithChangesTitle, labels.SwitchBranchWithChangesDescription
	if isTag {
		withoutChangesTitle, withoutChangesInfo = labels.CheckoutTagTitle, labels.CheckoutTagDescription
		withChangesTitle, withChangesInfo = labels.CheckoutTagWithChangesTitle, labels.CheckoutTagWithChangesDescription
	}
	switchBranchTypeOption := []GitSwitchBranchTypeOptionItem{
		{
			Name:             withoutChangesTitle,
			Info:             withoutChangesInfo,
			SwitchBranchType: git.SWITCHBRANCH,
		},
		{
			Name:             withChangesTitle,
			Info:             withChangesInfo,
			SwitchBranchType: git.SWITCHBRANCHWITHCHANGES,
		},
	}

	items := make([]list.Item, 0, len(switchBranchTypeOption))
	for _, switchBranchOption := range switchBranchTypeOption {
		items = append(items, GitSwitchBranchTypeOptionItem(switchBranchOption))
	}

	width := utils.PopUpWidth(m) - 4
	sBTOL := list.New(items, option.Delegate{}, width, 0)
	sBTOL.SetShowPagination(false)
	sBTOL.SetShowStatusBar(false)
	sBTOL.SetFilteringEnabled(false)
	sBTOL.SetShowTitle(false)

	// Custom Help Model for Count Display
	sBTOL.SetShowHelp(true)
	sBTOL.KeyMap = list.KeyMap{} // Clear default keybindings to hide them
	sBTOL.Styles.HelpStyle = style.NewStyle.MarginTop(0).MarginBottom(0).PaddingTop(0).PaddingBottom(0)
	sBTOL.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, &sBTOL)

	m.PopUp = &ChooseSwitchBranchTypePopUpModel{
		SwitchTypeOptionList: sBTOL,
		BranchName:           branchName,
		IsTag:                isTag,
	}
}

// ------------------------------------
//
//	Initialize the branch-deletion confirmation popup model, storing the target
//	branch name so the render function can display the localized confirmation.
//
// ------------------------------------
func InitGitDeleteBranchConfirmPromptPopUpModel(m *types.GittiModel, branchName string) {
	popUpModel := &GitDeleteBranchConfirmPromptPopUpModel{
		BranchName: branchName,
	}
	m.PopUp = popUpModel
	services.CountCommitsOnlyOnBranchService(m, popUpModel, branchName)
}

// ------------------------------------
//
//	Initialize the create-branch-from-remote input popup model with a focused
//	text input and the given remote origin stored for display in the render
//	function.
//
// ------------------------------------
func InitCreateBranchBasedOnRemotePopUpModel(m *types.GittiModel, remoteOrigin string) {
	remoteBranchNameInput := textinput.New()
	remoteBranchNameInput.Placeholder = i18n.LANGUAGEMAPPING.EnterRemoteBranchPrompt
	remoteBranchNameInput.Focus()
	remoteBranchNameInput.SetVirtualCursor(true)

	remoteBranchNameInput.SetWidth(utils.PopUpWidth(m) - 6)

	popUpModel := &CreateBranchBasedOnRemotePopUpModel{
		RemoteOrigin:          remoteOrigin,
		RemoteBranchNameInput: remoteBranchNameInput,
	}

	m.PopUp = popUpModel
}

// ------------------------------------
//
//	Initialize the remote-branch selection popup model, populating a list with
//	all known remote branches so the user can pick one to track locally, plus a
//	focused filter text input. Help, status bar, and pagination are hidden.
//
// ------------------------------------
func InitChooseRemoteBranchOptionPopUpModel(m *types.GittiModel) {
	remoteBranches := m.GitOperations.GitBranch.RemoteBranches()
	items := make([]list.Item, 0, len(remoteBranches))
	for _, remoteBranch := range remoteBranches {
		items = append(items, RemoteBranchItem{BranchName: remoteBranch.BranchName, IsCheckedOut: remoteBranch.IsCheckedOut})
	}

	width := utils.PopUpWidth(m) - 4
	cRBOL := list.New(items, RemoteBranchItemDelegate{}, width, constant.PopUpChooseRemoteBranchOptionHeight)
	cRBOL.SetShowPagination(false)
	cRBOL.SetShowStatusBar(false)
	cRBOL.SetFilteringEnabled(true)
	cRBOL.SetShowTitle(false)

	filterInput := textinput.New()
	filterInput.SetValue("")
	filterInput.Placeholder = i18n.LANGUAGEMAPPING.RemoteBranchFilterPlaceholder
	filterInput.Focus()
	filterInput.SetVirtualCursor(true)

	cRBOL.SetShowHelp(false) // the item counter is rendered beside the filter input instead

	m.PopUp = &ChooseRemoteBranchOptionPopUpModel{
		RemoteBranchOptionList: cRBOL,
		FilteringInput:         filterInput,
	}
}

// ------------------------------------
//
//	Initialize the split-list popup model for selecting branches to merge into
//	the current branch. Builds two lists: one for all non-checked-out branches
//	(available), one empty (selected). The available-branch panel starts focused.
//	Filtering and pagination are hidden; an item-count help key is attached to
//	both lists.
//
// ------------------------------------
func InitChooseBranchOptionForMergePopUpModel(m *types.GittiModel) {
	branches := m.GitOperations.GitBranch.AllBranches()
	items := make([]list.Item, 0, len(branches))
	for _, branch := range branches {
		if branch.IsCheckedOut {
			continue
		}
		items = append(items, GitMergeBranchOptionItem{BranchName: branch.BranchName})
	}
	width := utils.PopUpWidth(m) - 4

	// for selecting branch for git merge
	cBOFMBOL := list.New(items, GitMergeBranchOptionItemDelegate{}, width, constant.PopUpChooseBranchOptionForMergeBranchOptionHeight)
	cBOFMBOL.SetShowPagination(false)
	cBOFMBOL.SetShowStatusBar(false)
	cBOFMBOL.SetFilteringEnabled(false)
	cBOFMBOL.SetShowTitle(false)

	// Custom Help Model for Count Display
	cBOFMBOL.SetShowHelp(true)
	cBOFMBOL.KeyMap = list.KeyMap{} // Clear default keybindings to hide them
	cBOFMBOL.Styles.HelpStyle = style.NewStyle.MarginTop(0).MarginBottom(0).PaddingTop(0).PaddingBottom(0)
	cBOFMBOL.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, &cBOFMBOL)

	// for ALREADY selected branch for git merge
	cBOFMSBOL := list.New([]list.Item{}, GitMergeBranchOptionItemDelegate{}, width, constant.PopUpChooseBranchOptionForMergeSelectedBranchOptionHeight)
	cBOFMSBOL.SetShowPagination(false)
	cBOFMSBOL.SetShowStatusBar(false)
	cBOFMSBOL.SetFilteringEnabled(false)
	cBOFMSBOL.SetShowTitle(false)

	// Custom Help Model for Count Display
	cBOFMSBOL.SetShowHelp(true)
	cBOFMSBOL.KeyMap = list.KeyMap{} // Clear default keybindings to hide them
	cBOFMSBOL.Styles.HelpStyle = style.NewStyle.MarginTop(0).MarginBottom(0).PaddingTop(0).PaddingBottom(0)
	cBOFMSBOL.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, &cBOFMSBOL)

	popUpModel := &ChooseBranchOptionForMergePopUpModel{
		BranchOptionList:   cBOFMBOL,
		SelectedBranchList: cBOFMSBOL,
	}
	popUpModel.BranchOptionSectionSelected.Store(true)
	popUpModel.SelectedBranchSectionSelected.Store(false)
	m.PopUp = popUpModel
}
