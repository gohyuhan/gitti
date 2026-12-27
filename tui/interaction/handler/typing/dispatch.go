package typing

import (
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle key presses in typing mode (always inside a popup). Routes esc, tab,
//	shift+tab, ctrl+e, enter, ctrl+p, ctrl+y, and arrow keys to dedicated
//	handlers, then forwards remaining input to the active popup's text
//	input or textarea field.
//
// ------------------------------------
func Handle(msg tea.KeyPressMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case "esc":
		return handleTypingESCKeyBindingInteraction(m)

	// in typing mode, tab is move to next input
	case "tab":
		return handleTypingTabKeyBindingInteraction(m)

	// in typing mode, shift+tab is move to previous input
	case "shift+tab":
		return handleTypingShiftTabKeyBindingInteraction(m)

	// because textare will use `enter` for line change and it will not be safe to use `enter` for submitting,
	// so `ctrl+e` will be used for submitting
	case "ctrl+e":
		return handleTypingCtrleKeyBindingInteraction(m)

	// because input mostly will no involve `enter` for change line, so `enter` can be safely used for submitting
	case "enter":
		return handleTypingEnterKeyBindingInteraction(m, msg)

	// to paste clipboard content into the current input field
	case "ctrl+p":
		return handleTypingCtrlpKeyBindingInteraction(m)

	// to copy content from current input field to clipboard
	case "ctrl+y":
		return handleTypingCtrlyKeyBindingInteraction(m)

	case "up":
		m, cmd = handleTypingUpKeyBindingInteraction(m)

	case "down":
		m, cmd = handleTypingDownKeyBindingInteraction(m)

	case "left":
		m, cmd = handleTypingLeftKeyBindingInteraction(m)

	case "right":
		m, cmd = handleTypingRightKeyBindingInteraction(m)
	}

	// up and down move the selection of a popup that filters a list, not the cursor of the input
	switch m.PopUpType {
	case constant.BlamePopUp, constant.ChooseRemoteBranchOptionPopUp:
		if msg.String() == "up" || msg.String() == "down" {
			return m, cmd
		}
	}
	return updateActiveInput(m, msg)
}
