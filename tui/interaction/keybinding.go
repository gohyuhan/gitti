package interaction

import (
	"strings"

	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/tui/interaction/handler"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"

	tea "charm.land/bubbletea/v2"
)

// ------------------------------------
//
//	Entry point for all Bubbletea key-press events. ctrl+c always quits. Every other
//	key goes to the panel filter or the popup input while the user types, and to
//	the non-typing key handlers otherwise.
//
// ------------------------------------
func GittiKeyInteraction(msg tea.KeyPressMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		if api.GITDAEMON != nil {
			api.GITDAEMON.Stop()
		}
		return m, tea.Quit
	}

	// panel list filter typing mode captures all remaining keys
	if m.IsPanelFiltering.Load() {
		return handlePanelFilterKeyInput(msg, m)
	}

	if textview.IsTypingSearch(m) {
		return m, handleSearchInput(m, msg)
	}

	if !isInputFocused(m) {
		if cmd, isUsed := handleSelectionKey(m, msg.String()); isUsed {
			return m, cmd
		}
		if handleSearchKey(m, msg.String()) {
			return m, nil
		}
	} else {
		m.Selection = types.Selection{}
	}

	// for typing mode, it will always and must be a pop up
	if m.IsTyping.Load() {
		return handler.HandleTypingKeyBindingInteraction(msg, m)
	}
	return handler.HandleNonTypingGlobalKeyBindingInteraction(msg, m)
}

// ------------------------------------
//
//	Entry point for text that the user pastes into the terminal. It goes to the input the
//	user types into, and is ignored while there is none, so it never runs as key bindings.
//
// ------------------------------------
func GittiPasteInteraction(msg tea.PasteMsg, m *types.GittiModel) (*types.GittiModel, tea.Cmd) {
	switch {
	case m.IsPanelFiltering.Load():
		if filterKey := utils.CurrentPanelFilterKey(m); filterKey != "" {
			return updatePanelFilterInput(tea.PasteMsg{Content: strings.TrimSpace(msg.Content)}, m, filterKey)
		}
	case textview.IsTypingSearch(m):
		return m, textview.UpdateSearch(m, tea.PasteMsg{Content: strings.TrimSpace(msg.Content)})
	case m.IsTyping.Load():
		return handler.HandleTypingPaste(msg, m)
	}
	return m, nil
}

func isInputFocused(m *types.GittiModel) bool {
	popUp, ok := m.PopUpModel.(types.InputPopUp)
	return ok && m.IsTyping.Load() && len(popUp.Inputs()) > 0
}
