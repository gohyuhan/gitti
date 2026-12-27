package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/services"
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

func TestSwitchToAnotherWorktree(t *testing.T) {
	var other string
	app := newTestApp(t, func(app *testApp) {
		other = filepath.Join(t.TempDir(), "other")
		app.git("worktree", "add", "-q", "-b", "other-branch", other)
		app.git("config", "extensions.worktreeConfig", "true")
		app.git("-C", other, "config", "--worktree", "commit.gpgsign", "true")
	})
	home := app.model.RepoPath
	t.Chdir(home) // leaves the other worktree at the end: Windows cannot delete the current folder
	app.selectPanel(constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel)
	for app.model.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing != constant.SHOW_WORKTREE {
		app.press(">")
	}
	app.press("down")
	app.send(keyPress(t, "enter"))
	if app.model.RepoPath != home {
		t.Fatal("the switch did not wait for git")
	}
	app.settle()
	if filepath.Base(app.model.RepoPath) != "other" || !app.model.GitCommitRequireSigning {
		t.Fatalf("gitti is in %q, signing %t", app.model.RepoPath, app.model.GitCommitRequireSigning)
	}
	folder, _ := os.Getwd()
	if filepath.Base(folder) != "other" {
		t.Fatalf("the current folder is %q", folder)
	}
}

func TestAWorktreeThatIsGoneChangesNothing(t *testing.T) {
	app := newTestApp(t)
	home := app.model.RepoPath
	services.SwitchWorktreeService(app.model, filepath.Join(t.TempDir(), "gone"))
	app.settle()
	if app.model.RepoPath != home || !strings.Contains(app.screen(), "fail to switch to the worktree") {
		t.Fatalf("gitti is in %q:\n%s", app.model.RepoPath, app.screen())
	}
}
