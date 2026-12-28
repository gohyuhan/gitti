package keybinding

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/viewport"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	"github.com/gohyuhan/gitti/tui/types"
)

// otherModes are shown in every help, after the modes that are active when it opens.
var otherModes = []keymap.Mode{
	keymap.TextMode, keymap.SearchResultsMode, keymap.MarkingMode, keymap.PopupMode, keymap.FormMode, keymap.InputMode, keymap.QueryMode,
}

// modesInPopUps work while a popup is open.
var modesInPopUps = []keymap.Mode{keymap.NavigationMode, keymap.TextMode, keymap.SearchResultsMode, keymap.MarkingMode}

// ------------------------------------
//
//	Open the popup with the keys that work now, the keys of the other modes and the features
//
// ------------------------------------
func InitKeybindingAndFeatureInstructionsPopUpModel(m *types.GittiModel) {
	active := mode.Active(m)
	popUp := &KeybindingAndFeatureInstructionsPopUpModel{GlobalKeyBindingViewport: viewport.New()}
	for _, shown := range active {
		actions := slices.DeleteFunc(keymap.ActionsOf(shown), func(action keymap.Action) bool { return !mode.IsAvailable(m, active, shown, action) })
		if len(actions) > 0 {
			popUp.Sections = append(popUp.Sections, sectionOf(shown, actions, func(action keymap.Action) []string { return mode.Keys(m, action) }))
		}
	}
	others := otherModes
	if slices.Contains(active, keymap.DetailsMode) {
		others = append([]keymap.Mode{keymap.LineEditingMode}, others...)
	}
	for _, shown := range others {
		if !slices.Contains(active, shown) {
			popUp.Sections = append(popUp.Sections, sectionOf(shown, keymap.ActionsOf(shown), func(action keymap.Action) []string { return keymap.Current.Keys(shown, action) }))
		}
	}
	m.PopUp = popUp
}

// ------------------------------------
//
//	Return the help of the actions of a mode. Actions that follow each other with the same text share a row.
//
// ------------------------------------
func sectionOf(shown keymap.Mode, actions []keymap.Action, keysOf func(keymap.Action) []string) Section {
	text := i18n.LANGUAGEMAPPING
	section := Section{Title: text.ModeTitles[string(shown)]}
	var rows []i18n.KeyText
	for _, action := range actions {
		description := keymap.Current.Fill(text.DescribeAction(string(action)), text.KeyNotSet)
		if slices.Contains(modesInPopUps, shown) || shown == keymap.EverywhereMode && keymap.WorksInPopUps(action) {
			description += " [!!]"
		}
		var keys []string
		for _, key := range keysOf(action) {
			keys = append(keys, keymap.Show(key))
		}
		names := strings.Join(keys, "/")
		last := len(rows) - 1
		switch {
		case last < 0 || rows[last].Text != description:
			rows = append(rows, i18n.KeyText{Key: names, Text: description})
		case rows[last].Key == "" || names == "":
			rows[last].Key += names
		default:
			rows[last].Key += "/" + names
		}
	}
	for i := range rows {
		if rows[i].Key == "" {
			rows[i].Key = text.KeyNotSet
		}
	}
	if shown == keymap.EverywhereMode {
		section.Notes = slices.Clone(text.HelpNotes)
		if path, err := settings.ConfigFilePath(keymap.FileName); err == nil {
			section.Notes = append(section.Notes, fmt.Sprintf(text.HelpKeyFile, path))
		}
		if len(keymap.Current.Warnings) > 0 {
			section.Notes = append(section.Notes, text.HelpKeyWarnings)
		}
		rows = append(rows, text.HelpFixedKeys...)
	}
	section.Rows = rows
	return section
}
