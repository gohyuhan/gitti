package typing

import (
	"slices"

	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Move the focus by step inputs in the open popup. It stops at the first and the last input.
//
// ------------------------------------
func moveFocus(m *types.GittiModel, step int) {
	popUp, ok := m.PopUpModel.(types.InputPopUp)
	if !ok {
		return
	}
	inputs := popUp.Inputs()
	focused := slices.IndexFunc(inputs, types.Input.Focused)
	if next := focused + step; focused >= 0 && next >= 0 && next < len(inputs) {
		FocusInput(popUp, inputs[next])
	}
}

// ------------------------------------
//
//	Give the focus to one of the inputs of a popup
//
// ------------------------------------
func FocusInput(popUp types.InputPopUp, focused types.Input) {
	for _, input := range popUp.Inputs() {
		if input == focused {
			input.Focus()
		} else {
			input.Blur()
		}
	}
}
