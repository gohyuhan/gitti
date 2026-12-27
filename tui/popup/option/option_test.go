package option

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type item struct{ name, description string }

func (option item) FilterValue() string       { return option.name }
func (option item) OptionName() string        { return option.name }
func (option item) OptionDescription() string { return option.description }

func newOptions(items ...list.Item) *list.Model {
	options := list.New(items, Delegate{}, 0, 0)
	options.SetShowPagination(false)
	options.SetShowStatusBar(false)
	options.SetShowTitle(false)
	options.SetFilteringEnabled(false)
	options.Styles.HelpStyle = lipgloss.NewStyle()
	options.KeyMap = list.KeyMap{}
	return &options
}

func words(s string) string { return strings.Join(strings.Fields(ansi.Strip(s)), " ") }

func TestFitShowsEveryDescriptionInFull(t *testing.T) {
	long := "git push --force-with-lease --force-if-includes keeps the commits that somebody else has pushed in the meantime"
	japanese := strings.Repeat("他の人のコミットを残します。", 4)
	for _, width := range []int{60, 80, 146} {
		options := newOptions(item{"Safe", long}, item{"Short", "one line"}, item{"日本語", japanese})
		Fit(options, width, 40)
		view := options.View()
		if !strings.Contains(words(view), long) {
			t.Fatalf("width %d: the description is cut or a flag is broken:\n%s", width, view)
		}
		if !strings.Contains(strings.ReplaceAll(words(view), " ", ""), japanese) {
			t.Fatalf("width %d: the Japanese description is cut:\n%s", width, view)
		}
		if got := lipgloss.Width(view); got > width {
			t.Fatalf("width %d: the list is %d wide", width, got)
		}
		if got := lipgloss.Height(view); got != options.Height() {
			t.Fatalf("width %d: the list is %d high, want %d", width, got, options.Height())
		}
	}
}

func TestFitPagesWhenThereIsNoRoomAndKeepsTheSelection(t *testing.T) {
	var items []list.Item
	for i := range 20 {
		items = append(items, item{fmt.Sprintf("option-%02d", i), "description"})
	}
	options := newOptions(items...)
	options.Select(13)
	for _, maxHeight := range []int{40, 11, 1} {
		Fit(options, 60, maxHeight)
		if options.Index() != 13 || !strings.Contains(ansi.Strip(options.View()), "option-13") {
			t.Fatalf("max height %d: the selection moved to %d:\n%s", maxHeight, options.Index(), options.View())
		}
		if got := lipgloss.Height(options.View()); got > max(3, maxHeight) {
			t.Fatalf("max height %d: the list is %d high", maxHeight, got)
		}
	}
}

func TestVeryLongDescriptionsEndWithAnEllipsis(t *testing.T) {
	options := newOptions(item{"origin", "https://example.com/" + strings.Repeat("x", 2000)})
	Fit(options, 60, 40)
	if view := ansi.Strip(options.View()); lipgloss.Height(view) != 1+maxDescriptionLines+1 || !strings.Contains(view, "…") {
		t.Fatalf("the description is not cut:\n%s", view)
	}
}
