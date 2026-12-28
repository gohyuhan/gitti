package keymap

// Hint is an entry of the hint line: the keys of its actions and what they do. An empty label stands
// for the label of the first action. A hint without actions is shown as its label.
type Hint struct {
	Actions []Action
	Label   string
}

// Hints of two actions that belong together
var (
	UpDown      = Hint{Actions: []Action{MoveUp, MoveDown}}
	LeftRight   = Hint{Actions: []Action{ScrollLeft, ScrollRight}}
	SwitchList  = Hint{Actions: []Action{PreviousList, NextList}}
	SwitchMatch = Hint{Actions: []Action{NextMatch, PreviousMatch}}
)

// ------------------------------------
//
//	Return the hint of an action with the label of the action
//
// ------------------------------------
func (action Action) Hint() Hint {
	return Hint{Actions: []Action{action}}
}

// ------------------------------------
//
//	Return the hint of an action with a label of its own
//
// ------------------------------------
func (action Action) As(label string) Hint {
	return Hint{Actions: []Action{action}, Label: label}
}

func (hint Hint) As(label string) Hint {
	hint.Label = label
	return hint
}
