package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/popup/blame"
	"github.com/gohyuhan/gitti/tui/popup/branch"
	"github.com/gohyuhan/gitti/tui/popup/commit"
	"github.com/gohyuhan/gitti/tui/popup/commitfiles"
	"github.com/gohyuhan/gitti/tui/popup/commitlog"
	"github.com/gohyuhan/gitti/tui/popup/confirm"
	"github.com/gohyuhan/gitti/tui/popup/discard"
	interactiverebase "github.com/gohyuhan/gitti/tui/popup/interactive-rebase"
	"github.com/gohyuhan/gitti/tui/popup/keybinding"
	"github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/popup/pull"
	"github.com/gohyuhan/gitti/tui/popup/push"
	"github.com/gohyuhan/gitti/tui/popup/rebase"
	"github.com/gohyuhan/gitti/tui/popup/reflog"
	"github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/popup/resolve"
	"github.com/gohyuhan/gitti/tui/popup/stash"
	"github.com/gohyuhan/gitti/tui/popup/tag"
	"github.com/gohyuhan/gitti/tui/popup/worktree"
	"github.com/gohyuhan/gitti/tui/types"
)

type popUpCase struct {
	name     string
	isTyping bool
	open     func(m *types.GittiModel)
}

const longName = "a-long-name-that-does-not-fit-into-a-narrow-window-語"

var longText = strings.Repeat("a line of text that is wider than a narrow popup\n", 40)

// everyPopUp opens each popup of the app, on a repository with 60 commits.
func everyPopUp(app *testApp) []popUpCase {
	hash := app.git("rev-parse", "HEAD")
	remotes := []git.GitRemoteInfo{{Name: "origin", Url: "https://example.com/" + longName}, {Name: "fork", Url: "../fork"}}
	commits := []git.CommitInfo{{Hash: hash, Message: longName, Author: "Test"}, {Hash: hash, Message: "two", Author: "Test"}}
	return []popUpCase{
		{constant.KeybindingAndFeatureInstructionsPopUp, false, keybinding.InitKeybindingAndFeatureInstructionsPopUpModel},
		{constant.CommitPopUp, true, commit.InitGitCommitPopUpModel},
		{constant.AmendCommitPopUp, true, func(m *types.GittiModel) {
			m.ShowPopUp.Store(false)
			commit.ShowAmendCommit(m, m.GitOperations.GitCommit.GetLatestCommitMsgAndDesc())
		}},
		{constant.AddRemotePromptPopUp, true, func(m *types.GittiModel) { remote.InitAddRemotePromptPopUpModel(m, true) }},
		{constant.EditRemotePromptPopUp, true, func(m *types.GittiModel) { remote.InitEditRemotePromptPopUpModel(m, "origin", longName) }},
		{constant.ChooseRemotePopUp, false, func(m *types.GittiModel) { remote.InitChooseRemotePopUpModel(m, remotes, git.PUSH) }},
		{constant.RemoveRemoteConfirmationPopUp, false, func(m *types.GittiModel) {
			remote.InitRemoveRemoteConfirmationPopUpModel(m, longName, longName, true, true)
		}},
		{constant.RemoteAsTrackingUpstreamConfirmationPopUp, false, func(m *types.GittiModel) {
			remote.InitRemoteAsTrackingUpstreamConfirmationPopUpModel(m, longName, longName)
		}},
		{constant.ChoosePushTypePopUp, false, func(m *types.GittiModel) {
			push.InitChoosePushTypePopUpModel(m, []git.PushTarget{{Remote: "origin", Branch: longName}})
		}},
		{constant.ChooseGitPullTypePopUp, false, pull.InitChooseGitPullTypePopUpModel},
		{constant.ChooseNewBranchTypePopUp, false, branch.InitChooseNewBranchTypePopUpModel},
		{constant.CreateNewBranchPopUp, true, func(m *types.GittiModel) { branch.InitRenameBranchPopUpModel(m, longName) }},
		{constant.ChooseSwitchBranchTypePopUp, false, func(m *types.GittiModel) { branch.InitChooseSwitchBranchTypePopUpModel(m, longName, false) }},
		{constant.GitDeleteBranchConfirmPromptPopUp, false, func(m *types.GittiModel) { branch.InitGitDeleteBranchConfirmPromptPopUpModel(m, "main") }},
		{constant.CreateBranchBasedOnRemotePopUp, true, func(m *types.GittiModel) { branch.InitCreateBranchBasedOnRemotePopUpModel(m, longName) }},
		{constant.ChooseRemoteBranchOptionPopUp, true, branch.InitChooseRemoteBranchOptionPopUpModel},
		{constant.ChooseBranchOptionForMergePopUp, false, branch.InitChooseBranchOptionForMergePopUpModel},
		{constant.GitStashMessagePopUp, true, func(m *types.GittiModel) { stash.InitGitStashMessagePopUpModel(m, longName, git.STASHALL) }},
		{constant.GitStashConfirmPromptPopUp, false, func(m *types.GittiModel) {
			stash.InitGitStashConfirmPromptPopUpModel(m, git.DROPSTASH, "stash@{0}", longName)
		}},
		{constant.GitDiscardTypeOptionPopUp, false, func(m *types.GittiModel) {
			discard.InitGitDiscardTypeOptionPopUpModel(m, longName, longName, false, false)
		}},
		{constant.GitDiscardConfirmPromptPopUp, false, func(m *types.GittiModel) {
			discard.InitGitDiscardConfirmPromptPopUpModel(m, longName, longName, git.DISCARDWHOLE)
		}},
		{constant.GitResolveConflictOptionPopUp, false, func(m *types.GittiModel) { resolve.InitGitResolveConflictOptionPopUpModel(m, longName, longName) }},
		{constant.GitResetLatestCommitTypeOptionPopUp, false, commit.InitGitResetLatestCommitTypeOptionPopUpModel},
		{constant.GitResetToSelectedCommitTypeOptionPopUp, false, func(m *types.GittiModel) {
			commit.InitGitResetToSelectedCommitTypeOptionPopUpModel(m, hash, longName, "Test")
		}},
		{constant.GitCherryPickOptionSelectionPopUp, false, commitlog.InitGitCherryPickOptionSelectionPopUpModel},
		{constant.GitCherryPickPopUp, false, func(m *types.GittiModel) { commitlog.InitGitCherryPickPopUpModel(m, "main") }},
		{constant.GitEditCherryPickPopUp, false, func(m *types.GittiModel) { commitlog.InitGitEditCherryPickPopUpModel(m, 0) }},
		{constant.GitRevertConfirmationPopUp, false, func(m *types.GittiModel) { commitlog.InitGitRevertConfirmationPopUpModel(m, hash, 1) }},
		{constant.GitCherryPickFromRefLogApplyConfirmationPopUp, false, func(m *types.GittiModel) {
			reflog.InitGitCherryPickFromRefLogApplyConfirmationPopUpModel(m, hash, "HEAD@{1}", "commit", longName)
		}},
		{constant.GitRebaseBranchInputPopUp, true, func(m *types.GittiModel) { rebase.InitGitRebaseBranchInputPopUpModel(m, longName) }},
		{constant.CreateTagPopUp, true, func(m *types.GittiModel) { tag.InitCreateTagPopUpModel(m, hash, longName) }},
		{constant.ChooseDeleteTagOptionPopUp, false, func(m *types.GittiModel) { tag.InitChooseDeleteTagOptionPopUpModel(m, longName) }},
		{constant.ChooseRemoteForDeleteRemoteTagPopUp, false, func(m *types.GittiModel) {
			tag.InitChooseRemoteForDeleteRemoteTagPopUpModel(m, remotes, longName, git.TAGDELETELOCAL)
		}},
		{constant.ChoosePushTagOptionPopUp, false, func(m *types.GittiModel) { tag.InitChoosePushTagOptionPopUpModel(m, "origin", longName) }},
		{constant.ChooseFetchTagOptionPopUp, false, func(m *types.GittiModel) { tag.InitChooseFetchTagOptionPopUpModel(m, "origin") }},
		{constant.ChooseTagActionPopUp, false, func(m *types.GittiModel) { tag.InitChooseTagActionPopUpModel(m, longName) }},
		{constant.BlamePopUp, true, blame.InitBlamePopUpModel},
		{constant.InteractiveRebaseOptionPopUp, false, interactiverebase.InitInteractiveRebaseOptionPopUpModel},
		{constant.InteractiveRebaseFixupSquashSelectionPopUp, false, interactiverebase.InitInteractiveRebaseFixupSquashSelectionPopUpModel},
		{constant.InteractiveRebaseFixupSquashCommitPopUp, true, func(m *types.GittiModel) {
			interactiverebase.InitInteractiveRebaseFixupSquashCommitPopUp(m, commits, commits)
		}},
		{constant.InteractiveRebaseRewordSelectionPopUp, false, interactiverebase.InitInteractiveRebaseRewordSelectionPopUpModel},
		{constant.InteractiveRebaseRewordCommitPopUp, true, func(m *types.GittiModel) {
			interactiverebase.InitInteractiveRebaseRewordCommitPopUp(m, commits, commits[0])
		}},
		{constant.InteractiveRebaseDropSelectionPopUp, false, interactiverebase.InitInteractiveRebaseDropSelectionPopUpModel},
		{constant.WorktreeAddNewWorktreePopUp, true, worktree.InitWorktreeAddNewWorktreePopUpModel},
		{constant.WorktreeLockReasonInputPopUp, true, func(m *types.GittiModel) { worktree.InitWorktreeLockReasonInputPopUpModel(m, "/tmp/"+longName) }},
		{constant.WorktreeRemoveWorktreeConfirmationPopUp, false, func(m *types.GittiModel) {
			worktree.InitWorktreeRemoveWorktreeConfirmationPopUpModel(m, "/tmp/"+longName)
		}},
		{constant.GitCheckoutCommitFileConfirmPromptPopUp, false, func(m *types.GittiModel) {
			commitfiles.InitGitCheckoutCommitFileConfirmPromptPopUpModel(m, longName, longName, hash)
		}},
		{constant.ConfirmPopUp, false, func(m *types.GittiModel) {
			confirm.Open(m, longText, strings.Split(longText, "\n"), nil)
		}},
		{constant.OutputPopUp, false, func(m *types.GittiModel) { output.OpenFailed(m, longName, strings.Split(longText, "\n")) }},
	}
}

func (app *testApp) open(popUp popUpCase) {
	app.t.Helper()
	app.model.PopUpType = popUp.name
	app.model.IsTyping.Store(popUp.isTyping)
	app.model.ShowPopUp.Store(true)
	popUp.open(app.model)
	app.settle()
}

func TestEveryPopUpFitsEveryWindowSize(t *testing.T) {
	app := newTestApp(t, manyCommits)
	for _, popUp := range everyPopUp(app) {
		app.resize(140, 45)
		app.open(popUp)
		for _, size := range [][2]int{{140, 45}, {200, 60}, {80, 24}, {79, 40}, {100, 12}, {60, 20}, {40, 16}, {30, 9}, {20, 6}, {140, 45}} {
			app.resize(size[0], size[1])
			name := fmt.Sprintf("%s at %v", popUp.name, size)
			app.checkScreen(name)
			place := app.model.PopUpPlace
			if place.X < 0 || place.Y < 0 || place.X+place.Width > size[0] || place.Y+place.Height > size[1]-1 || place.Height < 3 {
				t.Fatalf("%s is at %+v\n%s", name, place, app.screen())
			}
			if strings.Contains(app.View().Content, "\x1b[0z") {
				t.Fatalf("%s: a mark is on the screen", name)
			}
			isInputShown, hasInput := false, false
			for _, part := range app.model.PopUpParts {
				if input, ok := part.View.(*textinput.Model); ok && input.Focused() {
					hasInput = true
					isInputShown = part.Place.Height == 1 && part.Place.Width > 0
				}
			}
			if hasInput && !isInputShown {
				t.Fatalf("%s: the input is not visible\n%s", name, app.screen())
			}
		}
		app.model.ShowPopUp.Store(false)
		app.model.IsTyping.Store(false)
	}
}

// The question is higher than the window, so its rows scroll and the last ones can be read.
func TestALongConfirmationScrolls(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.resize(60, 14)
	app.open(popUpCase{name: constant.ConfirmPopUp, open: func(m *types.GittiModel) {
		confirm.Open(m, "the question", strings.Split(strings.Repeat("detail\n", 9)+"the last detail", "\n"), nil)
	}})
	app.resize(60, 9)
	if screen := app.screen(); !strings.Contains(screen, "the question") || strings.Contains(screen, "the last detail") {
		t.Fatalf("the popup does not start at the question\n%s", screen)
	}
	app.press("end")
	if screen := app.screen(); strings.Contains(screen, "the question") || !strings.Contains(screen, "the last detail") {
		t.Fatalf("the end key does not show the last detail\n%s", screen)
	}
	app.press("home")
	if screen := app.screen(); !strings.Contains(screen, "the question") {
		t.Fatalf("the home key does not show the question\n%s", screen)
	}
}
