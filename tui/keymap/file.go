package keymap

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/gohyuhan/gitti/i18n"
)

// FileName is the name of the user's file in the config directory of gitti.
const FileName = "keybinding.json"

const fileVersion = 1

type fileContent struct {
	Version int                          `json:"version"`
	Modes   map[string]map[string]string `json:"modes"`
}

// ------------------------------------
//
//	Read the user's keys and make them the current ones. A missing or empty file stands for the
//	default keys. A file with a problem is not used at all.
//
// ------------------------------------
func Load(path string) {
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		Current = Default
	case err != nil:
		Current = withProblems(err.Error())
	default:
		Current = parseFile(data)
	}
}

func withProblems(problems ...string) *Keymap {
	keymap := buildKeymap(nil)
	keymap.Problems = problems
	return keymap
}

func parseFile(data []byte) *Keymap {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) // the mark that some Windows editors write
	if len(bytes.TrimSpace(data)) == 0 {
		return Default
	}
	var content fileContent
	if err := json.Unmarshal(data, &content, json.RejectUnknownMembers(true)); err != nil {
		return withProblems(fmt.Sprintf(i18n.LANGUAGEMAPPING.KeyFile.Line, errorLine(data, err), err))
	}
	if content.Version != fileVersion {
		return withProblems(fmt.Sprintf(i18n.LANGUAGEMAPPING.KeyFile.Version, fileVersion))
	}

	user, problems := readModes(content.Modes)
	if len(problems) > 0 {
		return withProblems(problems...)
	}
	keymap := buildKeymap(user)
	if problems := keymap.lostExits(); len(problems) > 0 {
		return withProblems(problems...)
	}
	keymap.Warnings = keymap.warnings()
	return keymap
}

// ------------------------------------
//
//	Return the line of data (starting at 1) that a decoding error points at
//
// ------------------------------------
func errorLine(data []byte, err error) int {
	offset := int64(0)
	var syntaxErr *jsontext.SyntacticError
	var typeErr *json.SemanticError
	if errors.As(err, &syntaxErr) {
		offset = syntaxErr.ByteOffset
	} else if errors.As(err, &typeErr) {
		offset = typeErr.ByteOffset
	}
	return 1 + bytes.Count(data[:min(int(offset), len(data))], []byte("\n"))
}

// ------------------------------------
//
//	Check the names of the modes, keys and actions of the file
//
// ------------------------------------
func readModes(modes map[string]map[string]string) (user map[Mode]map[string]Action, problems []string) {
	text := i18n.LANGUAGEMAPPING.KeyFile
	user = map[Mode]map[string]Action{}
	for _, name := range sortedNames(modes) {
		mode := Mode(name)
		if !slices.Contains(Modes(), mode) {
			problems = append(problems, fmt.Sprintf(text.UnknownMode, name))
			continue
		}
		user[mode] = map[string]Action{}
		for _, keyName := range sortedNames(modes[name]) {
			action := Action(modes[name][keyName])
			key, err := parseKey(keyName)
			if err == nil {
				err = checkBinding(mode, key, action)
			}
			if _, isRepeated := user[mode][key]; err == nil && isRepeated {
				err = errors.New(text.SameKey)
			}
			if err != nil {
				problems = append(problems, fmt.Sprintf(text.Entry, name, keyName, err))
				continue
			}
			user[mode][key] = action
		}
	}
	return user, problems
}

func checkBinding(mode Mode, key string, action Action) error {
	text := i18n.LANGUAGEMAPPING.KeyFile
	var modes []string // that have the action
	for _, group := range defaults {
		if hasAction(group.bindings, action) {
			modes = append(modes, string(group.mode))
		}
	}
	isAllowed := slices.Contains(modes, string(mode)) || slices.Contains(panelModes, mode) && slices.Contains(modes, string(EverywhereMode))
	switch {
	case key == ForceQuit:
		return errors.New(text.ForceQuit)
	case action == none:
		return nil
	case len(modes) == 0:
		return fmt.Errorf(text.UnknownAction, action)
	case !isAllowed:
		return fmt.Errorf(text.OtherMode, action, strings.Join(modes, ", "))
	case slices.Contains(typingModes, mode) && IsPrintable(key):
		return errors.New(text.TypesCharacter)
	}
	return nil
}

func sortedNames[Name ~string, Value any](values map[Name]Value) []Name {
	return slices.Sorted(maps.Keys(values))
}

// ------------------------------------
//
//	Return every key with its mode and action, one per line in columns. describe returns what an
//	action does.
//
// ------------------------------------
func (keymap *Keymap) List(describe func(Action) string) string {
	var rows [][]string
	for _, group := range defaults {
		actions := ActionsOf(group.mode)
		for _, action := range sortedNames(keymap.keys[group.mode]) {
			if !slices.Contains(actions, action) {
				actions = append(actions, action) // an action of EverywhereMode in a panel mode
			}
		}
		for _, action := range actions {
			keys := keymap.keys[group.mode][action]
			if len(keys) == 0 {
				rows = append(rows, []string{string(group.mode), "-", string(action), "-", describe(action)})
			}
			for _, key := range keys {
				source := "default"
				if keymap.userKeys[group.mode][key] {
					source = "user"
				}
				rows = append(rows, []string{string(group.mode), key, string(action), source, describe(action)})
			}
		}
	}

	var text strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&text, "%-15s %-12s %-24s %-8s %s\n", row[0], row[1], row[2], row[3], row[4])
	}
	return strings.TrimSuffix(text.String(), "\n")
}
