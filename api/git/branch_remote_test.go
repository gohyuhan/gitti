package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func remoteBranchNames(gb *GitBranch) []string {
	var names []string
	for _, b := range gb.RemoteBranches() {
		names = append(names, b.BranchName)
	}
	return names
}

// Only the origin/HEAD alias must be skipped, not branches whose name contains "HEAD".
func TestGetLatestRemoteBranchesInfoKeepsBranchesNamedHead(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	remoteDir := filepath.Join(t.TempDir(), "remote.git")
	r.git("init", "-q", "--bare", remoteDir)
	r.git("remote", "add", "origin", remoteDir)
	r.git("branch", "HEADER-fix")
	r.git("branch", "feature/HEAD")
	r.git("push", "-q", "origin", "main", "HEADER-fix", "feature/HEAD")
	r.git("remote", "set-head", "origin", "main")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GetLatestRemoteBranchesInfo()
	got := remoteBranchNames(gb)
	want := []string{"origin/HEADER-fix", "origin/feature/HEAD", "origin/main"}
	if !slices.Equal(got, want) {
		t.Fatalf("expected remote branches %v, got %v", want, got)
	}
}

// A failed checkout must not leave the user's changes hidden in a stash.
func TestGitSwitchBranchRestoresChangesWhenCheckoutFails(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("branch", "feat")
	r.git("worktree", "add", "-q", filepath.Join(t.TempDir(), "wt"), "feat")
	r.write("a.txt", "dirty\n")
	r.write("new.txt", "untracked\n")
	r.git("stash", "push", "-q", "-m", "older unrelated stash", "--", "a.txt")
	r.write("a.txt", "dirty\n")

	gb := InitGitBranch(r.lock, true, r.logger)
	if _, ok := gb.GitSwitchBranch("feat", false); ok {
		t.Fatalf("expected switching to a branch checked out in another worktree to fail")
	}
	status := r.git("status", "--porcelain")
	if !strings.Contains(status, "M a.txt") || !strings.Contains(status, "?? new.txt") {
		t.Fatalf("changes were not restored after failed switch, status:\n%s", status)
	}
	if stashes := r.git("stash", "list"); strings.Count(stashes, "\n")+1 != 1 || !strings.Contains(stashes, "older unrelated stash") {
		t.Fatalf("unexpected stash list after failed switch:\n%s", stashes)
	}
}

func TestGitRenameBranchUnbornRepo(t *testing.T) {
	r := newTestRepo(t)
	gb := InitGitBranch(r.lock, true, r.logger)
	if isRenamed, err := gb.GitRenameBranch("main", "renamed"); !isRenamed || err != nil {
		t.Fatalf("expected renaming the unborn branch to report success")
	}
	if head := r.git("symbolic-ref", "HEAD"); head != "refs/heads/renamed" {
		t.Fatalf("expected HEAD on refs/heads/renamed, got %s", head)
	}
}

func TestGetLatestBranchesInfoOrphanBranch(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("checkout", "-q", "--orphan", "orphan")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GetLatestBranchesInfo()
	if current := gb.CurrentCheckOut(); current.BranchName != "orphan" || !current.IsCheckedOut {
		t.Fatalf("expected current branch orphan, got %+v", current)
	}
	if !gb.IsRepoUnborn() {
		t.Fatalf("expected orphan branch to be treated as unborn")
	}
	gb.GitCreateNewBranch("newb")
	if head := r.git("symbolic-ref", "HEAD"); head != "refs/heads/newb" {
		t.Fatalf("expected unborn branch renamed to newb, got %s", head)
	}
}

// A tag that shares its name with a branch must still push and delete on the remote.
func TestGitPushAndDeleteTagSharingBranchName(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	remoteDir := filepath.Join(t.TempDir(), "remote.git")
	r.git("init", "-q", "--bare", remoteDir)
	r.git("remote", "add", "origin", remoteDir)
	r.git("branch", "release")
	r.git("tag", "release")
	r.git("push", "-q", "origin", "refs/heads/release")

	gt := InitGitTag(make(chan string, 1000), r.lock, r.logger)
	if status := gt.GitPushTag(context.Background(), "origin", "release", TAGPUSH); status != 0 {
		t.Fatalf("push tag failed with %d: %v", status, gt.PushTagOutput())
	}
	if out := r.git("ls-remote", "--tags", "origin"); !strings.Contains(out, "refs/tags/release") {
		t.Fatalf("tag not on remote: %s", out)
	}
	if out, ok := gt.GitDeleteTag(context.Background(), "origin", "release", TAGDELETEREMOTE); !ok {
		t.Fatalf("delete remote tag failed: %v", out)
	}
	out := r.git("ls-remote", "origin")
	if strings.Contains(out, "refs/tags/release") || !strings.Contains(out, "refs/heads/release") {
		t.Fatalf("expected only the remote tag deleted, ls-remote:\n%s", out)
	}
}

func TestCheckRemoteExistKeepsUrlWithSpaceAndOrder(t *testing.T) {
	r := newTestRepo(t)
	spaced := filepath.Join(t.TempDir(), "my remote.git")
	r.git("init", "-q", "--bare", spaced)
	r.git("remote", "add", "zeta", spaced)
	r.git("remote", "add", "alpha", spaced)
	r.git("remote", "add", "mid", "https://example.com/x.git")

	gr := InitGitRemote(make(chan string, 1000), r.lock, r.logger)
	for i := 0; i < 10; i++ {
		if !gr.CheckRemoteExist(true) {
			t.Fatalf("expected remotes")
		}
		var names []string
		for _, remote := range gr.Remote() {
			names = append(names, remote.Name)
			if remote.Name != "mid" && remote.Url != spaced {
				t.Fatalf("remote %s url mangled: %q", remote.Name, remote.Url)
			}
			if !remote.Fetch || !remote.Push {
				t.Fatalf("remote %s lost fetch/push flags: %+v", remote.Name, remote)
			}
		}
		if !slices.Equal(names, []string{"alpha", "mid", "zeta"}) {
			t.Fatalf("unexpected remote order %v", names)
		}
		if len(gr.FetchRemote()) != 3 || len(gr.PushRemote()) != 3 {
			t.Fatalf("expected 3 fetch and push remotes")
		}
	}
}

func TestIsValidGitRemoteURL(t *testing.T) {
	valid := []string{
		"https://github.com/user/repo.git",
		"http://example.com/repo",
		"ssh://git@host/x.git",
		"ssh://git@host:2222/x.git",
		"git://host/x.git",
		"file:///srv/repo.git",
		"/srv/repo.git",
		"../other",
		"./other",
		"~/repos/x.git",
		"host:user/repo",
		"git@github.com:user/repo.git",
		"git@host:~user/repo",
		`C:\repos\x.git`,
	}
	invalid := []string{"", "   ", "http://", "origin", "ht tp://x/y", "git@host:", "://x",
		" https://github.com/a/b.git", "git@github.com:a/b.git ", "-oProxyCommand=x:repo", "ext::sh -c touch% /tmp/x", "fd::3", "EXT::sh -c x", "Fd::3"}
	for _, remote := range valid {
		if !isValidGitRemoteURL(remote) {
			t.Errorf("expected %q to be valid", remote)
		}
	}
	for _, remote := range invalid {
		if isValidGitRemoteURL(remote) {
			t.Errorf("expected %q to be invalid", remote)
		}
	}
}

func TestGitSetRemoteAsTrackingUpstream(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	remoteDir := filepath.Join(t.TempDir(), "remote.git")
	r.git("init", "-q", "--bare", remoteDir)
	r.git("remote", "add", "origin", remoteDir)
	r.git("push", "-q", "origin", "main")
	r.git("branch", "not-pushed")

	gr := InitGitRemote(make(chan string, 1000), r.lock, r.logger)
	gr.GitSetRemoteAsTrackingUpstream("origin", "main")
	if upstream := r.git("rev-parse", "--abbrev-ref", "main@{u}"); upstream != "origin/main" {
		t.Fatalf("expected origin/main upstream, got %q", upstream)
	}

	// the remote branch does not exist yet: tracking config is written so the next push goes there
	gr.GitSetRemoteAsTrackingUpstream("origin", "not-pushed")
	if remote := r.git("config", "branch.not-pushed.remote"); remote != "origin" {
		t.Fatalf("expected branch.not-pushed.remote=origin, got %q", remote)
	}
	if merge := r.git("config", "branch.not-pushed.merge"); merge != "refs/heads/not-pushed" {
		t.Fatalf("expected branch.not-pushed.merge=refs/heads/not-pushed, got %q", merge)
	}
	r.git("checkout", "-q", "not-pushed")
	r.git("push", "-q")
	if out := r.git("ls-remote", "origin", "refs/heads/not-pushed"); out == "" {
		t.Fatalf("expected plain git push to publish not-pushed")
	}
}

func TestGitAddRemoteStoresTrimmedUrl(t *testing.T) {
	r := newTestRepo(t)
	gr := InitGitRemote(make(chan string, 1000), r.lock, r.logger)
	if _, status := gr.GitAddRemote(context.Background(), "o", "  https://github.com/a/b.git \t"); status != 0 {
		t.Fatalf("expected add remote to succeed, got %d", status)
	}
	// read the stored value raw: the test helper trims git's output
	raw, err := exec.Command("git", "-C", r.dir, "config", "--get", "remote.o.url").Output()
	if err != nil || string(raw) != "https://github.com/a/b.git\n" {
		t.Fatalf("expected the trimmed url stored, got %q (%v)", raw, err)
	}
}

func TestGitSetRemoteAsTrackingUpstreamRefusesDetachedHead(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("tag", "v1")
	r.git("remote", "add", "origin", filepath.Join(t.TempDir(), "remote.git"))
	r.git("checkout", "-q", "v1")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GetLatestBranchesInfo()
	gr := InitGitRemote(make(chan string, 1000), r.lock, r.logger)
	gr.GitSetRemoteAsTrackingUpstream("origin", gb.CurrentCheckOut().BranchName)
	if out, _ := r.gitErr("config", "--get-regexp", "^branch\\."); out != "" {
		t.Fatalf("expected no branch config for a detached HEAD, got %q", out)
	}
}

// Naming the unborn branch after an existing branch must not attach HEAD to that branch.
func TestGitCreateNewBranchOnOrphanKeepsExistingBranch(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	mainHash := r.git("rev-parse", "main")
	r.git("checkout", "-q", "--orphan", "orphan")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GetLatestBranchesInfo()
	gb.GitCreateNewBranch("main")
	if head := r.git("symbolic-ref", "HEAD"); head != "refs/heads/orphan" {
		t.Fatalf("expected HEAD to stay on the orphan branch, got %s", head)
	}
	if hash := r.git("rev-parse", "main"); hash != mainHash {
		t.Fatalf("existing main changed: %s -> %s", mainHash, hash)
	}
}

// A post-checkout hook failing after the switch happened must not pull the stashed
// changes onto the destination branch.
func TestGitSwitchBranchKeepsStashWhenHookFailsAfterSwitch(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("branch", "other")
	if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", "post-checkout"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "dirty\n")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GitSwitchBranch("other", false)
	if branch := r.git("branch", "--show-current"); branch != "other" {
		t.Fatalf("expected the checkout to have switched to other, got %s", branch)
	}
	if status := r.git("status", "--porcelain"); status != "" {
		t.Fatalf("expected no changes carried to other, got %q", status)
	}
	if count := strings.Count(r.git("stash", "list"), "stash@{"); count != 1 {
		t.Fatalf("expected the changes kept in one stash entry, got %d", count)
	}
}

// A failed switch restores only the work it stashed itself and keeps the stash entry the
// user already had (even one holding the very same changes).
func TestGitSwitchBranchRestoresOwnStashAndKeepsExisting(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("branch", "feat")
	r.git("worktree", "add", "-q", filepath.Join(t.TempDir(), "wt"), "feat")
	r.write("a.txt", "dirty\n")
	// the user's own stash of the same changes, applied again before switching
	r.git("stash", "push", "-q", "-u")
	r.git("stash", "apply", "-q")

	gb := InitGitBranch(r.lock, true, r.logger)
	if _, ok := gb.GitSwitchBranch("feat", false); ok {
		t.Fatalf("expected switching to a branch used by another worktree to fail")
	}
	if status := r.git("status", "--porcelain"); status != "M a.txt" {
		t.Fatalf("expected the changes restored, got %q", status)
	}
	if count := strings.Count(r.git("stash", "list"), "stash@{"); count != 1 {
		t.Fatalf("expected the original stash entry kept, got %d entries", count)
	}
}

// When the switch stash saves nothing (only a submodule has untracked files), a failed
// checkout must not apply an older, unrelated stash.
func TestGitSwitchBranchDoesNotApplyUnrelatedStash(t *testing.T) {
	r := newTestRepo(t)
	subDir := filepath.Join(t.TempDir(), "sub")
	r.git("init", "-q", "-b", "main", subDir)
	r.git("-C", subDir, "commit", "-q", "--allow-empty", "-m", "sub")
	r.commit("a.txt", "a\n", "A")
	r.git("-c", "protocol.file.allow=always", "submodule", "add", "-q", subDir, "sm")
	r.git("commit", "-q", "-m", "add submodule")
	r.git("branch", "feat")
	r.git("worktree", "add", "-q", filepath.Join(t.TempDir(), "wt"), "feat")

	// an unrelated stash the user keeps for later
	r.write("a.txt", "unrelated work\n")
	r.git("stash", "push", "-q", "-m", "keep for later")
	// only the submodule has untracked files: stash push -u has nothing to save
	r.write("sm/untracked.txt", "u\n")

	gb := InitGitBranch(r.lock, true, r.logger)
	if _, ok := gb.GitSwitchBranch("feat", false); ok {
		t.Fatalf("expected switching to a branch used by another worktree to fail")
	}
	if content, _ := os.ReadFile(filepath.Join(r.dir, "a.txt")); string(content) != "a\n" {
		t.Fatalf("an unrelated stash was applied: a.txt is %q", content)
	}
	if stashes := r.git("stash", "list"); strings.Count(stashes, "stash@{") != 1 || !strings.Contains(stashes, "keep for later") {
		t.Fatalf("expected only the unrelated stash, untouched, got:\n%s", stashes)
	}
}

// Checking out between two tags on the same commit leaves HEAD's position unchanged; a hook
// failing after that checkout must still keep the stash instead of restoring it.
func TestGitSwitchBranchKeepsStashWhenHookFailsBetweenTagsOnSameCommit(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("tag", "v1")
	r.git("tag", "v2")
	r.git("checkout", "-q", "--detach", "refs/tags/v1")
	if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", "post-checkout"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "dirty\n")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GitSwitchBranch("v2", true)
	if status := r.git("status", "--porcelain"); status != "" {
		t.Fatalf("expected the changes to stay stashed after the checkout ran, got %q", status)
	}
	if count := strings.Count(r.git("stash", "list"), "stash@{"); count != 1 {
		t.Fatalf("expected the changes kept in one stash entry, got %d", count)
	}
}

// Tags on different commits: a hook failing after the detached checkout must keep the stash.
func TestGitSwitchBranchKeepsStashWhenHookFailsBetweenTags(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("tag", "v1")
	r.commit("b.txt", "b\n", "B")
	r.git("tag", "v2")
	r.git("checkout", "-q", "--detach", "refs/tags/v1")
	if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", "post-checkout"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "dirty\n")

	gb := InitGitBranch(r.lock, true, r.logger)
	gb.GitSwitchBranch("v2", true)
	if head, v2 := r.git("rev-parse", "HEAD"), r.git("rev-parse", "v2^{commit}"); head != v2 {
		t.Fatalf("expected HEAD detached at v2")
	}
	if status := r.git("status", "--porcelain"); status != "" {
		t.Fatalf("expected the changes to stay stashed after the checkout ran, got %q", status)
	}
}

func TestCountCommitsOnlyOnBranch(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("branch", "merged")
	r.git("checkout", "-q", "-b", "topic")
	r.commit("b.txt", "b\n", "B")
	r.commit("c.txt", "c\n", "C")
	r.git("branch", "copy")
	r.git("branch", "topic-2", "topic~1")
	r.git("checkout", "-q", "main")
	gb := InitGitBranch(r.lock, true, r.logger)

	want := func(branchName string, want int) {
		t.Helper()
		if got, err := gb.CountCommitsOnlyOnBranch(branchName); err != nil || got != want {
			t.Fatalf("%s: got %d commits (%v), want %d", branchName, got, err, want)
		}
	}
	want("merged", 0)
	want("topic", 0) // copy has them
	r.git("branch", "-D", "copy")
	want("topic", 1) // topic-2 has B
	r.git("branch", "-D", "topic-2")
	want("topic", 2)
	r.git("tag", "keep", "topic")
	want("topic", 0)
	r.git("tag", "-d", "keep")
	r.git("update-ref", "refs/remotes/origin/topic", "topic~1")
	want("topic", 1)
	if _, err := gb.CountCommitsOnlyOnBranch("missing"); err == nil {
		t.Fatal("a missing branch has no count")
	}
}

// A copy of a remote branch that no fetch updates any more, as after "git remote set-branches",
// can not be tracked: git refuses it.
func TestGitSetRemoteAsTrackingUpstreamWithAnotherFetchSetting(t *testing.T) {
	r := newPushRepo(t)
	gr := InitGitRemote(make(chan string, 1000), r.lock, r.logger)
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)
	for _, test := range []struct{ refspec, want, merge string }{
		{"+refs/heads/other:refs/remotes/origin/other", "", "refs/heads/main"},
		{"+refs/heads/*:refs/cache/origin/*", "refs/cache/origin/main", "refs/heads/main"},
		// git writes the name of the fetch setting
		{"+main:refs/remotes/origin/main", "refs/remotes/origin/main", "main"},
		{"+heads/main:refs/remotes/origin/main", "refs/remotes/origin/main", "heads/main"},
		// git can not track a copy with a short name
		{"+main:remotes/origin/main", "", "refs/heads/main"},
		{"+refs/heads/main:remotes/origin/main", "remotes/origin/main", "refs/heads/main"},
	} {
		r.gitErr("branch", "--unset-upstream")
		r.setRefspecs("fetch", test.refspec)
		if test.want != "" {
			r.git("fetch", "-q")
		}
		if err := gr.GitSetRemoteAsTrackingUpstream("origin", "main"); err != nil {
			t.Errorf("%s: %v", test.refspec, err)
		}
		if remote, merge := r.git("config", "branch.main.remote"), r.git("config", "branch.main.merge"); remote != "origin" || merge != test.merge {
			t.Errorf("%s: main tracks %q of %q", test.refspec, merge, remote)
		}
		if got := strings.TrimSpace(r.git("for-each-ref", "--format=%(upstream)", "refs/heads/main")); got != test.want {
			t.Errorf("%s: the upstream is %q, want %q", test.refspec, got, test.want)
		}
		// "heads/main" can also be a branch of another name, so the push asks and offers it last
		wantTargets := 1
		if test.merge == "heads/main" {
			wantTargets = 2
		}
		if targets := gitCommit.PushTargets("origin", "main"); len(targets) != wantTargets || targets[wantTargets-1].Ref != test.merge {
			t.Errorf("%s: a push goes to %+v", test.refspec, targets)
		}
	}
}
