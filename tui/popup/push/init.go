package push

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/popup/option"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Initialize the choose push type popup. With one target it lists the push types (normal push,
//	safe force-push with --force-with-lease, dangerous force-push with --force). With more
//	targets it lists those first; after the choice, initialize it again with the chosen one.
//	Disables filtering/pagination/status bar, and attaches a counter help key.
//
// ------------------------------------
func InitChoosePushTypePopUpModel(m *types.GittiModel, targets []git.PushTarget) {
	var pushTypeOption []GitPushOptionItem
	var chosenTarget git.PushTarget
	if len(targets) == 1 {
		chosenTarget = targets[0]
		remoteBranch := " (" + chosenTarget.Name() + ")"
		pushTypeOption = []GitPushOptionItem{
			{
				Name:     i18n.LANGUAGEMAPPING.NormalPush,
				Info:     "git push" + remoteBranch,
				PushType: git.PUSH,
			},
			{
				Name:     i18n.LANGUAGEMAPPING.ForcePushSafe,
				Info:     "git push --force-with-lease" + remoteBranch,
				PushType: git.FORCEPUSHSAFE,
			},
			{
				Name:     i18n.LANGUAGEMAPPING.ForcePushDangerous,
				Info:     "git push --force" + remoteBranch,
				PushType: git.FORCEPUSHDANGEROUS,
			},
		}
		if chosenTarget.IsMirror {
			// a mirror gets every ref, and git always forces that
			pushTypeOption = pushTypeOption[:1]
			pushTypeOption[0].Info = "git push --mirror" + remoteBranch
		}
	}
	if len(targets) > 1 {
		for _, target := range targets {
			name, command := i18n.LANGUAGEMAPPING.PushTargetUpstream, "git push "
			switch {
			case target.SetUpstream:
				name, command = i18n.LANGUAGEMAPPING.PushTargetNewUpstream, "git push -u "
			case target.IsConfigured:
				name = i18n.LANGUAGEMAPPING.PushTargetConfigured
			}
			pushTypeOption = append(pushTypeOption, GitPushOptionItem{
				Name:   fmt.Sprintf(name, target.Name()),
				Info:   command + target.Remote + " " + m.CheckOutBranch + ":" + strings.TrimPrefix(target.Ref, "refs/heads/"),
				Target: target,
			})
		}
	}

	items := make([]list.Item, 0, len(pushTypeOption))
	for _, pushOption := range pushTypeOption {
		items = append(items, GitPushOptionItem(pushOption))
	}
	width := utils.PopUpWidth(m) - 4
	pOL := list.New(items, option.Delegate{}, width, 0)
	pOL.SetShowPagination(false)
	pOL.SetShowStatusBar(false)
	pOL.SetFilteringEnabled(false)
	pOL.SetShowTitle(false)

	// Custom Help Model for Count Display
	pOL.SetShowHelp(true)
	pOL.KeyMap = list.KeyMap{} // Clear default keybindings to hide them
	pOL.Styles.HelpStyle = style.NewStyle.MarginTop(0).MarginBottom(0).PaddingTop(0).PaddingBottom(0)
	pOL.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, &pOL)

	m.PopUp = &ChoosePushTypePopUpModel{
		PushOptionList: pOL,
		Target:         chosenTarget,
		IsConfigured:   len(targets) > 1 && targets[0].IsConfigured,
	}
}
