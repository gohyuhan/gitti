package branch

import (
	"fmt"
	"io"
	"strings"
	"sync/atomic"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	CreateNewBranchPopUpModel holds a focused text input for the new branch name,
//	the creation type constant, an optional commit hash to branch from, and the
//	old branch name when the popup is used to rename a branch.
//
// ------------------------------------
type CreateNewBranchPopUpModel struct {
	NewBranchNameInput textinput.Model
	CreateType         string
	CommitHash         string
	OldBranchName      string
	BasedOnTagName     string
}

// ------------------------------------
//
//	ChooseNewBranchTypeOptionPopUpModel holds the option list for the new branch
//	type selection popup, offering four modes: create-only, create-and-switch,
//	create-from-remote-input, and create-from-remote-selection.
//
// ------------------------------------
type ChooseNewBranchTypeOptionPopUpModel struct {
	NewBranchTypeOptionList list.Model
}

func (popUp *ChooseNewBranchTypeOptionPopUpModel) FocusedList() *list.Model {
	return &popUp.NewBranchTypeOptionList
}

// ------------------------------------
//
//	ChooseSwitchBranchTypePopUpModel holds the option list and the target branch
//	name for the switch type selection popup, offering clean-switch and
//	switch-with-changes modes.
//
// ------------------------------------
type ChooseSwitchBranchTypePopUpModel struct {
	SwitchTypeOptionList list.Model
	BranchName           string
	IsTag                bool
}

func (popUp *ChooseSwitchBranchTypePopUpModel) FocusedList() *list.Model {
	return &popUp.SwitchTypeOptionList
}

// ------------------------------------
//
//	GitDeleteBranchConfirmPromptPopUpModel holds the target branch name for the
//	deletion confirmation prompt popup, and the commits that are lost with it. The branch
//	cannot be deleted before they are counted and the user can see the result.
//
// ------------------------------------
type GitDeleteBranchConfirmPromptPopUpModel struct {
	BranchName          string
	IsCounted           bool // the count has ended, with a result or with an error
	CommitsOnlyOnBranch int
	CountError          error
}

// ------------------------------------
//
//	GitNewBranchTypeOptionItem carries the display name, description, and the
//	new branch type constant for a single creation mode choice.
//
// ------------------------------------
type GitNewBranchTypeOptionItem struct {
	Name          string
	Info          string
	NewBranchType string
}

// ------------------------------------
//
//	CreateBranchBasedOnRemotePopUpModel holds the remote origin name and a
//	focused text input for the user to type the remote branch name to track.
//
// ------------------------------------
type CreateBranchBasedOnRemotePopUpModel struct {
	RemoteOrigin          string // remote origin name
	RemoteBranchNameInput textinput.Model
}

func (i GitNewBranchTypeOptionItem) FilterValue() string {
	return i.Name
}

func (i GitNewBranchTypeOptionItem) OptionName() string        { return i.Name }
func (i GitNewBranchTypeOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	GitSwitchBranchTypeOptionItem carries the display name, description, and the
//	switch branch type constant for a single switch mode choice.
//
// ------------------------------------
type GitSwitchBranchTypeOptionItem struct {
	Name             string
	Info             string
	SwitchBranchType string
}

func (i GitSwitchBranchTypeOptionItem) FilterValue() string {
	return i.Name
}

func (i GitSwitchBranchTypeOptionItem) OptionName() string        { return i.Name }
func (i GitSwitchBranchTypeOptionItem) OptionDescription() string { return i.Info }

// ------------------------------------
//
//	ChooseRemoteBranchOptionPopUpModel holds the list of remote branches for the
//	user to select one to track as a new local branch.
//
// ------------------------------------
type ChooseRemoteBranchOptionPopUpModel struct {
	RemoteBranchOptionList list.Model
	FilteringInput         textinput.Model
}

func (popUp *ChooseRemoteBranchOptionPopUpModel) FocusedList() *list.Model {
	return &popUp.RemoteBranchOptionList
}

// ------------------------------------
//
//	RemoteBranchItemDelegate renders each remote branch as a single row in the
//	remote branch selection list.
//	RemoteBranchItem wraps a single remote branch name and its checked-out state.
//
// ------------------------------------
type (
	RemoteBranchItemDelegate struct{}
	RemoteBranchItem         struct {
		BranchName   string
		IsCheckedOut bool
	}
)

func (i RemoteBranchItem) FilterValue() string {
	return i.BranchName
}

func (d RemoteBranchItemDelegate) Height() int                             { return 1 }
func (d RemoteBranchItemDelegate) Spacing() int                            { return 0 }
func (d RemoteBranchItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d RemoteBranchItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(RemoteBranchItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("  %s", i.BranchName)

	componentWidth := m.Width() - constant.ListItemOrTitleWidthPad

	var fn func(...string) string
	if index == m.Index() {
		fn = func(s ...string) string {
			return style.SelectedItemStyle.Render("❯ " + strings.Join(s, " "))
		}
	} else {
		fn = func(s ...string) string {
			return style.ItemStyle.Render("  " + strings.Join(s, " "))
		}
	}
	str = utils.TruncateString(str, componentWidth)

	fmt.Fprint(w, fn(str))
}

// ------------------------------------
//
//	ChooseBranchOptionForMergePopUpModel holds two lists for the git merge branch
//	selection popup: one for available (unselected) branches and one for already-
//	selected branches, plus atomic flags tracking which panel is focused.
//
// ------------------------------------
type ChooseBranchOptionForMergePopUpModel struct {
	BranchOptionList              list.Model
	BranchOptionSectionSelected   atomic.Bool
	SelectedBranchList            list.Model
	SelectedBranchSectionSelected atomic.Bool
}

func (popUp *ChooseBranchOptionForMergePopUpModel) FocusedList() *list.Model {
	if popUp.SelectedBranchSectionSelected.Load() {
		return &popUp.SelectedBranchList
	}
	return &popUp.BranchOptionList
}

// ------------------------------------
//
//	GitMergeBranchOptionItemDelegate renders each branch name as a single row in
//	the merge branch selection lists (available and selected panels).
//	GitMergeBranchOptionItem wraps a single branch name for use in those lists.
//
// ------------------------------------
type (
	GitMergeBranchOptionItemDelegate struct{}
	GitMergeBranchOptionItem         struct {
		BranchName string
	}
)

func (i GitMergeBranchOptionItem) FilterValue() string {
	return i.BranchName
}

func (d GitMergeBranchOptionItemDelegate) Height() int                             { return 1 }
func (d GitMergeBranchOptionItemDelegate) Spacing() int                            { return 0 }
func (d GitMergeBranchOptionItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d GitMergeBranchOptionItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(GitMergeBranchOptionItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("  %s", i.BranchName)

	componentWidth := m.Width() - constant.ListItemOrTitleWidthPad

	var fn func(...string) string
	if index == m.Index() {
		fn = func(s ...string) string {
			return style.SelectedItemStyle.Render("❯ " + strings.Join(s, " "))
		}
	} else {
		fn = func(s ...string) string {
			return style.ItemStyle.Render("  " + strings.Join(s, " "))
		}
	}
	str = utils.TruncateString(str, componentWidth)

	fmt.Fprint(w, fn(str))
}

// Inputs returns the inputs in the order of the tab key
func (popUp *CreateNewBranchPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.NewBranchNameInput}
}

// Inputs returns the inputs in the order of the tab key
func (popUp *CreateBranchBasedOnRemotePopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.RemoteBranchNameInput}
}

// Inputs returns the inputs in the order of the tab key
func (popUp *ChooseRemoteBranchOptionPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.FilteringInput}
}

// FocusPart moves the focus to one of the two lists
func (popUp *ChooseBranchOptionForMergePopUpModel) FocusPart(part types.PopUpPartView) {
	popUp.BranchOptionSectionSelected.Store(part == &popUp.BranchOptionList)
	popUp.SelectedBranchSectionSelected.Store(part == &popUp.SelectedBranchList)
}

func (popUp *ChooseBranchOptionForMergePopUpModel) PicksSeveral() {}
