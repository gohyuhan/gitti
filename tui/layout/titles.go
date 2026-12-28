package layout

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

const tabSeparator = " • "

// tab is one of the lists that share a panel. Its icon is from https://www.nerdfonts.com/cheat-sheet
type tab struct {
	component              string
	icon, name, shortLabel string
}

// ------------------------------------
//
//	Return the key of an action for a title, e.g. "[1] ", or "" when the action has no key
//
// ------------------------------------
func keyLabel(action keymap.Action) string {
	if key := keymap.Current.KeyOf(action); key != "" {
		return "[" + key + "] "
	}
	return ""
}

// ------------------------------------
//
//	Return the label of the key of a left panel and the tabs in its title
//
// ------------------------------------
func panelTabs(component string) (label string, tabs []tab) {
	text := i18n.LANGUAGEMAPPING
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		return keyLabel(keymap.FocusBranches), []tab{
			{constant.SHOW_LOCAL_BRANCH, "\uf418", text.Branches, "B"},
			{constant.SHOW_TAG, "\uf412", text.Tag, "T"},
			{constant.SHOW_REMOTE, "\ueb39", text.Remote, "R"},
			{constant.SHOW_WORKTREE, "\ueb86", text.Worktree, "W"},
		}
	case constant.ModifiedFilesComponentPanel:
		return keyLabel(keymap.FocusFiles), []tab{{"", "\ueae9", text.ModifiedFiles, "F"}}
	case constant.CommitLogOrRefLogComponentPanel:
		return keyLabel(keymap.FocusCommits), []tab{
			{constant.SHOW_COMMITLOG, "\ue729", text.CommitLog, "C"},
			{constant.SHOW_REFLOG, "\uf4ed", text.RefLog, "R"},
		}
	case constant.StashComponentPanel:
		return keyLabel(keymap.FocusStashes), []tab{{"", "\uf0c7", text.Stash, "S"}}
	}
	return "", nil
}

func shownTab(m *types.GittiModel, component string) string {
	switch component {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		return m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing
	case constant.CommitLogOrRefLogComponentPanel:
		return m.CurrentCommitLogOrRefLogComponentShowing
	}
	return ""
}

// ------------------------------------
//
//	Return the text of each tab. While they do not fit into width, their names are replaced by a
//	letter, from the last tab to the first and the shown one at the end.
//
// ------------------------------------
func tabLabels(tabs []tab, shown string, width int) []string {
	labels := make([]string, len(tabs))
	total := ansi.StringWidth(tabSeparator) * (len(tabs) - 1)
	for i, tab := range tabs {
		labels[i] = tab.icon + " " + tab.name
		total += ansi.StringWidth(labels[i])
	}
	shorten := func(isShown bool) {
		for i := len(tabs) - 1; i >= 0 && total > width; i-- {
			if (tabs[i].component == shown) == isShown {
				total -= ansi.StringWidth(labels[i])
				labels[i] = tabs[i].icon + " " + tabs[i].shortLabel
				total += ansi.StringWidth(labels[i])
			}
		}
	}
	shorten(false)
	shorten(true)
	return labels
}

// ------------------------------------
//
//	Return the title of a left panel: its key and its tabs, with the shown tab highlighted
//
// ------------------------------------
func panelTitle(m *types.GittiModel, component string, width int) string {
	if component == constant.CommitFilesComponentPanel {
		hash := m.CommitFilesCommitHash[:min(7, len(m.CommitFilesCommitHash))]
		title := fmt.Sprintf(i18n.LANGUAGEMAPPING.CommitFilesTitleFormat, hash, len(m.CurrentRepoCommitFilesList.Items()))
		return style.TitleCurrentComponentStyle.Render(ansi.Truncate(keyLabel(keymap.FocusCommits)+title, width, "…"))
	}
	shown := shownTab(m, component)
	return m.Drawing.Part("title"+component, types.DrawingInput{Width: width, Contents: [5]string{shown}}, func() string {
		key, tabs := panelTabs(component)
		title := style.TitleCurrentComponentStyle.Render(key)
		for i, label := range tabLabels(tabs, shown, width-ansi.StringWidth(key)) {
			if i > 0 {
				title += style.TitleNonCurrentComponentStyle.Render(tabSeparator)
			}
			if tabs[i].component == shown {
				title += style.TitleCurrentComponentStyle.Render(label)
			} else {
				title += style.TitleNonCurrentComponentStyle.Render(label)
			}
		}
		return title
	})
}

// ------------------------------------
//
//	Return the tab of a left panel at the column x of its title, or "" when there is none
//
// ------------------------------------
func TabAt(m *types.GittiModel, component string, x int) string {
	place := m.Places.Left[indexOfPanel(component)]
	key, tabs := panelTabs(component)
	keyWidth := ansi.StringWidth(key)
	left := place.X + 2 + keyWidth
	if place.Height == 1 {
		left--
	}
	for i, label := range tabLabels(tabs, shownTab(m, component), titleWidth(place)-keyWidth) {
		right := left + ansi.StringWidth(label)
		if x >= left && x < right {
			return tabs[i].component
		}
		left = right + ansi.StringWidth(tabSeparator)
	}
	return ""
}

func titleWidth(place types.Place) int {
	return place.Width - borders - 2 // without the corners
}

// ------------------------------------
//
//	Return the position in the list of a left panel, e.g. "3/10", and the filter of the list. The
//	filter is an input while it is typed.
//
// ------------------------------------
func panelFooter(m *types.GittiModel, component string, width int) string {
	panelList, _ := PanelList(m, component)
	filterKey := shownTab(m, component)
	if filterKey == "" {
		filterKey = component
	}
	if m.IsPanelFiltering.Load() && utils.CurrentPanelFilterKey(m) == filterKey {
		return utils.ListCounterWithFilterInput(panelList, &m.PanelFilterInput, width)
	}
	counter := "0/0"
	if total := len(panelList.Items()); total > 0 {
		counter = fmt.Sprintf("%d/%d", panelList.Index()+1, total)
	}
	if query := m.PanelFilterQuery[filterKey]; query != "" {
		counter += " /" + strings.ReplaceAll(query, "\n", " ")
	}
	return style.PanelFooterStyle.Render(ansi.Truncate(counter, width, "…"))
}
