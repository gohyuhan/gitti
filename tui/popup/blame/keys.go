package blame

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

func (popUp *BlamePopUpModel) Actions() types.Actions {
	if popUp.ShowingBlameInfo {
		return types.Actions{keymap.Close: popUp.close}
	}
	return types.Actions{keymap.Confirm: popUp.confirm, keymap.Close: popUp.close}
}

func (popUp *BlamePopUpModel) confirm(m *types.GittiModel) tea.Cmd {
	selectedFilepath := popUp.CurrentGitTrackedFilesPathList.SelectedItem()
	if selectedFilepath == nil {
		return nil
	}
	parsedFilePath := selectedFilepath.(CurrentGitTrackedFilesPathItem).FilePath
	popUp.ShowBlameInfoView(parsedFilePath)
	popUp.readBlame(m, parsedFilePath)
	return nil
}

// ------------------------------------
//
//	Go back from the blame text to the file list, or close the popup
//
// ------------------------------------
func (popUp *BlamePopUpModel) close(m *types.GittiModel) tea.Cmd {
	if popUp.ShowingBlameInfo {
		popUp.ResetSelectedBlameFile(m)
	} else {
		m.PopUp = nil
	}
	return nil
}

func (popUp *BlamePopUpModel) ApplyFilter() {
	popUp.FilterValue = popUp.FilterInput.Value()
	popUp.CurrentGitTrackedFilesPathList.SetFilterText(popUp.FilterValue)
}

const infoLineSeparator = "  |  "

// ------------------------------------
//
//	Populate blame info for a file and display in blame popup viewport
//
// ------------------------------------
func (popUp *BlamePopUpModel) readBlame(m *types.GittiModel, filePath string) {
	largestBlameInfoLineLength, largestLineLength, lineBlameInfoArray := m.GitOperations.GitBlame.GetFileGitBlameInfo(filePath)

	rowSeparator := strings.Repeat("-", largestLineLength+ansi.StringWidth(infoLineSeparator))
	var viewportContent strings.Builder
	var previousCommitHash string
	for _, lineBlameInfo := range lineBlameInfoArray {
		blameInfoColor := style.ColorPurpleVibrant
		var blameInfo string
		if previousCommitHash != lineBlameInfo.CommitHash {
			previousCommitHash = lineBlameInfo.CommitHash
			isUncommittedChange := strings.ReplaceAll(lineBlameInfo.CommitHash, "0", "") == ""
			if isUncommittedChange {
				blameInfoColor = style.ColorYellowSoft
			}
			viewportContent.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Faint(true).Render(rowSeparator))
			viewportContent.WriteRune('\n')
			blameInfo = lineBlameInfo.ConsolidatedBlameInfo
		} else {
			blameInfo = ""
		}
		blameInfoLength := ansi.StringWidth(blameInfo)
		if blameInfoLength < largestBlameInfoLineLength {
			blameInfo += strings.Repeat(" ", largestBlameInfoLineLength-blameInfoLength)
		}
		viewportContent.WriteString(style.NewStyle.Foreground(blameInfoColor).Render(blameInfo))
		viewportContent.WriteString(style.NewStyle.Foreground(style.ColorPurpleSoft).Faint(true).Render(infoLineSeparator))
		viewportContent.WriteString(lineBlameInfo.CommittedLine)
		viewportContent.WriteRune('\n')
	}

	textview.SetText(m, &popUp.BlameViewport, viewportContent.String())
}
