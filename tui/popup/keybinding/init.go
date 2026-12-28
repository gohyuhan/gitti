package keybinding

import (
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Open the popup with the keys of the focused panel, the keys that work everywhere and the features
//
// ------------------------------------
func InitKeybindingAndFeatureInstructionsPopUpModel(m *types.GittiModel) {
	m.PopUp = &KeybindingAndFeatureInstructionsPopUpModel{
		GlobalKeyBindingViewport: viewport.New(),
		PanelKeys:                keysOfFocusedPanel(m),
	}
}
