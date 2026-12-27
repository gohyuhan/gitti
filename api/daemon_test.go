package api

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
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

func (repo *daemonRepo) git(args ...string) {
	repo.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = repo.dir
	if output, err := cmd.CombinedOutput(); err != nil {
		repo.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
}

func (repo *daemonRepo) write(name string, content string) {
	repo.t.Helper()
	if err := os.WriteFile(filepath.Join(repo.dir, name), []byte(content), 0o644); err != nil {
		repo.t.Fatal(err)
	}
}

// quiet waits until the daemon has sent nothing for a while and returns the updates it sent.
func (repo *daemonRepo) quiet() []string {
	var updates []string
	for {
		select {
		case update := <-repo.updates:
			updates = append(updates, update)
		case <-time.After(time.Second):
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
	for _, want := range []string{git.GIT_FILES_STATUS_UPDATE, git.GIT_BRANCH_UPDATE, git.GIT_COMMITLOG_UPDATE, git.GIT_REFLOG_UPDATE, git.GIT_WORKTREE_UPDATE} {
		if !slices.Contains(updates, want) {
			t.Errorf("a commit does not send %s", want)
		}
	}

	if runtime.GOOS == "linux" && (slices.Contains(updates, git.GIT_TAG_UPDATE) || slices.Contains(updates, git.GIT_STASH_UPDATE)) {
		t.Errorf("a commit reads the tags or the stashes: %v", updates)
	}

	r.git("tag", "v1")
	if updates = r.quiet(); !slices.Contains(updates, git.GIT_TAG_UPDATE) {
		t.Errorf("a new tag sends %v", updates)
	} else if runtime.GOOS == "linux" && slices.Contains(updates, git.GIT_COMMITLOG_UPDATE) {
		t.Errorf("a new tag reads the commit log: %v", updates)
	}
}

// panelData reads what the panels show from operations.
func panelData(operations *GitOperations) map[string]any {
	return map[string]any{
		"files": operations.GitFiles.FilesStatus(), "state": operations.GitStateUniversalUtils.GetCurrentGitState(),
		"branches": operations.GitBranch.AllBranches(), "current branch": operations.GitBranch.CurrentCheckOut(),
		"remote branches": operations.GitBranch.RemoteBranches(), "sync": operations.GitRemote.RemoteSyncStatus(),
		"upstream": operations.GitRemote.CurrentBranchUpStream(), "remotes": operations.GitRemote.Remote(),
		"commits": operations.GitCommitLog.GitCommitLogOutput(), "reflog": operations.GitRefLog.RefLog(),
		"stashes": operations.GitStash.AllStash(), "tags": operations.GitTag.AllTag(), "worktrees": operations.GitWorktree.AllWorktree(),
	}
}

func TestTheDaemonNoticesBranchChanges(t *testing.T) {
	r := newDaemonRepo(t)
	remote := filepath.Join(t.TempDir(), "remote.git")
	r.checkAfterEach([][]string{
		{"init", "-q", "--bare", remote},
		{"remote", "add", "origin", remote},
		{"push", "-q", "-u", "origin", "main"},
		{"commit", "-q", "--allow-empty", "-m", "ahead"},
		{"branch", "folder/other"},
		{"push", "-q", "origin", "folder/other"},
		{"fetch", "-q", "origin"},
		{"pack-refs", "--all"},
		{"branch", "-D", "folder/other"},
		{"branch", "-m", "main", "renamed"},
		{"config", "remote.origin.url", "elsewhere"},
		{"remote", "remove", "origin"},
	})
}

func TestTheDaemonNoticesHistoryChanges(t *testing.T) {
	r := newDaemonRepo(t)
	r.checkAfterEach([][]string{
		{"commit", "-q", "--allow-empty", "-m", "second"},
		{"tag", "v1"},
		{"checkout", "-q", "v1"},
		{"tag", "-d", "v1"},
		{"checkout", "-q", "-b", "side", "HEAD~1"},
		{"commit", "-q", "--allow-empty", "-m", "side"},
		{"merge", "-q", "--no-commit", "--no-ff", "main"},
		{"merge", "--abort"},
		{"rebase", "-q", "main"},
		{"reset", "-q", "--soft", "HEAD~1"},
	})
}

func TestTheDaemonNoticesWorktreeAndStashChanges(t *testing.T) {
	r := newDaemonRepo(t)
	worktree := filepath.Join(t.TempDir(), "linked")
	r.checkAfterEach([][]string{
		{"worktree", "add", "-q", "-b", "side", worktree},
		{"-C", worktree, "commit", "-q", "--allow-empty", "-m", "linked"},
		{"worktree", "lock", worktree},
		{"worktree", "remove", "-f", "-f", worktree},
		{"stash", "push", "-q", "-u"},
		{"stash", "drop", "-q"},
	})
}

// checkAfterEach runs the git commands and compares what the daemon knows after each of them with a
// fresh read of the repository.
func (repo *daemonRepo) checkAfterEach(steps [][]string) {
	repo.t.Helper()
	gitDir := filepath.Join(repo.dir, ".git")
	for _, step := range steps {
		if step[0] == "stash" && step[1] == "push" {
			repo.write("untracked", "new")
		}
		repo.git(step...)
		repo.quiet()
		fresh := InitGitOperations(gitDir, repo.dir, make(chan string, 100), GITDAEMON.gittiLogger)
		fresh.GitFiles.GetGitFilesStatus()
		fresh.GitStateUniversalUtils.CheckCurrentGitState()
		fresh.GitBranch.GetLatestBranchesInfo()
		fresh.GitBranch.GetLatestRemoteBranchesInfo()
		fresh.GitRemote.GetLatestRemoteSyncStatusAndUpstream(false, false)
		fresh.GitRemote.CheckRemoteExist(true)
		fresh.GitCommitLog.GetCommitLogs()
		fresh.GitRefLog.GetLatestRefLog()
		fresh.GitStash.GetLatestStashInfo()
		fresh.GitTag.GetLatestGitTag()
		fresh.GitWorktree.GetLatestWorktreeInfos()
		shown := panelData(GITDAEMON.gitOperations.Load())
		for name, want := range panelData(fresh) {
			// the versions of a file include times, which only matter for its diff
			if got := shown[name]; name != "files" && !reflect.DeepEqual(got, want) || name == "files" && reflect.ValueOf(got).Len() != reflect.ValueOf(want).Len() {
				repo.t.Errorf("after git %v the %s are\n%v\nwant\n%v", step, name, got, want)
			}
		}
	}
}

func TestTheDaemonKeepsUpWithManyNewFolders(t *testing.T) {
	r := newDaemonRepo(t)
	heads := filepath.Join(".git", "refs", "heads")
	for i := range 300 {
		if err := os.MkdirAll(filepath.Join(r.dir, heads, fmt.Sprintf("folder%d", i), "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r.quiet()
	r.git("commit", "-q", "--allow-empty", "-m", "after the folders")
	r.git("branch", "folder299/sub/branch")
	r.quiet()
	operations := GITDAEMON.gitOperations.Load()
	if commits := operations.GitCommitLog.GitCommitLogOutput(); len(commits) != 2 {
		t.Errorf("the daemon knows %d commits, want 2", len(commits))
	}
	if branches := operations.GitBranch.AllBranches(); len(branches) != 1 {
		t.Errorf("the daemon knows the branches %v, want the one in a new folder", branches)
	}
}

func TestLostEventsReadEverythingAgain(t *testing.T) {
	r := newDaemonRepo(t)
	GITDAEMON.watcher.Errors <- fsnotify.ErrEventOverflow
	updates := r.quiet()
	for _, want := range []string{git.GIT_FILES_STATUS_UPDATE, git.GIT_COMMITLOG_UPDATE, git.GIT_TAG_UPDATE, git.GIT_STASH_UPDATE, git.GIT_REMOTE_UPDATE} {
		if !slices.Contains(updates, want) {
			t.Errorf("%s is not sent: %v", want, updates)
		}
	}
}

func TestAChangeReadsOnlyWhatDependsOnIt(t *testing.T) {
	gd := &GitDaemon{mainGitRepoPath: filepath.FromSlash("/repo/.git")}
	head := []*refresher{&gd.files, &gd.branches, &gd.remoteSync, &gd.commitLog, &gd.refLog, &gd.worktrees}
	for path, want := range map[string][]*refresher{
		"index": {&gd.files}, "worktrees/a/index": {&gd.files}, "modules/sub/HEAD": {&gd.files}, "MERGE_HEAD": {&gd.files},
		"HEAD": head, "refs/heads/index": head, "refs/heads/refs/tags/x": head, "worktrees/a/HEAD": head,
		"refs/tags/v1": {&gd.tags, &gd.branches}, "refs/tags": {&gd.tags, &gd.branches},
		"refs/remotes/origin/main": {&gd.remoteSync}, "refs/stash": {&gd.stashes}, "logs/HEAD": {&gd.refLog}, "logs/refs/heads/main": nil,
		"config": gd.allParts(), "packed-refs": gd.allParts(), "refs": gd.allParts(), "": gd.allParts(), "reftable/tables.list": gd.allParts(),
		"worktrees/a": gd.allParts(), "worktrees/a/locked": gd.allParts(), "HEADS": gd.allParts(), "refs/tagsold/x": gd.allParts(),
	} {
		if got := gd.partsThatDependOn(filepath.Join(gd.mainGitRepoPath, filepath.FromSlash(path))); !slices.Equal(got, want) {
			t.Errorf("%q reads %d parts, want %d", path, len(got), len(want))
		}
	}
}
