package textview

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A text that is set in another way keeps old search matches and can hold escape sequences.
func TestEveryTextIsSetWithSetText(t *testing.T) {
	setContent := regexp.MustCompile(`\.SetContent(Lines)?\(`)
	err := filepath.WalkDir("..", func(path string, entry os.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		if name := filepath.ToSlash(path); name == "../textview/text.go" || name == "../tui.go" { // tui.go sets the whole screen
			return nil
		}
		source, err := os.ReadFile(path)
		for i, line := range strings.Split(string(source), "\n") {
			if setContent.MatchString(line) {
				t.Errorf("%s:%d: use textview.SetText: %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
