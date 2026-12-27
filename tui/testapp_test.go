package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
)

// testApp is the whole TUI on a scratch repository, without a terminal and without the daemon:
// refresh reads the repository, press and send deliver input, and screen returns what the user
// sees.
type testApp struct {
	*GittiAppModel
	t       *testing.T
	dir     string
	ops     *api.GitOperations
	gitChan chan string
	tuiChan chan interface{}
	logChan chan string
}

// newTestApp starts the TUI at 140x45 on a repository with one commit ("a.txt") on main. The
// setup functions change the repository before the TUI reads it.
func newTestApp(t *testing.T, setup ...func(app *testApp)) *testApp {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_EDITOR", "true")
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "Test")
		t.Setenv("GIT_"+who+"_EMAIL", "test@example.com")
	}

	config := settings.GittiDefaultConfigSettings
	previousConfig := settings.GITTICONFIGSETTINGS
	settings.GITTICONFIGSETTINGS = &config
	t.Cleanup(func() { settings.GITTICONFIGSETTINGS = previousConfig })
	i18n.InitGittiLanguageMapping("EN")

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	app := &testApp{
		t: t, dir: dir,
		gitChan: make(chan string, 1000), tuiChan: make(chan interface{}, 1000), logChan: make(chan string, 1000),
	}
	app.git("init", "-q", "-b", "main")
	app.commit("a.txt", "a\n", "first commit")
	for _, change := range setup {
		change(app)
	}

	executor.InitCmdExecutor(dir)
	logger := logging.InitGittiLogging(100, app.logChan, 10)
	app.ops = api.InitGitOperations(filepath.Join(dir, ".git"), dir, app.gitChan, logger)
	app.GittiAppModel = NewGittiAppModel(app.tuiChan, dir, "repo", app.ops, logger, make(chan string, 100), app.gitChan)
	t.Cleanup(app.finishBackgroundWork)
	app.send(tea.WindowSizeMsg{Width: 140, Height: 45})
	app.refresh()
	return app
}

// isWorkingInBackground reports whether a goroutine of the app still runs.
func (app *testApp) isWorkingInBackground() bool {
	stacks := make([]byte, 1<<20)
	all := string(stacks[:runtime.Stack(stacks, true)])
	return strings.Contains(all, "gitti/tui/services.") || strings.Contains(all, "gitti/api/")
}

// finishBackgroundWork waits for the goroutines of the app, which read the settings, the language
// and the repository that the next test replaces.
func (app *testApp) finishBackgroundWork() {
	if cancel := app.model.DetailComponentPanelInfoFetchCancelFunc; cancel != nil {
		cancel()
	}
	for deadline := time.Now().Add(20 * time.Second); app.isWorkingInBackground(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			app.t.Error("the app still works in the background")
			return
		}
	}
	// shows the race detector that the last fetch has ended
	app.model.IsDetailComponentPanelInfoFetchProcessing.Load()
}

func (app *testApp) git(args ...string) string {
	app.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = app.dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		app.t.Fatalf("git %v failed: %v: %s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func (app *testApp) write(name string, content string) {
	app.t.Helper()
	path := filepath.Join(app.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		app.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		app.t.Fatal(err)
	}
}

func (app *testApp) commit(name string, content string, message string) {
	app.t.Helper()
	app.write(name, content)
	app.git("add", "--", name)
	app.git("commit", "-q", "-m", message)
}

// refresh does what the daemon does after a change of the repository.
// manyCommits adds empty commits named "<branch> 00", "<branch> 01" and so on with a single git call.
func (app *testApp) manyCommits(branch string, count int) {
	app.t.Helper()
	var commits strings.Builder
	for i := range count {
		message := fmt.Sprintf("%s %02d", branch, i)
		fmt.Fprintf(&commits, "commit refs/heads/%s\ncommitter Tester <tester@example.com> %d +0000\ndata %d\n%s\n", branch, 1700000000+i, len(message), message)
		if i == 0 {
			fmt.Fprintf(&commits, "from refs/heads/%s^0\n", branch)
		}
	}
	cmd := exec.Command("git", "fast-import", "--quiet")
	cmd.Dir = app.dir
	cmd.Stdin = strings.NewReader(commits.String())
	if output, err := cmd.CombinedOutput(); err != nil {
		app.t.Fatalf("git fast-import: %v\n%s", err, output)
	}
}

func (app *testApp) refresh() {
	app.t.Helper()
	app.ops.GitFiles.GetGitFilesStatus()
	app.ops.GitStateUniversalUtils.CheckCurrentGitState()
	app.ops.GitBranch.GetLatestBranchesInfo()
	app.ops.GitBranch.GetLatestRemoteBranchesInfo()
	app.ops.GitRemote.CheckRemoteExist(true)
	app.ops.GitRemote.GetLatestRemoteSyncStatusAndUpstream(false, false)
	app.ops.GitCommitLog.GetCommitLogs()
	app.ops.GitRefLog.GetLatestRefLog()
	app.ops.GitStash.GetLatestStashInfo()
	app.ops.GitTag.GetLatestGitTag()
	app.ops.GitWorktree.GetLatestWorktreeInfos()
	for _, event := range []string{
		git.GIT_BRANCH_UPDATE, git.GIT_TAG_UPDATE, git.GIT_REMOTE_UPDATE, git.GIT_WORKTREE_UPDATE,
		git.GIT_FILES_STATUS_UPDATE, git.GIT_STATE_UPDATE, git.GIT_COMMITLOG_UPDATE, git.GIT_REFLOG_UPDATE,
		git.GIT_STASH_UPDATE, git.GIT_REMOTE_SYNC_STATUS_AND_UPSTREAM_UPDATE,
	} {
		app.send(GitUpdateMsg(event))
	}
	app.settle()
}

func (app *testApp) send(msg tea.Msg) tea.Cmd {
	_, cmd := app.Update(msg)
	return cmd
}

// press sends keys by the names that KeyPressMsg.String returns, e.g. "s", "S", "ctrl+s", "enter".
func (app *testApp) press(keys ...string) {
	app.t.Helper()
	for _, key := range keys {
		app.send(keyPress(app.t, key))
		app.settle()
	}
}

func keyPress(t *testing.T, name string) tea.KeyPressMsg {
	t.Helper()
	specialKeys := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "backspace": tea.KeyBackspace,
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
	}
	msg := tea.KeyPressMsg{}
	base := name
	if rest, found := strings.CutPrefix(base, "ctrl+"); found {
		base, msg.Mod = rest, tea.ModCtrl
	} else if rest, found := strings.CutPrefix(base, "shift+"); found {
		base, msg.Mod = rest, tea.ModShift
	}
	if code, isSpecial := specialKeys[base]; isSpecial {
		msg.Code = code
	} else if base == "space" {
		msg.Code, msg.Text = tea.KeySpace, " "
	} else {
		msg.Code = []rune(base)[0]
		if msg.Mod == 0 {
			msg.Text = base
		}
	}
	if msg.String() != name {
		t.Fatalf("the key %q was built as %q", name, msg.String())
	}
	return msg
}

// settle delivers the events of the background work until no git operation runs and none came for
// a while.
func (app *testApp) settle() {
	quiet := 30 * time.Millisecond
	for {
		var msg tea.Msg
		select {
		case event := <-app.gitChan:
			msg = GitUpdateMsg(event)
		case event := <-app.logChan:
			msg = GitUpdateMsg(event)
		case msg = <-app.tuiChan:
		case <-time.After(quiet):
			if app.ops.GitProcessLock.IsLocked() || app.isWorkingInBackground() {
				continue
			}
			return
		}
		app.send(msg)
	}
}

// waitFor settles until done returns true, and fails the test after 10 seconds.
func (app *testApp) waitFor(what string, done func() bool) {
	app.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); {
		if time.Now().After(deadline) {
			app.t.Fatalf("no %s after 10 seconds, the screen is:\n%s", what, app.screen())
		}
		app.settle()
	}
}

func (app *testApp) screen() string {
	return ansi.Strip(app.View().Content)
}

func (app *testApp) wantPopUp(want string) {
	app.t.Helper()
	if got := app.model.PopUpType; got != want || app.model.ShowPopUp.Load() != (want != constant.NoPopUp) {
		app.t.Fatalf("the open popup is %q (shown: %t), want %q", got, app.model.ShowPopUp.Load(), want)
	}
}

// selectPanel focuses a left panel by its component name.
func (app *testApp) selectPanel(component string) *types.GittiModel {
	app.t.Helper()
	index := slices.Index(constant.ComponentPanelNavigationList, component)
	if index < 1 {
		app.t.Fatalf("unknown panel %q", component)
	}
	if app.model.CurrentSelectedComponent != component {
		app.press(string(rune('0' + index)))
	}
	return app.model
}
