package textview

import (
	"fmt"
	"math/rand/v2"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// marked shows highlighted text between « and », without the other colors.
func marked(lines []string) string {
	text := strings.Join(lines, "\n")
	var result strings.Builder
	isOn, isShown := false, false
	for _, part := range regexp.MustCompile("\x1b\\[[0-9;]*m|[^\x1b]+").FindAllString(text, -1) {
		switch {
		case part == startHighlight:
			isOn = true
		case part == endHighlight || part == "\x1b[m":
			isOn = false
		case part[0] != '\x1b':
			if isOn != isShown {
				result.WriteString(map[bool]string{true: "«", false: "»"}[isOn])
				isShown = isOn
			}
			result.WriteString(part)
		}
	}
	if isShown {
		result.WriteString("»")
	}
	return result.String()
}

func TestOnlyTheWordsThatDifferAreHighlighted(t *testing.T) {
	for _, test := range []struct{ name, diff, want string }{
		{"one word", "-return first\n+return second", "-return «first»\n+return «second»"},
		{"a part of a name", "-user := m.getName()\n+user := m.getTitle()", "-user := m.«getName»()\n+user := m.«getTitle»()"},
		{"added words", "-call(a)\n+call(a, b)", "-call(a)\n+call(a«, b»)"},
		{"two places", "-one two three four\n+ONE two three FOUR", "-«one» two three «four»\n+«ONE» two three «FOUR»"},
		{"words in a row", "-a long line with old words here\n+a long line with some new ones here", "-a long line with «old words» here\n+a long line with «some new ones» here"},
		{"indentation", "-\tcall(a)\n+\t\tcall(a)", "-\tcall(a)\n+\t«\t»call(a)"},
		{"unlike lines", "-one two three\n+something else entirely", "-one two three\n+something else entirely"},
		{"only added", " same\n+one", " same\n+one"},
		{"blocks apart", "-old name\n same\n+new name", "-old name\n same\n+new name"},
		{"the like line of a block", "-value = old\n+// a comment\n+value = new", "-value = «old»\n+// a comment\n+value = «new»"},
		{"no newline at the end", "-the old\n\\ No newline at end of file\n+the new\n\\ No newline at end of file", "-the «old»\n\\ No newline at end of file\n+the «new»\n\\ No newline at end of file"},
		{"line ends", "-the same line\r\n+the same line", "-the same line\r\n+the same line"},
		{"wide characters", "-新しい名前です\n+新しい題名です", "-新しい名«前»です\n+新しい«題»名です"},
		{"lines like a header", "--- old flag\n+++ new flag", "-«-- old» flag\n+«++ new» flag"},
	} {
		lines := strings.Split("diff --git a/a b/b\n--- a/old name\n+++ b/new name\n@@ -1 +1 @@ x\n"+test.diff, "\n")
		_, got, _ := strings.Cut(marked(HighlightChangedWords(lines)), "@@ x\n")
		if got != test.want {
			t.Errorf("%s:\n%s\nwant\n%s", test.name, got, test.want)
		}
	}
}

func TestATextThatIsNoDiffStaysAsItIs(t *testing.T) {
	for _, text := range []string{"", "- old name\n+ new name", "@@@ -1 -1 +1 @@@\n- old name\n+ new name", "commit 1\n\n    - an old name\n    + a new name"} {
		if got := strings.Join(HighlightChangedWords(strings.Split(text, "\n")), "\n"); got != text {
			t.Errorf("%q becomes %q", text, got)
		}
	}
}

// The highlight is the only difference between a text and the original, and what is not
// highlighted is the same in both versions of a line.
func TestRandomLines(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	words := []string{"a", "bc", " ", "\t", "(", "語", "_x", "é", "=", "  "}
	randomLine := func(sign string) string {
		var line strings.Builder
		for range random.IntN(8) {
			line.WriteString(words[random.IntN(len(words))])
			if random.IntN(4) == 0 {
				line.WriteString("\x1b[m\x1b[32m")
			}
		}
		return "\x1b[31m" + sign + "\x1b[m" + line.String() + "\x1b[m"
	}
	kept := func(line string) string {
		var text strings.Builder
		for part := range strings.SplitSeq(line, "«") {
			_, after, ok := strings.Cut(part, "»")
			if !ok {
				after = part
			}
			text.WriteString(strings.Join(strings.Fields(after), ""))
		}
		return text.String()[1:]
	}
	for range 20_000 {
		lines := []string{"@@ -1 +1 @@"}
		deleted, added := random.IntN(4), random.IntN(4)
		for range deleted {
			lines = append(lines, randomLine("-"))
		}
		for range added {
			lines = append(lines, randomLine("+"))
		}
		result := HighlightChangedWords(lines)
		for i := range lines {
			if withoutColors(lines[i]) != withoutColors(result[i]) {
				t.Fatalf("the text changes: %q %q", lines[i], result[i])
			}
			if strings.Count(marked(result[i:i+1]), "«") != strings.Count(marked(result[i:i+1]), "»") {
				t.Fatalf("a highlight does not end: %q", result[i])
			}
		}
		if deleted == 1 && added == 1 && kept(marked(result[1:2])) != kept(marked(result[2:3])) &&
			strings.Contains(marked(result), "«") {
			t.Fatalf("the rest differs: %s", marked(result))
		}
	}
}

func TestTheColorsOfGitAreKept(t *testing.T) {
	line := []string{"@@ -1 +1 @@", "\x1b[31m-one\x1b[m two\x1b[m", "\x1b[32m+\x1b[m\x1b[32mone\x1b[m \x1b[32mthree\x1b[m"}
	got := HighlightChangedWords(line)
	if want := "\x1b[32m+\x1b[m\x1b[32mone\x1b[m \x1b[32m\x1b[7mthree\x1b[m\x1b[27m"; got[2] != want {
		t.Errorf("got %q, want %q", got[2], want)
	}
	if line[1] != "\x1b[31m-one\x1b[m two\x1b[m" {
		t.Error("the input changed")
	}
}

func TestLargeDiffsAreQuick(t *testing.T) {
	build := func(lines int, format string) []string {
		diff := []string{"@@ -1 +1 @@"}
		for i := range lines {
			diff = append(diff, "-"+fmt.Sprintf(format, i, "old"))
		}
		for i := range lines {
			diff = append(diff, "+"+fmt.Sprintf(format, i, "new"))
		}
		return diff
	}
	for name, diff := range map[string][]string{
		"one block of many lines": build(100_000, "line %d of the %s text"),
		"many blocks":             strings.Split(strings.Repeat(strings.Join(build(40, "a, b, c, d, e %d of (the) %s text")[1:], "\n")+"\n same\n", 500), "\n"),
		"long lines":              build(200, "%d "+strings.Repeat("x, ", 600)+"%s"+strings.Repeat(" y;", 40)),
	} {
		diff[0] = "@@ -1 +1 @@"
		start := time.Now()
		result := HighlightChangedWords(diff)
		duration := time.Since(start)
		t.Logf("%s: %v", name, duration)
		if !strings.Contains(strings.Join(result, "\n"), startHighlight) {
			t.Errorf("%s: nothing is highlighted", name)
		}
		if duration > 5*time.Second {
			t.Errorf("%s: %v", name, duration)
		}
	}
}

func BenchmarkHighlightThisRepository(b *testing.B) {
	output, err := exec.Command("git", "log", "-p", "-60", "--color=always").Output()
	if err != nil {
		b.Skip(err)
	}
	lines := strings.Split(string(output), "\n")
	b.SetBytes(int64(len(output)))
	for b.Loop() {
		HighlightChangedWords(lines)
	}
}
