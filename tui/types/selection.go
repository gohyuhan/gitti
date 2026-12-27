package types

import "charm.land/bubbles/v2/viewport"

// Selection is the marked part of a text that scrolls. The zero value is no selection.
type Selection struct {
	Text  *viewport.Model
	PopUp any // the popup that shows the text, nil on the main page
	State SelectionState

	// the first and the last marked cell, in the order in which they were chosen. On one line the
	// cells between them are marked, over several lines the whole lines are.
	Anchor, End TextPosition
	WholeLines  bool // also on one line

	Left, Top int // the position of the text on the screen
}

// TextPosition is a cell of a text. Its rows and columns do not change when the text is scrolled.
type TextPosition struct {
	Line, Column int
}

type SelectionState int

const (
	NoSelection      SelectionState = iota
	SelectionPressed                // the button is down and the mouse did not move yet
	SelectionDragged
	SelectionByKeys
	SelectionCopied // stays marked until the next key or click
)
