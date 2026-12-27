package types

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
)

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
