package types

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
)

// Search is the search in a text that scrolls. The zero value is no search.
type Search struct {
	Text  *viewport.Model
	PopUp any // the popup that shows the text, nil on the main page

	Input    textinput.Model
	IsTyping bool

	Lines   []string // of the text, without colors
	Matches []int    // the lines with a match, in order
	Current int      // index in Matches

	// where the text was when the search began
	StartLine, StartX, StartY int
}
