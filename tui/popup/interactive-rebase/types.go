package interactiverebase

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	InteractiveRebaseOptionPopUpModel holds the option list for the interactive
//	rebase type selection popup, where the user chooses between fixup/squash,
//	reword, and drop.
//
// ------------------------------------
type InteractiveRebaseOptionPopUpModel struct {
	InteractiveRebaseOptionList list.Model
}

func (popUp *InteractiveRebaseOptionPopUpModel) FocusedList() *list.Model {
	return &popUp.InteractiveRebaseOptionList
}

// ------------------------------------
//
//	InteractiveRebaseOptionItem carries the display name, info string, and the
//	interactive rebase type constant for a single operation choice.
//
// ------------------------------------
type InteractiveRebaseOptionItem struct {
	Name                  string
	Info                  string
	InteractiveRebaseType string
}

// ------------------------------------
//
//	Returns filter text for interactive rebase option list item
//
// ------------------------------------
func (i InteractiveRebaseOptionItem) FilterValue() string {
	return i.Name
}

// ------------------------------------
//
//	Returns list delegate row height for interactive rebase option items
//
// ------------------------------------

// ------------------------------------
//
//	Returns list delegate row spacing for interactive rebase option items
//
// ------------------------------------

// ------------------------------------
//
//	No-op update hook for interactive rebase option list delegate
//
// ------------------------------------

// ------------------------------------
//
//	Renders one interactive rebase option row with truncation and selected styling
//
// ------------------------------------
func (i InteractiveRebaseOptionItem) OptionName() string        { return i.Name }
func (i InteractiveRebaseOptionItem) OptionDescription() string { return i.Info }

// *************************************************************************************
//                        INTERACTIVE REBASE - FIXUP / SQUASH
// *************************************************************************************

// ------------------------------------
//
//	InteractiveRebaseFixupSquashSelectionPopUpModel holds the commit-selection
//	list, the preview viewport, retrieved commit infos, the selected-commit map,
//	pane focus flags, the sorted selection array, and any current validation
//	error for the fixup/squash commit selection popup.
//
// ------------------------------------
type InteractiveRebaseFixupSquashSelectionPopUpModel struct {
	CommitList                          list.Model
	CommitFixupSquashViewport           viewport.Model
	OriginalRetrievedCommitList         []git.CommitInfo
	SelectedCommitHashMap               map[string]git.CommitInfo // key is commit hash
	IsCommitListSelected                bool                      // to track if user was in the list section or not, default is here
	IsCommitFixupSquashViewportSelected bool                      // to track if user was in the viewport section or not
	SortedSelectedCommits               []git.CommitInfo
	SelectionError                      error
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) FocusedList() *list.Model {
	if popUp.IsCommitListSelected {
		return &popUp.CommitList
	}
	return nil
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) FocusedViewport() *viewport.Model {
	if popUp.IsCommitFixupSquashViewportSelected {
		return &popUp.CommitFixupSquashViewport
	}
	return nil
}

// ------------------------------------
//
//	InteractiveRebaseFixupSquashSelectionDelegate renders each commit row
//	(checkbox, short hash, author, message) in the fixup/squash selection list,
//	marking already-selected commits with a checked box.
//	InteractiveRebaseFixupSquashSelectionItem carries the hash, message, author,
//	description, parent hashes, and commit order for a single candidate commit.
//
// ------------------------------------
type (
	InteractiveRebaseFixupSquashSelectionDelegate struct {
		SelectedCommitHashMap *map[string]git.CommitInfo // key is commit hash
	}
	InteractiveRebaseFixupSquashSelectionItem struct {
		Hash        string
		Message     string
		Author      string
		Description string
		Parent      []string
		CommitOrder int
	}
)

// ------------------------------------
//
//	Returns filter text for fixup/squash commit selection list item
//
// ------------------------------------
func (i InteractiveRebaseFixupSquashSelectionItem) FilterValue() string {
	return i.Hash
}

// ------------------------------------
//
//	Returns list delegate row height for fixup/squash commit selection items
//
// ------------------------------------
func (d InteractiveRebaseFixupSquashSelectionDelegate) Height() int { return 2 }

// ------------------------------------
//
//	Returns list delegate row spacing for fixup/squash commit selection items
//
// ------------------------------------
func (d InteractiveRebaseFixupSquashSelectionDelegate) Spacing() int { return 0 }

// ------------------------------------
//
//	No-op update hook for fixup/squash commit selection list delegate
//
// ------------------------------------
func (d InteractiveRebaseFixupSquashSelectionDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd {
	return nil
}

// ------------------------------------
//
//	Renders one fixup/squash commit selection row with selected checkbox state and selected styling
//
// ------------------------------------
func (d InteractiveRebaseFixupSquashSelectionDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(InteractiveRebaseFixupSquashSelectionItem)
	if !ok {
		return
	}

	var firstStr string
	var secondStr string
	var str string

	var selected bool
	if d.SelectedCommitHashMap != nil {
		_, selected = (*d.SelectedCommitHashMap)[i.Hash]
	}
	componentWidth := m.Width() - constant.ListItemOrTitleWidthPad

	if selected {
		firstStr = fmt.Sprintf("[X]  %s  |  %s", i.Hash[:7], i.Author)
	} else {
		firstStr = fmt.Sprintf("[ ]  %s  |  %s", i.Hash[:7], i.Author)
	}

	firstStr = utils.TruncateString(firstStr, componentWidth)
	secondStr = utils.TruncateString(fmt.Sprintf("         %s", i.Message), componentWidth)

	// except for the first string, all other string should be faded
	secondStr = style.ItemStyle.Faint(true).Render(secondStr)

	str = fmt.Sprintf("%s\n%s", firstStr, secondStr)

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

	fmt.Fprint(w, fn(str))
}

// ------------------------------------
//
//	InteractiveRebaseFixupSquashCommitPopUpModel holds the message text input,
//	description textarea, input navigation state, the sorted selected commits,
//	and the original retrieved commit list for the fixup/squash commit message
//	editing popup shown before executing the rebase.
//
// ------------------------------------
type InteractiveRebaseFixupSquashCommitPopUpModel struct {
	MessageTextInput            textinput.Model // input index 1
	DescriptionTextAreaInput    textarea.Model  // input index 2
	SortedSelectedCommits       []git.CommitInfo
	OriginalRetrievedCommitList []git.CommitInfo
}

// *************************************************************************************
//
//	INTERACTIVE REBASE - REWORD
//
// *************************************************************************************

// ------------------------------------
//
//	InteractiveRebaseRewordSelectionPopUpModel holds the commit list, retrieved
//	commit infos, and any current validation error for the reword commit
//	selection popup.
//
// ------------------------------------
type InteractiveRebaseRewordSelectionPopUpModel struct {
	CommitList                  list.Model
	OriginalRetrievedCommitList []git.CommitInfo
	SelectionError              error
}

func (popUp *InteractiveRebaseRewordSelectionPopUpModel) FocusedList() *list.Model {
	return &popUp.CommitList
}

// ------------------------------------
//
//	InteractiveRebaseRewordSelectionDelegate renders each commit row (short hash,
//	author, message) in the reword selection list, fading merge commits since they
//	cannot be reworded.
//	InteractiveRebaseRewordSelectionItem carries the hash, message, author,
//	description, parent list, and commit order for a single commit row.
//
// ------------------------------------
type (
	InteractiveRebaseRewordSelectionDelegate struct{}
	InteractiveRebaseRewordSelectionItem     struct {
		Hash        string
		Message     string
		Author      string
		Description string
		Parent      []string
		CommitOrder int
	}
)

// ------------------------------------
//
//	Returns filter text for reword commit selection list item
//
// ------------------------------------
func (i InteractiveRebaseRewordSelectionItem) FilterValue() string {
	return i.Hash
}

// ------------------------------------
//
//	Returns list delegate row height for reword commit selection items
//
// ------------------------------------
func (d InteractiveRebaseRewordSelectionDelegate) Height() int { return 2 }

// ------------------------------------
//
//	Returns list delegate row spacing for reword commit selection items
//
// ------------------------------------
func (d InteractiveRebaseRewordSelectionDelegate) Spacing() int { return 0 }

// ------------------------------------
//
//	No-op update hook for reword commit selection list delegate
//
// ------------------------------------
func (d InteractiveRebaseRewordSelectionDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd {
	return nil
}

// ------------------------------------
//
//	Renders one reword commit selection row; fades merge commits (parent > 1)
//	since they are ineligible for reword
//
// ------------------------------------
func (d InteractiveRebaseRewordSelectionDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(InteractiveRebaseRewordSelectionItem)
	if !ok {
		return
	}

	var firstStr string
	var secondStr string
	var str string

	componentWidth := m.Width() - constant.ListItemOrTitleWidthPad

	firstStr = fmt.Sprintf("  %s  |  %s", i.Hash[:7], i.Author)
	firstStr = utils.TruncateString(firstStr, componentWidth)
	secondStr = utils.TruncateString(fmt.Sprintf("         %s", i.Message), componentWidth)

	// if it was a merge commit (parent is more than 1), fade the selection
	if len(i.Parent) > 1 {
		firstStr = style.ItemStyle.Faint(true).Render(firstStr)
	}
	secondStr = style.ItemStyle.Faint(true).Render(secondStr)

	str = fmt.Sprintf("%s\n%s", firstStr, secondStr)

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

	fmt.Fprint(w, fn(str))
}

// ------------------------------------
//
//	InteractiveRebaseRewordCommitPopUpModel holds the message text input, the
//	description textarea, input count and active index tracking, the selected
//	commit, and the full retrieved commit list for the reword commit editing popup.
//
// ------------------------------------
type InteractiveRebaseRewordCommitPopUpModel struct {
	MessageTextInput            textinput.Model // input index 1
	DescriptionTextAreaInput    textarea.Model  // input index 2
	SelectedCommit              git.CommitInfo
	OriginalRetrievedCommitList []git.CommitInfo
}

// *************************************************************************************
//                           INTERACTIVE REBASE - DROP
// *************************************************************************************

// ------------------------------------
//
//	InteractiveRebaseDropSelectionPopUpModel holds the commit list, retrieved
//	commit infos, the selected-commit map, the sorted selection array, and any
//	current validation error for the drop commit selection popup.
//
// ------------------------------------
type InteractiveRebaseDropSelectionPopUpModel struct {
	CommitList                  list.Model
	OriginalRetrievedCommitList []git.CommitInfo
	SelectedCommitHashMap       map[string]git.CommitInfo // key is commit hash
	SortedSelectedCommits       []git.CommitInfo
	SelectionError              error
}

func (popUp *InteractiveRebaseDropSelectionPopUpModel) FocusedList() *list.Model {
	return &popUp.CommitList
}

// ------------------------------------
//
//	InteractiveRebaseDropSelectionDelegate renders each commit row (checkbox,
//	short hash, author, message) in the drop selection list, marking already-
//	selected commits with a checked box.
//	InteractiveRebaseDropSelectionItem carries the hash, message, author,
//	description, parent list, and commit order for a single commit row.
//
// ------------------------------------
type (
	InteractiveRebaseDropSelectionDelegate struct {
		SelectedCommitHashMap *map[string]git.CommitInfo // key is commit hash
	}
	InteractiveRebaseDropSelectionItem struct {
		Hash        string
		Message     string
		Author      string
		Description string
		Parent      []string
		CommitOrder int
	}
)

// ------------------------------------
//
//	Returns filter text for drop commit selection list item
//
// ------------------------------------
func (i InteractiveRebaseDropSelectionItem) FilterValue() string {
	return i.Hash
}

// ------------------------------------
//
//	Returns list delegate row height for drop commit selection items
//
// ------------------------------------
func (d InteractiveRebaseDropSelectionDelegate) Height() int { return 2 }

// ------------------------------------
//
//	Returns list delegate row spacing for drop commit selection items
//
// ------------------------------------
func (d InteractiveRebaseDropSelectionDelegate) Spacing() int { return 0 }

// ------------------------------------
//
//	No-op update hook for drop commit selection list delegate
//
// ------------------------------------
func (d InteractiveRebaseDropSelectionDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd {
	return nil
}

// ------------------------------------
//
//	Renders one drop commit selection row with selected checkbox state and selected styling
//
// ------------------------------------
func (d InteractiveRebaseDropSelectionDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(InteractiveRebaseDropSelectionItem)
	if !ok {
		return
	}

	var firstStr string
	var secondStr string
	var str string

	var selected bool
	if d.SelectedCommitHashMap != nil {
		_, selected = (*d.SelectedCommitHashMap)[i.Hash]
	}
	componentWidth := m.Width() - constant.ListItemOrTitleWidthPad

	if selected {
		firstStr = fmt.Sprintf("[X]  %s  |  %s", i.Hash[:7], i.Author)
	} else {
		firstStr = fmt.Sprintf("[ ]  %s  |  %s", i.Hash[:7], i.Author)
	}

	firstStr = utils.TruncateString(firstStr, componentWidth)
	secondStr = utils.TruncateString(fmt.Sprintf("         %s", i.Message), componentWidth)

	// except for the first string, all other string should be faded
	secondStr = style.ItemStyle.Faint(true).Render(secondStr)

	str = fmt.Sprintf("%s\n%s", firstStr, secondStr)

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

	fmt.Fprint(w, fn(str))
}

// Inputs returns the inputs in the order of the tab key
func (popUp *InteractiveRebaseFixupSquashCommitPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.MessageTextInput, &popUp.DescriptionTextAreaInput}
}

// Inputs returns the inputs in the order of the tab key
func (popUp *InteractiveRebaseRewordCommitPopUpModel) Inputs() []types.Input {
	return []types.Input{&popUp.MessageTextInput, &popUp.DescriptionTextAreaInput}
}

// FocusPart moves the focus to the list or to the text
func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) FocusPart(part types.PopUpPartView) {
	popUp.IsCommitListSelected = part == &popUp.CommitList
	popUp.IsCommitFixupSquashViewportSelected = part == &popUp.CommitFixupSquashViewport
}

func (popUp *InteractiveRebaseFixupSquashSelectionPopUpModel) PicksSeveral() {}

func (popUp *InteractiveRebaseDropSelectionPopUpModel) PicksSeveral() {}
