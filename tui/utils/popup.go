package utils

import (
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Return the open popup, so RestorePopUp can open it again
//
// ------------------------------------
func CurrentPopUp(m *types.GittiModel) types.PopUpState {
	if !m.ShowPopUp.Load() {
		return types.PopUpState{Type: constant.NoPopUp}
	}
	return types.PopUpState{Type: m.PopUpType, Model: m.PopUpModel, IsTyping: m.IsTyping.Load()}
}

// ------------------------------------
//
//	Open popUp in place of the open popup, or close the open popup if popUp is none
//
// ------------------------------------
func RestorePopUp(m *types.GittiModel, popUp types.PopUpState) {
	m.PopUpType = popUp.Type
	m.PopUpModel = popUp.Model
	m.IsTyping.Store(popUp.IsTyping)
	m.ShowPopUp.Store(popUp.Type != constant.NoPopUp)
}
