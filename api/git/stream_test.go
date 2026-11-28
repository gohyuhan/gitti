package git

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// The tail of streamed output used to be dropped when cmd.Wait closed the pipe
// before the reader goroutine drained it.
func TestGitPullStreamedOutputIsComplete(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	gitPull := InitGitPull(make(chan string, 1000), r.lock, r.logger)

	for i := 0; i < 50; i++ {
		gitPull.ClearGitPullOutput()
		if status := gitPull.GitPull(context.Background(), GITPULL); status == 0 {
			t.Fatalf("expected pull without remote to fail")
		}
		if output := strings.Join(gitPull.GetGitPullOutput(), "\n"); !strings.Contains(output, "no tracking information") {
			t.Fatalf("run %d: incomplete pull output: %q", i, output)
		}
	}
}

func TestGitCommitStreamedOutputIsComplete(t *testing.T) {
	r := newTestRepo(t)
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)

	for i := 0; i < 30; i++ {
		r.write("a.txt", fmt.Sprintf("%d\n", i))
		r.git("add", "a.txt")
		gitCommit.ClearGitCommitOutput()
		message := fmt.Sprintf("commit number %d", i)
		if status := gitCommit.GitCommit(context.Background(), message, "", false); status != 0 {
			t.Fatalf("commit %d failed with %d", i, status)
		}
		if output := strings.Join(gitCommit.GitCommitOutput(), "\n"); !strings.Contains(output, message) {
			t.Fatalf("commit %d: incomplete output: %q", i, output)
		}
	}
}

// isStashSmall stops reading after a threshold; git must not be left blocked on the pipe.
func TestGitStashDetailLargeStashDoesNotHang(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	long := strings.Repeat("x", 200)
	for i := 0; i < 1500; i++ {
		r.write(fmt.Sprintf("%s-%04d.txt", long, i), "u\n")
	}
	r.git("stash", "push", "-q", "-u", "-m", "big")
	gitStash := InitGitStash(r.lock, r.logger)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	start := time.Now()
	detail := gitStash.GitStashDetail(ctx, "stash@{0}")
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("GitStashDetail took %s for a large stash", elapsed)
	}
	if len(detail) == 0 {
		t.Fatalf("expected stash detail output")
	}
}
