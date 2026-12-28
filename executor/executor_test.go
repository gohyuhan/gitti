package executor

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func initRepo(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", "Test"},
		{"config", "user.email", "test@example.com"},
		{"commit", "-q", "--allow-empty", "-m", "base"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	InitCmdExecutor(dir)
	return dir
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(path); err == nil {
			return
		}
	}
	t.Fatalf("%s was never created", path)
}

// "commit -a" holds .git/index.lock while the hook runs. A git that is killed leaves the file
// behind, and every later git command in the repository then fails.
func TestCancelledGitRemovesItsLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows can only kill a process")
	}
	dir := initRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".git", "hooks", "pre-commit"), []byte("#!/bin/sh\ntouch .git/hook-runs\nexec sleep 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := GittiCmdExecutor.RunGitCmdWithContext(ctx, []string{"commit", "-a", "--allow-empty", "-m", "cancelled"}, false)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitForFile(t, filepath.Join(dir, ".git", "hook-runs"))
	lock := filepath.Join(dir, ".git", "index.lock")
	if _, err := os.Stat(lock); err != nil {
		t.Fatalf("the test setup holds no lock: %v", err)
	}
	cancel()
	if err := cmd.Wait(); err == nil {
		t.Fatal("the cancelled command succeeded")
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Fatalf("index.lock was left behind (%v)", err)
	}
}

func TestCancelledGitThatIgnoresTheSignalIsKilled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows can only kill a process")
	}
	dir := initRepo(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := GittiCmdExecutor.RunGitCmdWithContext(ctx, []string{"version"}, false)
	// stand in for git with a process that ignores SIGTERM
	shell, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("needs sh")
	}
	cmd.Path, cmd.Args = shell, []string{"sh", "-c", "trap '' TERM; touch ready; while :; do sleep 1; done"}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waitForFile(t, filepath.Join(dir, "ready"))
	cancel()
	start := time.Now()
	if err := cmd.Wait(); err == nil {
		t.Fatal("the cancelled command succeeded")
	}
	if elapsed := time.Since(start); elapsed > CANCEL_GRACE_PERIOD+2*time.Second {
		t.Fatalf("the command ran for %s after it was cancelled", elapsed)
	}
}
