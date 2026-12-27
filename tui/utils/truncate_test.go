package utils

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTruncateStringLeftKeepsTheEnd(t *testing.T) {
	for _, test := range []struct {
		text     string
		maxWidth int
		want     string
	}{
		{"/home/me/work/feature-a", 40, "/home/me/work/feature-a"},
		{"/home/me/work/feature-a", 23, "/home/me/work/feature-a"},
		{"/home/me/work/feature-a", 12, "…k/feature-a"},
		{"abc", 1, "…"},
		{"abc", 0, ""},
		{"abc", -3, ""},
		{"", 5, ""},
	} {
		if got := TruncateStringLeft(test.text, test.maxWidth); got != test.want {
			t.Errorf("%q in %d columns: got %q, want %q", test.text, test.maxWidth, got, test.want)
		}
	}
	for maxWidth := 1; maxWidth < 20; maxWidth++ {
		got := TruncateStringLeft("/仕事/プロジェクト/機能", maxWidth)
		if ansi.StringWidth(got) > maxWidth || !strings.HasPrefix(got, "…") {
			t.Errorf("wide characters in %d columns: got %q", maxWidth, got)
		}
	}
}
