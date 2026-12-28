// Package keymap ties keys to actions: the default keys and the keys of the user's keybinding.json.
package keymap

import (
	"regexp"
	"slices"
	"strings"
)

// Keymap holds the keys of every mode. It does not change after it is built, so background work can
// read it.
type Keymap struct {
	actions  map[Mode]map[string]Action
	keys     map[Mode]map[Action][]string
	userKeys map[Mode]map[string]bool

	Problems []string // why the user's file is not used
	Warnings []string // what in the user's file may surprise the user
}

// Default holds the default keys.
var Default = buildKeymap(nil)

// Current holds the keys that gitti uses. Load sets it before the TUI starts.
var Current = Default

// none is the action name that removes a key.
const none = "none"

// ------------------------------------
//
//	Build the keymap from the default keys and the user's keys, which win. The user's keys come
//	first in the keys of an action, so they are the ones that hints show.
//
// ------------------------------------
func buildKeymap(user map[Mode]map[string]Action) *Keymap {
	keymap := &Keymap{actions: map[Mode]map[string]Action{}, keys: map[Mode]map[Action][]string{}, userKeys: map[Mode]map[string]bool{}}
	for _, group := range defaults {
		actions, keys, userKeys := map[string]Action{}, map[Action][]string{}, map[string]bool{}
		for _, key := range sortedNames(user[group.mode]) {
			userKeys[key] = true
			if action := user[group.mode][key]; action != none {
				actions[key] = action
				keys[action] = append(keys[action], key)
			}
		}
		for _, binding := range group.bindings {
			for _, key := range binding.keys {
				if !userKeys[key] {
					actions[key] = binding.action
					keys[binding.action] = append(keys[binding.action], key)
				}
			}
		}
		keymap.actions[group.mode], keymap.keys[group.mode], keymap.userKeys[group.mode] = actions, keys, userKeys
	}
	return keymap
}

// ------------------------------------
//
//	Return the action of a key in a mode, or "" when the key does nothing there
//
// ------------------------------------
func (keymap *Keymap) Action(mode Mode, key string) Action {
	return keymap.actions[mode][key]
}

// ------------------------------------
//
//	Return the keys of an action in a mode, the user's own first
//
// ------------------------------------
func (keymap *Keymap) Keys(mode Mode, action Action) []string {
	return keymap.keys[mode][action]
}

// ------------------------------------
//
//	Return the key of an action in its own mode as a text shows it, or "" when it has none there
//
// ------------------------------------
func (keymap *Keymap) KeyOf(action Action) string {
	for _, group := range defaults {
		if keys := keymap.keys[group.mode][action]; hasAction(group.bindings, action) && len(keys) > 0 {
			return Show(keys[0])
		}
	}
	return ""
}

// ------------------------------------
//
//	Return the key of an action for a sentence. An action that only has keys in some panels is shown
//	with them, e.g. "ctrl+o (files)".
//
// ------------------------------------
func (keymap *Keymap) keyForSentence(action Action) string {
	if key := keymap.KeyOf(action); key != "" {
		return key
	}
	var panelKeys []string
	for _, panel := range panelModes {
		if keys := keymap.keys[panel][action]; len(keys) > 0 {
			panelKeys = append(panelKeys, Show(keys[0])+" ("+string(panel)+")")
		}
	}
	return strings.Join(panelKeys, ", ")
}

func hasAction(bindings []binding, action Action) bool {
	return slices.ContainsFunc(bindings, func(b binding) bool { return b.action == action })
}

var placeholder = regexp.MustCompile(`\{([a-z]+(?:[-/][a-z]+)*)\}`)

// ------------------------------------
//
//	Replace every {action} in a text by its key, and {action/action} by both keys. An action without
//	a key is replaced by notSet.
//
// ------------------------------------
func (keymap *Keymap) Fill(text string, notSet string) string {
	return placeholder.ReplaceAllStringFunc(text, func(match string) string {
		var keys []string
		for name := range strings.SplitSeq(strings.Trim(match, "{}"), "/") {
			if key := keymap.keyForSentence(Action(name)); key != "" {
				keys = append(keys, key)
			}
		}
		if len(keys) == 0 {
			return notSet
		}
		return strings.Join(keys, "/")
	})
}

// ------------------------------------
//
//	Return the actions of a mode in the order of the help
//
// ------------------------------------
func ActionsOf(mode Mode) []Action {
	var actions []Action
	for _, group := range defaults {
		if group.mode == mode {
			for _, binding := range group.bindings {
				actions = append(actions, binding.action)
			}
		}
	}
	return actions
}

// ------------------------------------
//
//	Return every mode in the order of the help
//
// ------------------------------------
func Modes() []Mode {
	var modes []Mode
	for _, group := range defaults {
		modes = append(modes, group.mode)
	}
	return modes
}
