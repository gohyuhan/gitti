package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
)

func TestWorktreePathsShowTheirEnd(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		parent := filepath.Join(t.TempDir(), strings.Repeat("long-folder-name-", 6))
		app.git("worktree", "add", "-q", "-b", "a", filepath.Join(parent, "feature-one"))
		app.git("worktree", "add", "-q", "-b", "b", filepath.Join(parent, "feature-two"))
	})
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	for range 4 {
		if app.model.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing != constant.SHOW_WORKTREE {
			app.press(">")
		}
	}
	for _, name := range []string{"feature-one", "feature-two"} {
		if !strings.Contains(app.screen(), name) {
			t.Fatalf("%q is not on the screen:\n%s", name, app.screen())
		}
	}
}
