package textview

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/types"
)

func typeSearch(m *types.GittiModel, text string) {
	for _, letter := range text {
		UpdateSearch(m, tea.KeyPressMsg{Code: letter, Text: string(letter)})
	}
}

func TestASearchGoesFromMatchToMatch(t *testing.T) {
	i18n.InitGittiLanguageMapping("EN")
	lines := make([]string, 60)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %d", i)
	}
	lines[5], lines[30], lines[50] = "a Match", "\x1b[31ma ma\x1b[mtch\x1b[m", strings.Repeat("x", 40)+"match"
	m, view := newModel(strings.Join(lines, "\n"), nil, 20, 10)
	view.SetYOffset(8)
	StartSearch(m, view, 8)
	typeSearch(m, "match")
	if !slices.Equal(m.Search.Matches, []int{5, 30, 50}) || m.Search.Current != 1 {
		t.Fatalf("the matches are %v, the current one is %d", m.Search.Matches, m.Search.Current)
	}
	if drawn := View(m, view); !strings.Contains(ansi.Strip(drawn), "a match") {
		t.Fatalf("the match is not visible\n%s", drawn)
	}
	KeepSearch(m)
	NextMatch(m, 1)
	if drawn := ansi.Strip(View(m, view)); !strings.Contains(drawn, "xmatch") {
		t.Fatalf("a match on the right is not visible\n%s", drawn)
	}
	if status := ansi.Strip(SearchStatus(m, 40)); status != "/match 3/3" {
		t.Errorf("the status is %q", status)
	}
	NextMatch(m, 1)
	if m.Search.Current != 0 || view.XOffset() != 0 {
		t.Errorf("after the last match comes %d at column %d", m.Search.Current, view.XOffset())
	}
	NextMatch(m, -1)
	if m.Search.Current != 2 {
		t.Errorf("before the first match comes %d", m.Search.Current)
	}
	EndSearch(m)
	if strings.Contains(View(m, view), "\x1b[4") || HasSearch(m) {
		t.Error("the search does not end")
	}
}

func TestATextGoesBackWhenTheSearchIsCancelled(t *testing.T) {
	i18n.InitGittiLanguageMapping("EN")
	m, view := newModel(strings.Repeat("some line\n", 50)+"the end", nil, 5, 10)
	view.SetYOffset(7)
	view.SetXOffset(2)
	StartSearch(m, view, 7)
	typeSearch(m, "end")
	if view.YOffset() == 7 {
		t.Fatal("the match is not shown")
	}
	typeSearch(m, "x")
	if view.YOffset() != 7 || view.XOffset() != 2 || !strings.Contains(SearchStatus(m, 40), "not found") {
		t.Errorf("without a match the text is at %d, %d: %q", view.YOffset(), view.XOffset(), SearchStatus(m, 40))
	}
	NextMatch(m, 1)
	UpdateSearch(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	EndSearch(m)
	if view.YOffset() != 7 || view.XOffset() != 2 {
		t.Errorf("the text is at %d, %d", view.YOffset(), view.XOffset())
	}
}

func TestUpperCaseOnlyMattersWhenItIsTyped(t *testing.T) {
	// a reset after a reset shows nothing
	for _, test := range []struct{ line, query, want string }{
		{"Name name NAME", "name", "[Name] [name] [NAME]"},
		{"Name name NAME", "Name", "[Name] name NAME"},
		{"語 Ünï 語ü", "ü", "語 [Ü]nï 語[ü]"},
		{"aaa", "aa", "[aa]a"},
		{"a.b*c", ".b*", "a[.b*]c"},
	} {
		m, view := newModel(test.line, nil, 40, 3)
		StartSearch(m, view, 0)
		typeSearch(m, test.query)
		first, _, _ := strings.Cut(View(m, view), "\n")
		got := strings.TrimSpace(strings.NewReplacer("\x1b[m", "]").Replace(first))
		for i := strings.Index(got, "\x1b["); i >= 0; i = strings.Index(got, "\x1b[") {
			got = got[:i] + "[" + got[i+strings.IndexByte(got[i:], 'm')+1:]
		}
		if got = strings.ReplaceAll(got, "[]", ""); got != test.want {
			t.Errorf("%q in %q: got %q, want %q", test.query, test.line, got, test.want)
		}
	}
}

func TestASearchInWrappedLines(t *testing.T) {
	m, view := newModel(strings.Repeat("0123456789abcdef\n", 30)+"the end of it", nil, 10, 4)
	view.SoftWrap = true
	plain := ansi.Strip(view.View())
	StartSearch(m, view, 0)
	typeSearch(m, "9ab")
	drawn := View(m, view)
	if ansi.Strip(drawn) != plain || strings.Count(drawn, "\x1b[") == 0 {
		t.Errorf("the view is %q", drawn)
	}
	m.Search.Input.SetValue("")
	typeSearch(m, "end")
	if !strings.Contains(ansi.Strip(View(m, view)), "end") {
		t.Errorf("the match is not visible\n%s", View(m, view))
	}
}

func TestASearchFollowsAChangedText(t *testing.T) {
	m, view := newModel("one\ntwo\none", nil, 10, 4)
	StartSearch(m, view, 0)
	typeSearch(m, "one")
	NextMatch(m, 1)
	view.SetContent("new\none\ntwo\none")
	RefreshSearch(m, view)
	if !slices.Equal(m.Search.Matches, []int{1, 3}) || m.Search.Current != 1 {
		t.Errorf("the matches are %v, the current one is %d", m.Search.Matches, m.Search.Current)
	}
	view.SetContent("")
	View(m, view) // the search does not know yet
	RefreshSearch(m, view)
	NextMatch(m, 1)
	View(m, view)
}

func TestASearchInAHugeTextIsQuick(t *testing.T) {
	m, view := newModel(strings.Repeat("\x1b[32m+\x1b[m\x1b[32mthe quick brown fox jumps over the lazy dog\x1b[m\n", 400_000), nil, 100, 40)
	start := time.Now()
	StartSearch(m, view, 0)
	started := time.Since(start)
	typeSearch(m, "lazy")
	typed := time.Since(start) - started
	View(m, view)
	t.Logf("start %v, 4 letters %v, view %v", started, typed, time.Since(start)-started-typed)
	if time.Since(start) > 5*time.Second {
		t.Error("too slow")
	}
}
