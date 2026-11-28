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

// setupInteractiveRebaseRepo creates an empty repo with isolated git config and
// returns the interactive rebase API, the repo dir and a git runner for it.
func setupInteractiveRebaseRepo(t *testing.T) (*GitInteractiveRebase, string, func(args ...string) string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	t.Setenv("GIT_EDITOR", "true")
	tempDir := t.TempDir()

	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = tempDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %s", args, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	run("init", "-b", "main")
	run("config", "commit.gpgsign", "false")

	i18n.InitGittiLanguageMapping("EN")
	executor.InitCmdExecutor(tempDir)
	logChan := make(chan string, 100)
	logger := logging.InitGittiLogging(100, logChan, 10)
	lock := InitGitProcessLock(logger)
	return InitGitInteractiveRebase(make(chan string, 100), lock, 100, logger), tempDir, run
}

func commitFile(t *testing.T, dir string, run func(args ...string) string, name, content, message string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	run("add", name)
	run("commit", "-m", message)
}

func commitInfosBySubject(t *testing.T, infos []CommitInfo, subjects ...string) []CommitInfo {
	t.Helper()
	var selected []CommitInfo
	for _, subject := range subjects {
		found := false
		for _, info := range infos {
			if info.Message == subject {
				selected = append(selected, info)
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("commit %q not found", subject)
		}
	}
	return selected
}

// A -> (side: S1) -> main: B -> merge M -> C. Topo order puts B after S1,
// so a todo built from the commit list slice used to lose B.
func setupMergeHistory(t *testing.T) (*GitInteractiveRebase, string, func(args ...string) string) {
	gIR, dir, run := setupInteractiveRebaseRepo(t)
	commitFile(t, dir, run, "a.txt", "a\n", "A")
	run("checkout", "-q", "-b", "side")
	commitFile(t, dir, run, "s1.txt", "s1\n", "S1")
	run("checkout", "-q", "main")
	commitFile(t, dir, run, "b.txt", "b\n", "B")
	run("merge", "--no-ff", "-q", "-m", "M", "side")
	commitFile(t, dir, run, "c.txt", "c\n", "C")
	return gIR, dir, run
}

func subjects(run func(args ...string) string) string {
	return strings.ReplaceAll(run("log", "--format=%s", "--topo-order"), "\n", ",")
}

func TestInteractiveRebaseKeepsCommitsBroughtInByMerge(t *testing.T) {
	t.Run("reword", func(t *testing.T) {
		gIR, _, run := setupMergeHistory(t)
		infos := gIR.GetCommitInfos()
		target := commitInfosBySubject(t, infos, "S1")[0]
		if _, err := gIR.GitInteractiveRebaseReword(context.Background(), infos, target, "S1 reworded", ""); err != nil {
			t.Fatalf("reword failed: %v", err)
		}
		got := run("log", "--format=%s")
		for _, want := range []string{"A", "B", "S1 reworded", "C"} {
			if !strings.Contains("\n"+got+"\n", "\n"+want+"\n") {
				t.Errorf("commit %q lost after reword, history: %s", want, subjects(run))
			}
		}
	})

	t.Run("drop", func(t *testing.T) {
		gIR, _, run := setupMergeHistory(t)
		infos := gIR.GetCommitInfos()
		selected := commitInfosBySubject(t, infos, "S1", "C")
		if _, err := gIR.GitInteractiveRebaseDrop(context.Background(), infos, selected); err != nil {
			t.Fatalf("drop failed: %v", err)
		}
		if got := subjects(run); got != "B,A" {
			t.Errorf("expected history B,A after dropping S1 and C, got %s", got)
		}
	})

	t.Run("fixup", func(t *testing.T) {
		gIR, dir, run := setupMergeHistory(t)
		infos := gIR.GetCommitInfos()
		selected := commitInfosBySubject(t, infos, "S1", "C")
		if _, err := gIR.GitInteractiveRebaseFixupSquash(context.Background(), infos, selected, "SQ", ""); err != nil {
			t.Fatalf("fixup failed: %v", err)
		}
		got := subjects(run)
		if !strings.Contains(got, "B") || !strings.Contains(got, "SQ") || strings.Contains(got, "S1") {
			t.Errorf("unexpected history after fixup: %s", got)
		}
		for _, name := range []string{"a.txt", "b.txt", "s1.txt", "c.txt"} {
			if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
				t.Errorf("%s missing after fixup: %v", name, err)
			}
		}
	})
}

// A fixup that stops on a conflict must still apply the new message after --continue.
func TestInteractiveRebaseFixupContinuesAfterConflict(t *testing.T) {
	gIR, dir, run := setupInteractiveRebaseRepo(t)
	commitFile(t, dir, run, "f.txt", "a\n", "A")
	commitFile(t, dir, run, "f.txt", "b\n", "B")
	commitFile(t, dir, run, "f.txt", "c\n", "C")
	commitFile(t, dir, run, "f.txt", "d\n", "D")

	infos := gIR.GetCommitInfos()
	selected := commitInfosBySubject(t, infos, "B", "D")
	if _, err := gIR.GitInteractiveRebaseFixupSquash(context.Background(), infos, selected, "new 'msg'", "line one\nline two"); err == nil {
		t.Fatalf("expected the fixup to stop on a conflict")
	}

	// resolve every stop by taking the incoming version, until the rebase finishes
	for i := 0; i < 5; i++ {
		gitDir := run("rev-parse", "--absolute-git-dir")
		if _, err := os.Stat(filepath.Join(gitDir, "rebase-merge")); err != nil {
			break
		}
		if strings.Contains(run("status", "--porcelain"), "UU") {
			run("checkout", "--theirs", "--", "f.txt")
			run("add", "f.txt")
		}
		cmd := exec.Command("git", "rebase", "--continue")
		cmd.Dir = dir
		cmd.CombinedOutput()
	}

	gitDir := run("rev-parse", "--absolute-git-dir")
	if _, err := os.Stat(filepath.Join(gitDir, "rebase-merge")); err == nil {
		t.Fatalf("rebase still in progress: %s", run("status"))
	}
	if got := subjects(run); got != "C,new 'msg',A" {
		t.Errorf("unexpected history after continue: %s", got)
	}
	if body := run("log", "-1", "--format=%B", "HEAD~1"); body != "new 'msg'\n\nline one\nline two" {
		t.Errorf("unexpected squashed commit message: %q", body)
	}
}

// git runs GIT_SEQUENCE_EDITOR through sh, so a temp dir with a space must still work.
func TestInteractiveRebaseDropWithSpaceInTempDir(t *testing.T) {
	gIR, dir, run := setupInteractiveRebaseRepo(t)
	spacedTemp := filepath.Join(t.TempDir(), "my tmp")
	if err := os.MkdirAll(spacedTemp, 0o755); err != nil {
		t.Fatal(err)
	}
	// os.TempDir reads TMPDIR on Unix and TMP/TEMP on Windows
	t.Setenv("TMPDIR", spacedTemp)
	t.Setenv("TMP", spacedTemp)
	t.Setenv("TEMP", spacedTemp)
	scriptPath, cleanup, err := gIR.buildNonInteractiveTodoCmd("")
	if err != nil {
		t.Fatalf("build sequence editor: %v", err)
	}
	cleanup()
	if !strings.HasPrefix(scriptPath, spacedTemp+string(filepath.Separator)) {
		t.Fatalf("expected the sequence editor under %q, got %q", spacedTemp, scriptPath)
	}
	commitFile(t, dir, run, "a.txt", "a\n", "A")
	commitFile(t, dir, run, "b.txt", "b\n", "B")
	commitFile(t, dir, run, "c.txt", "c\n", "C")

	infos := gIR.GetCommitInfos()
	selected := commitInfosBySubject(t, infos, "B")
	if out, err := gIR.GitInteractiveRebaseDrop(context.Background(), infos, selected); err != nil {
		t.Fatalf("drop failed: %v %v", err, out)
	}
	if got := subjects(run); got != "C,A" {
		t.Errorf("expected C,A, got %s", got)
	}
}
