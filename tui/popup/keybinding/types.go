package keybinding

import (
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/i18n"
)

// ------------------------------------
//
//	KeybindingAndFeatureInstructionsPopUpModel holds a single scrollable viewport
//	used to display the full keybinding reference and feature instructions popup.
//
// ------------------------------------
type KeybindingAndFeatureInstructionsPopUpModel struct {
	GlobalKeyBindingViewport viewport.Model
	PanelKeys                []i18n.KeyBindingMappingFormat // of the panel that was focused, nil if it has none
}

func (p *KeybindingAndFeatureInstructionsPopUpModel) FocusedViewport() *viewport.Model {
	return &p.GlobalKeyBindingViewport
}
