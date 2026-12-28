package types

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/keymap"
)

// PopUp is a window over the panels. Render draws it, Hints returns the entries of the hint line.
type PopUp interface {
	Render(m *GittiModel) string
	Hints() []keymap.Hint
	Actions() Actions
}

// Actions maps an action to what runs it. A popup lists the actions that are its own; moving,
// scrolling and typing work the same in every popup, and a popup that does not list keymap.Close is
// just closed.
type Actions map[keymap.Action]func(m *GittiModel) tea.Cmd

// ------------------------------------
//
//	Report whether the user types into the open popup, so keys are text and not commands
//
// ------------------------------------
func (m *GittiModel) IsTyping() bool {
	return m.FocusedInput() != nil
}

// ------------------------------------
//
//	Return the input of the open popup that has the focus, or nil if it has none
//
// ------------------------------------
func (m *GittiModel) FocusedInput() Input {
	if popUp, ok := m.PopUp.(InputPopUp); ok {
		for _, input := range popUp.Inputs() {
			if input.Focused() {
				return input
			}
		}
	}
	return nil
}

// PickPopUp is a popup with a list to pick several items from
type PickPopUp interface {
	PicksSeveral()
}

// ListPopUp is a popup with a list to select from. FocusedList returns nil while another part of
// the popup has the focus.
type ListPopUp interface {
	FocusedList() *list.Model
}

// ViewportPopUp is a popup with a text that can be longer than the popup. FocusedViewport returns
// nil while the text is not shown or another part of the popup has the focus.
type ViewportPopUp interface {
	FocusedViewport() *viewport.Model
}

// InputPopUp is a popup with inputs that the user types into. One of them has the focus. Inputs
// returns none while the popup shows something else.
type InputPopUp interface {
	Inputs() []Input
}

// FilterPopUp is a popup whose input filters its list
type FilterPopUp interface {
	InputPopUp
	ApplyFilter()
}

// ------------------------------------
//
//	Give the focus to one of the inputs of a popup
//
// ------------------------------------
func FocusInput(popUp InputPopUp, focused Input) {
	for _, input := range popUp.Inputs() {
		if input == focused {
			input.Focus()
		} else {
			input.Blur()
		}
	}
}

// Input is a *textinput.Model, or a *textarea.Model for more than one line
type Input interface {
	PopUpPartView
	Focus() tea.Cmd
	Blur()
	Focused() bool
	Value() string
}

// PopUpPartView is a part of a popup that the user can act on, always a pointer to one of the
// models of bubbles.
type PopUpPartView interface {
	View() string
}

// SizedPart is a part of a popup that can show fewer rows: a list or a text that scrolls
type SizedPart interface {
	PopUpPartView
	Height() int
	SetHeight(rows int)
}

// PopUpPart is a part of the open popup and its place, on the screen when the popup is drawn
type PopUpPart struct {
	View       PopUpPartView
	Place      Place
	HiddenRows int // rows above Place that do not fit into the window
}

// PopUpFit is what makes the open popup fit into the window
type PopUpFit struct {
	Part               PopUpPartView // the list or text that shows fewer rows, nil when none has to
	Height, FullHeight int           // its rows now, and in a window that is high enough

	TextOf  any // the popup that TextRow belongs to
	TextRow int // the first visible row of a popup without a list, an input or a text that scrolls
}

// MultiPartPopUp is a popup with several lists or texts. FocusPart moves the focus to one of them.
type MultiPartPopUp interface {
	FocusPart(part PopUpPartView)
}
