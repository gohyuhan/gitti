package keybinding

import "charm.land/bubbles/v2/viewport"

// ------------------------------------
//
//	KeybindingAndFeatureInstructionsPopUpModel holds a single scrollable viewport
//	used to display the full keybinding reference and feature instructions popup.
//
// ------------------------------------
type KeybindingAndFeatureInstructionsPopUpModel struct {
	GlobalKeyBindingViewport viewport.Model
}

func (p *KeybindingAndFeatureInstructionsPopUpModel) FocusedViewport() *viewport.Model {
	return &p.GlobalKeyBindingViewport
}
