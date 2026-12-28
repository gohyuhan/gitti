package interaction

import (
	"testing"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/initialize"
	"github.com/gohyuhan/gitti/tui/internal/apptest"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/utils"
)

func TestClickOnCommitFilesComponentPanel(t *testing.T) {
	settings.GITTICONFIGSETTINGS = &settings.GittiDefaultConfigSettings
	i18n.InitGittiLanguageMapping("en")
	executor.InitCmdExecutor(".")
	tuiUpdateChan := make(chan interface{}, 10)
	daemonUpdateChan := make(chan string, 10)
	gitUpdateChan := make(chan string, 10)
	logger := logging.InitGittiLogging(100, make(chan string, 10), 10)
	lock := git.InitGitProcessLock(logger)
	gitCommitLog := git.InitGitCommitLog(make(chan string, 10), lock, 100, logger)
	gitOps := &api.GitOperations{
		GitCommitLog: gitCommitLog,
	}

	m := initialize.InitGittiModel(tuiUpdateChan, ".", "gitti", gitOps, logger, daemonUpdateChan, gitUpdateChan)
	t.Cleanup(func() { apptest.FinishBackgroundWork(t, m) })

	// Set up layout dimensions
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
	m.Width, m.Height = 140, 45
	layout.Arrange(m)

	// Set up commit files list
	items := []list.Item{
		commitfiles.GitCommitFileItem{CommitHash: "c1", Status: "M", FilePathname: "file1.txt"},
		commitfiles.GitCommitFileItem{CommitHash: "c1", Status: "A", FilePathname: "file2.txt"},
	}
	m.CurrentRepoCommitFilesList = utils.NewPanelList(&list.Model{}, items, commitfiles.GitCommitFileItemDelegate{})
	m.CurrentRepoCommitFilesList.SetSize(48, 10)
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel

	// 1. Click on second item of commit files panel
	clickMsg := tea.MouseClickMsg(tea.Mouse{
		X:      10,
		Y:      m.Places.Left[3].Y + 2, // below the border and the first row
		Button: tea.MouseLeft,
	})

	m, _ = handleLeftMouseClick(clickMsg, m)

	if m.CurrentSelectedComponent != constant.CommitFilesComponentPanel {
		t.Fatalf("expected CurrentSelectedComponent to remain CommitFilesComponentPanel, got %s", m.CurrentSelectedComponent)
	}
	if m.CurrentRepoCommitFilesList.Index() != 1 {
		t.Fatalf("expected commit files list index to be 1, got %d", m.CurrentRepoCommitFilesList.Index())
	}

	// 2. Click on detail panel
	clickDetailMsg := tea.MouseClickMsg(tea.Mouse{
		X:      60,
		Y:      10,
		Button: tea.MouseLeft,
	})

	m, _ = handleLeftMouseClick(clickDetailMsg, m)

	if m.CurrentSelectedComponent != constant.DetailComponentPanel {
		t.Fatalf("expected CurrentSelectedComponent to be DetailComponentPanel, got %s", m.CurrentSelectedComponent)
	}
	if m.DetailPanelParentComponent != constant.CommitFilesComponentPanel {
		t.Fatalf("expected DetailPanelParentComponent to be CommitFilesComponentPanel, got %s", m.DetailPanelParentComponent)
	}
}
