package files

import (
	"testing"

	"github.com/gohyuhan/gitti/api/git"
)

func TestIsStaged(t *testing.T) {
	for _, test := range []struct {
		before, after string
		want          bool
	}{
		{" M", "M ", true}, {"??", "A ", true}, {" D", "D ", true}, {"MM", "M ", true}, {"AM", "A ", true},
		{" M", "MM", true}, // the first line
		{"M ", " M", false}, {"A ", "??", false}, {"D ", " D", false}, {"MM", " M", false}, {"R ", "??", false},
		{"M ", "MM", false}, {"A ", "AM", false}, // one line
	} {
		after := GitModifiedFilesItem(git.FileStatus{IndexState: test.after[:1], WorkTree: test.after[1:]})
		if got := isStaged(test.before, after); got != test.want {
			t.Errorf("%q to %q: staged is %t", test.before, test.after, got)
		}
	}
}
