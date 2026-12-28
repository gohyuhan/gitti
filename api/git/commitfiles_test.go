package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

func setupTestGitRepo(t *testing.T) (string, *GitCommitLog) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()

	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v, output: %s", strings.Join(args, " "), err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	run("init", "-b", "main")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.com")

	i18n.InitGittiLanguageMapping("en")
	executor.InitCmdExecutor(dir)
	logger := logging.InitGittiLogging(100, make(chan string, 10), 10)
	lock := InitGitProcessLock(logger)
	commitLog := InitGitCommitLog(make(chan string, 10), lock, 100, logger)

	return dir, commitLog
}

func TestCommitTouchedFilesAndOperations(t *testing.T) {
	dir, commitLog := setupTestGitRepo(t)
	ctx := context.Background()

	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v, output: %s", strings.Join(args, " "), err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	// 1. Initial Root Commit
	os.WriteFile(filepath.Join(dir, "file1.txt"), []byte("initial file 1\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "file2.txt"), []byte("initial file 2\n"), 0o644)
	run("add", "file1.txt", "file2.txt")
	run("commit", "-m", "Initial root commit")
	rootHash := run("rev-parse", "HEAD")

	rootFiles := commitLog.GetCommitTouchedFiles(ctx, rootHash)
	if len(rootFiles) != 2 {
		t.Fatalf("expected 2 files in root commit, got %d", len(rootFiles))
	}
	for _, f := range rootFiles {
		if f.Status != "A" {
			t.Errorf("expected status 'A' for root commit file, got %s for %s", f.Status, f.FilePathname)
		}
	}

	// 2. Second Commit: modify file1, delete file2, add file3
	os.WriteFile(filepath.Join(dir, "file1.txt"), []byte("modified file 1\n"), 0o644)
	run("rm", "file2.txt")
	os.WriteFile(filepath.Join(dir, "file3.txt"), []byte("new file 3\n"), 0o644)
	run("add", "file1.txt", "file3.txt")
	run("commit", "-m", "Second commit: mod, del, add")
	secondHash := run("rev-parse", "HEAD")

	secondFiles := commitLog.GetCommitTouchedFiles(ctx, secondHash)
	if len(secondFiles) != 3 {
		t.Fatalf("expected 3 files in second commit, got %d", len(secondFiles))
	}

	statusMap := make(map[string]string)
	for _, f := range secondFiles {
		statusMap[f.FilePathname] = f.Status
	}

	if statusMap["file1.txt"] != "M" {
		t.Errorf("expected file1.txt status 'M', got '%s'", statusMap["file1.txt"])
	}
	if statusMap["file2.txt"] != "D" {
		t.Errorf("expected file2.txt status 'D', got '%s'", statusMap["file2.txt"])
	}
	if statusMap["file3.txt"] != "A" {
		t.Errorf("expected file3.txt status 'A', got '%s'", statusMap["file3.txt"])
	}

	// 3. Test GetCommitFileDiff
	diffOutput := commitLog.GetCommitFileDiff(ctx, secondHash, "file1.txt", "")
	diffJoined := strings.Join(diffOutput, "\n")
	if !strings.Contains(diffJoined, "modified file 1") {
		t.Errorf("expected diff to contain 'modified file 1', got:\n%s", diffJoined)
	}

	// 4. Test CheckoutFileFromCommit:
	// Working directory has "modified file 1". Check out file1 from root commit.
	err := commitLog.CheckoutFileFromCommit(ctx, rootHash, "file1.txt")
	if err != nil {
		t.Fatalf("CheckoutFileFromCommit failed: %v", err)
	}
	content, _ := os.ReadFile(filepath.Join(dir, "file1.txt"))
	if string(content) != "initial file 1\n" {
		t.Errorf("expected file1.txt to have root commit content after checkout, got %s", string(content))
	}

	// Revert working tree back to second commit state
	run("checkout", "HEAD", "--", "file1.txt")

	// 5. Test DiscardFileFromCommit:
	// Discarding file1.txt from second commit should restore it to root commit state (HEAD~1)
	err = commitLog.DiscardFileFromCommit(ctx, secondHash, "file1.txt", "")
	if err != nil {
		t.Fatalf("DiscardFileFromCommit failed: %v", err)
	}
	content, _ = os.ReadFile(filepath.Join(dir, "file1.txt"))
	if string(content) != "initial file 1\n" {
		t.Errorf("expected file1.txt to have root commit content after discard, got %s", string(content))
	}

	// 5b. Test DiscardFileFromCommit for newly added file in non-root commit:
	// Discarding file3.txt (added in second commit) should remove it from working directory
	err = commitLog.DiscardFileFromCommit(ctx, secondHash, "file3.txt", "")
	if err != nil {
		t.Fatalf("DiscardFileFromCommit on added file in second commit failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "file3.txt")); !os.IsNotExist(err) {
		t.Errorf("expected file3.txt to be removed after discard, but it exists")
	}

	// 6. Test DiscardFileFromCommit on root commit:
	// Discarding a file added in root commit should remove the file from working directory
	err = commitLog.DiscardFileFromCommit(ctx, rootHash, "file1.txt", "")
	if err != nil {
		t.Fatalf("DiscardFileFromCommit on root commit failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "file1.txt")); !os.IsNotExist(err) {
		t.Errorf("expected file1.txt to be removed after root commit discard, but it exists")
	}
}

func TestCommitTouchedFilesRename(t *testing.T) {
	dir, commitLog := setupTestGitRepo(t)
	ctx := context.Background()

	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v, output: %s", strings.Join(args, " "), err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	os.WriteFile(filepath.Join(dir, "old_name.txt"), []byte("content for rename test\n"), 0o644)
	run("add", "old_name.txt")
	run("commit", "-m", "Commit before rename")

	run("mv", "old_name.txt", "new_name.txt")
	run("commit", "-m", "Rename file")
	renameCommitHash := run("rev-parse", "HEAD")

	files := commitLog.GetCommitTouchedFiles(ctx, renameCommitHash)
	if len(files) != 1 {
		t.Fatalf("expected 1 touched file for rename, got %d", len(files))
	}

	if !strings.HasPrefix(files[0].Status, "R") {
		t.Errorf("expected status starting with 'R', got '%s'", files[0].Status)
	}
	if files[0].FilePathname != "new_name.txt" {
		t.Errorf("expected FilePathname 'new_name.txt', got '%s'", files[0].FilePathname)
	}
	if files[0].OldPathname != "old_name.txt" {
		t.Errorf("expected OldPathname 'old_name.txt', got '%s'", files[0].OldPathname)
	}

	// Discard rename commit: should restore old_name.txt and remove new_name.txt
	err := commitLog.DiscardFileFromCommit(ctx, renameCommitHash, "new_name.txt", "old_name.txt")
	if err != nil {
		t.Fatalf("discard rename failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "new_name.txt")); !os.IsNotExist(err) {
		t.Errorf("expected new_name.txt to be removed after discarding rename")
	}
	oldContent, err := os.ReadFile(filepath.Join(dir, "old_name.txt"))
	if err != nil || string(oldContent) != "content for rename test\n" {
		t.Errorf("expected old_name.txt to be restored after discarding rename, got %s (err: %v)", string(oldContent), err)
	}
}

func TestCommitFilesSpecialCharactersPathspec(t *testing.T) {
	dir, commitLog := setupTestGitRepo(t)
	ctx := context.Background()

	run := func(args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v, output: %s", strings.Join(args, " "), err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	specialFile := "[id].tsx"
	os.WriteFile(filepath.Join(dir, specialFile), []byte("export default function Post() {}\n"), 0o644)
	run("add", specialFile)
	run("commit", "-m", "Add bracketed filename")
	commit1 := run("rev-parse", "HEAD")

	// GetCommitFileDiff should succeed
	diff := commitLog.GetCommitFileDiff(ctx, commit1, specialFile, "")
	if len(diff) == 0 {
		t.Errorf("expected non-empty diff for bracketed file")
	}

	// Modify file in working tree and checkout
	os.WriteFile(filepath.Join(dir, specialFile), []byte("modified content\n"), 0o644)
	err := commitLog.CheckoutFileFromCommit(ctx, commit1, specialFile)
	if err != nil {
		t.Fatalf("checkout failed for bracketed file: %v", err)
	}
	content, _ := os.ReadFile(filepath.Join(dir, specialFile))
	if string(content) != "export default function Post() {}\n" {
		t.Errorf("checkout did not restore original content: %s", string(content))
	}

	// Discard from commit 1 (added in commit 1) -> should be removed
	err = commitLog.DiscardFileFromCommit(ctx, commit1, specialFile, "")
	if err != nil {
		t.Fatalf("discard failed for bracketed file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, specialFile)); !os.IsNotExist(err) {
		t.Errorf("expected file to be removed after discarding root commit addition")
	}

	// Non-ASCII and space filename test with -z
	unicodeFile := "日本語 文件 with space.txt"
	os.WriteFile(filepath.Join(dir, unicodeFile), []byte("unicode content\n"), 0o644)
	run("add", unicodeFile)
	run("commit", "-m", "Add unicode file with space")
	commitUnicode := run("rev-parse", "HEAD")

	touched := commitLog.GetCommitTouchedFiles(ctx, commitUnicode)
	foundUnicode := false
	for _, f := range touched {
		if f.FilePathname == unicodeFile && f.Status == "A" {
			foundUnicode = true
			break
		}
	}
	if !foundUnicode {
		t.Fatalf("expected to find unicodeFile in touched files, got %+v", touched)
	}
}
