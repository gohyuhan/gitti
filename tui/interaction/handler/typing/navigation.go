package typing

import (
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Handle the navigation keys in a popup whose input filters a list: the arrow and page keys
//	move the selection, or scroll the blame text once it is shown. Returns false for a key that
//	belongs to the input.
//
// ------------------------------------
func handleTypingNavigation(m *types.GittiModel, key string) bool {
	isBlameShown := false
	switch m.PopUpType {
	case constant.BlamePopUp:
		popUp, ok := m.PopUpModel.(*blamePopUp.BlamePopUpModel)
		isBlameShown = ok && popUp.ShowingBlameInfo
	case constant.ChooseRemoteBranchOptionPopUp:
	default:
		return false
	}

	switch key {
	case "up", "down", "pgup", "pgdown":
	case "home", "end":
		if !isBlameShown {
			return false
		}
	case "left", "right":
		if isBlameShown {
			columns := 1
			if key == "left" {
				columns = -1
			}
			keyutil.ScrollPopUpSideways(m, columns)
		}
		return isBlameShown
	default:
		return false
	}
	move, _ := keyutil.MoveOfKey(key)
	keyutil.MovePopUp(m, move)
	return true
}
