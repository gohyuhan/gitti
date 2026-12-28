package panel

import (
	"fmt"

	appUtils "github.com/gohyuhan/gitti/utils"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/api"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/layout"
	blamePopUp "github.com/gohyuhan/gitti/tui/popup/blame"
	commitPopUp "github.com/gohyuhan/gitti/tui/popup/commit"
	confirmPopUp "github.com/gohyuhan/gitti/tui/popup/confirm"
	keybindingPopUp "github.com/gohyuhan/gitti/tui/popup/keybinding"
	pullPopUp "github.com/gohyuhan/gitti/tui/popup/pull"
	pushPopUp "github.com/gohyuhan/gitti/tui/popup/push"
	remotePopUp "github.com/gohyuhan/gitti/tui/popup/remote"
	"github.com/gohyuhan/gitti/tui/services"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

var everywhereActions = types.Actions{
	// the panels
	keymap.FocusBranches:    func(m *types.GittiModel) tea.Cmd { return focusPanel(m, 1) },
	keymap.FocusFiles:       func(m *types.GittiModel) tea.Cmd { return focusPanel(m, 2) },
	keymap.FocusCommits:     func(m *types.GittiModel) tea.Cmd { return focusPanel(m, 3) },
	keymap.FocusStashes:     func(m *types.GittiModel) tea.Cmd { return focusPanel(m, 4) },
	keymap.FocusLog:         focusLog,
	keymap.NextPanel:        func(m *types.GittiModel) tea.Cmd { return focusPanelNextTo(m, 1) },
	keymap.PreviousPanel:    func(m *types.GittiModel) tea.Cmd { return focusPanelNextTo(m, -1) },
	keymap.PreviousList:     func(m *types.GittiModel) tea.Cmd { return showListNextTo(m, -1) },
	keymap.NextList:         func(m *types.GittiModel) tea.Cmd { return showListNextTo(m, 1) },
	keymap.Zoom:             zoom,
	keymap.NarrowLeftPanels: func(m *types.GittiModel) tea.Cmd { return changeLeftPanelRatio(m, -0.01) },
	keymap.WidenLeftPanels:  func(m *types.GittiModel) tea.Cmd { return changeLeftPanelRatio(m, 0.01) },
	keymap.Filter:           filterList,
	keymap.EditLines:        editLines,
	keymap.Copy:             copyValue,

	// git
	keymap.Commit:            openCommit,
	keymap.AmendCommit:       amendCommit,
	keymap.Blame:             openBlame,
	keymap.Push:              push,
	keymap.Pull:              pull,
	keymap.Fetch:             func(m *types.GittiModel) tea.Cmd { services.GitFetchService(m); return nil },
	keymap.StageAll:          func(m *types.GittiModel) tea.Cmd { services.GitStageAllChangesService(m); return nil },
	keymap.UnstageAll:        func(m *types.GittiModel) tea.Cmd { services.GitUnstageAllChangesService(m); return nil },
	keymap.ContinueOperation: continueOperation,
	keymap.AbortOperation:    askBeforeOperation("abort"),
	keymap.SkipOperation:     askBeforeOperation("skip"),

	// gitti
	keymap.Help:               openHelp,
	keymap.OpenRepository:     func(m *types.GittiModel) tea.Cmd { return launchEditor(m, m.RepoPath) },
	keymap.OpenAuthorGithub:   func(m *types.GittiModel) tea.Cmd { appUtils.OpenBrowser(constant.AUTHOR_GITHUB); return nil },
	keymap.OpenAuthorLinkedin: func(m *types.GittiModel) tea.Cmd { appUtils.OpenBrowser(constant.AUTHOR_LINKEDIN); return nil },
	keymap.Quit:               Quit,
}

func openHelp(m *types.GittiModel) tea.Cmd {
	keybindingPopUp.InitKeybindingAndFeatureInstructionsPopUpModel(m)
	return nil
}

func Quit(m *types.GittiModel) tea.Cmd {
	if api.GITDAEMON != nil {
		api.GITDAEMON.Stop()
	}
	return tea.Quit
}

func zoom(m *types.GittiModel) tea.Cmd {
	m.IsZoomed = !m.IsZoomed
	return nil
}

func editLines(m *types.GittiModel) tea.Cmd {
	layout.EnterLineEditing(m)
	return nil
}

// ------------------------------------
//
//	Open the commit popup, with the text of the last commit that was not finished
//
// ------------------------------------
func openCommit(m *types.GittiModel) tea.Cmd {
	m.GitOperations.GitCommit.ClearGitCommitOutput()
	if draft, ok := m.CommitDraft.(*commitPopUp.GitCommitPopUpModel); ok {
		m.PopUp, m.CommitDraft = draft, nil
		draft.InitialCommitStarted.Store(false)
		textview.SetText(m, &draft.GitCommitOutputViewport, "")
	} else {
		commitPopUp.InitGitCommitPopUpModel(m)
	}
	return nil
}

func amendCommit(m *types.GittiModel) tea.Cmd {
	commitPopUp.OpenAmendCommit(m)
	return nil
}

func openBlame(m *types.GittiModel) tea.Cmd {
	blamePopUp.InitBlamePopUpModel(m)
	return nil
}

func push(m *types.GittiModel) tea.Cmd {
	if m.GitOperations.GitRemote.CheckRemoteExist(false) {
		if reason := services.NothingToPushReason(m); reason != "" {
			services.ShowPushProblem(m, []string{reason})
			return nil
		}
	}
	return remotePopUp.WithRemote(m, m.GitOperations.GitRemote.PushRemote, func(m *types.GittiModel, remoteName string) tea.Cmd {
		pushPopUp.InitChoosePushTypePopUpModel(m, m.GitOperations.GitCommit.PushTargets(remoteName, m.CheckOutBranch))
		return nil
	})
}

func pull(m *types.GittiModel) tea.Cmd {
	if m.GitOperations.GitRemote.CheckRemoteExist(false) {
		pullPopUp.InitChooseGitPullTypePopUpModel(m)
	} else {
		remotePopUp.OpenAddRemote(m)
	}
	return nil
}

func continueOperation(m *types.GittiModel) tea.Cmd {
	if !m.GitCommitRequireSigning || settings.GITTICONFIGSETTINGS.OverrideSigningUISuspend {
		services.GitStateUniversalUtilsContinueService(m)
		return nil
	}
	gitArgs := m.GitOperations.GitStateUniversalUtils.GitUniversalContinueWithSigning()
	if len(gitArgs) == 0 {
		return nil
	}
	return utils.SuspendGittiUIForGitOperationRequireSigning(m, gitArgs, logging.CONTINUE_COMMIT_WITH_SIGNING_OPS)
}

// ------------------------------------
//
//	Return an action that asks before the paused git operation is aborted or its commit skipped
//
// ------------------------------------
func askBeforeOperation(action string) func(m *types.GittiModel) tea.Cmd {
	return func(m *types.GittiModel) tea.Cmd {
		command := m.GitOperations.GitStateUniversalUtils.PausedCommandFor(action)
		if command == "" {
			return nil
		}
		question, run := i18n.LANGUAGEMAPPING.AbortConfirmation, services.GitStateUniversalUtilsAbortService
		if action == "skip" {
			question, run = i18n.LANGUAGEMAPPING.SkipConfirmation, services.GitStateUniversalUtilsSkipService
		}
		confirmPopUp.Open(m, fmt.Sprintf(question, command), nil, func(m *types.GittiModel) tea.Cmd {
			run(m)
			return nil
		})
		return nil
	}
}
