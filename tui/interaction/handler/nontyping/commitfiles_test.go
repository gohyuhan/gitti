package nontyping

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/list"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/component/commitfiles"
	"github.com/gohyuhan/gitti/tui/component/commitlog"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/interaction/handler/keyutil"
	"github.com/gohyuhan/gitti/tui/internal/apptest"
	commitLogPopUp "github.com/gohyuhan/gitti/tui/popup/commitlog"
	"github.com/gohyuhan/gitti/tui/popup/copypopup"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/types"
)

func setupTestModel(t *testing.T) (*types.GittiModel, string, string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := t.TempDir()

	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s failed: %v, output: %s", strings.Join(args, " "), err, string(out))
		}
		return strings.TrimSpace(string(out))
	}

	run("init", "-b", "main")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.com")

	os.WriteFile(filepath.Join(dir, "file_a.txt"), []byte("content a"), 0o644)
	os.WriteFile(filepath.Join(dir, "file_b.txt"), []byte("content b"), 0o644)
	run("add", "file_a.txt", "file_b.txt")
	run("commit", "-m", "initial commit")
	hash := run("rev-parse", "HEAD")

	executor.InitCmdExecutor(dir)
	i18n.InitGittiLanguageMapping("en")
	logger := logging.InitGittiLogging(100, make(chan string, 10), 10)
	lock := git.InitGitProcessLock(logger)
	testGitProcessLock = lock
	gitCommitLog := git.InitGitCommitLog(make(chan string, 10), lock, 100, logger)

	commitItems := []list.Item{
		commitlog.GitCommitLogItem{
			Hash:    hash,
			Message: "initial commit",
			Author:  "Test",
		},
	}
	commitList := list.New(commitItems, commitlog.GitCommitLogItemDelegate{}, 60, 20)

	fileItems := []list.Item{
		commitfiles.GitCommitFileItem{
			CommitHash:   hash,
			Status:       "A",
			FilePathname: "file_a.txt",
		},
		commitfiles.GitCommitFileItem{
			CommitHash:   hash,
			Status:       "A",
			FilePathname: "file_b.txt",
		},
	}
	filesList := list.New(fileItems, commitfiles.GitCommitFileItemDelegate{}, 60, 20)

	m := &types.GittiModel{
		RepoPath: dir,
		GitOperations: &api.GitOperations{
			GitCommitLog: gitCommitLog,
		},
		CurrentSelectedComponent:                 constant.CommitLogOrRefLogComponentPanel,
		CurrentCommitLogOrRefLogComponentShowing: constant.SHOW_COMMITLOG,
		CurrentRepoCommitLogInfoList:             commitList,
		CurrentRepoCommitFilesList:               filesList,
		WindowLeftPanelWidth:                     60,
		CommitLogComponentPanelHeight:            20,
		PanelFilterQuery:                         make(map[string]string),
		TuiUpdateChannel:                         make(chan interface{}, 100),
	}
	m.ShowPopUp.Store(false)
	m.IsLineEditingState.Store(false)
	m.IsTyping.Store(false)
	t.Cleanup(func() { apptest.FinishBackgroundWork(t, m) })

	return m, dir, hash
}

func TestCommitFilesDrillDownEnterAndEsc(t *testing.T) {
	m, _, _ := setupTestModel(t)

	// 1. Press Enter on commit log item -> should drill down to CommitFilesComponentPanel
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)
	if m.CurrentSelectedComponent != constant.CommitFilesComponentPanel {
		t.Fatalf("expected CurrentSelectedComponent to be CommitFilesComponentPanel, got %s", m.CurrentSelectedComponent)
	}
	read := (<-m.TuiUpdateChannel).(types.GittiTuiUpdateMsg)
	services.UpdateCommitFiles(m, read.Data.(types.CommitFilesReadEventDataStructure))

	// 2. Press Enter on commit file item -> should focus DetailComponentPanel with parent CommitFilesComponentPanel
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)
	if m.CurrentSelectedComponent != constant.DetailComponentPanel {
		t.Fatalf("expected CurrentSelectedComponent to be DetailComponentPanel, got %s", m.CurrentSelectedComponent)
	}
	if m.DetailPanelParentComponent != constant.CommitFilesComponentPanel {
		t.Fatalf("expected DetailPanelParentComponent to be CommitFilesComponentPanel, got %s", m.DetailPanelParentComponent)
	}

	// 3. Press Esc in DetailComponentPanel -> should return to CommitFilesComponentPanel
	m, _ = handleNonTypingEscKeyBindingInteraction(m)
	if m.CurrentSelectedComponent != constant.CommitFilesComponentPanel {
		t.Fatalf("expected CurrentSelectedComponent to return to CommitFilesComponentPanel, got %s", m.CurrentSelectedComponent)
	}

	// Set a filter query to test that Esc clears it
	m.PanelFilterQuery[constant.CommitFilesComponentPanel] = "test"

	// 4. Press Esc in CommitFilesComponentPanel -> should return to CommitLogOrRefLogComponentPanel
	m, _ = handleNonTypingEscKeyBindingInteraction(m)
	if m.CurrentSelectedComponent != constant.CommitLogOrRefLogComponentPanel {
		t.Fatalf("expected CurrentSelectedComponent to return to CommitLogOrRefLogComponentPanel, got %s", m.CurrentSelectedComponent)
	}
	if _, ok := m.PanelFilterQuery[constant.CommitFilesComponentPanel]; ok {
		t.Errorf("expected PanelFilterQuery for CommitFilesComponentPanel to be cleared")
	}
}

func TestCommitFilesNavigation(t *testing.T) {
	m, _, _ := setupTestModel(t)
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
	m.CurrentRepoCommitFilesList.Select(0)
	m.ListNavigationIndexPosition.CommitFilesComponent = 0

	// Navigate down
	m, _ = handleNonTypingVerticalNavigation(m, keyutil.LineDown)
	if m.CurrentRepoCommitFilesList.Index() != 1 {
		t.Errorf("expected index 1 after down navigation, got %d", m.CurrentRepoCommitFilesList.Index())
	}
	if m.ListNavigationIndexPosition.CommitFilesComponent != 1 {
		t.Errorf("expected ListNavigationIndexPosition 1, got %d", m.ListNavigationIndexPosition.CommitFilesComponent)
	}

	// Navigate up
	m, _ = handleNonTypingVerticalNavigation(m, keyutil.LineUp)
	if m.CurrentRepoCommitFilesList.Index() != 0 {
		t.Errorf("expected index 0 after up navigation, got %d", m.CurrentRepoCommitFilesList.Index())
	}
	if m.ListNavigationIndexPosition.CommitFilesComponent != 0 {
		t.Errorf("expected ListNavigationIndexPosition 0, got %d", m.ListNavigationIndexPosition.CommitFilesComponent)
	}
}

// the lock of the model built by the latest setupTestModel call
var testGitProcessLock *git.GitProcessLock

// waitForAsyncGitOps polls until done reports true and the git ops lock is free again,
// so a background service has finished before the next step (and before TempDir cleanup)
func waitForAsyncGitOps(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if done() && testGitProcessLock.CanProceedWithGitOps() {
			testGitProcessLock.ReleaseGitOpsLock()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestCommitFilesCheckoutAndDiscard(t *testing.T) {
	m, dir, _ := setupTestModel(t)
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
	m.CurrentRepoCommitFilesList.Select(0)
	fileA := filepath.Join(dir, "file_a.txt")
	// modify the file so the checkout from the commit has a visible effect
	if err := os.WriteFile(fileA, []byte("modified"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Pressing 'c' should open GitCheckoutCommitFileConfirmPromptPopUp
	m, _ = handleNonTypingcKeyBindingInteraction(m)
	if m.PopUpType != constant.GitCheckoutCommitFileConfirmPromptPopUp {
		t.Fatalf("expected 'c' on CommitFilesComponentPanel to open GitCheckoutCommitFileConfirmPromptPopUp, got %s", m.PopUpType)
	}

	// Pressing Enter in GitCheckoutCommitFileConfirmPromptPopUp should confirm checkout and close popup
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)
	if m.PopUpType != constant.NoPopUp {
		t.Errorf("expected PopUpType to be NoPopUp after Enter, got %s", m.PopUpType)
	}
	if m.ShowPopUp.Load() {
		t.Errorf("expected ShowPopUp to be false after Enter")
	}
	waitForAsyncGitOps(t, "checkout of file_a.txt from commit", func() bool {
		content, err := os.ReadFile(fileA)
		return err == nil && string(content) == "content a"
	})

	// Pressing 'd' should open GitDiscardConfirmPromptPopUp
	m, _ = handleNonTypingdKeyBindingInteraction(m)
	if m.PopUpType != constant.GitDiscardConfirmPromptPopUp {
		t.Fatalf("expected 'd' on CommitFilesComponentPanel to open GitDiscardConfirmPromptPopUp, got %s", m.PopUpType)
	}

	// Pressing Enter in GitDiscardConfirmPromptPopUp should confirm discard and close popup
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)
	if m.PopUpType != constant.NoPopUp {
		t.Errorf("expected PopUpType to be NoPopUp after Enter, got %s", m.PopUpType)
	}
	if m.ShowPopUp.Load() {
		t.Errorf("expected ShowPopUp to be false after Enter")
	}
	// file_a.txt was added by the root commit, so discarding it removes the file
	waitForAsyncGitOps(t, "discard of file_a.txt", func() bool {
		_, err := os.Stat(fileA)
		return os.IsNotExist(err)
	})
}

func TestCommitLogSpaceFocusDetail(t *testing.T) {
	m, _, _ := setupTestModel(t)
	m.CurrentSelectedComponent = constant.CommitLogOrRefLogComponentPanel
	m.CurrentCommitLogOrRefLogComponentShowing = constant.SHOW_COMMITLOG

	m, _ = handleNonTypingSpaceKeyBindingInteraction(m)
	if m.CurrentSelectedComponent != constant.DetailComponentPanel {
		t.Errorf("expected CurrentSelectedComponent to be DetailComponentPanel, got %s", m.CurrentSelectedComponent)
	}
	if m.DetailPanelParentComponent != constant.CommitLogOrRefLogComponentPanel {
		t.Errorf("expected DetailPanelParentComponent to be CommitLogOrRefLogComponentPanel, got %s", m.DetailPanelParentComponent)
	}
}

func TestCommitFilesCopy(t *testing.T) {
	m, _, _ := setupTestModel(t)
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel
	m.CurrentRepoCommitFilesList.Select(0)

	m, _ = handleNonTypingyKeyBindingInteraction(m)
	if !m.ShowPopUp.Load() {
		t.Fatalf("expected ShowPopUp to be true after pressing 'y'")
	}
	if m.PopUpType != constant.ChooseCopyValuePopUp {
		t.Fatalf("expected PopUpType to be ChooseCopyValuePopUp, got %s", m.PopUpType)
	}
	copyModel, ok := m.PopUpModel.(*copypopup.Model)
	if !ok {
		t.Fatalf("expected PopUpModel to be *copypopup.Model")
	}
	if len(copyModel.Options.Items()) != 3 {
		t.Errorf("expected 3 copy options (relative, absolute, filename), got %d", len(copyModel.Options.Items()))
	}
}

func TestCommitFilesFilterMode(t *testing.T) {
	m, _, _ := setupTestModel(t)
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel

	m, _ = handleNonTypingFKeyBindingInteraction(m)
	if !m.IsPanelFiltering.Load() {
		t.Errorf("expected IsPanelFiltering to be true after pressing 'F'")
	}
}

// Confirming a revert must close the confirmation, or another enter reverts again.
func TestRevertConfirmClosesPopUp(t *testing.T) {
	m, dir, hash := setupTestModel(t)
	commitLogPopUp.InitGitRevertConfirmationPopUpModel(m, hash, 0)
	m.PopUpType = constant.GitRevertConfirmationPopUp
	m.ShowPopUp.Store(true)

	m, _ = handleNonTypingEnterKeyBindingInteraction(m)
	if m.ShowPopUp.Load() || m.PopUpType != constant.NoPopUp {
		t.Fatalf("expected the revert confirmation to close, got %s", m.PopUpType)
	}
	// reverting the root commit removes its files
	waitForAsyncGitOps(t, "revert of the root commit", func() bool {
		_, err := os.Stat(filepath.Join(dir, "file_a.txt"))
		return os.IsNotExist(err)
	})
}

// The detail fetch runs in the background while the UI keeps rebuilding and moving lists;
// it must work from a snapshot of the selection (run with -race).
func TestDetailFetchDoesNotReadLiveLists(t *testing.T) {
	m, _, hash := setupTestModel(t)
	m.TuiUpdateChannel = make(chan interface{}, 100)
	m.CurrentSelectedComponent = constant.CommitFilesComponentPanel

	for i := 0; i < 20; i++ {
		services.FetchDetailComponentPanelInfoService(m, true)
		// what a file/log refresh or navigation does on the bubbletea goroutine meanwhile
		m.CurrentRepoCommitFilesList.SetItems([]list.Item{
			commitfiles.GitCommitFileItem{CommitHash: hash, Status: "A", FilePathname: "file_b.txt"},
			commitfiles.GitCommitFileItem{CommitHash: hash, Status: "A", FilePathname: "file_a.txt"},
		})
		m.CurrentRepoCommitFilesList.Select(i % 2)
	}
	// only the last fetch is not superseded; wait for its result so no fetch outlives the test
	deadline := time.After(10 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatalf("detail fetch did not finish")
		case event := <-m.TuiUpdateChannel:
			if msg, ok := event.(types.GittiTuiUpdateMsg); ok && msg.Event == constant.DETAIL_COMPONENT_PANEL_LAYOUT_STATE_UPDATED_EVENT {
				for m.IsDetailComponentPanelInfoFetchProcessing.Load() {
					time.Sleep(5 * time.Millisecond)
				}
				return
			}
		}
	}
}

// A cherry-pick rejected because another git operation runs must keep the user's selection.
func TestCherryPickServiceKeepsSelectionWhenLockBusy(t *testing.T) {
	m, _, hash := setupTestModel(t)
	m.TuiUpdateChannel = make(chan interface{}, 10)
	if !testGitProcessLock.CanProceedWithGitOps() {
		t.Fatal("lock unexpectedly busy")
	}
	services.GitCherryPickService(m, map[string]git.CherryPickedCommitLog{hash: {Hash: hash}})
	select {
	case event := <-m.TuiUpdateChannel:
		msg := event.(types.GittiTuiUpdateMsg)
		failure, isFailure := msg.Data.(types.GitOperationFailure)
		if !isFailure || !errors.Is(failure.Err, git.ErrGitBusy) {
			t.Fatalf("expected the busy message and no selection reset, got %+v", msg)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("nothing tells the user that git is busy")
	}
	testGitProcessLock.ReleaseGitOpsLock()
}
