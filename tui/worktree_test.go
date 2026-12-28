package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/gohyuhan/gitti/executor"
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

// Two switches can end in any order: the last choice of the user counts.
func TestTheLastChosenWorktreeWins(t *testing.T) {
	folders := map[string]string{}
	app := newTestApp(t, func(app *testApp) {
		for _, name := range []string{"one", "two"} {
			folders[name] = filepath.Join(t.TempDir(), name)
			app.git("worktree", "add", "-q", "-b", "branch-"+name, folders[name])
		}
	})
	t.Chdir(app.model.RepoPath)

	services.SwitchWorktreeService(app.model, folders["one"])
	readOne := <-app.tuiChan
	services.SwitchWorktreeService(app.model, folders["two"])
	app.send((<-app.tuiChan).(tea.Msg))
	app.settle()
	app.press("c")
	popUp := app.model.PopUp
	app.send(readOne.(tea.Msg))
	app.settle()

	folder, _ := os.Getwd()
	branch, err := executor.GittiCmdExecutor.RunGitCmd([]string{"branch", "--show-current"}, false).Output()
	if filepath.Base(app.model.RepoPath) != "two" || filepath.Base(folder) != "two" || err != nil || strings.TrimSpace(string(branch)) != "branch-two" {
		t.Fatalf("gitti shows %q, works in %q and git is on %q", app.model.RepoPath, folder, branch)
	}
	if popUp == nil || app.model.PopUp != popUp {
		t.Fatal("the commit popup was closed")
	}

	// a failure of the older switch is no news either
	services.SwitchWorktreeService(app.model, filepath.Join(t.TempDir(), "gone"))
	readGone := <-app.tuiChan
	services.SwitchWorktreeService(app.model, folders["one"])
	app.send(readGone.(tea.Msg))
	if strings.Contains(app.screen(), "fail to switch") {
		t.Fatal("the failure of the older switch is shown")
	}
	app.settle()
	if filepath.Base(app.model.RepoPath) != "one" {
		t.Fatalf("gitti shows %q", app.model.RepoPath)
	}
}
