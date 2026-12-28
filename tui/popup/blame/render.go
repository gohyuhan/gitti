package blame

import (
	"fmt"

	"github.com/gohyuhan/gitti/api/git"

	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the blame popup: file-selection list with filter input, or blame viewport for chosen file
//
// ------------------------------------
func (popUp *BlamePopUpModel) Render(m *types.GittiModel) string {
	width := int(float64(m.Width) * 0.9)
	height := int(float64(m.Height) * 0.9)
	popUpComponentWidth := width - 4
	popUpComponentHeight := height - 2
	popUp.CurrentGitTrackedFilesPathList.SetWidth(popUpComponentWidth)
	popUp.CurrentGitTrackedFilesPathList.SetHeight(popUpComponentHeight)
	popUp.BlameViewport.SetWidth(popUpComponentWidth)
	popUp.BlameViewport.SetHeight(popUpComponentHeight)

	var content string

	if !popUp.HasFilePathChosen && !popUp.ShowingBlameInfo {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			i18n.LANGUAGEMAPPING.GitTrackedFileTitle,
			utils.PopUpPart(m, &popUp.CurrentGitTrackedFilesPathList),
			utils.ListCounterWithFilterInput(&popUp.CurrentGitTrackedFilesPathList, &popUp.FilterInput, width),
		)
	} else {
		content = lipgloss.JoinVertical(
			lipgloss.Left,
			fmt.Sprintf(i18n.LANGUAGEMAPPING.BlameViewportTitle, git.QuoteFilePathName(popUp.SelectedFilePath)),
			utils.PopUpPart(m, &popUp.BlameViewport),
		)
	}

	return style.PopUpBorderStyle.Width(width).Height(height).Render(content)
}

func (popUp *BlamePopUpModel) Hints() []string {
	if popUp.ShowingBlameInfo {
		return i18n.LANGUAGEMAPPING.KeyBindingForBlamePopUpBlameView
	}
	return i18n.LANGUAGEMAPPING.KeyBindingForBlamePopUpFilePathSelection
}
