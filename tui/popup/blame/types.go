package blame

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	BlamePopUpModel holds the file-selection list, filter text input, and blame
//	output viewport for the blame popup. ShowingBlameInfo/HasFilePathChosen
//	control which view is active; SelectedFilePath tracks the current file.
//
// ------------------------------------
type BlamePopUpModel struct {
	CurrentGitTrackedFilesPathList list.Model
	BlameViewport                  viewport.Model
	FilterInput                    textinput.Model
	ShowingBlameInfo               bool
	HasFilePathChosen              bool
	FilterValue                    string
	SelectedFilePath               string
}

func (popUp *BlamePopUpModel) FocusedList() *list.Model {
	if popUp.ShowingBlameInfo {
		return nil
	}
	return &popUp.CurrentGitTrackedFilesPathList
}

func (popUp *BlamePopUpModel) FocusedViewport() *viewport.Model {
	if popUp.ShowingBlameInfo {
		return &popUp.BlameViewport
	}
	return nil
}

// ------------------------------------
//
//	Reset the popup back to file-selection state, clearing any chosen file and blame view
//
// ------------------------------------
func (bPM *BlamePopUpModel) ResetSelectedBlameFile(m *types.GittiModel) {
	bPM.ShowingBlameInfo = false
	bPM.HasFilePathChosen = false
	bPM.SelectedFilePath = ""
	textview.SetText(m, &bPM.BlameViewport, "")
}

// ------------------------------------
//
//	Transition the blame popup to blame-view state for the given file path,
//	setting ShowingBlameInfo and HasFilePathChosen to true and storing the path.
//
// ------------------------------------
func (bPM *BlamePopUpModel) ShowBlameInfoView(filePath string) {
	bPM.ShowingBlameInfo = true
	bPM.HasFilePathChosen = true
	bPM.SelectedFilePath = filePath
}

// ------------------------------------
//
//	CurrentGitTrackedFilesPathDelegate renders each file path row as a single
//	line in the git-tracked file selection list inside the blame popup.
//	CurrentGitTrackedFilesPathItem wraps a single file path string.
//
// ------------------------------------
type (
	CurrentGitTrackedFilesPathDelegate struct{}
	CurrentGitTrackedFilesPathItem     struct {
		FilePath string
	}
)

func (i CurrentGitTrackedFilesPathItem) FilterValue() string {
	return i.FilePath
}

func (d CurrentGitTrackedFilesPathDelegate) Height() int                             { return 1 }
func (d CurrentGitTrackedFilesPathDelegate) Spacing() int                            { return 0 }
func (d CurrentGitTrackedFilesPathDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d CurrentGitTrackedFilesPathDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(CurrentGitTrackedFilesPathItem)
	if !ok {
		return
	}
	componentWidth := m.Width() - constant.ListItemOrTitleWidthPad

	// show control characters (e.g. a newline in a file name) git-quoted so a row stays one line;
	// the raw path is kept for running blame
	filePathStr := utils.TruncateString(git.QuoteFilePathName(i.FilePath), componentWidth)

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

	fmt.Fprint(w, fn(filePathStr))
}

// Inputs returns the filter while the files are shown
func (popUp *BlamePopUpModel) Inputs() []types.Input {
	if popUp.ShowingBlameInfo {
		return nil
	}
	return []types.Input{&popUp.FilterInput}
}
