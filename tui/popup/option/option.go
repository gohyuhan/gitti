package option

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/utils"
)

const (
	maxDescriptionLines = 4
	descriptionIndent   = 6

	noBreakHyphen = "\u2011"
)

// ------------------------------------
//
//	Item is an option of a popup list: a name with a description below it
//
// ------------------------------------
type Item interface {
	list.Item
	OptionName() string
	OptionDescription() string
}

// ------------------------------------
//
//	Delegate draws an option. The name is cut to one line, the description is wrapped. All rows
//	have the same height, which Fit sets for the longest description.
//
// ------------------------------------
type Delegate struct {
	rowHeight int
}

func (delegate Delegate) Height() int                             { return max(2, delegate.rowHeight) }
func (delegate Delegate) Spacing() int                            { return 0 }
func (delegate Delegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (delegate Delegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(Item)
	if !ok {
		return
	}
	name := "   " + utils.TruncateString(item.OptionName(), m.Width()-constant.ListItemOrTitleWidthPad-2-3)
	if index == m.Index() {
		name = style.SelectedItemStyle.Render("❯ " + name)
	} else {
		name = "  " + name
	}
	fmt.Fprint(w, name)
	for _, line := range descriptionLines(item, m.Width()) {
		fmt.Fprint(w, "\n"+strings.Repeat(" ", descriptionIndent)+style.ItemStyle.Faint(true).Render(line))
	}
}

func descriptionLines(item Item, listWidth int) []string {
	width := max(1, listWidth-constant.ListItemOrTitleWidthPad-descriptionIndent)
	// ansi.Wrap breaks after every "-", which cuts git flags in two
	text := strings.ReplaceAll(item.OptionDescription(), "-", noBreakHyphen)
	lines := strings.Split(strings.ReplaceAll(ansi.Wrap(text, width, ""), noBreakHyphen, "-"), "\n")
	if len(lines) > maxDescriptionLines {
		rest := strings.Join(lines[maxDescriptionLines-1:], " ")
		lines = append(lines[:maxDescriptionLines-1], utils.TruncateString(rest, width))
	}
	return lines
}

// ------------------------------------
//
//	Set the width of an option list and make it as high as its options need, up to maxHeight
//
// ------------------------------------
func Fit(options *list.Model, width int, maxHeight int) {
	rowHeight := 2
	for _, listItem := range options.Items() {
		if item, ok := listItem.(Item); ok {
			rowHeight = max(rowHeight, 1+len(descriptionLines(item, width)))
		}
	}
	options.SetDelegate(Delegate{rowHeight: rowHeight})
	options.SetWidth(width)
	counterHeight := lipgloss.Height(options.Styles.HelpStyle.Render(" "))
	options.SetHeight(max(rowHeight+counterHeight, min(rowHeight*len(options.Items())+counterHeight, maxHeight)))
}
