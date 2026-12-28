package movement

import (
	"math"
	"strings"

	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// Move is how far an action or the mouse wheel moves a selection or scrolls a text.
type Move int

const (
	LineUp Move = iota
	LineDown
	PageUp
	PageDown
	Top
	Bottom
)

// ------------------------------------
//
//	Return the move of a navigation action, or false for any other action
//
// ------------------------------------
func OfAction(action keymap.Action) (Move, bool) {
	switch action {
	case keymap.MoveUp:
		return LineUp, true
	case keymap.MoveDown:
		return LineDown, true
	case keymap.PageUp:
		return PageUp, true
	case keymap.PageDown:
		return PageDown, true
	case keymap.GoToStart:
		return Top, true
	case keymap.GoToEnd:
		return Bottom, true
	}
	return 0, false
}

// ------------------------------------
//
//	Return the move of the vertical mouse wheel, or false for any other button
//
// ------------------------------------
func OfWheel(button tea.MouseButton) (Move, bool) {
	switch button {
	case tea.MouseWheelUp:
		return LineUp, true
	case tea.MouseWheelDown:
		return LineDown, true
	}
	return 0, false
}

// ------------------------------------
//
//	Return the index that the move leads to from current, out of count rows with page rows visible
//
// ------------------------------------
func (move Move) Index(current int, count int, page int) int {
	switch move {
	case LineUp:
		current--
	case LineDown:
		current++
	case PageUp:
		current -= page
	case PageDown:
		current += page
	case Top:
		current = 0
	case Bottom:
		current = count - 1
	}
	return max(0, min(current, count-1))
}

// ------------------------------------
//
//	Move the selection of a list. Returns false when the selection stays.
//
// ------------------------------------
func MoveSelection(l *list.Model, move Move) bool {
	index := move.Index(l.Index(), len(l.Items()), l.Paginator.PerPage)
	if index == l.Index() {
		return false
	}
	l.Select(index)
	return true
}

// ------------------------------------
//
//	Scroll a text
//
// ------------------------------------
func Scroll(vp *viewport.Model, move Move) {
	switch move {
	case LineUp:
		vp.ScrollUp(1)
	case LineDown:
		vp.ScrollDown(1)
	case PageUp:
		vp.PageUp()
	case PageDown:
		vp.PageDown()
	case Top:
		vp.GotoTop()
	case Bottom:
		vp.GotoBottom()
	}
}

// ------------------------------------
//
//	Move the selection of the open popup, or scroll its text
//
// ------------------------------------
func MovePopUp(m *types.GittiModel, move Move) {
	if popUp, ok := m.PopUp.(types.ListPopUp); ok {
		if l := popUp.FocusedList(); l != nil {
			MoveSelection(l, move)
			l.AdditionalShortHelpKeys = utils.PopUpListCounterHelper(m, l)
			return
		}
	}
	if vp := popUpViewport(m); vp != nil {
		Scroll(vp, move)
		return
	}
	fit := &m.PopUpFit
	const anyRow = math.MaxInt32 // the last row is only known when the popup is drawn
	fit.TextRow = move.Index(fit.TextRow, anyRow, max(1, m.PopUpPlace.Height-2))
}

// ------------------------------------
//
//	Scroll the text of the open popup sideways by the columns of one character, to the left when
//	columns is negative
//
// ------------------------------------
func ScrollPopUpSideways(m *types.GittiModel, columns int) {
	vp := popUpViewport(m)
	if vp == nil {
		return
	}
	// every language but English is written in characters that are two columns wide
	if _, isHelp := m.PopUp.(*keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel); isHelp && !strings.EqualFold(settings.GITTICONFIGSETTINGS.LanguageCode, "EN") {
		columns *= 2
	}
	ScrollSideways(vp, columns)
}

// ------------------------------------
//
//	Scroll a text sideways, to the left when columns is negative
//
// ------------------------------------
func ScrollSideways(vp *viewport.Model, columns int) {
	if columns < 0 {
		vp.ScrollLeft(-columns)
	} else {
		vp.ScrollRight(columns)
	}
}

func popUpViewport(m *types.GittiModel) *viewport.Model {
	if popUp, ok := m.PopUp.(types.ViewportPopUp); ok {
		return popUp.FocusedViewport()
	}
	return nil
}
