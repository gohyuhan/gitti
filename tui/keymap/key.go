package keymap

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gohyuhan/gitti/i18n"
)

// ForceQuit always quits gitti and cannot be bound.
const ForceQuit = "ctrl+c"

// modifiers in the order in which Bubble Tea names them
var modifiers = []string{"ctrl+", "alt+", "shift+", "meta+", "hyper+", "super+"}

// namedKeys maps the names that the file accepts to the names of Bubble Tea.
var namedKeys = map[string]string{
	"enter": "enter", "return": "enter", "tab": "tab", "backspace": "backspace", "esc": "esc", "escape": "esc",
	"space": "space", "up": "up", "↑": "up", "down": "down", "↓": "down", "left": "left", "←": "left",
	"right": "right", "→": "right", "insert": "insert", "delete": "delete", "home": "home", "end": "end",
	"pgup": "pgup", "pageup": "pgup", "pgdown": "pgdown", "pagedown": "pgdown",
	"f1": "f1", "f2": "f2", "f3": "f3", "f4": "f4", "f5": "f5", "f6": "f6",
	"f7": "f7", "f8": "f8", "f9": "f9", "f10": "f10", "f11": "f11", "f12": "f12",
}

// ------------------------------------
//
//	Return the name that Bubble Tea gives to a key of the file, e.g. "ctrl+shift+a" for
//	"Shift+Ctrl+a" and "A" for "shift+a"
//
// ------------------------------------
func parseKey(text string) (string, error) {
	messages := i18n.LANGUAGEMAPPING.KeyFile
	base := text
	isPressed := map[string]bool{}
	for {
		modifier := leadingModifier(base)
		if modifier == "" {
			break
		}
		isPressed[modifier] = true
		base = base[len(modifier):]
	}

	if name, ok := namedKeys[strings.ToLower(base)]; ok {
		return withModifiers(isPressed, name), nil
	}
	character, _ := utf8.DecodeRuneInString(base)
	switch {
	case base == " ":
		return "", errors.New(messages.SpaceKey)
	case strings.Contains(base, " "):
		return "", errors.New(messages.KeySequence)
	case utf8.RuneCountInString(base) != 1 || !unicode.IsPrint(character):
		return "", errors.New(messages.UnknownKey)
	case len(isPressed) == 0:
		return base, nil
	case len(isPressed) == 1 && isPressed["shift+"]:
		if !unicode.IsLetter(character) {
			return "", errors.New(messages.ShiftCharacter)
		}
		return strings.ToUpper(base), nil
	case unicode.IsUpper(character):
		return "", errors.New(messages.Uppercase)
	}
	return withModifiers(isPressed, base), nil
}

// ------------------------------------
//
//	Return the modifier that text starts with, or "". The "+" key itself is no modifier.
//
// ------------------------------------
func leadingModifier(text string) string {
	for _, modifier := range modifiers {
		if len(text) > len(modifier) && strings.EqualFold(text[:len(modifier)], modifier) {
			return modifier
		}
	}
	return ""
}

func withModifiers(isPressed map[string]bool, base string) string {
	name := ""
	for _, modifier := range modifiers {
		if isPressed[modifier] {
			name += modifier
		}
	}
	return name + base
}

// ------------------------------------
//
//	Report whether a key types a character into an input
//
// ------------------------------------
func IsPrintable(key string) bool {
	return key == "space" || key == "shift+space" || utf8.RuneCountInString(key) == 1
}

// sentAs maps the keys that share a byte with another key to that key. Only terminals with the
// newer keyboard protocols can tell them apart.
var sentAs = map[string]string{"ctrl+i": "tab", "ctrl+m": "enter", "ctrl+[": "esc"}

// ------------------------------------
//
//	Report whether only terminals with the newer keyboard protocols send a key as itself
//
// ------------------------------------
func isRarelySent(key string) bool {
	base := key[strings.LastIndex(key[:len(key)-1], "+")+1:]
	has := func(modifier string) bool { return strings.Contains(strings.TrimSuffix(key, base), modifier) }
	if has("meta+") || has("hyper+") || has("super+") {
		return true
	}
	switch base {
	case "enter", "esc", "backspace":
		return has("ctrl+") || has("shift+")
	case "space":
		return has("shift+")
	case "tab":
		return has("ctrl+")
	}
	isCharacter := utf8.RuneCountInString(base) == 1
	return isCharacter && has("ctrl+") && (has("shift+") || !strings.Contains("abcdefghijklmnopqrstuvwxyz\\]^_", base))
}

// ------------------------------------
//
//	Return a key as the user sees it: an arrow key as an arrow, every other key by its name
//
// ------------------------------------
func Show(key string) string {
	arrows := map[string]string{"up": "↑", "down": "↓", "left": "←", "right": "→"}
	base := key[strings.LastIndex(key, "+")+1:]
	if arrow, ok := arrows[base]; ok {
		return strings.TrimSuffix(key, base) + arrow
	}
	return key
}
