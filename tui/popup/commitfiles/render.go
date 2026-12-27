package commitfiles

import (
	"fmt"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func (popUp *GitCheckoutCommitFileConfirmPromptPopUpModel) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	shortHash := popUp.CommitHash
	if len(shortHash) > 7 {
		shortHash = shortHash[:7]
	}
	content := style.NewStyle.Render(fmt.Sprintf(i18n.LANGUAGEMAPPING.GitCheckoutCommitFileConfirmation, popUp.FileDisplayName, shortHash))
	return style.PopUpBorderStyle.Width(popUpWidth).Render(content)
}

func (popUp *GitCheckoutCommitFileConfirmPromptPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForGitCheckoutCommitFileConfirmPromptPopUp
}
