package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/logging"
)

func (r *testRepo) gitFiles() *GitFiles {
	gf := InitGitFile(make(chan string, 1000), r.lock, r.logger)
	gf.GetGitFilesStatus()
	return gf
}

func TestStageOrUnstageFileUnstagesBothSidesOfRename(t *testing.T) {
	r := newTestRepo(t)
	r.commit("old.txt", "content\n", "A")
	r.git("mv", "old.txt", "new.txt")

	r.gitFiles().StageOrUnstageFile("new.txt")
	status := r.git("status", "--porcelain")
	if status != "D old.txt\n?? new.txt" {
		t.Fatalf("expected rename fully unstaged, got:\n%s", status)
	}
}

// A content line "-- comment" shows up as "--- comment" when deleted; it is a change, not a header.
func TestStageLineTreatsTripleDashContentAsChange(t *testing.T) {
	r := newTestRepo(t)
	r.commit("x.sql", "-- comment\nselect 1;\n", "A")
	r.write("x.sql", "select 1;\nselect 3;\n")

	diffLines := strings.Split(r.git("diff", "--no-color", "--", "x.sql"), "\n")
	addIndex := slices.Index(diffLines, "+select 3;")
	delIndex := slices.Index(diffLines, "--- comment")
	if addIndex < 0 || delIndex < 0 {
		t.Fatalf("unexpected diff:\n%s", strings.Join(diffLines, "\n"))
	}

	gf := r.gitFiles()
	gf.StageLine("x.sql", diffLines, 0, addIndex)
	staged := r.git("diff", "--cached", "--no-color", "--", "x.sql")
	if !strings.Contains(staged, "+select 3;") || strings.Contains(staged, "--- comment") {
		t.Fatalf("expected only the addition staged, got:\n%s", staged)
	}

	// the deletion itself must be selectable as a change
	r.git("reset", "-q")
	gf.GetGitFilesStatus()
	gf.StageLine("x.sql", diffLines, 0, delIndex)
	staged = r.git("diff", "--cached", "--no-color", "--", "x.sql")
	if !strings.Contains(staged, "--- comment") || strings.Contains(staged, "+select 3;") {
		t.Fatalf("expected only the deletion staged, got:\n%s", staged)
	}
}

// delete/modify conflict: the side that deleted the file has no version to check out.
func setupDeleteModifyConflict(t *testing.T) *testRepo {
	r := newTestRepo(t)
	r.commit("f.txt", "base\n", "A")
	r.git("checkout", "-q", "-b", "other")
	r.commit("f.txt", "theirs\n", "modify")
	r.git("checkout", "-q", "main")
	r.git("rm", "-q", "f.txt")
	r.git("commit", "-q", "-m", "delete")
	if _, err := r.gitErr("merge", "other"); err == nil {
		t.Fatalf("expected merge conflict")
	}
	if status := r.git("status", "--porcelain"); status != "DU f.txt" {
		t.Fatalf("expected DU conflict, got %q", status)
	}
	return r
}

func TestGitResolveConflictDeleteModify(t *testing.T) {
	t.Run("accept ours removes the file", func(t *testing.T) {
		r := setupDeleteModifyConflict(t)
		r.gitFiles().GitResolveConflict("f.txt", CONFLICTACCEPTOURSCHANGES)
		if status := r.git("status", "--porcelain"); status != "" {
			t.Fatalf("expected conflict resolved by deletion, got %q", status)
		}
	})
	t.Run("accept theirs keeps their version", func(t *testing.T) {
		r := setupDeleteModifyConflict(t)
		r.gitFiles().GitResolveConflict("f.txt", CONFLICTACCEPTTHEIRSCHANGES)
		content, err := os.ReadFile(filepath.Join(r.dir, "f.txt"))
		if err != nil || string(content) != "theirs\n" {
			t.Fatalf("expected their version, got %q (%v)", content, err)
		}
	})
}

func TestGitStashPopConflictKeepsGitOutput(t *testing.T) {
	r := newTestRepo(t)
	r.commit("f.txt", "content\n", "A")
	r.write("f.txt", "stashed\n")
	r.git("stash", "push", "-q")
	r.commit("f.txt", "committed\n", "B")

	// pop on top of a conflicting change: git's CONFLICT message must reach the caller
	output, code := InitGitStash(r.lock, r.logger).GitStashPop("stash@{0}")
	if code == 0 {
		t.Fatalf("expected conflicting pop to fail")
	}
	if !strings.Contains(strings.Join(output, "\n"), "CONFLICT") {
		t.Fatalf("expected git's conflict message in output, got %v", output)
	}
}

func TestTopoOrderCherryPickedCommit(t *testing.T) {
	r := newTestRepo(t)
	t.Setenv("GIT_COMMITTER_DATE", "2030-01-01T00:00:00")
	r.commit("a.txt", "a\n", "parent")
	parent := r.git("rev-parse", "HEAD")
	t.Setenv("GIT_COMMITTER_DATE", "2020-01-01T00:00:00")
	r.commit("b.txt", "b\n", "child")
	child := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "--orphan", "side")
	r.git("rm", "-q", "-r", "--cached", ".")
	r.commit("c.txt", "c\n", "unrelated")
	unrelated := r.git("rev-parse", "HEAD")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	got := gCL.topoOrderCherryPickedCommit([]string{unrelated, child, parent})
	want := []string{unrelated, parent, child}
	if !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestGetCommitHashParentInfoKeepsPipesInSubject(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "fix a || b case")
	r.commit("b.txt", "b\n", "child")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	parents := gCL.GetCommitHashParentInfo(r.git("rev-parse", "HEAD"))
	if len(parents) != 1 || parents[0].ParentCommitMessage != "fix a || b case" {
		t.Fatalf("unexpected parent info %+v", parents)
	}
}

func TestGetCommitTouchedFilesAndDiffForMergeAndRename(t *testing.T) {
	r := newTestRepo(t)
	r.commit("f.txt", strings.Repeat("same line\n", 20), "A")
	r.git("checkout", "-q", "-b", "side")
	r.commit("s.txt", "s\n", "S")
	r.git("checkout", "-q", "main")
	r.commit("m.txt", "m\n", "B")
	r.git("merge", "--no-ff", "-q", "-m", "merge", "side")
	merge := r.git("rev-parse", "HEAD")
	r.git("mv", "f.txt", "g.txt")
	r.git("commit", "-q", "-m", "rename")
	rename := r.git("rev-parse", "HEAD")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	ctx := context.Background()

	mergeFiles := gCL.GetCommitTouchedFiles(ctx, merge)
	if len(mergeFiles) != 1 || mergeFiles[0].FilePathname != "s.txt" || mergeFiles[0].Status != "A" {
		t.Fatalf("expected merge to list s.txt against its first parent, got %+v", mergeFiles)
	}
	if diff := ansi.Strip(strings.Join(gCL.GetCommitFileDiff(ctx, merge, "s.txt", ""), "\n")); !strings.Contains(diff, "+s") {
		t.Fatalf("expected merge file diff, got:\n%s", diff)
	}

	renameFiles := gCL.GetCommitTouchedFiles(ctx, rename)
	if len(renameFiles) != 1 || renameFiles[0].OldPathname != "f.txt" || renameFiles[0].FilePathname != "g.txt" {
		t.Fatalf("unexpected rename touched files %+v", renameFiles)
	}
	diff := ansi.Strip(strings.Join(gCL.GetCommitFileDiff(ctx, rename, "g.txt", "f.txt"), "\n"))
	if !strings.Contains(diff, "rename from f.txt") || strings.Contains(diff, "new file mode") {
		t.Fatalf("expected a rename diff, got:\n%s", diff)
	}
}

func TestGetLatestCommitMsgAndDescKeepsMultiLineMessage(t *testing.T) {
	r := newTestRepo(t)
	r.write("a.txt", "a\n")
	r.git("add", "a.txt")
	r.git("commit", "-q", "-m", "line one\nline two\n\nbody")

	gc := InitGitCommit(make(chan string, 1000), r.lock, r.logger)
	got := gc.GetLatestCommitMsgAndDesc()
	if got.Message != "line one" || got.Description != "line two\n\nbody" {
		t.Fatalf("unexpected prefill %+v", got)
	}

	r.commit("b.txt", "b\n", "subject only")
	if got := gc.GetLatestCommitMsgAndDesc(); got.Message != "subject only" || got.Description != "" {
		t.Fatalf("unexpected prefill %+v", got)
	}
}

// After resolving the first stopped commit of a multi-commit cherry-pick by hand,
// only sequencer/todo says the operation is still in progress.
func TestCheckCurrentGitStateDetectsSequencer(t *testing.T) {
	r := newTestRepo(t)
	r.commit("f.txt", "base\n", "A")
	r.git("checkout", "-q", "-b", "other")
	r.commit("f.txt", "other\n", "X")
	x := r.git("rev-parse", "HEAD")
	r.commit("y.txt", "y\n", "Y")
	y := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "main")
	r.commit("f.txt", "main\n", "B")
	if _, err := r.gitErr("cherry-pick", x, y); err == nil {
		t.Fatalf("expected cherry-pick conflict")
	}
	r.write("f.txt", "resolved\n")
	r.git("add", "f.txt")
	r.git("commit", "-q", "--no-edit")

	gSUU := InitGitStateUniversalUtils(r.git("rev-parse", "--absolute-git-dir"), r.lock, r.logger)
	gSUU.CheckCurrentGitState()
	if state := gSUU.GetCurrentGitState(); state != "CHERRY-PICK" {
		t.Fatalf("expected CHERRY-PICK state, got %q", state)
	}
	gSUU.GitUniversalContinue()
	gSUU.CheckCurrentGitState()
	if state := gSUU.GetCurrentGitState(); state != "" {
		t.Fatalf("expected no state after continue, got %q", state)
	}
	if _, err := os.Stat(filepath.Join(r.dir, "y.txt")); err != nil {
		t.Fatalf("expected the remaining commit to be picked: %v", err)
	}
}

func TestGetLatestRefLogIgnoresUserDecorateAndColor(t *testing.T) {
	r := newTestRepo(t)
	r.git("config", "log.decorate", "full")
	r.git("config", "color.ui", "always")
	r.commit("a.txt", "a\n", "A")

	grl := InitGitRefLog(make(chan string, 1000), r.lock, 10, r.logger)
	grl.GetLatestRefLog()
	reflog := grl.RefLog()
	if len(reflog) != 1 || reflog[0].Head != "HEAD@{0}" || reflog[0].Hash != r.git("rev-parse", "HEAD") {
		t.Fatalf("unexpected reflog %+v", reflog)
	}
}

func TestGetLatestWorktreeInfosKeepsSpacesInPath(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	name := " lead and trail "
	if runtime.GOOS == "windows" {
		name = " lead and mid dle" // Windows allows no space at the end of a folder name
	}
	// git reports the path without symlinks (the temp folder of macOS is one)
	tempDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	worktreePath := filepath.Join(tempDir, name)
	r.git("worktree", "add", "-q", "-b", "wt", worktreePath)

	gwt := InitGitWorktree(make(chan string, 1000), r.lock, r.logger, r.dir)
	gwt.GetLatestWorktreeInfos()
	var paths []string
	for _, worktree := range gwt.AllWorktree() {
		paths = append(paths, worktree.WorktreePath)
	}
	if !slices.Contains(paths, filepath.Clean(worktreePath)) {
		t.Fatalf("expected worktree path %q in %q", worktreePath, paths)
	}
}

func TestGitBlameFilesAndLines(t *testing.T) {
	r := newTestRepo(t)
	r.commit("ünï.txt", "l1\n", "A")
	r.commit("-dash.txt", "l1\n\n", "B")
	r.write("untracked.txt", "u\n")

	gb := InitGitBlame(make(chan string, 1000), r.lock, r.logger)
	files := gb.GetCurrentGitTrackedFiles()
	if !slices.Contains(files, "ünï.txt") || !slices.Contains(files, "-dash.txt") || slices.Contains(files, "untracked.txt") {
		t.Fatalf("unexpected blame file list %q", files)
	}
	if _, _, lines := gb.GetFileGitBlameInfo("ünï.txt"); len(lines) != 1 {
		t.Fatalf("expected 1 blame line for non-ASCII file, got %d", len(lines))
	}
	if _, _, lines := gb.GetFileGitBlameInfo("-dash.txt"); len(lines) != 2 {
		t.Fatalf("expected 2 blame lines (trailing empty line kept), got %d", len(lines))
	}
}

func TestProcessGitOpsOutputForDisplayCollapsesProgress(t *testing.T) {
	output := []byte("Rebasing (1/3)\rRebasing (2/3)\rExecuting: git commit\n\x1b[KSuccessfully rebased.\r\n")
	got := processGitOpsOutputForDisplay(output)
	want := []string{"Executing: git commit", "Successfully rebased."}
	if !slices.Equal(got, want) {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestGetCommitLogsUnbornRepoLogsNoError(t *testing.T) {
	r := newTestRepo(t)
	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	gCL.GetCommitLogs()
	if len(gCL.GitCommitLogOutput()) != 0 {
		t.Fatalf("expected no commits")
	}
	for _, entry := range r.logger.GetFullLogs() {
		if entry.OpsType == logging.COMMIT_LOG_OPS {
			t.Fatalf("unexpected commit log entry in an unborn repo: %+v", entry)
		}
	}
}

func TestGetCommitTouchedFilesHonoursRootAndMergesUnderUserConfig(t *testing.T) {
	r := newTestRepo(t)
	r.git("config", "log.showRoot", "false")
	r.git("config", "log.diffMerges", "combined")
	r.commit("a.txt", "a\n", "A")
	root := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "-b", "side")
	r.commit("s.txt", "s\n", "S")
	r.git("checkout", "-q", "main")
	r.commit("m.txt", "m\n", "B")
	r.git("merge", "--no-ff", "-q", "-m", "merge", "side")
	merge := r.git("rev-parse", "HEAD")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	ctx := context.Background()
	if files := gCL.GetCommitTouchedFiles(ctx, root); len(files) != 1 || files[0].FilePathname != "a.txt" {
		t.Fatalf("expected the root commit to list a.txt, got %+v", files)
	}
	if diff := ansi.Strip(strings.Join(gCL.GetCommitFileDiff(ctx, root, "a.txt", ""), "\n")); !strings.Contains(diff, "+a") {
		t.Fatalf("expected the root commit file diff, got:\n%s", diff)
	}
	if files := gCL.GetCommitTouchedFiles(ctx, merge); len(files) != 1 || files[0].FilePathname != "s.txt" {
		t.Fatalf("expected the merge to list s.txt against its first parent, got %+v", files)
	}
	if diff := ansi.Strip(strings.Join(gCL.GetCommitFileDiff(ctx, merge, "s.txt", ""), "\n")); !strings.Contains(diff, "+s") {
		t.Fatalf("expected the merge file diff, got:\n%s", diff)
	}
}

func TestGetCommitLogsLogsRealFailures(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	// point the branch at an object that does not exist
	r.write(".git/refs/heads/main", "1111111111111111111111111111111111111111\n")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	gCL.GetCommitLogs()
	for _, entry := range r.logger.GetFullLogs() {
		if entry.OpsType == logging.COMMIT_LOG_OPS && entry.OpsSeverityLevel == logging.ERROR {
			return
		}
	}
	t.Fatalf("expected the commit log failure to be logged")
}

func TestTopoOrderCherryPickedCommitChainAndBranches(t *testing.T) {
	r := newTestRepo(t)
	r.commit("base.txt", "base\n", "base")
	r.commit("a.txt", "a\n", "A")
	a := r.git("rev-parse", "HEAD")
	r.commit("d.txt", "d\n", "D (not selected)")
	r.commit("b.txt", "b\n", "B")
	b := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "-b", "side", a)
	r.commit("s.txt", "s\n", "S")
	s := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "main")
	r.git("merge", "-q", "--no-ff", "-m", "merge side", "side")
	r.commit("c.txt", "c\n", "C")
	c := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "--orphan", "unrelated")
	r.git("rm", "-q", "-r", "--cached", ".")
	r.commit("u.txt", "u\n", "U")
	u := r.git("rev-parse", "HEAD")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	got := gCL.topoOrderCherryPickedCommit([]string{c, u, s, b, a})
	// U has no relation and comes first in user order after nothing blocks it; A precedes S and B, both precede C
	want := []string{u, a, s, b, c}
	if !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	// already-independent commits keep the user's order
	if got := gCL.topoOrderCherryPickedCommit([]string{b, s}); !slices.Equal(got, []string{b, s}) {
		t.Fatalf("expected user order for unrelated siblings, got %v", got)
	}
}

func TestGitCherryPickReportsWhenLockIsBusy(t *testing.T) {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	r.git("checkout", "-q", "-b", "side")
	r.commit("b.txt", "b\n", "B")
	pick := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "main")

	gCL := InitGitCommitLog(make(chan string, 1000), r.lock, 100, r.logger)
	if !r.lock.CanProceedWithGitOps() {
		t.Fatal("lock unexpectedly busy")
	}
	if err := gCL.GitCherryPick([]string{pick}); !errors.Is(err, ErrGitBusy) {
		t.Fatalf("expected the cherry-pick not to run while the lock is held")
	}
	r.lock.ReleaseGitOpsLock()
	if err := gCL.GitCherryPick([]string{pick}); err != nil {
		t.Fatalf("expected the cherry-pick to run")
	}
	if subject := r.git("log", "-1", "--format=%s"); subject != "B" {
		t.Fatalf("expected B picked onto main, got %q", subject)
	}
}
