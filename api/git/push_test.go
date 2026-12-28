package git

import (
	"cmp"
	"context"
	"path/filepath"
	"slices"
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

func (repo *pushRepo) colleaguePushes() {
	repo.t.Helper()
	repo.colleague.git("pull", "-q")
	repo.colleague.commit("colleague.txt", "c\n", "work of a colleague")
	repo.colleague.git("push", "-q")
}

func (repo *pushRepo) push(pushType string) (status int, output string) {
	branch := repo.git("branch", "--show-current")
	status = repo.gitCommit.GitPush(context.Background(), repo.gitCommit.PushTargets("origin", branch)[0], pushType, branch)
	return status, strings.Join(repo.gitCommit.GitRemotePushOutput(), "\n")
}

func (repo *pushRepo) remoteLog(branch string) string {
	repo.t.Helper()
	return repo.git("ls-remote", "origin", "refs/heads/"+branch)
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
			name := target.Name()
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

// The settings remote.<name>.push decide where a push goes. The expected destinations are the ones
// that "git push origin" itself uses.
func TestPushFollowsTheConfiguredDestination(t *testing.T) {
	for _, test := range []struct {
		refspecs string
		want     string // the destinations of the branch, "" when the settings do not name one
		excluded string // the destination when the settings exclude all of them
	}{
		{"refs/heads/main:refs/for/main", "refs/for/main", ""},
		{"HEAD:refs/for/main", "refs/for/main", ""},
		{"@:refs/for/main", "refs/for/main", ""},
		{"main:refs/for/main", "refs/for/main", ""},
		{"heads/main:refs/for/main", "refs/for/main", ""},
		{"+refs/heads/*:refs/heads/me/*", "refs/heads/me/main", ""},
		{"refs/heads/m*n:refs/x/*/y", "refs/x/ai/y", ""},
		{"main", "refs/heads/main", ""},
		{"HEAD", "refs/heads/main", ""},
		{"refs/heads/main", "refs/heads/main", ""},
		{"main:refs/heads/one main:refs/heads/two", "refs/heads/one refs/heads/two", ""},
		{":", "", ""},
		{"refs/heads/other:refs/heads/z", "", ""},
		{"refs/tags/*", "", ""},
		{"refs/heads/* ^refs/heads/m*", "", "refs/heads/main"},
		{"refs/heads/*:refs/x/* ^refs/heads/main", "refs/x/main", ""},
		{"refs/heads/*:refs/x/* ^refs/x/main", "", "refs/x/main"},
		{"main:review ^refs/heads/review", "", "review"},
		{"main:refs/heads/one main:refs/heads/two ^refs/heads/two", "refs/heads/one", ""},
		{"refs/heads/other ^refs/heads/main", "", "refs/heads/main"},
	} {
		t.Run(test.refspecs, func(t *testing.T) {
			r := newPushRepo(t)
			r.commit("n.txt", "n\n", "N")
			r.git("branch", "other")
			for refspec := range strings.FieldsSeq(test.refspecs) {
				r.git("config", "--add", "remote.origin.push", refspec)
			}
			var used []string
			for line := range strings.SplitSeq(r.git("push", "--dry-run", "--porcelain", "origin"), "\n") {
				columns := strings.Split(line, "\t")
				if len(columns) < 2 {
					continue
				}
				source, destination, _ := strings.Cut(columns[1], ":")
				if source == "HEAD" || source == "refs/heads/main" {
					used = append(used, destination)
				}
			}
			slices.Sort(used)
			if got := strings.Join(slices.Compact(used), " "); test.refspecs != ":" && got != test.want {
				t.Fatalf("git itself pushes to %q, the test wants %q", got, test.want)
			}

			var got []string
			for _, target := range r.gitCommit.PushTargets("origin", "main") {
				got = append(got, target.Ref)
			}
			if want := cmp.Or(test.want, test.excluded, "refs/heads/main"); strings.Join(got, " ") != want {
				t.Fatalf("got %q, want %q", got, want)
			}

			before := r.git("ls-remote", "origin")
			for _, pushType := range []string{PUSH, FORCEPUSHSAFE, FORCEPUSHDANGEROUS} {
				status, output := r.push(pushType)
				if test.excluded == "" {
					if status != 0 {
						t.Fatalf("%s failed: %s", pushType, output)
					}
					continue
				}
				if status == 0 || r.git("ls-remote", "origin") != before || !strings.Contains(output, "remote.origin.push") {
					t.Fatalf("%s to an excluded ref, status %d: %s", pushType, status, output)
				}
			}
		})
	}
}

// refsAtHead returns the refs of origin that hold the commit that is checked out.
func (repo *pushRepo) refsAtHead() string {
	repo.t.Helper()
	head := repo.git("rev-parse", "HEAD")
	var refs []string
	for line := range strings.SplitSeq(repo.git("ls-remote", "origin", "refs/*"), "\n") {
		if hash, ref, _ := strings.Cut(line, "\t"); hash == head {
			refs = append(refs, ref)
		}
	}
	return strings.Join(refs, " ")
}

// What a short name in the settings means depends on the refs of the remote. The expected refs are
// the ones that "git push origin" itself uses, "" when it refuses.
func TestPushToAShortNameGoesWhereGitSendsIt(t *testing.T) {
	settings := map[string]func(r *pushRepo, name string){
		"push": func(r *pushRepo, name string) { r.setRefspecs("push", "main:"+name) },
		"upstream": func(r *pushRepo, name string) {
			r.setRefspecs("fetch", "+"+name+":refs/remotes/origin/copy")
			if _, err := r.gitErr("fetch", "-q"); err != nil {
				r.t.Skip("the remote has no such ref, so it is no upstream")
			}
			r.git("config", "branch.main.merge", name)
			r.git("config", "push.default", "upstream")
		},
	}
	for _, test := range []struct{ name, remoteRefs, want string }{
		{"heads/topic", "", "refs/heads/heads/topic"},
		{"heads/topic", "refs/heads/topic", "refs/heads/topic"},
		{"heads/topic", "refs/heads/heads/topic", "refs/heads/heads/topic"},
		{"heads/topic", "refs/heads/topic refs/heads/heads/topic", ""}, // git refuses to choose
		{"heads/main", "", "refs/heads/main"},
		{"topic", "", "refs/heads/topic"},
		{"topic", "refs/heads/topic", "refs/heads/topic"},
		{"topic", "refs/heads/heads/topic", "refs/heads/topic"},
		{"topic", "refs/tags/topic", ""},
		{"tags/topic", "", "refs/heads/tags/topic"},
		{"tags/topic", "refs/tags/topic", ""},
		{"refs/review/topic", "refs/review/topic", "refs/review/topic"},
	} {
		for setting, configure := range settings {
			t.Run(strings.Join([]string{setting, test.name, test.remoteRefs}, ","), func(t *testing.T) {
				r := newPushRepo(t)
				for ref := range strings.FieldsSeq(test.remoteRefs) {
					r.git("push", "-q", "origin", "main~1:"+ref)
				}
				configure(r, test.name)
				r.commit("n.txt", "n\n", "N")

				output, err := r.gitErr("push", "--dry-run", "--porcelain", "origin")
				if test.want == "" && err == nil || test.want != "" && !strings.Contains(output, "refs/heads/main:"+test.want+"\t") {
					t.Fatalf("git itself does not push to %q: %s", test.want, output)
				}
				if status, output := r.push(PUSH); r.refsAtHead() != test.want || (status == 0) != (test.want != "") {
					t.Fatalf("status %d, the push went to %q, want %q: %s", status, r.refsAtHead(), test.want, output)
				}
			})
		}
	}
}

// A safe force push finds the local copy of either branch that "heads/review" can mean.
func TestSafeForcePushToAShortName(t *testing.T) {
	for _, test := range []struct{ remoteRef, want string }{
		{"", "refs/heads/heads/review"},
		{"refs/heads/review", "refs/heads/review"},
		{"refs/heads/heads/review", "refs/heads/heads/review"},
	} {
		t.Run(test.remoteRef, func(t *testing.T) {
			r := newPushRepo(t)
			r.git("branch", "--unset-upstream")
			r.setRefspecs("push", "main:heads/review")
			if test.remoteRef != "" {
				r.git("push", "-q", "origin", "main:"+test.remoteRef)
				r.git("fetch", "-q")
			}
			r.git("commit", "-q", "--amend", "-m", "B2")
			if status, output := r.push(FORCEPUSHSAFE); status != 0 || r.refsAtHead() != test.want {
				t.Fatalf("status %d, the push went to %q: %s", status, r.refsAtHead(), output)
			}
			if merge := r.git("config", "branch.main.merge"); merge != test.want {
				t.Fatalf("main tracks %q", merge)
			}

			r.colleague.git("fetch", "-q", "origin", test.want)
			r.colleague.git("checkout", "-q", "--detach", "FETCH_HEAD")
			r.colleague.commit("colleague.txt", "c\n", "work of a colleague")
			r.colleague.git("push", "-q", "origin", "HEAD:"+test.want)
			r.git("fetch", "-q")
			r.git("commit", "-q", "--amend", "-m", "B3")
			before := r.git("ls-remote", "origin")
			status, output := r.push(FORCEPUSHSAFE)
			if status == 0 || r.git("ls-remote", "origin") != before || !strings.Contains(output, "origin heads/review has 1 commit") {
				t.Fatalf("the commit of a colleague is not protected, status %d: %s", status, output)
			}
		})
	}
}

// "^refs/heads/review" excludes only one of the two branches that "heads/review" can mean. The
// expected refs are the ones that "git push origin" itself updates, "" for none. Git reports success
// for a push that it skips, gitti does not.
func TestExcludedShortDestination(t *testing.T) {
	for _, test := range []struct{ exclusion, remoteRef, want string }{
		{"^refs/heads/review", "refs/heads/review", ""},
		{"^refs/heads/review", "refs/heads/heads/review", "refs/heads/heads/review"},
		{"^refs/heads/review", "", "refs/heads/heads/review"},
		{"^refs/heads/heads/*", "refs/heads/review", "refs/heads/review"},
		{"^refs/heads/heads/*", "refs/heads/heads/review", ""},
		{"^refs/heads/heads/*", "", ""},
	} {
		t.Run(test.exclusion+","+test.remoteRef, func(t *testing.T) {
			r := newPushRepo(t)
			r.setRefspecs("push", "main:heads/review "+test.exclusion)
			if test.remoteRef != "" {
				r.git("push", "-q", "origin", "main:"+test.remoteRef)
				r.git("fetch", "-q")
			}
			for _, pushType := range []string{PUSH, FORCEPUSHSAFE, FORCEPUSHDANGEROUS} {
				r.git("commit", "-q", "--allow-empty", "-m", pushType)
				output, _ := r.gitErr("push", "--dry-run", "--porcelain", "origin")
				if updates := strings.Contains(output, "refs/heads/main:"); updates != (test.want != "") || !strings.Contains(output, test.want) {
					t.Fatalf("git itself does not push to %q: %s", test.want, output)
				}
				status, output := r.push(pushType)
				if r.refsAtHead() != test.want {
					t.Fatalf("%s went to %q, want %q: %s", pushType, r.refsAtHead(), test.want, output)
				}
				isSkipped := test.want == ""
				if (status != 0) != isSkipped || strings.Contains(output, "remote.origin.push") != isSkipped {
					t.Fatalf("%s, skipped: %v, status %d: %s", pushType, isSkipped, status, output)
				}
				r.git("fetch", "-q")
				// a push without new commits is no skipped push
				if status, output := r.push(pushType); (status != 0) != isSkipped {
					t.Fatalf("%s again, skipped: %v, status %d: %s", pushType, isSkipped, status, output)
				}
			}
			if merge := r.git("config", "branch.main.merge"); merge != "refs/heads/main" {
				t.Fatalf("main tracks %q", merge)
			}
		})
	}
}

// Without a configured destination, a branch and its upstream are both possible targets, and an
// exclusion counts for each of them.
func TestPushToAnExcludedUpstream(t *testing.T) {
	r := newPushRepo(t)
	r.git("checkout", "-q", "-b", "feature", "origin/main")
	r.commit("n.txt", "n\n", "N")
	r.setRefspecs("push", "^refs/heads/main")
	targets := r.gitCommit.PushTargets("origin", "feature")
	if len(targets) != 2 {
		t.Fatalf("got %+v", targets)
	}
	before := r.remoteLog("main")
	if gitArgs, canPush := r.gitCommit.GitPushWithSigning(targets[1], PUSH, "feature"); canPush {
		t.Fatalf("the push with signing is not stopped: %q", gitArgs)
	}
	if status := r.gitCommit.GitPush(context.Background(), targets[1], PUSH, "feature"); status == 0 || r.remoteLog("main") != before {
		t.Fatalf("the excluded upstream was updated: %q", r.gitCommit.GitRemotePushOutput())
	}
	if status := r.gitCommit.GitPush(context.Background(), targets[0], PUSH, "feature"); status != 0 {
		t.Fatalf("the push to the same name failed: %q", r.gitCommit.GitRemotePushOutput())
	}
}

// An upstream such as "heads/topic" can be a branch of another name than the local one. Git refuses
// to guess with push.default=simple, so both branches are offered.
func TestPushAsksWhenAShortUpstreamCanBeAnotherBranch(t *testing.T) {
	for _, test := range []struct{ branch, upstream, remoteRef, pushDefault, want string }{
		{"heads/topic", "heads/topic", "refs/heads/topic", "current", "refs/heads/heads/topic heads/topic"},
		{"heads/topic", "heads/topic", "refs/heads/topic", "simple", "refs/heads/heads/topic heads/topic"},
		{"heads/topic", "heads/topic", "refs/heads/topic", "upstream", "heads/topic"},
		{"topic", "heads/topic", "refs/heads/heads/topic", "current", "refs/heads/topic heads/topic"},
		{"topic", "heads/topic", "refs/heads/heads/topic", "upstream", "heads/topic"},
		{"topic", "topic", "refs/heads/topic", "current", "topic"},
		{"heads/topic", "refs/heads/heads/topic", "refs/heads/heads/topic", "current", "refs/heads/heads/topic"},
	} {
		t.Run(strings.Join([]string{test.branch, test.upstream, test.pushDefault}, ","), func(t *testing.T) {
			r := newPushRepo(t)
			r.git("push", "-q", "origin", "main:"+test.remoteRef)
			r.setRefspecs("fetch", "+"+test.upstream+":refs/remotes/origin/copy")
			r.git("fetch", "-q")
			r.git("checkout", "-q", "-b", test.branch)
			r.git("config", "branch."+test.branch+".remote", "origin")
			r.git("config", "branch."+test.branch+".merge", test.upstream)
			r.git("config", "push.default", test.pushDefault)

			targets := r.gitCommit.PushTargets("origin", test.branch)
			var got []string
			for _, target := range targets {
				got = append(got, target.Ref)
			}
			if strings.Join(got, " ") != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
			// each choice updates another branch; the upstream goes first, because its short name is
			// ambiguous as soon as the remote has both branches
			updated := map[string]bool{}
			for _, target := range slices.Backward(targets) {
				r.git("commit", "-q", "--allow-empty", "-m", "N")
				if status := r.gitCommit.GitPush(context.Background(), target, PUSH, test.branch); status != 0 {
					t.Fatalf("the push to %q failed: %q", target.Ref, r.gitCommit.GitRemotePushOutput())
				}
				updated[r.refsAtHead()] = true
			}
			if len(updated) != len(targets) || !updated[test.remoteRef] {
				t.Fatalf("the pushes updated %v", updated)
			}
		})
	}
}

func TestPushTargetDestination(t *testing.T) {
	for ref, want := range map[string]string{
		"refs/heads/topic":       "topic",
		"refs/heads/heads/topic": "refs/heads/heads/topic", // "heads/topic" can mean "topic"
		"refs/heads/refs/topic":  "refs/heads/refs/topic",
		"topic":                  "topic",
		"heads/topic":            "heads/topic",
		"refs/for/main":          "refs/for/main",
	} {
		if got := (PushTarget{Remote: "origin", Ref: ref}).Destination(); got != want {
			t.Errorf("%s: got %q, want %q", ref, got, want)
		}
	}
}

func TestPushTargetName(t *testing.T) {
	for ref, want := range map[string]string{
		"refs/heads/topic":       "origin/topic",
		"refs/heads/heads/topic": "origin/heads/topic",
		"topic":                  "origin/topic",
		"heads/topic":            "origin heads/topic", // only the remote knows which branch it is
		"refs/for/main":          "origin refs/for/main",
	} {
		if got := (PushTarget{Remote: "origin", Ref: ref}).Name(); got != want {
			t.Errorf("%s: got %q, want %q", ref, got, want)
		}
	}
}

func TestPushToAReviewRef(t *testing.T) {
	r := newPushRepo(t)
	r.git("config", "remote.origin.push", "refs/heads/main:refs/for/main")
	before := r.remoteLog("main")
	r.commit("n.txt", "n\n", "N")
	if status, output := r.push(PUSH); status != 0 {
		t.Fatalf("the push failed: %s", output)
	}
	if review := r.git("ls-remote", "origin", "refs/for/main"); !strings.HasPrefix(review, r.git("rev-parse", "HEAD")) {
		t.Fatalf("the review ref is %q", review)
	}
	if r.remoteLog("main") != before {
		t.Fatal("the push went around the review")
	}
	if upstream := r.git("rev-parse", "--abbrev-ref", "@{upstream}"); upstream != "origin/main" {
		t.Fatalf("the upstream is %q", upstream)
	}
}

// A safe force push protects a configured branch like any other.
func TestSafeForcePushToAConfiguredBranch(t *testing.T) {
	r := newPushRepo(t)
	r.git("config", "remote.origin.push", "refs/heads/*:refs/heads/me/*")
	if status, output := r.push(PUSH); status != 0 {
		t.Fatalf("the push failed: %s", output)
	}
	r.colleague.git("fetch", "-q")
	r.colleague.git("checkout", "-q", "-b", "me/main", "origin/me/main")
	r.colleague.commit("colleague.txt", "c\n", "work of a colleague")
	r.colleague.git("push", "-q", "origin", "me/main")
	r.git("fetch", "-q")
	r.git("commit", "-q", "--amend", "-m", "B2")
	before := r.remoteLog("me/main")
	status, output := r.push(FORCEPUSHSAFE)
	if status == 0 || r.remoteLog("me/main") != before || !strings.Contains(output, "origin/me/main has 1 commit") {
		t.Fatalf("status %d: %s", status, output)
	}
}

func TestPushToAMirror(t *testing.T) {
	r := newPushRepo(t)
	mirror := filepath.Join(t.TempDir(), "mirror.git")
	r.git("init", "-q", "--bare", mirror)
	r.git("remote", "add", "--mirror=push", "backup", mirror)
	r.git("branch", "other")
	targets := r.gitCommit.PushTargets("backup", "main")
	if len(targets) != 1 || !targets[0].IsMirror || targets[0].Name() != "backup" {
		t.Fatalf("got %+v", targets)
	}
	if status := r.gitCommit.GitPush(context.Background(), targets[0], PUSH, "main"); status != 0 {
		t.Fatalf("the push failed: %q", r.gitCommit.GitRemotePushOutput())
	}
	if refs := r.git("ls-remote", "backup", "refs/heads/*"); strings.Count(refs, "\n") != 1 {
		t.Fatalf("the mirror has the branches:\n%s", refs)
	}
}

// setRefspecs replaces the values of a setting of origin, "fetch" or "push".
func (repo *pushRepo) setRefspecs(setting string, refspecs string) {
	repo.t.Helper()
	repo.gitErr("config", "--unset-all", "remote.origin."+setting)
	for refspec := range strings.FieldsSeq(refspecs) {
		repo.git("config", "--add", "remote.origin."+setting, refspec)
	}
}

// remote.<name>.fetch decides where the local copy of a remote branch is. The expected refs are the
// ones that git itself finds for a branch with that upstream.
func TestTrackingRefFollowsTheFetchSetting(t *testing.T) {
	r := newPushRepo(t)
	for _, test := range []struct{ refspecs, branch, want string }{
		{"+refs/heads/*:refs/remotes/origin/*", "main", "refs/remotes/origin/main"},
		{"+refs/heads/*:refs/cache/origin/*", "main", "refs/cache/origin/main"},
		{"+refs/heads/*:refs/cache/origin/*", "dir/x", "refs/cache/origin/dir/x"},
		{"+refs/heads/main:refs/remotes/origin/main", "main", "refs/remotes/origin/main"},
		{"+refs/heads/main:refs/remotes/origin/main", "dir/x", ""},
		{"+refs/heads/*:refs/a/* +refs/heads/main:refs/b/main", "main", "refs/a/main"},
		{"+refs/heads/main:refs/b/main +refs/heads/*:refs/a/*", "main", "refs/b/main"},
		{"+refs/heads/d*x:refs/a/q*z", "dir/x", "refs/a/qir/z"},
		{"+refs/*:refs/*", "main", "refs/heads/main"},
		{"^refs/heads/other +refs/heads/*:refs/a/*", "main", "refs/a/main"},
		{"refs/heads/main +refs/heads/*:refs/a/*", "main", "refs/a/main"},
		{"refs/heads/main", "main", ""},
		{"+main:refs/a/main +refs/heads/*:refs/b/*", "main", "refs/b/main"},
		{"", "main", ""},
	} {
		r.setRefspecs("fetch", test.refspecs)
		r.git("branch", "-f", "probe")
		r.git("config", "branch.probe.remote", "origin")
		r.git("config", "branch.probe.merge", "refs/heads/"+test.branch)
		if git := strings.TrimSpace(r.git("for-each-ref", "--format=%(upstream)", "refs/heads/probe")); git != test.want {
			t.Errorf("%q: git itself finds %q for %s, the test wants %q", test.refspecs, git, test.branch, test.want)
		}
		if got := trackingRef("origin", test.branch); got != test.want {
			t.Errorf("%q: got %q for %s, want %q", test.refspecs, got, test.branch, test.want)
		}
	}
}

// A fetch also accepts a short name of the remote branch. Git finds no upstream then, so the expected
// ref is the one that a real fetch writes.
func TestTrackingRefOfAShortFetchSource(t *testing.T) {
	for _, test := range []struct{ refspecs, branch, want string }{
		{"main:refs/a/main", "main", "refs/a/main"},
		{"+main:refs/a/main", "main", "refs/a/main"},
		{"+heads/main:refs/a/main", "main", "refs/a/main"},
		{"+dir/x:refs/a/x", "dir/x", "refs/a/x"},
		{"+main:refs/a/main +dir/x:refs/a/x", "dir/x", "refs/a/x"},
		{"+main:remotes/origin/copy", "main", "remotes/origin/copy"},
		{"+main:refs/a/main", "dir/x", ""},
		{"+x:refs/a/x", "dir/x", ""},
		{"main", "main", ""},
	} {
		t.Run(test.refspecs+" "+test.branch, func(t *testing.T) {
			r := newPushRepo(t)
			r.git("push", "-q", "origin", "main~1:refs/heads/dir/x", "main~1:refs/heads/x")
			r.setRefspecs("fetch", test.refspecs)
			r.git("fetch", "-q")
			if got := trackingRef("origin", test.branch); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
			if test.want == "" {
				return
			}
			if fetched, _, _ := strings.Cut(r.remoteLog(test.branch), "\t"); r.git("rev-parse", test.want) != fetched {
				t.Fatalf("git did not fetch %s into %s", test.branch, test.want)
			}
		})
	}
}

// A fetch of "main" prefers a tag of that name on the remote. The copy is not the branch then, and
// the push is refused.
func TestSafeForcePushWhenAShortFetchSourceIsATag(t *testing.T) {
	r := newPushRepo(t)
	r.git("push", "-q", "origin", "main~1:refs/tags/main")
	r.git("update-ref", "-d", "refs/remotes/origin/main")
	r.setRefspecs("fetch", "+main:refs/remotes/origin/main")
	r.git("fetch", "-q", "--no-tags")
	if r.git("rev-parse", "refs/remotes/origin/main") != r.git("rev-parse", "main~1") {
		t.Fatal("git did not fetch the tag")
	}
	r.git("commit", "-q", "--amend", "-m", "B2")
	before := r.remoteLog("main")
	if status, output := r.push(FORCEPUSHSAFE); status == 0 || r.remoteLog("main") != before {
		t.Fatalf("the remote branch was replaced: %s", output)
	}
}

// The protection of a safe force push works wherever the fetch setting puts the remote branches.
func TestSafeForcePushWithAnotherFetchSetting(t *testing.T) {
	setUps := map[string]func(r *pushRepo){
		"configured destination": func(r *pushRepo) { r.setRefspecs("push", "main:refs/heads/main") },
		"upstream":               func(r *pushRepo) {},
		"no upstream":            func(r *pushRepo) { r.git("branch", "--unset-upstream") },
	}
	for _, test := range []struct{ refspec, setUp string }{
		{"+refs/heads/*:refs/cache/origin/*", "configured destination"},
		{"+refs/heads/*:refs/cache/origin/*", "upstream"},
		{"+refs/heads/*:refs/cache/origin/*", "no upstream"},
		{"+main:refs/remotes/origin/main", "configured destination"},
		{"+main:refs/remotes/origin/main", "upstream"},
		{"+main:refs/remotes/origin/main", "no upstream"},
		{"+heads/main:refs/remotes/origin/main", "upstream"},
	} {
		t.Run(test.refspec+" "+test.setUp, func(t *testing.T) {
			r := newPushRepo(t)
			r.git("update-ref", "-d", "refs/remotes/origin/main")
			r.setRefspecs("fetch", test.refspec)
			r.git("fetch", "-q")
			setUps[test.setUp](r)

			r.git("commit", "-q", "--amend", "-m", "B2")
			if status, output := r.push(FORCEPUSHSAFE); status != 0 {
				t.Fatalf("the push of an amended commit failed: %s", output)
			}
			if remote := r.remoteLog("main"); !strings.HasPrefix(remote, r.git("rev-parse", "HEAD")) {
				t.Fatalf("the remote was not updated: %s", remote)
			}

			r.colleague.git("fetch", "-q")
			r.colleague.git("reset", "-q", "--hard", "origin/main")
			r.colleaguePushes()
			r.git("fetch", "-q")
			r.git("commit", "-q", "--amend", "-m", "B3")
			before := r.remoteLog("main")
			status, output := r.push(FORCEPUSHSAFE)
			if status == 0 || r.remoteLog("main") != before || !strings.Contains(output, "origin/main has 1 commit") {
				t.Fatalf("the commit of a colleague is not protected, status %d: %s", status, output)
			}
		})
	}
}
