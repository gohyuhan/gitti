package blame

import (
	"bytes"
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
)

// A file name with a newline must still render as a single list row.
func TestCurrentGitTrackedFilesPathDelegateRendersOneLine(t *testing.T) {
	items := []list.Item{CurrentGitTrackedFilesPathItem{FilePath: "one\ntwo.txt"}}
	l := list.New(items, CurrentGitTrackedFilesPathDelegate{}, 80, 10)
	var row bytes.Buffer
	CurrentGitTrackedFilesPathDelegate{}.Render(&row, l, 0, items[0])
	if strings.Contains(row.String(), "\n") {
		t.Fatalf("expected one rendered line, got %q", row.String())
	}
	if !strings.Contains(row.String(), `one\ntwo.txt`) {
		t.Fatalf("expected the git-quoted name in the row, got %q", row.String())
	}
}
