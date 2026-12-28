package tui

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestThePushPopUpShowsTheConfiguredDestination(t *testing.T) {
	for name, test := range map[string]struct {
		config        [][]string
		shown, hidden []string
	}{
		"review": {
			[][]string{{"remote.origin.push", "HEAD:refs/for/main"}},
			[]string{"git push (origin refs/for/main)", "Force Push (safe)"}, nil,
		},
		"several": {
			[][]string{{"remote.origin.push", "main:one"}, {"remote.origin.push", "HEAD:refs/for/main"}},
			[]string{"several destinations", "Push to origin/one and track it", "Push to origin refs/for/main", "git push origin main:refs/for/main"},
			[]string{"another name", "Force Push"},
		},
		"short upstream": {
			[][]string{
				{"remote.origin.fetch", "+heads/main:refs/remotes/origin/copy"},
				{"branch.main.remote", "origin"}, {"branch.main.merge", "heads/main"},
			},
			[]string{
				"another name", "Push to origin/main and track it", "git push -u origin main:main",
				"Push to origin heads/main, the current upstream", "git push origin main:heads/main",
			},
			[]string{"Force Push"},
		},
		"mirror": {
			[][]string{{"remote.origin.mirror", "true"}},
			[]string{"git push --mirror (origin)"}, []string{"Force Push"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			app := newTestApp(t, func(app *testApp) {
				remote := filepath.Join(t.TempDir(), "remote.git")
				app.git("init", "-q", "--bare", remote)
				app.git("remote", "add", "origin", remote)
				app.git("push", "-q", "origin", "main:main")
				for _, setting := range test.config {
					app.git("config", "--add", setting[0], setting[1])
				}
				app.git("fetch", "-q")
			})
			app.press("p")
			screen := app.screen()
			for _, text := range test.shown {
				if !strings.Contains(screen, text) {
					t.Errorf("%q is not on the screen", text)
				}
			}
			for _, text := range test.hidden {
				if strings.Contains(screen, text) {
					t.Errorf("%q is on the screen", text)
				}
			}
			if t.Failed() {
				t.Log(screen)
			}
		})
	}
}

// The settings of the remote exclude the destination. The push says so, and the remote stays as it
// is. For "heads/review" only git finds out, because the remote has the branch "review".
func TestAPushToAnExcludedBranchSaysWhyItStops(t *testing.T) {
	for target, refspecs := range map[string][]string{
		"origin/main":         {"^refs/heads/main"},
		"origin heads/review": {"main:heads/review", "^refs/heads/review"},
	} {
		t.Run(target, func(t *testing.T) {
			app := newTestApp(t, func(app *testApp) {
				remote := filepath.Join(t.TempDir(), "remote.git")
				app.git("init", "-q", "--bare", remote)
				app.git("remote", "add", "origin", remote)
				app.git("push", "-q", "origin", "main:main", "main:refs/heads/review")
				for _, refspec := range refspecs {
					app.git("config", "--add", "remote.origin.push", refspec)
				}
				app.commit("b.txt", "b\n", "second commit")
			})
			before := app.git("ls-remote", "origin")
			app.press("p", "enter")
			app.waitFor("the result of the push", func() bool { return strings.Contains(app.screen(), "remote.origin.push") })
			if screen := app.screen(); !strings.Contains(screen, target) {
				t.Errorf("%q is not on the screen:\n%s", target, screen)
			}
			if after := app.git("ls-remote", "origin"); after != before {
				t.Errorf("the push updated the remote:\n%s", after)
			}
		})
	}
}
