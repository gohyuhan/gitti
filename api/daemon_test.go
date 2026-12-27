package api

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
)

type daemonRepo struct {
	t       *testing.T
	dir     string
	updates chan string
}

// newDaemonRepo starts the daemon on a repository with one commit. The periodic refreshes are off.
func newDaemonRepo(t *testing.T) *daemonRepo {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	config := settings.GittiDefaultConfigSettings
	config.FileWatcherDebounceMS = 200
	config.GitFilesActiveRefreshDurationMS = int(time.Hour / time.Millisecond)
	config.GitRemoteSyncStatusDurationMS = int(time.Hour / time.Millisecond)
	previous := settings.GITTICONFIGSETTINGS
	settings.GITTICONFIGSETTINGS = &config
	i18n.InitGittiLanguageMapping("EN")

	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := &daemonRepo{t: t, dir: dir, updates: make(chan string, 1000)}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.name", "Test")
	r.git("config", "user.email", "test@example.com")
	r.write("file", "1\n")
	r.git("add", ".")
	r.git("commit", "-qm", "first")

	executor.InitCmdExecutor(dir)
	logger := logging.InitGittiLogging(100, make(chan string, 1000), 10)
	gitDir := filepath.Join(dir, ".git")
	InitGitDaemon(gitDir, r.updates, InitGitOperations(gitDir, dir, r.updates, logger), false, make(chan string), logger)
	daemon := GITDAEMON
	daemon.Start()
	t.Cleanup(func() {
		daemon.Stop()
		r.quiet()
		GITDAEMON, settings.GITTICONFIGSETTINGS = nil, previous
	})
	r.quiet()
	return r
}

func (r *daemonRepo) git(args ...string) {
	r.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.dir
	if output, err := cmd.CombinedOutput(); err != nil {
		r.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func (r *daemonRepo) write(name string, content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, name), []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// quiet waits until the daemon has sent nothing for a while and returns the updates it sent.
func (r *daemonRepo) quiet() []string {
	var updates []string
	for {
		select {
		case update := <-r.updates:
			updates = append(updates, update)
		case <-time.After(2 * time.Second):
			return updates
		}
	}
}

func TestTheDaemonRefreshesOnlyTheFilesAfterStaging(t *testing.T) {
	r := newDaemonRepo(t)
	r.write("file", "2\n")
	r.git("update-index", "--add", "file")
	updates := r.quiet()
	if !slices.Contains(updates, git.GIT_FILES_STATUS_UPDATE) || !slices.Contains(updates, git.GIT_STATE_UPDATE) {
		t.Fatalf("staging a file sends %v", updates)
	}
	// other systems also report a change of the folder that holds the index
	if runtime.GOOS == "linux" && slices.Contains(updates, git.GIT_COMMITLOG_UPDATE) {
		t.Fatalf("staging a file reads more than the files: %v", updates)
	}
	if GITDAEMON.gitOperations.Load().GitFiles.FilesStatus()[0].IndexState != "M" {
		t.Fatal("the staged file is not known")
	}

	r.git("commit", "-qm", "second")
	updates = r.quiet()
	for _, want := range []string{git.GIT_FILES_STATUS_UPDATE, git.GIT_BRANCH_UPDATE, git.GIT_COMMITLOG_UPDATE, git.GIT_REFLOG_UPDATE, git.GIT_STASH_UPDATE, git.GIT_TAG_UPDATE} {
		if !slices.Contains(updates, want) {
			t.Errorf("a commit does not send %s", want)
		}
	}

	r.git("tag", "v1")
	if updates = r.quiet(); !slices.Contains(updates, git.GIT_TAG_UPDATE) {
		t.Errorf("a new tag sends %v", updates)
	}
}

func TestIsIndexFile(t *testing.T) {
	r := t.TempDir()
	for _, folder := range []string{"refs/heads", "worktrees/a"} {
		if err := os.MkdirAll(filepath.Join(r, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, head := range []string{"HEAD", "worktrees/a/HEAD"} {
		if err := os.WriteFile(filepath.Join(r, head), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for path, want := range map[string]bool{"index": true, "worktrees/a/index": true, "refs/heads/index": false, "HEAD": false, "index.lock": false} {
		if got := isIndexFile(filepath.Join(r, filepath.FromSlash(path))); got != want {
			t.Errorf("%s: %t", path, got)
		}
	}
}
