package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupConflict leaves the file in conflict, with the content of each given stage
// (1 is the base, 2 is ours, 3 is theirs).
func setupConflict(t *testing.T, path string, stages map[int]string) *testRepo {
	r := newTestRepo(t)
	r.commit("a.txt", "a\n", "A")
	var indexInfo strings.Builder
	for stage, content := range stages {
		hash := r.gitInput(content, "hash-object", "-w", "--stdin")
		fmt.Fprintf(&indexInfo, "100644 %s %d\t%s\n", hash, stage, path)
		if stage > 1 {
			r.write(path, content)
		}
	}
	r.gitInput(indexInfo.String(), "update-index", "--index-info")
	return r
}

func TestAcceptingOneSideOfEveryConflictKind(t *testing.T) {
	const removed = "(removed)"
	for _, test := range []struct {
		kind         string
		stages       map[int]string
		ours, theirs string
	}{
		{"DD", map[int]string{1: "base\n"}, removed, removed},
		{"AU", map[int]string{2: "ours\n"}, "ours\n", removed},
		{"UD", map[int]string{1: "base\n", 2: "ours\n"}, "ours\n", removed},
		{"UA", map[int]string{3: "theirs\n"}, removed, "theirs\n"},
		{"DU", map[int]string{1: "base\n", 3: "theirs\n"}, removed, "theirs\n"},
		{"AA", map[int]string{2: "ours\n", 3: "theirs\n"}, "ours\n", "theirs\n"},
		{"UU", map[int]string{1: "base\n", 2: "ours\n", 3: "theirs\n"}, "ours\n", "theirs\n"},
	} {
		for resolveType, want := range map[string]string{CONFLICTACCEPTOURSCHANGES: test.ours, CONFLICTACCEPTTHEIRSCHANGES: test.theirs} {
			t.Run(test.kind+" "+resolveType, func(t *testing.T) {
				r := setupConflict(t, test.kind, test.stages)
				if status := r.git("status", "--porcelain", "--", test.kind); status != test.kind+" "+test.kind {
					t.Fatalf("the test repo has status %q", status)
				}
				gf := r.gitFiles()
				gf.GetGitFilesStatus()
				gf.GitResolveConflict(test.kind, resolveType)

				got := removed
				if content, err := os.ReadFile(filepath.Join(r.dir, test.kind)); err == nil {
					got = string(content)
				}
				if got != want {
					t.Fatalf("got %q, want %q", got, want)
				}
				if unmerged := r.git("ls-files", "--unmerged", "--", test.kind); want == removed && unmerged != "" {
					t.Fatalf("still in conflict: %s", unmerged)
				}
			})
		}
	}
}
