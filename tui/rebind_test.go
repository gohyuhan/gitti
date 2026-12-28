package tui

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/mode"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	discardPopUp "github.com/gohyuhan/gitti/tui/popup/discard"
	failurePopUp "github.com/gohyuhan/gitti/tui/popup/failure"
	interactiverebase "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"
)

type userKeys = map[keymap.Mode]map[string]string

// useKeys starts gitti with a keybinding.json.
func useKeys(t *testing.T, modes userKeys) {
	t.Helper()
	t.Cleanup(func() { keymap.Current = keymap.Default })
	loadKeys(t, filepath.Join(t.TempDir(), keymap.FileName), modes)
}

func loadKeys(t *testing.T, path string, modes userKeys) {
	t.Helper()
	data, err := json.Marshal(map[string]any{"version": 1, "modes": modes})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	i18n.InitGittiLanguageMapping("EN")
	keymap.Load(path)
}

// movedKeys gives every action of every mode one new key, and removes all default keys.
func movedKeys() (modes userKeys, newKeys map[keymap.Mode]map[keymap.Action]string) {
	modes, newKeys = userKeys{}, map[keymap.Mode]map[keymap.Action]string{}
	var free []string
	for _, modifier := range []string{"alt+", "ctrl+alt+", "meta+", "super+"} {
		for _, character := range "abcdefghijklmnopqrstuvwxyz0123456789" {
			free = append(free, modifier+string(character))
		}
	}
	for _, of := range keymap.Modes() {
		modes[of], newKeys[of] = map[string]string{}, map[keymap.Action]string{}
		for _, action := range keymap.ActionsOf(of) {
			for _, key := range keymap.Default.Keys(of, action) {
				modes[of][key] = "none"
			}
			modes[of][free[0]] = string(action)
			newKeys[of][action] = free[0]
			free = free[1:]
		}
	}
	return modes, newKeys
}

func pressMoved(app *testApp, key string) {
	app.t.Helper()
	msg := tea.KeyPressMsg{Code: rune(key[len(key)-1])}
	for modifier, mod := range map[string]tea.KeyMod{"ctrl+": tea.ModCtrl, "alt+": tea.ModAlt, "meta+": tea.ModMeta, "super+": tea.ModSuper} {
		if strings.Contains(key, modifier) {
			msg.Mod |= mod
		}
	}
	if msg.String() != key {
		app.t.Fatalf("the key %q was built as %q", key, msg.String())
	}
	app.send(msg)
	app.settle()
}

// In every panel and popup, a moved action runs with its new key and only with it.
func TestEveryActionCanBeMoved(t *testing.T) {
	modes, newKeys := movedKeys()
	useKeys(t, modes)
	if len(keymap.Current.Problems) > 0 {
		t.Fatal(keymap.Current.Problems)
	}
	app := newTestApp(t, manyCommits, func(app *testApp) {
		app.git("tag", "v1")
		app.git("remote", "add", "origin", "https://example.com/x.git")
		app.write("a.txt", "changed\n")
	})
	checked := map[keymap.Action]bool{}
	seen := map[int]bool{}
	check := func(where string) {
		t.Helper()
		// the doctor only finds the clashes of the stacks that it knows
		withoutSearch := func(stack []keymap.Mode) []keymap.Mode {
			return slices.DeleteFunc(slices.Clone(stack), func(of keymap.Mode) bool { return of == keymap.SearchResultsMode })
		}
		active := withoutSearch(mode.Active(app.model))
		stack := slices.IndexFunc(keymap.Stacks, func(stack []keymap.Mode) bool { return slices.Equal(withoutSearch(stack), active) })
		if stack < 0 {
			t.Errorf("%s: keymap.Stacks has no %q", where, active)
		}
		seen[stack] = true
		for _, active := range mode.Active(app.model) {
			for _, action := range keymap.ActionsOf(active) {
				for _, key := range keymap.Default.Keys(active, action) {
					if _, runs := mode.Resolve(keymap.Current, app.model, key); runs != "" {
						t.Errorf("%s: the old key %q still runs %q", where, key, runs)
					}
					if in, runs := mode.Resolve(keymap.Default, app.model, key); in == active && runs == action {
						newKey := newKeys[active][action]
						if _, runs := mode.Resolve(keymap.Current, app.model, newKey); runs != action {
							t.Errorf("%s: the new key %q runs %q, want %q", where, newKey, runs, action)
						}
						checked[action] = true
					}
				}
			}
		}
	}

	for _, state := range []struct {
		focus keymap.Action
		press []keymap.Action
	}{
		{keymap.FocusBranches, []keymap.Action{keymap.NextList, keymap.NextList, keymap.NextList}},
		{keymap.FocusFiles, []keymap.Action{keymap.OpenFile, keymap.EditLines, keymap.LeaveLineEditing, keymap.StartMarking, keymap.EndMarking, keymap.StartSearch, keymap.CancelQuery}},
		{keymap.FocusCommits, []keymap.Action{keymap.OpenCommitFiles, keymap.LeaveCommitFiles, keymap.NextList}},
		{keymap.FocusStashes, []keymap.Action{keymap.FocusLog}},
	} {
		pressMoved(app, newKeys[keymap.EverywhereMode][state.focus])
		check(string(state.focus))
		for _, action := range state.press {
			keys := mode.Keys(app.model, action)
			if len(keys) != 1 {
				t.Fatalf("%s: the keys of %q are %q", state.focus, action, keys)
			}
			before := app.screen()
			pressMoved(app, keys[0])
			if app.screen() == before {
				t.Errorf("%s: %q did nothing", state.focus, action)
			}
			check(string(state.focus) + " after " + string(action))
		}
	}

	press := func(action keymap.Action) {
		t.Helper()
		keys := mode.Keys(app.model, action)
		if len(keys) != 1 {
			t.Fatalf("the keys of %q are %q", action, keys)
		}
		pressMoved(app, keys[0])
	}
	checkMarking := func(where string) {
		t.Helper()
		press(keymap.StartMarking)
		check(where + ", marking")
		press(keymap.EndMarking)
	}
	// a click gives the focus to the details of every list
	for focus, lists := range map[keymap.Action]int{keymap.FocusBranches: 4, keymap.FocusCommits: 2, keymap.FocusStashes: 1, keymap.FocusLog: 1} {
		press(focus)
		for range lists {
			press(keymap.PreviousList)
		}
		for list := range lists {
			if list > 0 {
				press(keymap.NextList)
			}
			if focus == keymap.FocusLog {
				press(keymap.OpenLog)
			} else {
				app.click(app.model.Places.Details.X+3, app.model.Places.Details.Y+3)
			}
			check(fmt.Sprintf("details of %s, list %d", focus, list))
			checkMarking(fmt.Sprintf("details of %s, list %d", focus, list))
			press(keymap.LeaveDetails)
		}
	}
	press(keymap.FocusCommits)
	press(keymap.PreviousList)
	press(keymap.GoToEnd) // the first commit is the one with a file
	press(keymap.OpenCommitFiles)
	press(keymap.OpenCommitFile)
	check("details of a commit file")
	checkMarking("details of a commit file")
	press(keymap.FocusLog)
	checkMarking("log")
	press(keymap.FocusFiles)
	press(keymap.OpenFile)
	press(keymap.EditLines)
	checkMarking("line editing")

	app.model.CurrentSelectedComponent, app.model.DetailPanelParentComponent = constant.ModifiedFilesComponentPanel, ""
	for _, popUp := range everyPopUp(app) {
		app.open(popUp)
		check(popUp.name)
		if len(mode.Keys(app.model, keymap.ShowCommitDetails)) > 0 {
			press(keymap.ShowCommitDetails)
			check(popUp.name + ", details")
		}
		if len(mode.Keys(app.model, keymap.StartMarking)) > 0 {
			checkMarking(popUp.name)
		}
		app.model.PopUp = nil
	}
	for i, stack := range keymap.Stacks {
		if !seen[i] {
			t.Errorf("no state has the modes %q of keymap.Stacks", stack)
		}
	}
	for _, of := range keymap.Modes() {
		for _, action := range keymap.ActionsOf(of) {
			if !checked[action] && of != keymap.SearchResultsMode {
				t.Errorf("%s: %q was never active", of, action)
			}
		}
	}
}

func TestTheScreenShowsTheKeysOfTheUser(t *testing.T) {
	useKeys(t, userKeys{
		keymap.EverywhereMode: {"ctrl+n": "commit", "c": "none", "f2": "focus-files", "2": "none", "/": "none"},
		keymap.FilesMode:      {"x": "discard-file", "d": "none"},
		keymap.FormMode:       {"ctrl+o": "submit", "ctrl+e": "none"},
	})
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	app.resize(300, 45)
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	for _, want := range []string{"[ctrl+n] commit", "[x] discard changes", "[space] stage this change"} {
		if line := hintLine(app); !strings.Contains(line, want) {
			t.Errorf("the hint line is %q, want %q", line, want)
		}
	}
	screen := app.screen()
	if !strings.Contains(screen, "[f2] ") || strings.Contains(screen, "[2] ") || strings.Contains(screen, "[/] ") {
		t.Errorf("the titles do not show the keys of the user:\n%s", screen)
	}

	app.press("d", "c")
	app.wantNoPopUp()
	app.press("x")
	app.wantPopUp((*discardPopUp.GitDiscardConfirmPromptPopUpModel)(nil))
	app.press("esc", "space", "ctrl+n")
	app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
	if line := hintLine(app); !strings.Contains(line, "[ctrl+o] commit changes") {
		t.Errorf("the hint line of the commit popup is %q", line)
	}
	app.press("d", "o", "ctrl+o")
	app.waitFor("commit", func() bool {
		return app.git("log", "-1", "--format=%s") == "do"
	})

	app.model.PopUp = nil
	app.press("?", "/")
	app.typeText("Press `ctrl+n`")
	app.press("enter")
	if screen := app.screen(); !strings.Contains(screen, "Press `ctrl+n`") {
		t.Errorf("the guide does not show the key of the user:\n%s", screen)
	}
}

// A key that a panel uses is not shown for the action that it hides there.
func TestAHiddenKeyIsNotShown(t *testing.T) {
	app := newTestApp(t)
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("enter")
	if keys := mode.Keys(app.model, keymap.Commit); len(keys) > 0 {
		t.Errorf("the files of a commit use c, but commit has the keys %q", keys)
	}
	app.press("?")
	if screen := app.screen(); !strings.Contains(screen, "checkout this file") {
		t.Errorf("the help does not start with the focused panel:\n%s", screen)
	}
}

func TestAPrintableKeyOfAPopUpIsTextWhileTyping(t *testing.T) {
	useKeys(t, userKeys{keymap.PopupMode: {"q": "close", "y": "confirm"}})
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	app.press("c", "q", "y")
	app.wantPopUp((*commitPopUp.GitCommitPopUpModel)(nil))
	if got := app.model.PopUp.(*commitPopUp.GitCommitPopUpModel).MessageTextInput.Value(); got != "qy" {
		t.Errorf("the message is %q", got)
	}
	app.press("esc")
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.press("d", "q")
	app.wantNoPopUp()
	app.press("d", "y")
	if status := app.git("status", "--porcelain"); status != "" {
		t.Errorf("y did not confirm, the status is %q", status)
	}
}

func TestTheHelpTellsWhereToChangeTheKeys(t *testing.T) {
	useKeys(t, userKeys{keymap.EverywhereMode: {"o": "push"}})
	app := newTestApp(t)
	app.press("?")
	path, err := settings.ConfigFilePath(keymap.FileName)
	if err != nil {
		t.Fatal(err)
	}
	var notes []string // the screen wraps a long path
	for _, section := range app.model.PopUp.(*keybindingPopUp.KeybindingAndFeatureInstructionsPopUpModel).Sections {
		notes = append(notes, section.Notes...)
	}
	for _, want := range []string{fmt.Sprintf(i18n.LANGUAGEMAPPING.HelpKeyFile, path), i18n.LANGUAGEMAPPING.HelpKeyWarnings} {
		if !slices.Contains(notes, want) {
			t.Errorf("the help has the notes %q, want %q", notes, want)
		}
	}
	if screen := app.screen(); !strings.Contains(screen, "change the keys in") {
		t.Errorf("the help does not show its notes:\n%s", screen)
	}
}

func TestTheHintLineTellsHowToEndAFilter(t *testing.T) {
	app := newTestApp(t)
	app.press("F")
	if line := strings.TrimSpace(hintLine(app)); !strings.HasPrefix(line, "[enter] keep the filter | [esc] clear the filter") {
		t.Errorf("the hint line is %q", line)
	}
}

// A double click does not depend on the keys of the user.
func TestADoubleClickWorksWithMovedKeys(t *testing.T) {
	modes, _ := movedKeys()
	useKeys(t, modes)
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	x, y := app.titleRow(constant.ModifiedFilesComponentPanel)
	app.click(x+4, y+1)
	app.click(x+4, y+1)
	if got := app.model.CurrentSelectedComponent; got != constant.DetailComponentPanel {
		t.Errorf("the focus is on %q, want the details", got)
	}
}

func TestABrokenKeyFileIsReported(t *testing.T) {
	useKeys(t, userKeys{keymap.FilesMode: {"x": "explode"}})
	app := newTestApp(t, func(app *testApp) { app.write("a.txt", "changed\n") })
	app.wantPopUp((*failurePopUp.GitOperationFailedPopUpModel)(nil))
	if screen := app.screen(); !strings.Contains(screen, "keybinding.json has problems") || !strings.Contains(screen, "explode") {
		t.Errorf("the popup does not name the problem:\n%s", screen)
	}
	app.press("enter")
	app.wantNoPopUp()
	app.press("d")
	app.wantPopUp((*discardPopUp.GitDiscardConfirmPromptPopUpModel)(nil))
}

func TestABrokenKeyFileIsReportedBeforeTheSizeIsKnown(t *testing.T) {
	useKeys(t, userKeys{keymap.FilesMode: {"x": "explode"}})
	app := newTestApp(t)
	fresh := NewGittiAppModel(app.tuiChan, app.dir, "repo", app.ops, app.model.GittiLogger, make(chan string, 100), app.gitChan)
	fresh.Update(tea.BackgroundColorMsg{})
	fresh.View()
	fresh.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	if content := fresh.View().Content; !strings.Contains(content, "explode") {
		t.Error("the problem is not shown")
	}
}

// Whatever file gitti accepts, the user can leave every popup, search and filter.
func TestNoAcceptedFileTrapsTheUser(t *testing.T) {
	app := newTestApp(t, manyCommits)
	t.Cleanup(func() { keymap.Current = keymap.Default })
	path := filepath.Join(t.TempDir(), keymap.FileName)
	random := rand.New(rand.NewPCG(1, 2))
	keys := []string{"enter", "esc", "tab", "space", "x", "q", "/", "n", "v", "ctrl+e", "ctrl+q", "ctrl+o", "up", "d", "alt+x"}
	popUps := everyPopUp(app)
	accepted := 0
	for range 800 {
		modes := userKeys{}
		for range 1 + random.IntN(6) {
			all := keymap.Modes()
			of := all[random.IntN(len(all))]
			actions := append(keymap.ActionsOf(of), "none", "none")
			if modes[of] == nil {
				modes[of] = map[string]string{}
			}
			modes[of][keys[random.IntN(len(keys))]] = string(actions[random.IntN(len(actions))])
		}
		loadKeys(t, path, modes)
		if len(keymap.Current.Problems) > 0 {
			continue
		}
		accepted++
		popUp := popUps[accepted%len(popUps)]
		popUp.open(app.model)
		if len(mode.Keys(app.model, keymap.Close)) == 0 {
			t.Fatalf("%s cannot be closed with %v", popUp.name, modes)
		}
		for _, action := range []keymap.Action{keymap.Confirm, keymap.Submit} {
			if app.model.PopUp.Actions()[action] != nil && len(mode.Keys(app.model, action)) == 0 {
				t.Fatalf("%s: %q has no key with %v", popUp.name, action, modes)
			}
		}
		app.model.PopUp = nil
		app.model.IsPanelFiltering.Store(true)
		for _, action := range []keymap.Action{keymap.KeepQuery, keymap.CancelQuery} {
			if len(mode.Keys(app.model, action)) == 0 {
				t.Fatalf("%q has no key with %v", action, modes)
			}
		}
		app.model.IsPanelFiltering.Store(false)
	}
	if accepted < 100 {
		t.Errorf("only %d files were accepted", accepted)
	}
}

func TestEnterWithoutSelectedCommitsKeepsTheSquashPopUp(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.open(popUpCase{"squash", interactiverebase.InitInteractiveRebaseFixupSquashSelectionPopUpModel})
	app.press("enter")
	app.wantPopUp((*interactiverebase.InteractiveRebaseFixupSquashSelectionPopUpModel)(nil))
}

func TestEveryActionAndModeHasAText(t *testing.T) {
	for _, code := range i18n.SUPPORTED_LANGUAGE_CODE {
		i18n.InitGittiLanguageMapping(code)
		for _, of := range keymap.Modes() {
			isShownInHelp := !slices.Contains([]keymap.Mode{keymap.MergeMode, keymap.CherryPickMode, keymap.RebaseMode}, of)
			if isShownInHelp && i18n.LANGUAGEMAPPING.ModeTitles[string(of)] == "" {
				t.Errorf("%s: the mode %q has no title", code, of)
			}
			for _, action := range keymap.ActionsOf(of) {
				if i18n.LANGUAGEMAPPING.DescribeAction(string(action)) == "" {
					t.Errorf("%s: the action %q has no text", code, action)
				}
			}
		}
	}
	i18n.InitGittiLanguageMapping("EN")
}
