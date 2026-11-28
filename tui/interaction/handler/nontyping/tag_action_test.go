package nontyping

import (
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
	tagComponent "github.com/gohyuhan/gitti/tui/component/tag"
	"github.com/gohyuhan/gitti/tui/constant"
	branchPopUp "github.com/gohyuhan/gitti/tui/popup/branch"
	tagPopUp "github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/types"
)

func init() {
	i18n.InitGittiLanguageMapping("EN")
}

func setupTagModel(t *testing.T, tagName string) (*types.GittiModel, string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	tempDir := t.TempDir()

	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = tempDir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %s", args, string(out))
		}
	}

	run("init")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.com")

	dummyFile := filepath.Join(tempDir, "test.txt")
	if err := os.WriteFile(dummyFile, []byte("hello\n"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	run("add", "test.txt")
	run("commit", "-m", "init")
	run("tag", "-a", tagName, "-m", "tag "+tagName)

	// Add a second commit so the tag is on an older commit
	dummyFile2 := filepath.Join(tempDir, "test2.txt")
	if err := os.WriteFile(dummyFile2, []byte("second\n"), 0644); err != nil {
		t.Fatalf("failed to write test file 2: %v", err)
	}
	run("add", "test2.txt")
	run("commit", "-m", "second")

	executor.InitCmdExecutor(tempDir)
	logChan := make(chan string, 100)
	logger := logging.InitGittiLogging(100, logChan, 10)
	lock := git.InitGitProcessLock(logger)
	gitBranch := git.InitGitBranch(lock, true, logger)
	gitOps := &api.GitOperations{
		GitBranch: gitBranch,
	}

	tagItems := []list.Item{
		tagComponent.GitTagItem{
			TagName: tagName,
		},
	}
	tagList := list.New(tagItems, tagComponent.GitTagItemDelegate{}, 80, 20)

	m := &types.GittiModel{
		Width:                    100,
		Height:                   40,
		CurrentSelectedComponent: constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel,
		CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing: constant.SHOW_TAG,
		CurrentRepoTagInfoList: tagList,
		TuiUpdateChannel:       make(chan interface{}, 10),
		PopUpType:              constant.NoPopUp,
		GitOperations:          gitOps,
	}
	m.ShowPopUp.Store(false)
	m.IsTyping.Store(false)
	return m, tempDir
}

func TestTagEnter_OpensChooseTagActionPopUp(t *testing.T) {
	m, _ := setupTagModel(t, "v1.0.0")

	resModel, _ := handleNonTypingEnterKeyBindingInteraction(m)

	if !resModel.ShowPopUp.Load() {
		t.Fatalf("expected ShowPopUp to be true")
	}
	if resModel.PopUpType != constant.ChooseTagActionPopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.ChooseTagActionPopUp, resModel.PopUpType)
	}
	popUp, ok := resModel.PopUpModel.(*tagPopUp.ChooseTagActionPopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *tagPopUp.ChooseTagActionPopUpModel")
	}
	if popUp.TagName != "v1.0.0" {
		t.Errorf("expected TagName 'v1.0.0', got '%s'", popUp.TagName)
	}
	if len(popUp.TagActionList.Items()) != 2 {
		t.Fatalf("expected 2 options, got %d", len(popUp.TagActionList.Items()))
	}
}

func TestTagEnter_SelectCheckoutTagOption(t *testing.T) {
	m, tempDir := setupTagModel(t, "v2.0.0")
	// Open choose tag action popup
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)

	popUp := m.PopUpModel.(*tagPopUp.ChooseTagActionPopUpModel)
	popUp.TagActionList.Select(0) // Checkout option

	// Press enter on the option -> transitions to choose switch type popup
	resModel, _ := handleNonTypingEnterKeyBindingInteraction(m)

	if resModel.PopUpType != constant.ChooseSwitchBranchTypePopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.ChooseSwitchBranchTypePopUp, resModel.PopUpType)
	}
	switchPopUp, ok := resModel.PopUpModel.(*branchPopUp.ChooseSwitchBranchTypePopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *branchPopUp.ChooseSwitchBranchTypePopUpModel")
	}
	if switchPopUp.BranchName != "v2.0.0" {
		t.Errorf("expected BranchName 'v2.0.0', got '%s'", switchPopUp.BranchName)
	}
	if !switchPopUp.IsTag {
		t.Errorf("expected IsTag to be true")
	}

	// Press enter on switch type option -> transitions to SwitchBranchOutputPopUp
	editTrackedFile(t, tempDir)
	switchPopUp.SwitchTypeOptionList.Select(0)
	resModel, cmd := handleNonTypingEnterKeyBindingInteraction(resModel)
	if resModel.PopUpType != constant.SwitchBranchOutputPopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.SwitchBranchOutputPopUp, resModel.PopUpType)
	}
	outputPopUp, ok := resModel.PopUpModel.(*branchPopUp.SwitchBranchOutputPopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *branchPopUp.SwitchBranchOutputPopUpModel")
	}
	if outputPopUp.BranchName != "v2.0.0" {
		t.Errorf("expected BranchName 'v2.0.0', got '%s'", outputPopUp.BranchName)
	}
	if !outputPopUp.IsTag {
		t.Errorf("expected IsTag to be true")
	}
	if !outputPopUp.IsProcessing.Load() {
		t.Errorf("expected IsProcessing to be true")
	}
	if cmd == nil {
		t.Errorf("expected spinner tick cmd to be returned")
	}

	// Wait for switch branch result event from channel
	select {
	case msg := <-m.TuiUpdateChannel:
		updateMsg, ok := msg.(types.GittiTuiUpdateMsg)
		if !ok {
			t.Fatalf("expected GittiTuiUpdateMsg, got %T", msg)
		}
		if updateMsg.Event != constant.GIT_SWITCH_BRANCH_RESULT_EVENT {
			t.Errorf("expected event %s, got %s", constant.GIT_SWITCH_BRANCH_RESULT_EVENT, updateMsg.Event)
		}
		data, ok := updateMsg.Data.(types.GitSwitchBranchResultEventDataStructure)
		if !ok || !data.Success {
			t.Errorf("expected switch branch to succeed, got %v", updateMsg.Data)
		}

		// Verify HEAD is detached: git symbolic-ref -q HEAD fails
		symCmd := exec.Command("git", "symbolic-ref", "-q", "HEAD")
		symCmd.Dir = tempDir
		if err := symCmd.Run(); err == nil {
			t.Errorf("expected symbolic-ref to fail for detached HEAD, but succeeded")
		}

		// Verify HEAD points to the tag commit
		headCmd := exec.Command("git", "rev-parse", "HEAD")
		headCmd.Dir = tempDir
		headOut, err := headCmd.Output()
		if err != nil {
			t.Fatalf("failed to rev-parse HEAD: %v", err)
		}

		tagCmd := exec.Command("git", "rev-parse", "v2.0.0^{commit}")
		tagCmd.Dir = tempDir
		tagOut, err := tagCmd.Output()
		if err != nil {
			t.Fatalf("failed to rev-parse tag commit: %v", err)
		}

		if string(headOut) != string(tagOut) {
			t.Errorf("expected HEAD (%s) to match tag commit (%s)", string(headOut), string(tagOut))
		}

		// "without changes" stashes the local edit and leaves a clean working tree
		if stashList := gitOutput(t, tempDir, "stash", "list"); stashList == "" {
			t.Errorf("expected the local edit to be stashed, but the stash list is empty")
		}
		if status := gitOutput(t, tempDir, "status", "--porcelain"); status != "" {
			t.Errorf("expected a clean working tree, got %q", status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for switch branch result event")
	}
}

func TestTagEnter_SelectCheckoutTagOption_WithChanges(t *testing.T) {
	m, tempDir := setupTagModel(t, "v2.0.0")
	// Open choose tag action popup
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)

	popUp := m.PopUpModel.(*tagPopUp.ChooseTagActionPopUpModel)
	popUp.TagActionList.Select(0) // Checkout option

	// Press enter on the option -> transitions to choose switch type popup
	resModel, _ := handleNonTypingEnterKeyBindingInteraction(m)

	if resModel.PopUpType != constant.ChooseSwitchBranchTypePopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.ChooseSwitchBranchTypePopUp, resModel.PopUpType)
	}
	switchPopUp, ok := resModel.PopUpModel.(*branchPopUp.ChooseSwitchBranchTypePopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *branchPopUp.ChooseSwitchBranchTypePopUpModel")
	}
	if switchPopUp.BranchName != "v2.0.0" {
		t.Errorf("expected BranchName 'v2.0.0', got '%s'", switchPopUp.BranchName)
	}
	if !switchPopUp.IsTag {
		t.Errorf("expected IsTag to be true")
	}

	// Press enter on second switch type option (switch with changes) -> transitions to SwitchBranchOutputPopUp
	editTrackedFile(t, tempDir)
	switchPopUp.SwitchTypeOptionList.Select(1)
	resModel, cmd := handleNonTypingEnterKeyBindingInteraction(resModel)
	if resModel.PopUpType != constant.SwitchBranchOutputPopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.SwitchBranchOutputPopUp, resModel.PopUpType)
	}
	outputPopUp, ok := resModel.PopUpModel.(*branchPopUp.SwitchBranchOutputPopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *branchPopUp.SwitchBranchOutputPopUpModel")
	}
	if outputPopUp.BranchName != "v2.0.0" {
		t.Errorf("expected BranchName 'v2.0.0', got '%s'", outputPopUp.BranchName)
	}
	if !outputPopUp.IsTag {
		t.Errorf("expected IsTag to be true")
	}
	if !outputPopUp.IsProcessing.Load() {
		t.Errorf("expected IsProcessing to be true")
	}
	if cmd == nil {
		t.Errorf("expected spinner tick cmd to be returned")
	}

	// Wait for switch branch result event from channel
	select {
	case msg := <-m.TuiUpdateChannel:
		updateMsg, ok := msg.(types.GittiTuiUpdateMsg)
		if !ok {
			t.Fatalf("expected GittiTuiUpdateMsg, got %T", msg)
		}
		if updateMsg.Event != constant.GIT_SWITCH_BRANCH_RESULT_EVENT {
			t.Errorf("expected event %s, got %s", constant.GIT_SWITCH_BRANCH_RESULT_EVENT, updateMsg.Event)
		}
		data, ok := updateMsg.Data.(types.GitSwitchBranchResultEventDataStructure)
		if !ok || !data.Success {
			t.Errorf("expected switch branch to succeed, got %v", updateMsg.Data)
		}

		// Verify HEAD is detached: git symbolic-ref -q HEAD fails
		symCmd := exec.Command("git", "symbolic-ref", "-q", "HEAD")
		symCmd.Dir = tempDir
		if err := symCmd.Run(); err == nil {
			t.Errorf("expected symbolic-ref to fail for detached HEAD, but succeeded")
		}

		// Verify HEAD points to the tag commit
		headCmd := exec.Command("git", "rev-parse", "HEAD")
		headCmd.Dir = tempDir
		headOut, err := headCmd.Output()
		if err != nil {
			t.Fatalf("failed to rev-parse HEAD: %v", err)
		}

		tagCmd := exec.Command("git", "rev-parse", "v2.0.0^{commit}")
		tagCmd.Dir = tempDir
		tagOut, err := tagCmd.Output()
		if err != nil {
			t.Fatalf("failed to rev-parse tag commit: %v", err)
		}

		if string(headOut) != string(tagOut) {
			t.Errorf("expected HEAD (%s) to match tag commit (%s)", string(headOut), string(tagOut))
		}

		// "with changes" keeps the local edit and makes no stash
		if stashList := gitOutput(t, tempDir, "stash", "list"); stashList != "" {
			t.Errorf("expected no stash, got %q", stashList)
		}
		if status := gitOutput(t, tempDir, "status", "--porcelain"); status != "M test.txt" {
			t.Errorf("expected test.txt to stay modified, got %q", status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for switch branch result event")
	}
}

func TestTagEnter_SelectCreateBranchOption(t *testing.T) {
	m, _ := setupTagModel(t, "v3.0.0")
	// Open choose tag action popup
	m, _ = handleNonTypingEnterKeyBindingInteraction(m)

	popUp := m.PopUpModel.(*tagPopUp.ChooseTagActionPopUpModel)
	popUp.TagActionList.Select(1) // Create branch option

	// Press enter on the option
	resModel, _ := handleNonTypingEnterKeyBindingInteraction(m)

	if resModel.PopUpType != constant.CreateNewBranchPopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.CreateNewBranchPopUp, resModel.PopUpType)
	}
	if !resModel.IsTyping.Load() {
		t.Errorf("expected IsTyping to be true")
	}
	branchPopUpModel, ok := resModel.PopUpModel.(*branchPopUp.CreateNewBranchPopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *branchPopUp.CreateNewBranchPopUpModel")
	}
	if branchPopUpModel.CreateType != git.NEWBRANCHBASEDONTAG {
		t.Errorf("expected CreateType %s, got %s", git.NEWBRANCHBASEDONTAG, branchPopUpModel.CreateType)
	}
	if branchPopUpModel.BasedOnTagName != "v3.0.0" {
		t.Errorf("expected BasedOnTagName 'v3.0.0', got '%s'", branchPopUpModel.BasedOnTagName)
	}
}

func TestTagNKey_DirectlyOpensCreateBranchPopUp(t *testing.T) {
	m, _ := setupTagModel(t, "v4.0.0")

	resModel, _ := handleNonTypingnKeyBindingInteraction(m)

	if !resModel.ShowPopUp.Load() {
		t.Fatalf("expected ShowPopUp to be true")
	}
	if resModel.PopUpType != constant.CreateNewBranchPopUp {
		t.Fatalf("expected PopUpType to be %s, got %s", constant.CreateNewBranchPopUp, resModel.PopUpType)
	}
	if !resModel.IsTyping.Load() {
		t.Errorf("expected IsTyping to be true")
	}
	branchPopUpModel, ok := resModel.PopUpModel.(*branchPopUp.CreateNewBranchPopUpModel)
	if !ok {
		t.Fatalf("expected PopUpModel to be *branchPopUp.CreateNewBranchPopUpModel")
	}
	if branchPopUpModel.CreateType != git.NEWBRANCHBASEDONTAG {
		t.Errorf("expected CreateType %s, got %s", git.NEWBRANCHBASEDONTAG, branchPopUpModel.CreateType)
	}
	if branchPopUpModel.BasedOnTagName != "v4.0.0" {
		t.Errorf("expected BasedOnTagName 'v4.0.0', got '%s'", branchPopUpModel.BasedOnTagName)
	}
}

// editTrackedFile changes test.txt, which is the same at the tag and at HEAD
func editTrackedFile(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "test.txt"), []byte("local edit\n"), 0644); err != nil {
		t.Fatalf("failed to edit test file: %v", err)
	}
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v failed: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}
