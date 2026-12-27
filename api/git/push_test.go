package git

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/executor"
)

// pushRepo is a clone with "main" pushed to origin, next to the clone of a colleague.
type pushRepo struct {
	*testRepo
	gitCommit *GitCommit
	colleague *testRepo
}

func newPushRepo(t *testing.T) *pushRepo {
	r := newTestRepo(t)
	remoteDir := filepath.Join(t.TempDir(), "remote.git")
	r.git("init", "-q", "--bare", "-b", "main", remoteDir)
	r.commit("a.txt", "a\n", "A")
	r.commit("a.txt", "b\n", "B")
	r.git("remote", "add", "origin", remoteDir)
	r.git("push", "-q", "-u", "origin", "main")

	colleague := &testRepo{t: t, dir: filepath.Join(t.TempDir(), "colleague")}
	r.git("clone", "-q", remoteDir, colleague.dir)
	return &pushRepo{testRepo: r, gitCommit: InitGitCommit(make(chan string, 1000), r.lock, r.logger), colleague: colleague}
}

func (r *pushRepo) colleaguePushes() {
	r.t.Helper()
	r.colleague.git("pull", "-q")
	r.colleague.commit("colleague.txt", "c\n", "work of a colleague")
	r.colleague.git("push", "-q")
}

func (r *pushRepo) push(pushType string) (status int, output string) {
	branch := r.git("branch", "--show-current")
	status = r.gitCommit.GitPush(context.Background(), r.gitCommit.PushTargets("origin", branch)[0], pushType, branch)
	return status, strings.Join(r.gitCommit.GitRemotePushOutput(), "\n")
}

func (r *pushRepo) remoteLog(branch string) string {
	r.t.Helper()
	return r.git("ls-remote", "origin", "refs/heads/"+branch)
}

func TestSafeForcePushAllowsRewritingOwnCommits(t *testing.T) {
	for name, rewrite := range map[string]func(r *pushRepo){
		"amend":            func(r *pushRepo) { r.git("commit", "-q", "--amend", "-m", "B2") },
		"reset and commit": func(r *pushRepo) { r.git("reset", "-q", "--hard", "HEAD~1"); r.commit("n.txt", "n\n", "N") },
		"amend twice": func(r *pushRepo) {
			r.git("commit", "-q", "--amend", "-m", "B2")
			if status, output := r.push(FORCEPUSHSAFE); status != 0 {
				r.t.Fatalf("the first push failed: %s", output)
			}
			r.git("commit", "-q", "--amend", "-m", "B3")
		},
		"dropped a commit of a colleague after pulling it": func(r *pushRepo) {
			r.colleaguePushes()
			r.git("pull", "-q")
			r.git("reset", "-q", "--hard", "HEAD~1")
			r.commit("n.txt", "n\n", "N")
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newPushRepo(t)
			rewrite(r)
			if status, output := r.push(FORCEPUSHSAFE); status != 0 {
				t.Fatalf("the push failed: %s", output)
			}
			if remote := r.remoteLog("main"); !strings.HasPrefix(remote, r.git("rev-parse", "HEAD")) {
				t.Fatalf("the remote was not updated: %s", remote)
			}
		})
	}
}

// Rewriting right after a clone must work too: there the reflog of the branch has one entry.
func TestSafeForcePushAfterCloneAndAmend(t *testing.T) {
	r := newPushRepo(t)
	r.colleague.git("commit", "-q", "--amend", "-m", "B2")
	r.dir = r.colleague.dir
	executor.InitCmdExecutor(r.dir)
	if status, output := r.push(FORCEPUSHSAFE); status != 0 {
		t.Fatalf("the push failed: %s", output)
	}
}

func TestSafeForcePushKeepsUnseenCommits(t *testing.T) {
	t.Run("fetched in the background", func(t *testing.T) {
		r := newPushRepo(t)
		r.colleaguePushes()
		before := r.remoteLog("main")
		r.git("fetch", "-q")
		r.git("commit", "-q", "--amend", "-m", "B2")

		status, output := r.push(FORCEPUSHSAFE)
		if status == 0 || r.remoteLog("main") != before {
			t.Fatalf("the commit of the colleague was deleted: %s", output)
		}
		if !strings.Contains(output, "origin/main has 1 commit") || !strings.Contains(output, "Test: work of a colleague") {
			t.Fatalf("the output does not name the commit:\n%s", output)
		}
		if _, canPush := r.gitCommit.GitPushWithSigning(r.gitCommit.PushTargets("origin", "main")[0], FORCEPUSHSAFE, "main"); canPush {
			t.Fatal("the push with signing is not stopped")
		}

		if status, output := r.push(FORCEPUSHDANGEROUS); status != 0 || r.remoteLog("main") == before {
			t.Fatalf("the dangerous push did not run: %s", output)
		}
	})
	t.Run("not fetched yet", func(t *testing.T) {
		r := newPushRepo(t)
		r.colleaguePushes()
		before := r.remoteLog("main")
		r.git("commit", "-q", "--amend", "-m", "B2")
		if status, output := r.push(FORCEPUSHSAFE); status == 0 || r.remoteLog("main") != before {
			t.Fatalf("the commit of the colleague was deleted: %s", output)
		}
	})
	t.Run("branch that was never fetched", func(t *testing.T) {
		r := newPushRepo(t)
		r.colleague.git("push", "-q", "origin", "main:topic")
		before := r.remoteLog("topic")
		r.git("checkout", "-q", "--no-track", "-b", "topic", "main~1")
		r.commit("n.txt", "n\n", "N")
		if status, output := r.push(FORCEPUSHSAFE); status == 0 || r.remoteLog("topic") != before {
			t.Fatalf("the branch of the colleague was replaced: %s", output)
		}
	})
	t.Run("no reflog", func(t *testing.T) {
		r := newPushRepo(t)
		r.git("commit", "-q", "--amend", "-m", "B2")
		r.git("reflog", "expire", "--expire=all", "--all")
		before := r.remoteLog("main")
		if status, output := r.push(FORCEPUSHSAFE); status == 0 || r.remoteLog("main") != before {
			t.Fatalf("pushed without knowing the history of the branch: %s", output)
		}
	})
}

func TestPushTracksANewBranch(t *testing.T) {
	r := newPushRepo(t)
	r.git("checkout", "-q", "-b", "topic")
	r.commit("n.txt", "n\n", "N")
	for range 2 {
		if status, output := r.push(PUSH); status != 0 {
			t.Fatalf("the push failed: %s", output)
		}
		if upstream := r.git("rev-parse", "--abbrev-ref", "@{upstream}"); upstream != "origin/topic" {
			t.Fatalf("the upstream is %q", upstream)
		}
	}
}

func TestPushTargets(t *testing.T) {
	targets := func(r *pushRepo, remote string, branch string) string {
		var names []string
		for _, target := range r.gitCommit.PushTargets(remote, branch) {
			name := target.Remote + "/" + target.Branch
			if target.SetUpstream {
				name += " -u"
			}
			names = append(names, name)
		}
		return strings.Join(names, ", ")
	}

	r := newPushRepo(t)
	r.git("branch", "--track", "feature", "origin/main")
	r.git("branch", "--no-track", "local")
	r.git("remote", "add", "fork", r.git("remote", "get-url", "origin"))
	for _, test := range []struct{ remote, branch, want string }{
		{"origin", "main", "origin/main"},
		{"origin", "local", "origin/local -u"},
		{"origin", "feature", "origin/feature -u, origin/main"},
		{"fork", "main", "fork/main"},
	} {
		if got := targets(r, test.remote, test.branch); got != test.want {
			t.Errorf("%s to %s: got %q, want %q", test.branch, test.remote, got, test.want)
		}
	}

	r.git("config", "push.default", "upstream")
	if got := targets(r, "origin", "feature"); got != "origin/main" {
		t.Errorf("with push.default=upstream: got %q", got)
	}
	r.git("update-ref", "-d", "refs/remotes/origin/main")
	if got := targets(r, "origin", "feature"); got != "origin/feature -u" {
		t.Errorf("with a deleted upstream: got %q", got)
	}
}

func TestPushToAnotherBranchName(t *testing.T) {
	r := newPushRepo(t)
	r.git("checkout", "-q", "-b", "feature", "origin/main")
	r.commit("n.txt", "n\n", "N")
	head := r.git("rev-parse", "HEAD")
	targets := r.gitCommit.PushTargets("origin", "feature")

	if status := r.gitCommit.GitPush(context.Background(), targets[1], PUSH, "feature"); status != 0 {
		t.Fatalf("push to the upstream failed: %q", r.gitCommit.GitRemotePushOutput())
	}
	if !strings.HasPrefix(r.remoteLog("main"), head) || r.remoteLog("feature") != "" {
		t.Fatalf("wrong remote branches:\n%s", r.git("ls-remote", "origin"))
	}
	if status := r.gitCommit.GitPush(context.Background(), targets[0], PUSH, "feature"); status != 0 {
		t.Fatalf("push to the same name failed: %q", r.gitCommit.GitRemotePushOutput())
	}
	if upstream := r.git("rev-parse", "--abbrev-ref", "@{upstream}"); upstream != "origin/feature" {
		t.Fatalf("the upstream is %q", upstream)
	}
}
