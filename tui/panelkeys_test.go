package tui

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/movement"
	"github.com/gohyuhan/gitti/tui/interaction/panel"
	"github.com/gohyuhan/gitti/tui/types"
)

func keysOfHint(hint string) []string {
	match := regexp.MustCompile(`^\[([^\]]+|\])\]`).FindStringSubmatch(hint)
	if match == nil {
		return nil
	}
	if match[1] == "/" {
		return []string{"/"}
	}
	return strings.Split(match[1], "/")
}

func actsInPanel(app *testApp, key string) bool {
	arrows := map[string]string{"↑": "up", "↓": "down", "←": "left", "→": "right"}
	if arrow, ok := arrows[key]; ok {
		key = arrow
	}
	if _, isMove := movement.OfKey(key); isMove {
		return true
	}
	return slices.ContainsFunc(panel.KeysOf(app.model), func(keys types.Keys) bool { return keys[key] != nil })
}

// The hint line of a panel names no key that does nothing there.
func TestEveryPanelHandlesTheKeysOfItsHints(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.git("tag", "v1")
		app.git("remote", "add", "origin", "https://example.com/x.git")
		app.git("branch", "other")
		app.write("stashed.txt", "x\n")
		app.git("add", ".")
		app.git("stash")
		app.write("a.txt", "changed\n")
		app.write("new.txt", "new\n")
	})
	check := func(where string) {
		t.Helper()
		for _, hint := range strings.Split(strings.TrimSpace(hintLine(app)), " | ") {
			for _, key := range keysOfHint(hint) {
				if !actsInPanel(app, key) {
					t.Errorf("%s: the key %q of the hint %q does nothing", where, key, hint)
				}
			}
		}
	}
	app.resize(400, 45)
	for _, component := range constant.ComponentPanelNavigationList[1:] {
		app.selectPanel(component)
		app.settle()
		for range 4 {
			check(component)
			app.press("down")
			check(component)
			app.press(">")
		}
	}
	app.selectPanel(constant.CommitLogOrRefLogComponentPanel)
	app.press("<", "enter")
	check("commit files")
	app.press("enter")
	check("details of a commit file")
	app.press("/")
	check("log")
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.press("enter")
	check("details of a file")
	app.press("L")
	check("line editing")
}
