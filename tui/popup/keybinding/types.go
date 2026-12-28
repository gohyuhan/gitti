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
	Sections                 []Section // the keys, one section per mode
}

// Section is the help of one mode.
type Section struct {
	Title string
	Notes []string
	Rows  []i18n.KeyText
}

func (popUp *KeybindingAndFeatureInstructionsPopUpModel) FocusedViewport() *viewport.Model {
	return &popUp.GlobalKeyBindingViewport
}
