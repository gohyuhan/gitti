package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/services"
)

func TestADiffIsReadAgainOnlyWhenItChanged(t *testing.T) {
	app := newTestApp(t, func(app *testApp) {
		app.write("a.txt", "a\nfirst change\n")
		app.write("b.txt", "b\n")
	})
	age := func(name string) {
		past := time.Now().Add(-time.Minute)
		if err := os.Chtimes(filepath.Join(app.dir, name), past, past); err != nil {
			t.Fatal(err)
		}
	}
	age("a.txt")
	app.selectPanel(constant.ModifiedFilesComponentPanel)
	app.waitFor("diff", func() bool { return strings.Contains(app.detail(), "first change") })
	// the panel keeps text that no diff contains for as long as the diff is not read again
	mark := func() { app.model.DetailPanelViewport.SetContent("not read again") }
	isMarked := func() bool { return strings.Contains(app.detail(), "not read again") }

	app.refresh()
	mark()
	app.refresh()
	if !isMarked() {
		t.Fatal("an unchanged diff is read again")
	}
	app.git("add", "b.txt")
	app.refresh()
	if !isMarked() {
		t.Fatal("staging another file reads the diff again")
	}

	for name, change := range map[string]func(){
		"writing the file":  func() { app.write("a.txt", "a\nsecond change\n") },
		"staging the file":  func() { app.git("add", "a.txt") },
		"committing others": func() { app.git("commit", "-qm", "b", "b.txt") },
	} {
		age("a.txt")
		app.refresh()
		mark()
		change()
		app.refresh()
		if name != "committing others" && isMarked() {
			t.Errorf("%s does not read the diff again", name)
		}
	}

	age("a.txt")
	app.refresh()
	// a refresh that comes while a diff is being read cannot tell which state that diff shows
	app.model.IsDetailComponentPanelInfoFetchProcessing.Store(true)
	services.FetchDetailComponentPanelInfoService(app.model, false)
	app.model.IsDetailComponentPanelInfoFetchProcessing.Store(false)
	mark()
	app.refresh()
	if isMarked() {
		t.Fatal("the diff is not read again after a skipped refresh")
	}
}
