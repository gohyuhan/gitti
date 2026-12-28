package layout

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

func TestTabNamesGetShorterFromTheLastToTheShownOne(t *testing.T) {
	tabs := []tab{{"a", "1", "first", "F"}, {"b", "2", "second", "S"}, {"c", "3", "third", "T"}}
	for _, test := range []struct {
		width int
		want  string
	}{
		{100, "1 first • 2 second • 3 third"},
		{28, "1 first • 2 second • 3 third"},
		{27, "1 first • 2 second • 3 T"},
		{23, "1 F • 2 second • 3 T"},
		{19, "1 F • 2 S • 3 T"},
		{0, "1 F • 2 S • 3 T"},
	} {
		if got := strings.Join(tabLabels(tabs, "b", test.width), tabSeparator); got != test.want {
			t.Errorf("width %d: %q, want %q", test.width, got, test.want)
		}
	}
}

func TestPanelTitlesFitInEveryLanguage(t *testing.T) {
	defer i18n.InitGittiLanguageMapping("EN")
	for _, language := range []string{"EN", "JA", "ZH-HANS", "ZH-HANT"} {
		i18n.InitGittiLanguageMapping(language)
		m := &types.GittiModel{CurrentCommitLogOrRefLogComponentShowing: constant.SHOW_REFLOG}
		for _, shown := range []string{constant.SHOW_LOCAL_BRANCH, constant.SHOW_TAG, constant.SHOW_REMOTE, constant.SHOW_WORKTREE} {
			m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing = shown
			for _, component := range constant.ComponentPanelNavigationList[1:] {
				for width := 28; width < 90; width++ {
					title := panelTitle(m, component, width)
					if got := ansi.StringWidth(title); got > width {
						t.Fatalf("%s %s: the title %q is %d wide, want at most %d", language, component, ansi.Strip(title), got, width)
					}
				}
			}
		}
	}
}

func TestTheFooterShowsThePositionAndTheFilter(t *testing.T) {
	m := &types.GittiModel{PanelFilterQuery: map[string]string{}}
	m.CurrentRepoStashInfoList = utils.NewPanelList(&list.Model{}, nil, list.DefaultDelegate{})
	footer := func(width int) string { return ansi.Strip(panelFooter(m, constant.StashComponentPanel, width)) }
	if got := footer(20); got != "0/0" {
		t.Errorf("the footer of an empty list is %q", got)
	}
	m.CurrentRepoStashInfoList.SetItems(make([]list.Item, 12))
	m.CurrentRepoStashInfoList.SetSize(20, 5)
	m.CurrentRepoStashInfoList.Select(3)
	m.PanelFilterQuery[constant.StashComponentPanel] = "a long query"
	if got := footer(20); got != "4/12 /a long query" {
		t.Errorf("the footer is %q", got)
	}
	if got := footer(10); got != "4/12 /a l…" {
		t.Errorf("the short footer is %q", got)
	}
}

func TestALongTitleOfTheDetailPanelKeepsTheFileName(t *testing.T) {
	title := func(label string, name string, width int) string {
		return ansi.Strip(detailTitle(label, name, width))
	}
	for _, test := range []struct {
		label, name string
		width       int
		want        string
	}{
		{"Staged", "folder/file.go", 40, "Staged • folder/file.go"},
		{"Staged", "folder/file.go", 17, "Staged • …file.go"},
		{"", "folder/file.go", 8, "…file.go"},
		{"Staged", "", 40, "Staged"},
		{"Staged", "file.go", 4, "Sta…"},
		{"Staged", "file.go", 0, ""},
		{"", "a\x1b[2Jb\nc", 40, `a\033[2Jb\nc`},
		{"", "", 40, ""},
	} {
		if got := title(test.label, test.name, test.width); got != test.want {
			t.Errorf("%q and %q in %d cells are %q, want %q", test.label, test.name, test.width, got, test.want)
		}
	}
}
