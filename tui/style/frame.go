package style

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Frame is a border of exactly Width x Height cells with a title in its top line and a footer at
// the right end of its bottom line.
type Frame struct {
	Title, Footer string
	Width, Height int
	IsSelected    bool
}

// ------------------------------------
//
//	Draw content inside the frame. Lines that are too long or too many are cut. A frame of one
//	line has no room for content: it is only its title and footer.
//
// ------------------------------------
func (f Frame) Render(content string) string {
	if f.Width < 2 || f.Height < 1 {
		return ""
	}
	border, borderColor := lipgloss.RoundedBorder(), NewStyle.Foreground(ColorBlueGrayMuted)
	if f.IsSelected {
		border, borderColor = lipgloss.DoubleBorder(), NewStyle.Foreground(ColorBlueVeryLight)
	}
	horizontal := func(length int) string {
		return borderColor.Render(strings.Repeat(border.Top, max(0, length)))
	}
	inner := f.Width - 2

	if f.Height == 1 {
		footer := ansi.Truncate(f.Footer, inner/2, "…")
		title := ansi.Truncate(f.Title, inner-ansi.StringWidth(footer), "…")
		return horizontal(1) + title + horizontal(inner-ansi.StringWidth(title)-ansi.StringWidth(footer)) + footer + horizontal(1)
	}

	var frame strings.Builder
	title := ansi.Truncate(f.Title, max(0, inner-2), "…")
	frame.WriteString(borderColor.Render(border.TopLeft+strings.Repeat(border.Top, min(1, inner))) + title)
	frame.WriteString(horizontal(inner-1-ansi.StringWidth(title)) + borderColor.Render(border.TopRight) + "\n")

	left, right := borderColor.Render(border.Left), borderColor.Render(border.Right)
	for range f.Height - 2 {
		var line string
		line, content, _ = strings.Cut(content, "\n")
		width := ansi.StringWidth(line)
		if width > inner {
			line = ansi.Truncate(line, inner, "")
			width = ansi.StringWidth(line)
		}
		frame.WriteString(left + line + strings.Repeat(" ", inner-width) + right + "\n")
	}

	footer := ansi.Truncate(f.Footer, max(0, inner-2), "…")
	frame.WriteString(borderColor.Render(border.BottomLeft) + horizontal(inner-1-ansi.StringWidth(footer)) + footer)
	frame.WriteString(borderColor.Render(strings.Repeat(border.Bottom, min(1, inner)) + border.BottomRight))
	return frame.String()
}
