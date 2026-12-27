package keybinding

import (
	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Initialize the keybinding and feature instructions popup. Creates a scrollable
//	viewport sized to 80% of the terminal height (clamped to the minimum constant)
//	and 80% of the terminal width (minus inner padding), with mouse-wheel scrolling
//	enabled and soft-wrap disabled.
//
// ------------------------------------
func InitKeybindingAndFeatureInstructionsPopUpModel(m *types.GittiModel) {
	vp := viewport.New()
	vp.SoftWrap = false
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 1
	vp.SetHeight(max(constant.PopUpGlobalKeyBindingViewPortHeight, int(float64(m.Height)*0.8)))
	vp.SetWidth(min(constant.MaxKeybindingAndFeatureInstructionsPopUpWidth, int(float64(m.Width)*0.8)) - 4)
	vp.SetContent(keyBindingAndFeatureInstructions(m))

	m.PopUpModel = &KeybindingAndFeatureInstructionsPopUpModel{
		GlobalKeyBindingViewport: vp,
	}
}
