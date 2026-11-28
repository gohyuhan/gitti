package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

func setupTestGitRepoWithTag(t *testing.T, tagName string) (*GitTag, *GitBranch, string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	tempDir := t.TempDir()

	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = tempDir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s", args, string(out))
		}
	}

	run("init")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.com")

	dummyFile := filepath.Join(tempDir, "test.txt")
	if err := os.WriteFile(dummyFile, []byte("hello world\n"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	run("add", "test.txt")
	run("commit", "-m", "initial commit")
	run("tag", "-a", tagName, "-m", "annotated tag "+tagName)

	// Add a second commit so the tag points to an older commit
	dummyFile2 := filepath.Join(tempDir, "test2.txt")
	if err := os.WriteFile(dummyFile2, []byte("second commit\n"), 0644); err != nil {
		t.Fatalf("failed to write test file 2: %v", err)
	}
	run("add", "test2.txt")
	run("commit", "-m", "second commit")

	i18n.InitGittiLanguageMapping("EN")
	executor.InitCmdExecutor(tempDir)
	logChan := make(chan string, 100)
	logger := logging.InitGittiLogging(100, logChan, 10)
	lock := InitGitProcessLock(logger)
	gitTag := InitGitTag(logChan, lock, logger)
	gitBranch := InitGitBranch(lock, true, logger)

	return gitTag, gitBranch, tempDir
}

func TestGitCreateNewBranchBasedOnTagAndSwitch(t *testing.T) {
	_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1.2.3")

	newBranch := "feature-from-tag"
	gitBranch.GitCreateNewBranchBasedOnTagAndSwitch(newBranch, "v1.2.3")

	gitBranch.GetLatestBranchesInfo()
	current := gitBranch.CurrentCheckOut()
	if current.BranchName != newBranch {
		t.Errorf("expected current branch to be %s, got %s", newBranch, current.BranchName)
	}

	// Verify HEAD points to the tag commit, not the latest commit
	headCmd := exec.Command("git", "rev-parse", "HEAD")
	headCmd.Dir = tempDir
	headOut, err := headCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse HEAD: %v", err)
	}

	tagCmd := exec.Command("git", "rev-parse", "v1.2.3^{commit}")
	tagCmd.Dir = tempDir
	tagOut, err := tagCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse tag commit: %v", err)
	}

	if string(headOut) != string(tagOut) {
		t.Errorf("expected HEAD (%s) to match tag commit (%s)", string(headOut), string(tagOut))
	}
}

func TestGitCreateNewBranchBasedOnTagAndSwitch_NonExistentTag(t *testing.T) {
	_, gitBranch, _ := setupTestGitRepoWithTag(t, "v1.2.3")

	gitBranch.GetLatestBranchesInfo()
	initialBranch := gitBranch.CurrentCheckOut().BranchName
	gitBranch.GitCreateNewBranchBasedOnTagAndSwitch("invalid-branch", "nonexistent-tag")

	gitBranch.GetLatestBranchesInfo()
	current := gitBranch.CurrentCheckOut()
	if current.BranchName != initialBranch {
		t.Errorf("expected current branch to remain %s, got %s", initialBranch, current.BranchName)
	}
}

func TestGitCreateNewBranchBasedOnTagAndSwitch_AmbiguousBranchName(t *testing.T) {
	_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1.2.3")

	// Create an ambiguous branch named tags/v1.2.3
	cmdBranch := exec.Command("git", "branch", "tags/v1.2.3")
	cmdBranch.Dir = tempDir
	if err := cmdBranch.Run(); err != nil {
		t.Fatalf("git branch failed: %v", err)
	}

	newBranch := "branch-from-ambiguous-tag"
	gitBranch.GitCreateNewBranchBasedOnTagAndSwitch(newBranch, "v1.2.3")

	gitBranch.GetLatestBranchesInfo()
	current := gitBranch.CurrentCheckOut()
	if current.BranchName != newBranch {
		t.Errorf("expected current branch to be %s, got %s", newBranch, current.BranchName)
	}

	// Verify HEAD points to tag commit (older commit), not tags/v1.2.3 branch
	headCmd := exec.Command("git", "rev-parse", "HEAD")
	headCmd.Dir = tempDir
	headOut, err := headCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse HEAD: %v", err)
	}

	tagCmd := exec.Command("git", "rev-parse", "v1.2.3^{commit}")
	tagCmd.Dir = tempDir
	tagOut, err := tagCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse tag commit: %v", err)
	}

	if string(headOut) != string(tagOut) {
		t.Errorf("expected HEAD (%s) to match tag commit (%s)", string(headOut), string(tagOut))
	}
}

func TestGitSwitchBranch_TagDetachedHead(t *testing.T) {
	_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1.0.0")

	output, success := gitBranch.GitSwitchBranch("v1.0.0", true)
	if !success {
		t.Fatalf("GitSwitchBranch failed, output: %v", output)
	}

	// Verify HEAD is detached: git symbolic-ref -q HEAD fails
	symCmd := exec.Command("git", "symbolic-ref", "-q", "HEAD")
	symCmd.Dir = tempDir
	if err := symCmd.Run(); err == nil {
		t.Errorf("expected symbolic-ref to fail for detached HEAD, but succeeded")
	}

	// Verify HEAD points to the tag commit
	headCmd := exec.Command("git", "rev-parse", "HEAD")
	headCmd.Dir = tempDir
	headOut, err := headCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse HEAD: %v", err)
	}

	tagCmd := exec.Command("git", "rev-parse", "v1.0.0^{commit}")
	tagCmd.Dir = tempDir
	tagOut, err := tagCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse tag commit: %v", err)
	}

	if string(headOut) != string(tagOut) {
		t.Errorf("expected HEAD (%s) to match tag commit (%s)", string(headOut), string(tagOut))
	}
}

func TestGitSwitchBranchWithChanges_TagDetachedHead(t *testing.T) {
	_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1.0.0")

	output, success := gitBranch.GitSwitchBranchWithChanges("v1.0.0", true)
	if !success {
		t.Fatalf("GitSwitchBranchWithChanges failed, output: %v", output)
	}

	symCmd := exec.Command("git", "symbolic-ref", "-q", "HEAD")
	symCmd.Dir = tempDir
	if err := symCmd.Run(); err == nil {
		t.Errorf("expected symbolic-ref to fail for detached HEAD, but succeeded")
	}

	headCmd := exec.Command("git", "rev-parse", "HEAD")
	headCmd.Dir = tempDir
	headOut, err := headCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse HEAD: %v", err)
	}

	tagCmd := exec.Command("git", "rev-parse", "v1.0.0^{commit}")
	tagCmd.Dir = tempDir
	tagOut, err := tagCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse tag commit: %v", err)
	}

	if string(headOut) != string(tagOut) {
		t.Errorf("expected HEAD (%s) to match tag commit (%s)", string(headOut), string(tagOut))
	}
}

func TestGitSwitchBranch_TagAmbiguousBranchName(t *testing.T) {
	_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1.0.0")

	// Create an ambiguous branch named tags/v1.0.0
	cmdBranch := exec.Command("git", "branch", "tags/v1.0.0")
	cmdBranch.Dir = tempDir
	if err := cmdBranch.Run(); err != nil {
		t.Fatalf("git branch failed: %v", err)
	}

	output, success := gitBranch.GitSwitchBranch("v1.0.0", true)
	if !success {
		t.Fatalf("GitSwitchBranch failed, output: %v", output)
	}

	// Must be on tag commit (detached HEAD), not on branch tags/v1.0.0
	tagCmd := exec.Command("git", "rev-parse", "v1.0.0^{commit}")
	tagCmd.Dir = tempDir
	tagOut, err := tagCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse tag commit: %v", err)
	}

	headCmd := exec.Command("git", "rev-parse", "HEAD")
	headCmd.Dir = tempDir
	headOut, err := headCmd.Output()
	if err != nil {
		t.Fatalf("failed to rev-parse HEAD: %v", err)
	}

	if string(headOut) != string(tagOut) {
		t.Errorf("expected HEAD to match tag commit, got %s vs %s", string(headOut), string(tagOut))
	}
}

func TestGitSwitchBranch_BranchNamedRefsTags(t *testing.T) {
	_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1.0.0")

	// Create a branch named refs/tags/custom
	cmdBranch := exec.Command("git", "branch", "refs/tags/custom")
	cmdBranch.Dir = tempDir
	if err := cmdBranch.Run(); err != nil {
		t.Fatalf("git branch failed: %v", err)
	}

	// Normal branch switch (detach = false) should switch to the branch without detaching HEAD
	output, success := gitBranch.GitSwitchBranch("refs/tags/custom", false)
	if !success {
		t.Fatalf("GitSwitchBranch failed, output: %v", output)
	}

	// Verify HEAD is NOT detached
	symCmd := exec.Command("git", "symbolic-ref", "-q", "HEAD")
	symCmd.Dir = tempDir
	symOut, err := symCmd.Output()
	if err != nil {
		t.Fatalf("expected symbolic-ref to succeed for branch switch, got error: %v", err)
	}
	if string(symOut) != "refs/heads/refs/tags/custom\n" {
		t.Errorf("expected HEAD on refs/heads/refs/tags/custom, got %s", string(symOut))
	}
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v failed: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}

func TestGitSwitchBranch_DetachToTagNamedLikeRef(t *testing.T) {
	for _, withChanges := range []bool{false, true} {
		// tag "v1" is on the first commit, tag "refs/tags/v1" (ref refs/tags/refs/tags/v1) is on HEAD
		_, gitBranch, tempDir := setupTestGitRepoWithTag(t, "v1")
		gitOutput(t, tempDir, "tag", "refs/tags/v1")
		want := gitOutput(t, tempDir, "rev-parse", "refs/tags/refs/tags/v1^{commit}")

		var ok bool
		if withChanges {
			_, ok = gitBranch.GitSwitchBranchWithChanges("refs/tags/v1", true)
		} else {
			_, ok = gitBranch.GitSwitchBranch("refs/tags/v1", true)
		}
		if !ok {
			t.Fatalf("withChanges=%v: expected checkout to succeed", withChanges)
		}
		if got := gitOutput(t, tempDir, "rev-parse", "HEAD"); got != want {
			t.Errorf("withChanges=%v: expected HEAD at tag 'refs/tags/v1' (%s), got %s", withChanges, want, got)
		}
	}
}

func TestGetLatestBranchesInfo_DetachedHead(t *testing.T) {
	_, gitBranch, _ := setupTestGitRepoWithTag(t, "v1.0.0")
	if _, ok := gitBranch.GitSwitchBranch("v1.0.0", true); !ok {
		t.Fatalf("expected checkout of tag to succeed")
	}

	gitBranch.GetLatestBranchesInfo()
	current := gitBranch.CurrentCheckOut()
	if !current.IsCheckedOut || !current.IsDetached {
		t.Errorf("expected current checkout to be checked out and detached, got %+v", current)
	}
	branches := gitBranch.AllBranches()
	if len(branches) != 1 || branches[0].BranchName != "master" || branches[0].IsDetached {
		t.Errorf("expected only branch 'master', got %+v", branches)
	}
}
