package nontyping

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/utils"
)

// ------------------------------------
//
//	Handle key presses in non-typing mode. Dispatches each key (letters, arrows,
//	special keys, and panel-resize +/-) to its dedicated handler function.
//	While a popup is open, only the keys that popups use are dispatched.
//
// ------------------------------------
func Handle(msg tea.KeyPressMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if m.ShowPopUp.Load() && !isPopUpKey(msg.String()) {
		return m, nil
	}
	if move, ok := keyutil.MoveOfKey(msg.String()); ok {
		return handleNonTypingVerticalNavigation(m, move)
	}
	switch msg.String() {
	case "?":
		return handleNonTypingGlobalKeyBindingInteraction(m)

	case "1":
		return handleNonTyping1KeyBindingInteraction(m)

	case "2":
		return handleNonTyping2KeyBindingInteraction(m)

	case "3":
		return handleNonTyping3KeyBindingInteraction(m)

	case "4":
		return handleNonTyping4KeyBindingInteraction(m)

	case "a":
		return handleNonTypingaKeyBindingInteraction(m)

	case "A":
		return handleNonTypingAKeyBindingInteraction(m)

	case "b":
		return handleNonTypingbKeyBindingInteraction(m)

	case "c":
		return handleNonTypingcKeyBindingInteraction(m)

	case "C":
		return handleNonTypingCKeyBindingInteraction(m)

	case "d":
		return handleNonTypingdKeyBindingInteraction(m)

	case "e":
		return handleNonTypingeKeyBindingInteraction(m)

	case "f":
		return handleNonTypingfKeyBindingInteraction(m)

	case "F":
		return handleNonTypingFKeyBindingInteraction(m)

	case "i":
		return handleNonTypingiKeyBindingInteraction(m)

	case "L":
		return handleNonTypingLKeyBindingInteraction(m)

	case "m":
		return handleNonTypingmKeyBindingInteraction(m)

	case "n":
		return handleNonTypingnKeyBindingInteraction(m)

	case "o":
		return handleNonTypingoKeyBindingInteraction(m)

	case "O":
		return handleNonTypingOKeyBindingInteraction(m)

	case "p":
		return handleNonTypingpKeyBindingInteraction(m)

	case "P":
		return handleNonTypingPKeyBindingInteraction(m)

	case "r":
		return handleNonTypingrKeyBindingInteraction(m)

	case "R":
		return handleNonTypingRKeyBindingInteraction(m)

	case "s":
		return handleNonTypingsKeyBindingInteraction(m)

	case "S":
		return handleNonTypingSKeyBindingInteraction(m)

	case "t":
		return handleNonTypingtKeyBindingInteraction(m)

	case "y":
		return handleNonTypingyKeyBindingInteraction(m)

	case "[":
		return handleNonTypingLeftBracketKeyBindingInteraction(m)

	case "]":
		return handleNonTypingRightBracketKeyBindingInteraction(m)

	case "/":
		return handleNonTypingSlashKeyBindingInteraction(m)

	case "q", "Q":
		// only work when there is no pop up
		return handleNonTypingqQKeyBindingInteraction(m)

	case "backspace":
		return handleNonTypingBackspaceKeyBindingInteraction(m)

	case "enter":
		return handleNonTypingEnterKeyBindingInteraction(m)

	case "tab":
		// next component navigation
		return handleNonTypingTabKeyBindingInteraction(m)

	case "shift+tab":
		// previous component navigation
		return handleNonTypingShiftTabKeyBindingInteraction(m)

	case "space":
		return handleNonTypingSpaceKeyBindingInteraction(m)

	case "esc":
		return handleNonTypingEscKeyBindingInteraction(m)

	case "left", "h":
		return handleNonTypingSidewaysNavigation(m, -1)

	case "right", "l":
		return handleNonTypingSidewaysNavigation(m, 1)

	case "-":
		if !m.ShowPopUp.Load() {
			m.WindowLeftPanelRatio = max(settings.MINLEFTPANELWIDTHRATIO, m.WindowLeftPanelRatio-0.01)
			layout.TuiWindowSizing(m)
		}
		return m, nil
	case "+":
		if !m.ShowPopUp.Load() {
			m.WindowLeftPanelRatio = min(settings.MAXLEFTPANELWIDTHRATIO, m.WindowLeftPanelRatio+0.01)
			layout.TuiWindowSizing(m)
		}
		return m, nil
	case "<":
		return handleNonTypingLeftAngleBracketKeyBindingInteraction(m)

	case ">":
		return handleNonTypingRightAngleBracketKeyBindingInteraction(m)

	case "ctrl+s":
		services.GitStageAllChangesService(m)
		return m, nil
	case "ctrl+u":
		services.GitUnstageAllChangesService(m)
		return m, nil
	case "ctrl+f":
		services.GitFetchService(m)
		return m, nil
	case "ctrl+g":
		utils.OpenBrowser(constant.AUTHOR_GITHUB)
		return m, nil
	case "ctrl+l":
		utils.OpenBrowser(constant.AUTHOR_LINKEDIN)
		return m, nil
	case "ctrl+a":
		return handleNonTypingCtrlaKeyBindingInteraction(m)
	case "ctrl+p":
		return handleNonTypingCtrlpKeyBindingInteraction(m)
	case "ctrl+k":
		return handleNonTypingCtrlkKeyBindingInteraction(m)
	case "ctrl+r":
		return handleNonTypingCtrlrKeyBindingInteraction(m)
	}
	return m, nil
}

// ------------------------------------
//
//	Report whether the key works while a popup is open: the keys that act on popups, and the ones
//	that the keybinding list marks with [!!]. Every other key belongs to the panels and would
//	replace the open popup or change the panels behind it.
//
// ------------------------------------
func isPopUpKey(key string) bool {
	if _, ok := keyutil.MoveOfKey(key); ok {
		return true
	}
	switch key {
	case "a", "d", "e", "enter", "esc", "space", "backspace", "tab", "shift+tab", "ctrl+p", "<", ">",
		"left", "h", "right", "l":
		return true
	case "ctrl+s", "ctrl+u", "ctrl+g", "ctrl+l":
		return true
	}
	return false
}
