package types

import (
	"time"

	"charm.land/bubbles/v2/list"
)

// Mouse is what the mouse did before, as far as it changes what it does next
type Mouse struct {
	LastRow RowClick

	// while the border between the left and the right panels is dragged, it is DividerGrab
	// columns to the right of the mouse
	IsDividerDragged bool
	DividerGrab      int
}

// RowClick is a click on a row of a list
type RowClick struct {
	List  *list.Model
	Index int
	Y     int // the line of the screen
	Time  time.Time
}
