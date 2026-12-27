package git

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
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
	long := strings.Repeat("x", 100) // the whole path must stay below the 260 characters of Windows
	for i := 0; i < 3000; i++ {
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

// gitWaitsForHookJobs reports whether git itself, without gitti, waits for the background
// processes of a hook. Git 2.36 does.
func gitWaitsForHookJobs(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if err := cmd.Run(); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, ".git", "hooks", "post-commit"), []byte("#!/bin/sh\nsleep 2 &\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	git("commit", "-q", "--allow-empty", "-m", "x")
	isWaiting := time.Since(start) > 1500*time.Millisecond
	if runtime.GOOS == "windows" && !isWaiting {
		// Windows cannot delete the folder that the job runs in
		time.Sleep(2 * time.Second)
	}
	return isWaiting
}

// A hook that leaves a background process holding git's stderr must not keep the
// streamed command (and the git ops lock) waiting until that process exits.
func TestGitCommitReturnsWhenHookLeavesBackgroundProcess(t *testing.T) {
	r := newTestRepo(t)
	hook := filepath.Join(r.dir, ".git", "hooks", "post-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho hook-ran\nsleep 5 &\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "a\n")
	r.git("add", "a.txt")
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)

	start := time.Now()
	status := gitCommit.GitCommit(context.Background(), "with hook", "", false)
	if elapsed := time.Since(start); elapsed > 3*time.Second && !gitWaitsForHookJobs(t) {
		t.Fatalf("GitCommit waited %s for the hook's background process", elapsed)
	}
	if status != 0 {
		t.Fatalf("expected the commit to succeed, got %d", status)
	}
	output := strings.Join(gitCommit.GitCommitOutput(), "\n")
	if !strings.Contains(output, "hook-ran") || !strings.Contains(output, "with hook") {
		t.Fatalf("expected the hook and commit output, got %q", output)
	}
}

// Cancelling a streamed command (e.g. esc on a slow commit) must return promptly even when
// a hook started by git is still running and holding the output pipe.
func TestGitCommitCancelReturnsPromptlyWhileHookRuns(t *testing.T) {
	r := newTestRepo(t)
	hook := filepath.Join(r.dir, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho checking\nsleep 5\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		// the hook outlives git, and Windows cannot delete the folder it runs in
		t.Cleanup(func() { time.Sleep(5 * time.Second) })
	}
	r.write("a.txt", "a\n")
	r.git("add", "a.txt")
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	status := gitCommit.GitCommit(ctx, "cancelled", "", false)
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("cancelled GitCommit took %s to return", elapsed)
	}
	if status != -1 {
		t.Fatalf("expected a cancelled commit to report -1, got %d", status)
	}
	// the git ops lock must be free again for the next operation
	if !r.lock.CanProceedWithGitOps() {
		t.Fatalf("git ops lock still held after cancel")
	}
	r.lock.ReleaseGitOpsLock()
}

// A hook's background job that keeps writing after git exits must not be killed by
// SIGPIPE when gitti stops waiting for it.
func TestGitCommitLeavesHookBackgroundJobRunning(t *testing.T) {
	r := newTestRepo(t)
	marker := filepath.Join(t.TempDir(), "job")
	hook := "#!/bin/sh\n(trap 'echo sigpipe > \"" + marker + ".sigpipe\"; exit 1' PIPE; i=0; while [ $i -lt 15 ]; do echo bg$i; i=$((i+1)); sleep 0.1; done; touch \"" + marker + ".done\") &\n"
	if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", "post-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "a\n")
	r.git("add", "a.txt")
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)

	start := time.Now()
	if status := gitCommit.GitCommit(context.Background(), "bg job", "", false); status != 0 {
		t.Fatalf("expected the commit to succeed, got %d", status)
	}
	if elapsed := time.Since(start); elapsed > 1200*time.Millisecond && !gitWaitsForHookJobs(t) {
		t.Fatalf("GitCommit waited %s for the hook's background job", elapsed)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(marker + ".done"); err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := os.Stat(marker + ".sigpipe"); err == nil {
		t.Fatalf("the hook's background job was killed by SIGPIPE")
	}
	if _, err := os.Stat(marker + ".done"); err != nil {
		t.Fatalf("the hook's background job did not finish: %v", err)
	}
}

// A hook printing a line longer than the scanner limit must not block git.
func TestGitCommitWithHugeHookOutputLine(t *testing.T) {
	r := newTestRepo(t)
	hook := "#!/bin/sh\nhead -c 3000000 /dev/zero | tr '\\0' x\n"
	if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", "post-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "a\n")
	r.git("add", "a.txt")
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	status := gitCommit.GitCommit(ctx, "huge hook output", "", false)
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("GitCommit took %s with a huge hook output line", elapsed)
	}
	if status != 0 {
		t.Fatalf("expected the commit to succeed, got %d", status)
	}
}

func TestHandleProgressOutputStreamStripsEraseLine(t *testing.T) {
	scanner := bufio.NewScanner(strings.NewReader("Rebasing (1/1)\r\x1b[KSuccessfully rebased.\n"))
	scanner.Split(splitOnCarriageReturnOrNewline)
	var output []string
	cursor := 0
	for scanner.Scan() {
		cursor, output = handleProgressOutputStream(cursor, scanner, output)
	}
	if len(output) != 1 || output[0] != "Successfully rebased." {
		t.Fatalf("unexpected streamed output %q", output)
	}
}

// Output after an over-long line must still be shown (here: the hook's failure reason).
func TestGitCommitKeepsOutputAfterOverlongLine(t *testing.T) {
	r := newTestRepo(t)
	hook := "#!/bin/sh\nhead -c 3000000 /dev/zero | tr '\\0' x\necho\necho 'reason: lint failed'\nexit 1\n"
	if err := os.WriteFile(filepath.Join(r.dir, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write("a.txt", "a\n")
	r.git("add", "a.txt")
	gitCommit := InitGitCommit(make(chan string, 1000), r.lock, r.logger)

	if status := gitCommit.GitCommit(context.Background(), "blocked", "", false); status == 0 {
		t.Fatalf("expected the pre-commit hook to block the commit")
	}
	output := gitCommit.GitCommitOutput()
	if len(output) < 2 || output[len(output)-1] != "reason: lint failed" {
		t.Fatalf("expected the failure reason after the long line, got %d lines ending %q", len(output), output[len(output)-1:])
	}
	if long := output[0]; len(long) > MAX_STREAMED_LINE_LENGTH+len("…") || !strings.HasSuffix(long, "…") {
		t.Fatalf("expected the long line shown truncated, got %d bytes", len(long))
	}
}

func TestLimitTokenLength(t *testing.T) {
	scanner := bufio.NewScanner(strings.NewReader("short\n" + strings.Repeat("y", 50) + "\rnext\rlast"))
	scanner.Buffer(make([]byte, 0, 8), 64)
	scanner.Split(limitTokenLength(splitOnCarriageReturnOrNewline, 16))
	var tokens []string
	for scanner.Scan() {
		tokens = append(tokens, scanner.Text())
	}
	want := []string{"short", strings.Repeat("y", 16) + "…\r", "next\r", "last"}
	if scanner.Err() != nil || !slices.Equal(tokens, want) {
		t.Fatalf("expected %q, got %q (err %v)", want, tokens, scanner.Err())
	}
}

// A line longer than the scanner buffer keeps its trailing "\r", so a long progress update
// still replaces its row; one that ends at EOF is still shown.
func TestLimitTokenLengthBeyondBuffer(t *testing.T) {
	scan := func(input string) []string {
		scanner := bufio.NewScanner(strings.NewReader(input))
		scanner.Buffer(make([]byte, 0, 8), 64)
		scanner.Split(limitTokenLength(splitOnCarriageReturnOrNewline, 16))
		var tokens []string
		for scanner.Scan() {
			tokens = append(tokens, scanner.Text())
		}
		if scanner.Err() != nil {
			t.Fatalf("scan error: %v", scanner.Err())
		}
		return tokens
	}
	if got, want := scan(strings.Repeat("y", 200)+"\rdone\n"), []string{strings.Repeat("y", 16) + "…\r", "done"}; !slices.Equal(got, want) {
		t.Fatalf("expected %q, got %q", want, got)
	}
	if got, want := scan("first\n"+strings.Repeat("z", 200)), []string{"first", strings.Repeat("z", 16) + "…"}; !slices.Equal(got, want) {
		t.Fatalf("expected %q, got %q", want, got)
	}

	// end to end with the progress handler: the shortened update is replaced by "done"
	scanner := bufio.NewScanner(strings.NewReader(strings.Repeat("x", 200) + "\rdone\n"))
	scanner.Buffer(make([]byte, 0, 8), 64)
	scanner.Split(limitTokenLength(splitOnCarriageReturnOrNewline, 16))
	var output []string
	cursor := 0
	for scanner.Scan() {
		cursor, output = handleProgressOutputStream(cursor, scanner, output)
	}
	if !slices.Equal(output, []string{"done"}) {
		t.Fatalf("expected the long progress row replaced by done, got %q", output)
	}
}
