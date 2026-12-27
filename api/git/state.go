package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/logging"
)

type GitStateUniversalUtils struct {
	currentGitState   string
	currentGitStateMu sync.RWMutex
	gitProcessLock    *GitProcessLock
	GitAbsolutePath   string
	logging           *logging.GittiLogging
}

// ------------------------------------
//
//	Initialize git state utility with repo path, process lock, and logger dependencies
//
// ------------------------------------
func InitGitStateUniversalUtils(gitAbsolutePath string, gitProcessLock *GitProcessLock, logging *logging.GittiLogging) *GitStateUniversalUtils {
	gitStateUniversalUtils := &GitStateUniversalUtils{
		currentGitState: "",
		gitProcessLock:  gitProcessLock,
		GitAbsolutePath: gitAbsolutePath,
		logging:         logging,
	}

	return gitStateUniversalUtils
}

// ------------------------------------
//
//	Return cached current git state string
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) GetCurrentGitState() string {
	gSUU.currentGitStateMu.RLock()
	defer gSUU.currentGitStateMu.RUnlock()
	return gSUU.currentGitState
}

// paused git operations, as reported by detectGitState
const (
	gitStateAm         = "AM"
	gitStateRebase     = "REBASE"
	gitStateMerge      = "MERGE"
	gitStateCherryPick = "CHERRY-PICK"
	gitStateRevert     = "REVERT"
	gitStateNotesMerge = "NOTES-MERGE"
)

// ------------------------------------
//
//	Detect the paused git operation from its marker files under the git dir, "" when none.
//	A multi-commit cherry-pick/revert whose stopped commit was committed by hand has no
//	CHERRY_PICK_HEAD/REVERT_HEAD any more, but its remaining commits are in sequencer/todo.
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) detectGitState() string {
	switch {
	case checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "rebase-apply/applying"):
		return gitStateAm
	case checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "rebase-merge"),
		checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "rebase-apply"):
		return gitStateRebase
	case checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "MERGE_HEAD"):
		return gitStateMerge
	case checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "CHERRY_PICK_HEAD"):
		return gitStateCherryPick
	case checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "REVERT_HEAD"):
		return gitStateRevert
	case checkIfFileExistWithinDotGitFolder(gSUU.GitAbsolutePath, "NOTES_MERGE_WORKTREE"):
		return gitStateNotesMerge
	}
	return sequencerTodoState(gSUU.GitAbsolutePath)
}

// ------------------------------------
//
//	Read the first command of sequencer/todo to tell a pending cherry-pick from a pending revert
//
// ------------------------------------
func sequencerTodoState(gitAbsolutePath string) string {
	todo, err := os.ReadFile(filepath.Join(gitAbsolutePath, "sequencer", "todo"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(todo), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		switch fields[0] {
		case "pick", "p":
			return gitStateCherryPick
		case "revert":
			return gitStateRevert
		}
		return ""
	}
	return ""
}

// ------------------------------------
//
//	Map a paused git operation to its continue / abort / skip command; nil when it has none
//
// ------------------------------------
func gitStateActionArgs(gitState string, action string) []string {
	switch gitState {
	case gitStateAm:
		return []string{"am", "--" + action}
	case gitStateRebase:
		return []string{"rebase", "--" + action}
	case gitStateMerge:
		if action == "skip" {
			return nil
		}
		return []string{"merge", "--" + action}
	case gitStateCherryPick:
		return []string{"cherry-pick", "--" + action}
	case gitStateRevert:
		return []string{"revert", "--" + action}
	case gitStateNotesMerge:
		switch action {
		case "continue":
			return []string{"notes", "merge", "--commit"}
		case "abort":
			return []string{"notes", "merge", "--abort"}
		}
	}
	return nil
}

// ------------------------------------
//
//	Report whether the paused operation, as returned by GetCurrentGitState, can be skipped
//
// ------------------------------------
func CanSkipGitState(gitState string) bool {
	return len(gitStateActionArgs(gitState, "skip")) > 0
}

// ------------------------------------
//
//	Return the git command of the paused operation without its action, e.g. "git rebase", or "" if
//	no paused operation accepts the action ("continue", "abort" or "skip")
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) PausedCommandFor(action string) string {
	gitArgs := gitStateActionArgs(gSUU.detectGitState(), action)
	if len(gitArgs) == 0 {
		return ""
	}
	return "git " + strings.Join(gitArgs[:len(gitArgs)-1], " ")
}

// ------------------------------------
//
//	Run a continue / abort / skip command under the gitti lock, logging git's own message on failure
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) runGitStateAction(action string, logType string) {
	if !gSUU.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer func() {
		gSUU.gitProcessLock.ReleaseGitOpsLock()
	}()

	gitArgs := gitStateActionArgs(gSUU.detectGitState(), action)
	if len(gitArgs) < 1 {
		return
	}

	output, err := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false).CombinedOutput()
	gSUU.logging.RegisterNewLog(logType, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gSUU.logging.RegisterNewLog(logType, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s %s", logType, err.Error(), strings.TrimSpace(string(output))), true)
	}
}

// ------------------------------------
//
//	Detect active git state and execute corresponding continue command
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) GitUniversalContinue() {
	gSUU.runGitStateAction("continue", logging.CONTINUE)
}

// ------------------------------------
//
//	GitUniversalContinueWithSigning constructs a git continue command for terminal execution when signing is required.
//	When signing is enabled, gitti UI is suspended and the continue operation is executed directly in the terminal,
//	allowing the user to interact with the signing prompt (e.g., GPG passphrase).
//	This function detects the current git operation in progress and builds the appropriate continue command.
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) GitUniversalContinueWithSigning() []string {
	return gitStateActionArgs(gSUU.detectGitState(), "continue")
}

// ------------------------------------
//
//	Detect active git state and execute corresponding abort command
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) GitUniversalAbort() {
	gSUU.runGitStateAction("abort", logging.ABORT)
}

// ------------------------------------
//
//	Detect active git state and execute corresponding skip command
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) GitUniversalSkip() {
	gSUU.runGitStateAction("skip", logging.SKIP)
}

// ------------------------------------
//
//	Refresh cached git state by checking operation marker files under .git
//
// ------------------------------------
func (gSUU *GitStateUniversalUtils) CheckCurrentGitState() {
	// detect first, then publish, so readers never see a transient empty state
	currentGitState := gSUU.detectGitState()
	gSUU.currentGitStateMu.Lock()
	gSUU.currentGitState = currentGitState
	gSUU.currentGitStateMu.Unlock()
}
