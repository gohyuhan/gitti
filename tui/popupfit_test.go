package tui

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textinput"

	"github.com/gohyuhan/gitti/api/git"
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
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
)

type popUpCase struct {
	name string
	open func(m *types.GittiModel)
}

const longName = "a-long-name-that-does-not-fit-into-a-narrow-window-語"

var longText = strings.Repeat("a line of text that is wider than a narrow popup\n", 40)

// everyPopUp opens each popup of the app, on a repository with 60 commits.
func everyPopUp(app *testApp) []popUpCase {
	hash := app.git("rev-parse", "HEAD")
	remotes := []git.GitRemoteInfo{{Name: "origin", Url: "https://example.com/" + longName}, {Name: "fork", Url: "../fork"}}
	commits := []git.CommitInfo{{Hash: hash, Message: longName, Author: "Test"}, {Hash: hash, Message: "two", Author: "Test"}}
	return []popUpCase{
		{"KeybindingAndFeatureInstructionsPopUp", keybinding.InitKeybindingAndFeatureInstructionsPopUpModel},
		{"CommitPopUp", commit.InitGitCommitPopUpModel},
		{"AmendCommitPopUp", func(m *types.GittiModel) {
			m.PopUp = nil
			commit.ShowAmendCommit(m, types.LatestCommitReadEventDataStructure{GitCommit: m.GitOperations.GitCommit})
		}},
		{"AddRemotePromptPopUp", func(m *types.GittiModel) { remote.InitAddRemotePromptPopUpModel(m, true) }},
		{"EditRemotePromptPopUp", func(m *types.GittiModel) { remote.InitEditRemotePromptPopUpModel(m, "origin", longName) }},
		{"ChooseRemotePopUp", func(m *types.GittiModel) { remote.InitChooseRemotePopUpModel(m, remotes, nil) }},
		{"RemoveRemoteConfirmationPopUp", func(m *types.GittiModel) {
			remote.InitRemoveRemoteConfirmationPopUpModel(m, longName, longName, true, true)
		}},
		{"RemoteAsTrackingUpstreamConfirmationPopUp", func(m *types.GittiModel) {
			remote.InitRemoteAsTrackingUpstreamConfirmationPopUpModel(m, longName, longName)
		}},
		{"ChoosePushTypePopUp", func(m *types.GittiModel) {
			push.InitChoosePushTypePopUpModel(m, []git.PushTarget{{Remote: "origin", Ref: "refs/heads/" + longName}})
		}},
		{"ChooseGitPullTypePopUp", pull.InitChooseGitPullTypePopUpModel},
		{"ChooseNewBranchTypePopUp", branch.InitChooseNewBranchTypePopUpModel},
		{"CreateNewBranchPopUp", func(m *types.GittiModel) { branch.InitRenameBranchPopUpModel(m, longName) }},
		{"ChooseSwitchBranchTypePopUp", func(m *types.GittiModel) { branch.InitChooseSwitchBranchTypePopUpModel(m, longName, false) }},
		{"GitDeleteBranchConfirmPromptPopUp", func(m *types.GittiModel) { branch.InitGitDeleteBranchConfirmPromptPopUpModel(m, "main") }},
		{"CreateBranchBasedOnRemotePopUp", func(m *types.GittiModel) { branch.InitCreateBranchBasedOnRemotePopUpModel(m, longName) }},
		{"ChooseRemoteBranchOptionPopUp", branch.InitChooseRemoteBranchOptionPopUpModel},
		{"ChooseBranchOptionForMergePopUp", branch.InitChooseBranchOptionForMergePopUpModel},
		{"GitStashMessagePopUp", func(m *types.GittiModel) { stash.InitGitStashMessagePopUpModel(m, longName, git.STASHALL) }},
		{"GitStashConfirmPromptPopUp", func(m *types.GittiModel) {
			stash.InitGitStashConfirmPromptPopUpModel(m, git.DROPSTASH, "stash@{0}", longName)
		}},
		{"GitDiscardTypeOptionPopUp", func(m *types.GittiModel) {
			discard.InitGitDiscardTypeOptionPopUpModel(m, longName, longName, false, false)
		}},
		{"GitDiscardConfirmPromptPopUp", func(m *types.GittiModel) {
			discard.InitGitDiscardConfirmPromptPopUpModel(m, longName, longName, git.DISCARDWHOLE)
		}},
		{"GitResolveConflictOptionPopUp", func(m *types.GittiModel) { resolve.InitGitResolveConflictOptionPopUpModel(m, longName, longName) }},
		{"GitResetLatestCommitTypeOptionPopUp", commit.InitGitResetLatestCommitTypeOptionPopUpModel},
		{"GitResetToSelectedCommitTypeOptionPopUp", func(m *types.GittiModel) {
			commit.InitGitResetToSelectedCommitTypeOptionPopUpModel(m, hash, longName, "Test")
		}},
		{"GitCherryPickOptionSelectionPopUp", commitlog.InitGitCherryPickOptionSelectionPopUpModel},
		{"GitCherryPickPopUp", func(m *types.GittiModel) { commitlog.InitGitCherryPickPopUpModel(m, "main") }},
		{"GitEditCherryPickPopUp", func(m *types.GittiModel) { commitlog.InitGitEditCherryPickPopUpModel(m, 0) }},
		{"GitRevertConfirmationPopUp", func(m *types.GittiModel) { commitlog.InitGitRevertConfirmationPopUpModel(m, hash, 1) }},
		{"GitCherryPickFromRefLogApplyConfirmationPopUp", func(m *types.GittiModel) {
			reflog.InitGitCherryPickFromRefLogApplyConfirmationPopUpModel(m, hash, "HEAD@{1}", "commit", longName)
		}},
		{"GitRebaseBranchInputPopUp", func(m *types.GittiModel) { rebase.InitGitRebaseBranchInputPopUpModel(m, longName) }},
		{"CreateTagPopUp", func(m *types.GittiModel) { tag.InitCreateTagPopUpModel(m, hash, longName) }},
		{"ChooseDeleteTagOptionPopUp", func(m *types.GittiModel) { tag.InitChooseDeleteTagOptionPopUpModel(m, longName) }},
		{"ChoosePushTagOptionPopUp", func(m *types.GittiModel) { tag.InitChoosePushTagOptionPopUpModel(m, "origin", longName) }},
		{"ChooseFetchTagOptionPopUp", func(m *types.GittiModel) { tag.InitChooseFetchTagOptionPopUpModel(m, "origin") }},
		{"ChooseTagActionPopUp", func(m *types.GittiModel) { tag.InitChooseTagActionPopUpModel(m, longName) }},
		{"BlamePopUp", blame.InitBlamePopUpModel},
		{"BlamePopUp with the text", func(m *types.GittiModel) {
			blame.InitBlamePopUpModel(m)
			m.PopUp.Keys()["enter"](m)
		}},
		{"InteractiveRebaseOptionPopUp", interactiverebase.InitInteractiveRebaseOptionPopUpModel},
		{"InteractiveRebaseFixupSquashSelectionPopUp", interactiverebase.InitInteractiveRebaseFixupSquashSelectionPopUpModel},
		{"InteractiveRebaseFixupSquashCommitPopUp", func(m *types.GittiModel) {
			interactiverebase.InitInteractiveRebaseFixupSquashCommitPopUp(m, commits, commits)
		}},
		{"InteractiveRebaseRewordSelectionPopUp", interactiverebase.InitInteractiveRebaseRewordSelectionPopUpModel},
		{"InteractiveRebaseRewordCommitPopUp", func(m *types.GittiModel) {
			interactiverebase.InitInteractiveRebaseRewordCommitPopUp(m, commits, commits[0])
		}},
		{"InteractiveRebaseDropSelectionPopUp", interactiverebase.InitInteractiveRebaseDropSelectionPopUpModel},
		{"WorktreeAddNewWorktreePopUp", worktree.InitWorktreeAddNewWorktreePopUpModel},
		{"WorktreeLockReasonInputPopUp", func(m *types.GittiModel) { worktree.InitWorktreeLockReasonInputPopUpModel(m, "/tmp/"+longName) }},
		{"WorktreeRemoveWorktreeConfirmationPopUp", func(m *types.GittiModel) {
			worktree.InitWorktreeRemoveWorktreeConfirmationPopUpModel(m, "/tmp/"+longName)
		}},
		{"GitCheckoutCommitFileConfirmPromptPopUp", func(m *types.GittiModel) {
			commitfiles.InitGitCheckoutCommitFileConfirmPromptPopUpModel(m, longName, longName, hash)
		}},
		{"ConfirmPopUp", func(m *types.GittiModel) {
			confirm.Open(m, longText, strings.Split(longText, "\n"), nil)
		}},
		{"OutputPopUp", func(m *types.GittiModel) { output.OpenFailed(m, longName, strings.Split(longText, "\n")) }},
	}
}

func (app *testApp) open(popUp popUpCase) {
	app.t.Helper()
	popUp.open(app.model)
	app.settle()
}

// The hint line of a popup names every key of the popup, and no key that does nothing.
func TestEveryPopUpHandlesTheKeysOfItsHints(t *testing.T) {
	inEveryPopUp := []string{"esc", "/", "↑", "↓", "←", "→", "j", "k", "h", "l", "pgup", "pgdown", "home", "end"}
	inInputs := []string{"tab", "shift+tab", "ctrl+p", "ctrl+y", "type <char>"}
	app := newTestApp(t, manyCommits)
	hintKeys := regexp.MustCompile(`^\[([^\]]+)\]`)
	for _, popUp := range everyPopUp(app) {
		app.open(popUp)
		keys := app.model.PopUp.Keys()
		var shown []string
		for _, hint := range app.model.PopUp.Hints() {
			match := hintKeys.FindStringSubmatch(hint)
			if match == nil {
				if hint != "..." {
					t.Errorf("%s: the hint %q names no key", popUp.name, hint)
				}
				continue
			}
			names := []string{match[1]}
			if match[1] != "/" {
				names = strings.Split(match[1], "/")
			}
			shown = append(shown, names...)
			for _, key := range names {
				if keys[key] == nil && !slices.Contains(inEveryPopUp, key) && !(app.model.IsTyping() && slices.Contains(inInputs, key)) {
					t.Errorf("%s: the key %q of the hint %q does nothing", popUp.name, key, hint)
				}
			}
		}
		if slices.Contains(shown, "/") {
			app.press("/")
			if !textview.IsTypingSearch(app.model) {
				t.Errorf("%s: the key \"/\" does not start a search", popUp.name)
			}
			app.press("esc")
		}
		for key := range keys {
			if !slices.Contains(shown, key) {
				t.Errorf("%s: the key %q is not in the hints", popUp.name, key)
			}
		}
		app.model.PopUp = nil
	}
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
		app.model.PopUp = nil
	}
}

// The question is higher than the window, so its rows scroll and the last ones can be read.
func TestALongConfirmationScrolls(t *testing.T) {
	app := newTestApp(t, manyCommits)
	app.resize(60, 14)
	app.open(popUpCase{name: "ConfirmPopUp", open: func(m *types.GittiModel) {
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
