package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStashOfARenamedFile(t *testing.T) {
	const content = "1\n2\n3\n4\n5\n6\n7\n8\n"
	setup := func(t *testing.T) *testRepo {
		r := newTestRepo(t)
		r.commit("old [1].txt", content, "A")
		r.commit("other.txt", "other\n", "B")
		r.git("mv", "old [1].txt", "new.txt")
		r.write("new.txt", content+"9\n")
		r.write("other.txt", "other changed\n")
		return r
	}
	stashFile := func(r *testRepo, message string) ([]string, int) {
		gf := r.gitFiles()
		gf.GetGitFilesStatus()
		return InitGitStash(r.lock, r.logger).GitStashFile("new.txt", gf.RenamedFrom("new.txt"), message)
	}

	for _, message := range []string{"", "a message"} {
		r := setup(t)
		if output, status := stashFile(r, message); status != 0 {
			t.Fatalf("stash failed: %q", output)
		}
		if status := r.git("status", "--porcelain"); status != "M other.txt" {
			t.Fatalf("only the other file must be left, got:\n%s", status)
		}
		r.git("stash", "pop", "-q")
		if _, err := os.Stat(filepath.Join(r.dir, "old [1].txt")); !os.IsNotExist(err) {
			t.Fatalf("the file is back under its old name too: %v", err)
		}
		if got, _ := os.ReadFile(filepath.Join(r.dir, "new.txt")); string(got) != content+"9\n" {
			t.Fatalf("the content is not back: %q", got)
		}
	}
}

func TestFailedStashOfARenamedFileKeepsTheRenameStaged(t *testing.T) {
	r := newTestRepo(t)
	r.commit("old.txt", "1\n2\n3\n4\n", "A")
	r.git("mv", "old.txt", "new.txt")
	before := r.git("status", "--porcelain")
	r.write(".git/refs/stash.lock", "")

	gf := r.gitFiles()
	gf.GetGitFilesStatus()
	if _, status := InitGitStash(r.lock, r.logger).GitStashFile("new.txt", gf.RenamedFrom("new.txt"), ""); status == 0 {
		t.Fatal("the stash did not fail")
	}
	if after := r.git("status", "--porcelain"); after != before {
		t.Fatalf("the status changed from %q to %q", before, after)
	}
}
