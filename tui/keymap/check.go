package keymap

import (
	"fmt"
	"slices"
	"strings"

	"github.com/gohyuhan/gitti/i18n"
)

// Stacks lists the modes that can be active together, in the order in which a key reaches them. The
// checks of the user's file go through it, so it holds exactly what mode.Active can return.
// SearchResultsMode is only active while a text has a search. While the user marks lines, MarkingMode
// and NavigationMode come before the modes of the text.
var Stacks = buildStacks()

func buildStacks() [][]Mode {
	stacks := [][]Mode{
		{QueryMode},
		{PopupMode, InputMode, NavigationMode},
		{FormMode, PopupMode, InputMode, NavigationMode},
		{PopupMode, EverywhereMode, NavigationMode},
		{MergeMode, PopupMode, EverywhereMode, NavigationMode},
		{CherryPickMode, PopupMode, EverywhereMode, NavigationMode},
		{RebaseMode, PopupMode, EverywhereMode, NavigationMode},
		{SearchResultsMode, TextMode, PopupMode, EverywhereMode, NavigationMode},
		{SearchResultsMode, TextMode, RebaseMode, PopupMode, EverywhereMode, NavigationMode},
		{SearchResultsMode, TextMode, LogMode, EverywhereMode, NavigationMode},
		{SearchResultsMode, TextMode, LineEditingMode, DetailsMode, FilesMode, EverywhereMode, NavigationMode},
	}
	for _, list := range listModes {
		stacks = append(stacks,
			[]Mode{list, EverywhereMode, NavigationMode},
			[]Mode{SearchResultsMode, TextMode, DetailsMode, list, EverywhereMode, NavigationMode})
	}
	stacks = append(stacks, []Mode{SearchResultsMode, TextMode, DetailsMode, LogMode, EverywhereMode, NavigationMode})
	for _, stack := range slices.Clone(stacks) {
		if slices.Contains(stack, TextMode) {
			stacks = append(stacks, append([]Mode{MarkingMode, NavigationMode}, stack...))
		}
	}
	return stacks
}

func isMarkingIn(stack []Mode) bool { return stack[0] == MarkingMode }

func isTypingIn(stack []Mode) bool {
	return slices.Contains(stack, InputMode) || slices.Contains(stack, QueryMode)
}

// ------------------------------------
//
//	Report whether an action of a mode works while the modes of a stack are active
//
// ------------------------------------
func WorksIn(stack []Mode, mode Mode, action Action) bool {
	switch {
	case mode == EverywhereMode && slices.Contains(stack, PopupMode):
		return WorksInPopUps(action)
	case mode == NavigationMode && slices.Contains(stack, InputMode):
		// the list that the input filters moves, every other navigation key moves in the input
		return slices.Contains([]Action{MoveUp, MoveDown, PageUp, PageDown}, action)
	case slices.Contains(listModes, mode) && slices.Contains(stack, DetailsMode):
		return slices.Contains([]Action{FetchTags, PushTag, CherryPick, CherryPickReflogEntry, PruneWorktrees}, action)
	case mode == LogMode && slices.Contains(stack, DetailsMode):
		return false
	}
	return true
}

// ------------------------------------
//
//	Report whether an action of EverywhereMode also works while a popup is open
//
// ------------------------------------
func WorksInPopUps(action Action) bool {
	return slices.Contains([]Action{StageAll, UnstageAll, OpenAuthorGithub, OpenAuthorLinkedin}, action)
}

// ------------------------------------
//
//	Return the mode of a stack that uses a key for something else before it reaches mode, or "".
//	Navigation is only that early because of the marking, so it counts as MarkingMode there.
//
// ------------------------------------
func (keymap *Keymap) takenBy(stack []Mode, mode Mode, key string, action Action) Mode {
	for i, first := range stack[:slices.Index(stack, mode)] {
		if other := keymap.actions[first][key]; other != "" && other != action && WorksIn(stack, first, other) {
			if isMarkingIn(stack) && i < 2 {
				return MarkingMode
			}
			return first
		}
	}
	return ""
}

// exits are the actions that the user could get stuck without.
var exits = []struct {
	mode   Mode
	action Action
}{
	{QueryMode, KeepQuery}, {QueryMode, CancelQuery}, {PopupMode, Confirm}, {PopupMode, Close}, {FormMode, Submit},
	{SearchResultsMode, EndSearch}, {LineEditingMode, LeaveLineEditing},
}

// ------------------------------------
//
//	Return a problem for every exit without a key that works in each of its stacks: the key is
//	removed, used by a mode that comes first, or types a character
//
// ------------------------------------
func (keymap *Keymap) lostExits() (problems []string) {
	text := i18n.LANGUAGEMAPPING.KeyFile
	for _, exit := range exits {
		isLost, isLostWhileTyping := false, false
		var takers []string
		for _, stack := range Stacks {
			if !slices.Contains(stack, exit.mode) || exit.action == Confirm && slices.Contains(stack, FormMode) {
				continue
			}
			if isMarkingIn(stack) { // every other key ends the marking
				continue
			}
			if exit.mode != SearchResultsMode { // the search is ended first, then its keys are free
				stack = slices.DeleteFunc(slices.Clone(stack), func(mode Mode) bool { return mode == SearchResultsMode })
			}
			works := func(key string) bool {
				if isTypingIn(stack) && IsPrintable(key) {
					return false
				}
				taker := keymap.takenBy(stack, exit.mode, key, exit.action)
				if taker != "" && !slices.Contains(takers, string(taker)) {
					takers = append(takers, string(taker))
				}
				return taker == ""
			}
			if !slices.ContainsFunc(keymap.keys[exit.mode][exit.action], works) {
				isLost = true
				isLostWhileTyping = isLostWhileTyping || isTypingIn(stack)
			}
		}
		if !isLost {
			continue
		}
		problem := fmt.Sprintf(text.NeedsKey, exit.mode, exit.action)
		if isLostWhileTyping {
			problem = fmt.Sprintf(text.NeedsKeyWhileTyping, exit.mode, exit.action)
		}
		if len(takers) > 0 {
			problem += fmt.Sprintf(text.TakenFirst, strings.Join(takers, ", "))
		}
		problems = append(problems, problem)
	}
	return problems
}

// asksFirst are the actions that lose work, and so ask before they run.
var asksFirst = []Action{
	DiscardFile, DiscardLine, DiscardCommitFile, DeleteBranch, DeleteTag, RemoveRemote, RemoveWorktree, DropStash, PopStash,
	ResetToCommit, ResetLatestCommit, ResetToReflogEntry, AbortOperation, SkipOperation,
}

// ------------------------------------
//
//	Return what may surprise the user although the file is used
//
// ------------------------------------
func (keymap *Keymap) warnings() (warnings []string) {
	text := i18n.LANGUAGEMAPPING.KeyFile
	for _, group := range defaults {
		mode := group.mode
		for _, key := range sortedNames(keymap.userKeys[mode]) {
			if action := keymap.actions[mode][key]; action != "" {
				warnings = append(warnings, keymap.clashes(mode, key, action)...)
				if name := sentAs[key]; name != "" {
					warnings = append(warnings, fmt.Sprintf(text.SentAs, mode, key, name))
				} else if isRarelySent(key) {
					warnings = append(warnings, fmt.Sprintf(text.RarelySent, mode, key))
				}
			}
		}
		for _, key := range sortedNames(keymap.actions[mode]) {
			if action := keymap.actions[mode][key]; slices.Contains(asksFirst, action) && keymap.actions[PopupMode][key] == Confirm {
				warnings = append(warnings, fmt.Sprintf(text.ConfirmsToo, mode, key, action))
			}
		}
		for _, binding := range group.bindings {
			isTaken := func(key string) bool { return keymap.actions[mode][key] != "" }
			if len(keymap.keys[mode][binding.action]) == 0 && slices.ContainsFunc(binding.keys, isTaken) {
				warnings = append(warnings, fmt.Sprintf(text.NoKey, mode, binding.action))
			}
		}
	}
	return warnings
}

// ------------------------------------
//
//	Return the warnings for a key of the user that means something else in a mode that is active at
//	the same time
//
// ------------------------------------
func (keymap *Keymap) clashes(mode Mode, key string, action Action) (warnings []string) {
	text := i18n.LANGUAGEMAPPING.KeyFile
	var takers []string
	runsSomewhere := false
	for _, stack := range Stacks {
		if !slices.Contains(stack, mode) || !WorksIn(stack, mode, action) || isTypingIn(stack) && IsPrintable(key) {
			continue
		}
		taker := keymap.takenBy(stack, mode, key, action)
		if taker == "" || taker == SearchResultsMode {
			runsSomewhere = true
		}
		if taker != "" {
			if !slices.Contains(takers, string(taker)) {
				takers = append(takers, string(taker))
			}
			continue
		}
		if isMarkingIn(stack) {
			continue // the marking ends first, then the hidden action has its keys
		}
		for _, later := range stack[slices.Index(stack, mode)+1:] {
			hidden := keymap.actions[later][key]
			if hidden == "" || hidden == action || !WorksIn(stack, later, hidden) || keymap.isReachable(stack, hidden) {
				continue
			}
			if warning := fmt.Sprintf(text.Hides, mode, key, hidden); !slices.Contains(warnings, warning) {
				warnings = append(warnings, warning)
			}
		}
	}
	switch {
	case len(takers) > 0 && runsSomewhere:
		warnings = append(warnings, fmt.Sprintf(text.TakenIn, mode, key, strings.Join(takers, ", ")))
	case len(takers) > 0:
		warnings = append(warnings, fmt.Sprintf(text.NeverRuns, mode, key, action, strings.Join(takers, ", ")))
	}
	return warnings
}

// ------------------------------------
//
//	Report whether a key of any mode of a stack runs an action
//
// ------------------------------------
func (keymap *Keymap) isReachable(stack []Mode, action Action) bool {
	return slices.ContainsFunc(stack, func(mode Mode) bool {
		return WorksIn(stack, mode, action) && slices.ContainsFunc(keymap.keys[mode][action], func(key string) bool {
			return keymap.takenBy(stack, mode, key, action) == ""
		})
	})
}
