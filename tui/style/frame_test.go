package style

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestAFrameHasExactlyItsSize(t *testing.T) {
	red := lipgloss.NewStyle().Foreground(lipgloss.Red)
	contents := []string{"", "short", strings.Repeat("a long line ", 20), strings.Repeat("日本語", 30), strings.Repeat("line\n", 30), red.Render(strings.Repeat("red ", 40)) + "\nnext"}
	for width := 0; width <= 40; width++ {
		for height := 0; height <= 8; height++ {
			for _, content := range contents {
				for _, title := range []string{"", "a title", red.Render("ブランチのタイトルです")} {
					frame := Frame{Title: title, Footer: "12/345", Width: width, Height: height, IsSelected: width%2 == 0}.Render(content)
					if width < 2 || height < 1 {
						if frame != "" {
							t.Fatalf("%dx%d is %q", width, height, frame)
						}
						continue
					}
					lines := strings.Split(frame, "\n")
					if len(lines) != height {
						t.Fatalf("%dx%d has %d lines", width, height, len(lines))
					}
					for _, line := range lines {
						if got := ansi.StringWidth(line); got != width {
							t.Fatalf("%dx%d has a line of %d: %q", width, height, got, ansi.Strip(line))
						}
					}
				}
			}
		}
	}
}

func TestAFrameShowsItsTitleAndFooter(t *testing.T) {
	for height, want := range map[int]string{
		1: "─Files──────1/7─",
		3: "╭─Files────────╮\n│a.txt         │\n╰──────────1/7─╯",
	} {
		if got := ansi.Strip(Frame{Title: "Files", Footer: "1/7", Width: 16, Height: height}.Render("a.txt")); got != want {
			t.Errorf("height %d:\n%s\nwant:\n%s", height, got, want)
		}
	}
}
