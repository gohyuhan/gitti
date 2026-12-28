package git

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// porcelainV1 reads the changed files the way `git status --porcelain=v1` lists them.
func (r *testRepo) porcelainV1() []string {
	// git trims its output, so a line in front keeps the space of an unchanged index state
	output := r.git("-c", "alias.lines=!printf ',\\0' && git status --porcelain -z --untracked-files=all", "lines")
	fields := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	var files []string
	for i := 0; i < len(fields); i++ {
		if len(fields[i]) < 3 {
			continue
		}
		file := fields[i]
		if strings.ContainsAny(file[:2], "RC") {
			i++
			file += " from " + fields[i]
		}
		files = append(files, file)
	}
	return files
}

func asPorcelainV1(filesStatus []FileStatus) []string {
	var files []string
	for _, file := range filesStatus {
		line := file.IndexState + file.WorkTree + " " + file.NewFilePathname
		if file.OldFilePathname != "" {
			line += " from " + file.OldFilePathname
		}
		files = append(files, line)
	}
	return files
}

func TestFilesStatusListsEveryKindOfChange(t *testing.T) {
	r := newTestRepo(t)
	for _, name := range []string{"modified", "staged", "both", "deleted", "deleted staged", "renamed", "renamed and changed", "back", "conflict", "their delete"} {
		r.write(name, name+"\n"+strings.Repeat(name+" has its own text\n", 20))
	}
	r.git("add", ".")
	r.git("commit", "-qm", "files")
	r.git("checkout", "-q", "-b", "other")
	r.write("conflict", "theirs\n")
	r.write("both added", "theirs\n")
	r.git("rm", "-q", "their delete")
	r.git("add", ".")
	r.git("commit", "-qm", "theirs")
	r.git("checkout", "-q", "main")
	r.write("conflict", "ours\n")
	r.write("both added", "ours\n")
	r.write("their delete", "ours\n")
	r.git("add", ".")
	r.git("commit", "-qm", "ours")
	r.gitErr("merge", "other")

	r.write("modified", "x")
	r.write("staged", "x")
	r.write("both", "x")
	r.git("add", "staged", "both")
	r.write("both", "y")
	os.Remove(filepath.Join(r.dir, "deleted"))
	r.git("rm", "-q", "deleted staged")
	r.git("mv", "renamed", "new name")
	r.git("mv", "renamed and changed", "new  name with 語 and more")
	r.write("new  name with 語 and more", "renamed and changed\n"+strings.Repeat("renamed and changed has its own text\n", 20)+"more\n")
	r.git("rm", "-q", "--cached", "back")
	r.write("folder/untracked file", "x")
	r.write("intent", "x")
	r.git("add", "-N", "intent")

	want := r.porcelainV1()
	files := InitGitFileAt(r.dir, make(chan string, 100), r.lock, r.logger)
	if err := files.RefreshFilesStatus(); err != nil {
		t.Fatal(err)
	}
	got := files.FilesStatus()
	if lines := asPorcelainV1(got); !slices.Equal(sorted(lines), sorted(want)) || len(lines) != 14 {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(sorted(lines), "\n"), strings.Join(sorted(want), "\n"))
	}
	conflicts := 0
	for _, file := range got {
		if file.HasConflict {
			conflicts++
		}
		if (file.Versions == "") != (file.IndexState == "?") {
			t.Errorf("%s has the versions %q", file.FilePathname, file.Versions)
		}
	}
	if conflicts != 3 {
		t.Errorf("%d files are in conflict, want 3", conflicts)
	}
}

func TestFilesStatusIgnoresHeadersAndBrokenEntries(t *testing.T) {
	for output, want := range map[string]int{
		"":                               0,
		"\x00":                           0,
		"# branch.oid 123\x00# stash 2":  0,
		"? a\x00# stash 1\x00? b":        2,
		"1 .M N... 1 1 1 a b":            0,
		"1 M N... 1 1 1 a b path":        0,
		"x future entry kind":            0,
		"2 R. N... 1 1 1 a b R100 new":   1,
		"1 .M N... 1 1 1 a b one two  3": 1,
	} {
		if got := parseFilesStatus(output); len(got) != want {
			t.Errorf("%q gives %+v, want %d files", output, got, want)
		}
	}
	if got := parseFilesStatus("1 .M N... 1 1 1 a b one two  3")[0].NewFilePathname; got != "one two  3" {
		t.Errorf("the path is %q", got)
	}
}

func sorted(lines []string) []string {
	lines = slices.Clone(lines)
	slices.Sort(lines)
	return lines
}

// allDiffs is everything the detail panel can show of a file.
func allDiffs(t *testing.T, files *GitFiles, file FileStatus) string {
	var all strings.Builder
	for _, diffType := range []string{GETSTAGEDDIFF, GETUNSTAGEDDIFF, GETCOMBINEDDIFF} {
		fmt.Fprintf(&all, "%s\n%s\n", diffType, strings.Join(files.GetFilesDiffInfo(t.Context(), file, diffType), "\n"))
	}
	return all.String()
}

func TestADiffIsCurrentOnlyWhileItsSourceIsUnchanged(t *testing.T) {
	r := newTestRepo(t)
	r.write("other", "1\n")
	r.write("file", "1\n2\n3\n")
	r.git("add", ".")
	r.git("commit", "-qm", "files")
	files := InitGitFileAt(r.dir, make(chan string, 100), r.lock, r.logger)
	read := func() (FileStatus, bool) {
		if err := files.RefreshFilesStatus(); err != nil {
			t.Fatal(err)
		}
		return files.fileStatusByPath("file")
	}
	random := rand.New(rand.NewPCG(1, 2))
	path := filepath.Join(r.dir, "file")
	actions := []func(){
		func() { r.write("file", fmt.Sprintf("%d\n2\n3\n", random.IntN(9))) },
		func() { r.gitErr("add", "file") },
		func() { r.gitErr("reset", "-q", "--", "file") },
		func() { r.git("commit", "-qm", "more", "--allow-empty") },
		func() { r.gitErr("reset", "-q", "--soft", "HEAD~1") },
		func() { r.write("other", fmt.Sprint(random.IntN(1000))); r.git("add", "other") },
		func() { os.Remove(path) },
		func() { r.gitErr("rm", "-q", "--cached", "file") },
		func() {
			// a same sized file with the same time put in its place
			info, err := os.Stat(path)
			if err == nil {
				r.write("copy", fmt.Sprintf("%d\n2\n3\n", random.IntN(9)))
				os.Chtimes(filepath.Join(r.dir, "copy"), info.ModTime(), info.ModTime())
				os.Rename(filepath.Join(r.dir, "copy"), path)
			}
		},
		func() {},
	}
	skipped := 0
	for step := range 50 {
		time.Sleep(110 * time.Millisecond)
		file, isChanged := read()
		if !isChanged {
			r.write("file", fmt.Sprintf("changed %d\n", step))
			continue
		}
		source := files.DiffSource(file)
		shown := allDiffs(t, files, file)
		name := random.IntN(len(actions))
		actions[name]()
		file, isChanged = read()
		if !isChanged || !source.IsCurrent(files.DiffSource(file)) {
			continue
		}
		skipped++
		if now := allDiffs(t, files, file); now != shown {
			t.Fatalf("step %d, action %d: the diff changed from\n%s\nto\n%s", step, name, shown, now)
		}
	}
	if skipped < 4 {
		t.Fatalf("only %d of 50 diffs were taken as current", skipped)
	}
}

func TestADiffOfAFileThatJustChangedIsNotCurrent(t *testing.T) {
	r := newTestRepo(t)
	r.write("file", "1\n")
	files := InitGitFileAt(r.dir, make(chan string, 100), r.lock, r.logger)
	status := FileStatus{NewFilePathname: "file", IndexState: "?", WorkTree: "?"}
	source := func(age time.Duration, step time.Duration) DiffSource {
		modified := time.Now().Add(-age).Truncate(step)
		if err := os.Chtimes(filepath.Join(r.dir, "file"), modified, modified); err != nil {
			t.Fatal(err)
		}
		return files.DiffSource(status)
	}
	for _, test := range []struct {
		age, step time.Duration
		want      bool
	}{
		{time.Second, time.Second, false}, {5 * time.Second, time.Second, true}, {-time.Hour, time.Second, false}, {5 * time.Second, 1, true},
	} {
		if s := source(test.age, test.step); s.IsCurrent(s) != test.want {
			t.Errorf("age %v in steps of %v: current is %t", test.age, test.step, !test.want)
		}
	}
	if (DiffSource{}).IsCurrent(DiffSource{}) {
		t.Error("the zero source is current")
	}
}
