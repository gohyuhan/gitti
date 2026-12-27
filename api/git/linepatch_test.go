package git

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// lineActionCase is one file with an old and a new content.
type lineActionCase struct{ oldContent, newContent string }

// expectedAfterLineAction applies the change at diffLines[target] to content by hand: content is
// the old side of the diff, or the new side when the change is taken back (undo).
func expectedAfterLineAction(content string, diffLines []string, target int, undo bool) string {
	lines := strings.SplitAfter(content, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	position := 0
	for index, diffLine := range diffLines[:target+1] {
		if header := hunkHeaderRegex.FindStringSubmatch(diffLine); header != nil {
			var start, count int
			side := strings.Fields(diffLine)[1]
			if undo {
				side = strings.Fields(diffLine)[2]
			}
			count = 1
			fmt.Sscanf(side[1:], "%d,%d", &start, &count)
			position = start - 1
			if count == 0 {
				position = start
			}
			continue
		}
		if index < target {
			if strings.HasPrefix(diffLine, " ") || (undo && strings.HasPrefix(diffLine, "+")) || (!undo && strings.HasPrefix(diffLine, "-")) {
				position++
			}
			continue
		}
		if strings.HasPrefix(diffLine, "+") != undo {
			text := diffLine[1:] + "\n"
			if target+1 < len(diffLines) && strings.HasPrefix(diffLines[target+1], "\\") {
				text = diffLine[1:]
			}
			lines = append(lines[:position:position], append([]string{text}, lines[position:]...)...)
		} else {
			lines = append(lines[:position:position], lines[position+1:]...)
		}
	}
	// only the last line can miss its newline
	for index := range lines[:max(0, len(lines)-1)] {
		lines[index] = strings.TrimSuffix(lines[index], "\n") + "\n"
	}
	return strings.Join(lines, "")
}

func (r *testRepo) stagedContent(name string) string {
	r.t.Helper()
	cmd := exec.Command("git", "cat-file", "blob", ":"+name)
	cmd.Dir = r.dir
	out, err := cmd.Output()
	if err != nil {
		r.t.Fatalf("no staged content for %s: %v", name, err)
	}
	return string(out)
}

// checkLineActions runs stage, unstage and both kinds of discard on one changed line of the
// case, chosen by pick, and compares the result with the expected content.
func checkLineActions(t *testing.T, r *testRepo, test lineActionCase, pick func(count int) int) {
	t.Helper()
	for _, action := range []string{"stage", "unstage", "discard unstaged", "discard staged"} {
		r.write("f.txt", test.oldContent)
		r.git("add", "f.txt")
		r.git("commit", "-q", "--allow-empty", "-m", "base")
		r.write("f.txt", test.newContent)
		isStaged := action == "unstage" || action == "discard staged"
		diffType := GETUNSTAGEDDIFF
		if isStaged {
			r.git("add", "f.txt")
			diffType = GETSTAGEDDIFF
		}

		gf := r.gitFiles()
		status, isChanged := gf.fileStatusByPath("f.txt")
		if !isChanged {
			t.Fatalf("no change found for %+v", test)
		}
		diffLines := gf.GetFilesDiffInfo(context.Background(), status, diffType)
		var changes []int
		inHunk := false
		for index := range diffLines {
			diffLines[index] = ansi.Strip(diffLines[index])
			if strings.HasPrefix(diffLines[index], "@@") {
				inHunk = true
			} else if inHunk && (strings.HasPrefix(diffLines[index], "+") || strings.HasPrefix(diffLines[index], "-")) {
				changes = append(changes, index)
			}
		}
		target := changes[pick(len(changes))]

		var got, want string
		switch action {
		case "stage":
			gf.StageLine("f.txt", diffLines, 0, target)
			got, want = r.stagedContent("f.txt"), expectedAfterLineAction(test.oldContent, diffLines, target, false)
		case "unstage":
			gf.UnstageLine("f.txt", diffLines, 0, target)
			got, want = r.stagedContent("f.txt"), expectedAfterLineAction(test.newContent, diffLines, target, true)
		case "discard staged":
			gf.GitDiscardFileLineChange("f.txt", diffLines, 0, target, STAGE)
			got, want = r.stagedContent("f.txt"), expectedAfterLineAction(test.newContent, diffLines, target, true)
		case "discard unstaged":
			gf.GitDiscardFileLineChange("f.txt", diffLines, 0, target, UNSTAGE)
			content, err := os.ReadFile(filepath.Join(r.dir, "f.txt"))
			if err != nil {
				t.Fatal(err)
			}
			got, want = string(content), expectedAfterLineAction(test.newContent, diffLines, target, true)
		}
		if got != want {
			t.Errorf("%s line %q of %+v\n got %q\nwant %q", action, diffLines[target], test, got, want)
		}
		r.git("reset", "-q", "--hard")
	}
}

func randomContent(random *rand.Rand) string {
	pool := []string{"a", "b", "", "", "\tx", " ", "c ", "-- q", "++ z", "@@ -1 +1 @@", "é", "}"}
	lines := make([]string, 1+random.Intn(13))
	for index := range lines {
		lines[index] = pool[random.Intn(len(pool))]
	}
	return strings.Join(lines, "\n") + "\n"
}

func randomlyChanged(random *rand.Rand, content string) string {
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	for range 1 + random.Intn(3) {
		index := random.Intn(len(lines) + 1)
		if index < len(lines) && random.Intn(2) == 0 {
			lines = append(lines[:index:index], lines[index+1:]...)
		} else {
			lines = append(lines[:index:index], append([]string{fmt.Sprintf("new%d", random.Intn(9))}, lines[index:]...)...)
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// A file that does not end in a newline used to get two lines joined into one.
func TestLineActionsWithoutNewlineAtEndOfFile(t *testing.T) {
	for _, test := range []lineActionCase{
		{"a\nb", "a\nb\nc\n"},
		{"a\nb", "a\nb\nc"},
		{"a\nb\n", "a\nb\nc"},
		{"a\nb\n", "a\nc"},
		{"a\nb", "a\nc\n"},
		{"a\nb", "a\nb\n"},
		{"a", "x\na"},
		{"a\nb\n", "a"},
	} {
		t.Run(fmt.Sprintf("%q to %q", test.oldContent, test.newContent), func(t *testing.T) {
			r := newTestRepo(t)
			checkLineActions(t, r, test, func(int) int { return 0 })
			checkLineActions(t, r, test, func(count int) int { return count - 1 })
		})
	}
}

func TestLineActionsOnRandomFiles(t *testing.T) {
	r := newTestRepo(t)
	random := rand.New(rand.NewSource(1))
	for range 40 {
		test := lineActionCase{oldContent: randomContent(random)}
		test.newContent = randomlyChanged(random, test.oldContent)
		if random.Intn(3) == 0 {
			test.oldContent = strings.TrimSuffix(test.oldContent, "\n")
		}
		if random.Intn(3) == 0 {
			test.newContent = strings.TrimSuffix(test.newContent, "\n")
		}
		if test.oldContent == test.newContent {
			continue
		}
		checkLineActions(t, r, test, random.Intn)
	}
}

// CRLF files, also with lines whose ending changes.
func TestLineActionsOnCRLFFiles(t *testing.T) {
	for _, test := range []lineActionCase{
		{"a\r\nb\r\n", "a\r\nb\r\nc\r\n"},
		{"a\r\nb\r\nc\r\n", "a\r\nc\r\n"},
		{"a\r\n\r\n", "a\r\nb\r\n\r\n"},
		{"a\nb\n", "a\r\nb\r\n"},
		{"a\r\nb", "a\r\nb\r\n"},
		{"a\n \n", "b\n \n"},
	} {
		t.Run(fmt.Sprintf("%q to %q", test.oldContent, test.newContent), func(t *testing.T) {
			r := newTestRepo(t)
			checkLineActions(t, r, test, func(int) int { return 0 })
			checkLineActions(t, r, test, func(count int) int { return count - 1 })
		})
	}
}

// New, untracked and deleted files have no content on one side of the diff.
func TestLineActionsOnFilesMissingOnOneSide(t *testing.T) {
	const name = "dir/my file é.txt"
	setup := func(t *testing.T) (*testRepo, func(diffType string) (*GitFiles, []string)) {
		r := newTestRepo(t)
		r.commit("other.txt", "other\n", "base")
		return r, func(diffType string) (*GitFiles, []string) {
			gf := r.gitFiles()
			for _, status := range gf.FilesStatus() {
				if status.NewFilePathname == name {
					diffLines := gf.GetFilesDiffInfo(context.Background(), status, diffType)
					for index := range diffLines {
						diffLines[index] = ansi.Strip(diffLines[index])
					}
					return gf, diffLines
				}
			}
			t.Fatalf("%s is not changed: %+v", name, gf.FilesStatus())
			return nil, nil
		}
	}
	indexOf := func(t *testing.T, lines []string, line string) int {
		for index := range lines {
			if lines[index] == line {
				return index
			}
		}
		t.Fatalf("no line %q in\n%s", line, strings.Join(lines, "\n"))
		return -1
	}

	t.Run("stage a line of an untracked file", func(t *testing.T) {
		r, diff := setup(t)
		r.write(name, "one\ntwo\n")
		r.write("dir/z", "") // keeps git from listing only the folder in some settings
		r.git("add", "dir/z")
		gf, diffLines := diff(GETCOMBINEDDIFF)
		gf.StageLine(name, diffLines, 0, indexOf(t, diffLines, "+two"))
		if got := r.stagedContent(name); got != "two\n" {
			t.Fatalf("staged %q", got)
		}
	})
	t.Run("unstage a line of a new file", func(t *testing.T) {
		r, diff := setup(t)
		r.write(name, "one\ntwo\n")
		r.git("add", ".")
		gf, diffLines := diff(GETSTAGEDDIFF)
		gf.UnstageLine(name, diffLines, 0, indexOf(t, diffLines, "+one"))
		if got := r.stagedContent(name); got != "two\n" {
			t.Fatalf("staged %q", got)
		}
	})
	t.Run("deleted file", func(t *testing.T) {
		r, diff := setup(t)
		r.commit(name, "one\ntwo\n", "add")
		if err := os.Remove(filepath.Join(r.dir, name)); err != nil {
			t.Fatal(err)
		}
		gf, diffLines := diff(GETUNSTAGEDDIFF)
		gf.StageLine(name, diffLines, 0, indexOf(t, diffLines, "-one"))
		if got := r.stagedContent(name); got != "two\n" {
			t.Fatalf("staged %q", got)
		}

		r.git("reset", "-q")
		gf, diffLines = diff(GETUNSTAGEDDIFF)
		gf.GitDiscardFileLineChange(name, diffLines, 0, indexOf(t, diffLines, "-two"), UNSTAGE)
		if got, err := os.ReadFile(filepath.Join(r.dir, name)); err != nil || string(got) != "two\n" {
			t.Fatalf("the file holds %q, %v", got, err)
		}
	})
	t.Run("unstage a line of a staged deletion", func(t *testing.T) {
		r, diff := setup(t)
		r.commit(name, "one\ntwo\n", "add")
		r.git("rm", "-q", name)
		gf, diffLines := diff(GETSTAGEDDIFF)
		gf.UnstageLine(name, diffLines, 0, indexOf(t, diffLines, "-two"))
		if got := r.stagedContent(name); got != "two\n" {
			t.Fatalf("staged %q", got)
		}
	})
}
