package git

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// setupSameNamedTag creates a branch and a tag that share the name "release" but point to
// different commits, with main checked out.
func setupSameNamedTag(t *testing.T) *testRepo {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("tag", "release")
	r.git("checkout", "-q", "-b", "release")
	r.commit("b.txt", "b\n", "on the branch")
	r.git("checkout", "-q", "main")
	r.commit("c.txt", "c\n", "C")
	return r
}

func TestMergePrefersTheBranchOverASameNamedTag(t *testing.T) {
	r := setupSameNamedTag(t)
	if output, success := InitGitBranch(r.lock, false, r.logger).GitMerge(context.Background(), []string{"release"}); !success {
		t.Fatalf("merge failed: %q", output)
	}
	if subjects := r.git("log", "--format=%s"); !strings.Contains(subjects, "on the branch") {
		t.Fatalf("the branch was not merged:\n%s", subjects)
	}
	if subject := r.git("log", "-1", "--format=%s"); !strings.HasPrefix(subject, "Merge branch 'release'") {
		t.Fatalf("unexpected merge message %q", subject)
	}
}

func TestMergeMessageOfOtherBranchesStaysTheOneOfGit(t *testing.T) {
	r := setupSameNamedTag(t)
	r.git("branch", "-m", "release", "other")
	if got := InitGitBranch(r.lock, false, r.logger).GitMergeWithSigning([]string{"other"}); strings.Join(got, " ") != "merge --no-ff other" {
		t.Fatalf("unexpected arguments %q", got)
	}
}

func TestRebasePrefersTheBranchOverASameNamedTag(t *testing.T) {
	for _, remote := range []string{"", "origin"} {
		t.Run("remote "+remote, func(t *testing.T) {
			r := setupSameNamedTag(t)
			if remote != "" {
				remoteDir := filepath.Join(t.TempDir(), "remote.git")
				r.git("init", "-q", "--bare", remoteDir)
				r.git("remote", "add", remote, remoteDir)
				r.git("push", "-q", remote, "refs/heads/release", "refs/tags/release")
			}
			rebase := InitGitRebase(make(chan string, 1000), r.lock, r.logger)
			if status := rebase.GitRebase(context.Background(), remote, "release"); status != 0 {
				t.Fatalf("rebase failed: %q", rebase.GetGitRebaseOutput())
			}
			if subjects := r.git("log", "--format=%s"); subjects != "C\non the branch\nA" {
				t.Fatalf("unexpected history:\n%s", subjects)
			}
		})
	}
}

func TestFirstPushOfABranchWithASameNamedTag(t *testing.T) {
	r := setupSameNamedTag(t)
	remoteDir := filepath.Join(t.TempDir(), "remote.git")
	r.git("init", "-q", "--bare", remoteDir)
	r.git("remote", "add", "origin", remoteDir)
	r.git("checkout", "-q", "release", "--")

	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)
	if status := gitCommit.GitPush(context.Background(), gitCommit.DefaultPushTarget("origin", "release"), PUSH, "release"); status != 0 {
		t.Fatalf("push failed: %q", gitCommit.GitRemotePushOutput())
	}
	if got, want := r.git("rev-parse", "refs/remotes/origin/release"), r.git("rev-parse", "refs/heads/release"); got != want {
		t.Fatalf("origin/release is %s, want %s", got, want)
	}
	if upstream := r.git("for-each-ref", "--format=%(upstream:short)", "refs/heads/release"); upstream != "origin/release" {
		t.Fatalf("the upstream is %q", upstream)
	}
}
