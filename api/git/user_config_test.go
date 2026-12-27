package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// signCommits makes git sign every commit and print the signature check in every log. A small
// script stands in for gpg, so the test needs no key.
func (r *testRepo) signCommits() {
	r.t.Helper()
	const fakeGpg = `#!/bin/sh
case "$*" in
*--verify*)
	echo "gpg: Signature made by the test" >&2
	echo "[GNUPG:] GOODSIG 0123456789ABCDEF Test"
	;;
*)
	cat >/dev/null
	echo "[GNUPG:] SIG_CREATED D" >&2
	printf -- '-----BEGIN PGP SIGNATURE-----\n\ntest\n-----END PGP SIGNATURE-----\n'
	;;
esac
`
	path := filepath.Join(r.t.TempDir(), "fake-gpg")
	if err := os.WriteFile(path, []byte(fakeGpg), 0o755); err != nil {
		r.t.Fatal(err)
	}
	r.git("config", "gpg.program", filepath.ToSlash(path))
	r.git("config", "user.signingkey", "test")
	r.git("config", "commit.gpgsign", "true")
	r.git("config", "log.showSignature", "true")
}

// log.showSignature puts the signature check in front of git's formatted output.
func TestSignatureOutputDoesNotReachParsedData(t *testing.T) {
	r := newTestRepo(t)
	r.signCommits()
	r.commit("a.txt", "a\n", "first title")
	r.commit("a.txt", "b\n", "second title")
	if out := r.git("log", "-1", "--format=%s"); out == "second title" {
		t.Fatalf("the test setup prints no signature check: %q", out)
	}
	hash := r.git("rev-parse", "HEAD")

	gitCommit := InitGitCommit(make(chan string, 100), r.lock, r.logger)
	if got := gitCommit.GetLatestCommitMsgAndDesc(); got.Message != "second title" || got.Description != "" {
		t.Errorf("amend is prefilled with %+v", got)
	}

	rebase := InitGitInteractiveRebase(make(chan string, 100), r.lock, 100, r.logger)
	commits := rebase.GetCommitInfos()
	if len(commits) != 2 || commits[0].Hash != hash || commits[0].Message != "second title" {
		t.Errorf("interactive rebase lists %+v", commits)
	}

	r.write("a.txt", "c\n")
	gitStash := InitGitStash(r.lock, r.logger)
	r.git("stash", "push", "-m", "work")
	gitStash.GetLatestStashInfo()
	if stashes := gitStash.AllStash(); len(stashes) != 1 || !strings.Contains(stashes[0].Message, "work") || stashes[0].Id != "stash@{0}" {
		t.Errorf("stash list is %+v", stashes)
	}

	r.git("stash", "drop", "-q")
	commitLog := InitGitCommitLog(make(chan string, 100), r.lock, 100, r.logger)
	if files := commitLog.GetCommitTouchedFiles(context.Background(), hash); len(files) != 1 || files[0].FilePathname != "a.txt" {
		t.Errorf("files of the commit are %+v", files)
	}
	if parents := commitLog.GetCommitHashParentInfo(hash); len(parents) != 1 || parents[0].ParentCommitMessage != "first title" {
		t.Errorf("parents of the commit are %+v", parents)
	}
}
