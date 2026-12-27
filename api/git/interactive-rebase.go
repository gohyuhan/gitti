package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

// ------------------------------------
//
//	Represents one commit entry used by the interactive rebase fixup/squash flow
//
// ------------------------------------
type CommitInfo struct {
	Hash        string
	Message     string
	Author      string
	Description string
	Parent      []string
	CommitOrder int // latest commit have the smallest integer value
}

type GitInteractiveRebase struct {
	updateChannel     chan string
	maxCommitLogCount string
	gitProcessLock    *GitProcessLock
	logging           *logging.GittiLogging
}

// ------------------------------------
//
//	Init Git Interactive Rebase
//
// ------------------------------------
func InitGitInteractiveRebase(updateChannel chan string, gitProcessLock *GitProcessLock, maxCommitLogCountInt int, logging *logging.GittiLogging) *GitInteractiveRebase {
	maxCommitLogCount := strconv.Itoa(maxCommitLogCountInt)
	gitInteractiveRebase := GitInteractiveRebase{
		gitProcessLock:    gitProcessLock,
		updateChannel:     updateChannel,
		maxCommitLogCount: maxCommitLogCount,
		logging:           logging,
	}
	return &gitInteractiveRebase
}

// ------------------------------------
//
//	Get the Commit Info for Interactive Rebase
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GetCommitInfos() []CommitInfo {
	// 1. Prepare git command
	gitArgs := []string{
		"log",
		"--no-show-signature",
		"--topo-order",
		"--no-decorate",
		"--no-notes",
		"--pretty=format:%H%x00%s%x00%an%x00%b%x00%P%x01",
		"-n", gIR.maxCommitLogCount,
		"--",
	}

	var commitInfos []CommitInfo

	commitInfoCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	commitInfoOutput, commitInfoErr := commitInfoCmdExecutor.Output()
	if commitInfoErr != nil {
		return commitInfos
	}

	parsedCommitInfoArray := strings.Split(string(commitInfoOutput), "\x01")
	for _, commitInfo := range parsedCommitInfoArray {
		parsedCommitInfo := strings.SplitN(commitInfo, SEPARATOR, 5)
		if len(parsedCommitInfo) < 5 {
			continue
		}
		var commitParent []string
		if utf8.RuneCountInString(parsedCommitInfo[4]) > 0 {
			commitParent = strings.Fields(parsedCommitInfo[4])
		}
		commitInfos = append(commitInfos, CommitInfo{
			Hash:        strings.TrimSpace(parsedCommitInfo[0]),
			Message:     strings.TrimSpace(parsedCommitInfo[1]),
			Author:      strings.TrimSpace(parsedCommitInfo[2]),
			Description: strings.TrimSpace(parsedCommitInfo[3]),
			Parent:      commitParent,
			CommitOrder: len(commitInfos),
		})
	}

	return commitInfos
}

// *************************************************************************************
//                        INTERACTIVE REBASE - FIXUP / SQUASH
// *************************************************************************************

// ------------------------------------
//
//	Interactive Rebase - Fixup
//	Squashes all selected commits into one with a new message. No editor is opened.
//
//	* sortedSelectedCommitInfos must be sorted oldest → latest (largest CommitOrder first)
//	* at least 2 commits must be selected
//	* the oldest (base) selected commit must not be a merge commit
//	* merge commits in the range are not replayed (git's default linearization), but the
//	  commits they brought in are, so no non-selected commit is lost
//
//	Flow:
//	* affected range: what `git rebase -i <oldest-selected>^` replays (rev-list, merges excluded)
//	* todo: pick oldest-selected → fixup rest-of-selected → exec amend with new message → pick non-selected
//	* GIT_SEQUENCE_EDITOR is a temp shell script that replaces the todo file non-interactively
//	* message applied via `printf ... | git commit --amend -F -` — no editor flag
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GitInteractiveRebaseFixupSquash(ctx context.Context, gitCommitInfo []CommitInfo, sortedSelectedCommitInfos []CommitInfo, newCommitMessage string, newCommitDescription string) ([]string, error) {
	if !gIR.gitProcessLock.CanProceedWithGitOps() {
		return []string{gIR.gitProcessLock.OtherProcessRunningWarning()}, fmt.Errorf("%s", gIR.gitProcessLock.OtherProcessRunningWarning())
	}
	defer func() {
		gIR.gitProcessLock.ReleaseGitOpsLock()
	}()

	fixupCmd, fixupCleanup, fixupErr := gIR.interactiveRebaseFixupSquash(ctx, gitCommitInfo, sortedSelectedCommitInfos, newCommitMessage, newCommitDescription, false)
	if fixupErr != nil {
		return []string{fixupErr.Error()}, fixupErr
	}
	if fixupCleanup != nil {
		defer fixupCleanup()
	}
	gIR.logging.RegisterNewLog(logging.INTERACTIVE_REBASE_FIXUP_SQUASH, strings.Join(fixupCmd.Args, " "), logging.INFO, "", true)
	fixupOutput, runErr := fixupCmd.CombinedOutput()
	parsedFixupOutput := processGitOpsOutputForDisplay(fixupOutput)

	if runErr != nil {
		if ctx.Err() != nil {
			return parsedFixupOutput, ctx.Err()
		}
		return parsedFixupOutput, runErr
	}

	return parsedFixupOutput, nil
}

// ------------------------------------
//
//	Interactive Rebase - Fixup (Signing variant)
//	Returns the rebase cmd without running it — caller (bubbletea) suspends the TUI,
//	hands the cmd to the OS, and resumes after git finishes.
//
//	* gitti lock is released before the cmd runs — intentional
//	* git's own repo lock (.git/rebase-merge/) prevents concurrent ops during execution
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GitInteractiveRebaseFixupSquashWithSigning(ctx context.Context, gitCommitInfo []CommitInfo, sortedSelectedCommitInfos []CommitInfo, newCommitMessage string, newCommitDescription string) (*exec.Cmd, func(), error) {
	if !gIR.gitProcessLock.CanProceedWithGitOps() {
		return nil, nil, fmt.Errorf("%s", gIR.gitProcessLock.OtherProcessRunningWarning())
	}
	defer func() {
		gIR.gitProcessLock.ReleaseGitOpsLock()
	}()

	return gIR.interactiveRebaseFixupSquash(ctx, gitCommitInfo, sortedSelectedCommitInfos, newCommitMessage, newCommitDescription, true)
}

// ------------------------------------
//
//	Builds the rebase command and cleanup callback for fixup/squash; validates selected commits,
//	generates todo and message temp files, and configures a non-interactive sequence editor
//
// ------------------------------------
func (gIR *GitInteractiveRebase) interactiveRebaseFixupSquash(ctx context.Context, gitCommitInfo []CommitInfo, sortedSelectedCommitInfos []CommitInfo, newCommitMessage string, newCommitDescription string, signing bool) (*exec.Cmd, func(), error) {
	if len(sortedSelectedCommitInfos) < 2 {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseFixupMustHaveAtLeastTwoSelectedError)
	}

	// base is merge commit, does not allow that
	if len(sortedSelectedCommitInfos[0].Parent) > 1 {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseFixupBaseSelectionMustNotBeMergeCommitError)
	}

	// sanity check: the selection must still match the loaded commit list (latest-first)
	targetCommitPosition := sortedSelectedCommitInfos[0].CommitOrder
	if targetCommitPosition < 0 || targetCommitPosition >= len(gitCommitInfo) {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseFixupPositionMismatchError)
	}

	// rebase from just before the oldest selected commit; use --root only if it has no parent
	rebaseBase := ""
	if len(sortedSelectedCommitInfos[0].Parent) > 0 {
		rebaseBase = sortedSelectedCommitInfos[0].Parent[0]
	}
	rangeHashes, rangeErr := rebaseRangeHashes(ctx, rebaseBase)
	if rangeErr != nil {
		return nil, nil, rangeErr
	}

	// build the `exec ... | git commit --amend -F -` line that applies the new message
	execAmendCommitCommandString, execErr := gIR.buildRebaseAmendExec(newCommitMessage, newCommitDescription)
	if execErr != nil {
		return nil, nil, execErr
	}
	fixupTodoString, todoErr := gIR.constructFixupTodo(rangeHashes, sortedSelectedCommitInfos, execAmendCommitCommandString)
	if todoErr != nil {
		return nil, nil, todoErr
	}

	// write todo to a temp file; the sequence editor script will cp it into git's todo path
	sequenceEditorScriptPath, cleanupFn, buildCmdErr := gIR.buildNonInteractiveTodoCmd(fixupTodoString)
	if buildCmdErr != nil {
		return nil, cleanupFn, buildCmdErr
	}

	gitArgs := rebaseInteractiveArgs(rebaseBase)
	// signing path uses no context — bubbletea owns execution, gitti must not cancel it
	rebaseCmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	if signing {
		rebaseCmd = executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	}
	// override git's sequence editor with our script so no interactive editor is ever opened
	// git runs the editor through sh, so the path must be quoted (temp dirs may contain spaces)
	rebaseCmd.Env = append(rebaseCmd.Env, "GIT_SEQUENCE_EDITOR="+shellSingleQuote(sequenceEditorScriptPath))

	return rebaseCmd, cleanupFn, nil
}

// ------------------------------------
//
//	Construct Fixup Todo
//	Builds the rebase todo file content for the fixup operation.
//
//	Todo structure (oldest → latest order, following rangeHashes):
//	  pick  <non-selected older>       ← only when a merge brought in commits older in topo order
//	  pick  <oldest-selected>          ← anchor: becomes the squashed commit
//	  fixup <each-newer-selected>      ← absorbed into pick; message discarded (no editor)
//	  exec ... git commit --amend -F - ← replace squashed message with user's new message
//	  pick  <non-selected-N>           ← replayed on top unchanged
//
//	* rangeHashes is the list git itself would rebase (see rebaseRangeHashes), so every
//	  commit replayed by git appears in the todo and nothing is silently lost
//	* merge commits are never part of rangeHashes; selected merge commits are skipped
//
// ------------------------------------
func (gIR *GitInteractiveRebase) constructFixupTodo(rangeHashes []string, sortedSelectedCommitInfos []CommitInfo, execAmendCommitCommandString string) (string, error) {
	var fixupTodoString strings.Builder

	selectedSet := make(map[string]struct{}, len(sortedSelectedCommitInfos))
	for _, c := range sortedSelectedCommitInfos {
		if len(c.Parent) > 1 {
			continue
		}
		selectedSet[c.Hash] = struct{}{}
	}
	if err := ensureHashesInRange(rangeHashes, selectedSet); err != nil {
		return "", err
	}

	anchorHash := sortedSelectedCommitInfos[0].Hash
	for _, hash := range rangeHashes {
		if hash == anchorHash {
			// oldest selected commit is the rebase anchor — `pick` preserves it as the surviving commit
			fixupTodoString.WriteString("pick " + hash + "\n")
			// remaining selected commits are absorbed via `fixup` — their messages are silently discarded
			for _, commitInfo := range sortedSelectedCommitInfos[1:] {
				if _, ok := selectedSet[commitInfo.Hash]; !ok {
					continue
				}
				fixupTodoString.WriteString("fixup " + commitInfo.Hash + "\n")
			}
			// `exec` replaces the surviving commit's message with the user-supplied one
			fixupTodoString.WriteString(execAmendCommitCommandString + "\n")
			continue
		}
		if _, found := selectedSet[hash]; found {
			continue
		}
		// non-selected commits in the range are replayed unchanged
		fixupTodoString.WriteString("pick " + hash + "\n")
	}

	return fixupTodoString.String(), nil
}

// *************************************************************************************
//                           INTERACTIVE REBASE - REWORD
// *************************************************************************************

// ------------------------------------
//
//	Interactive Rebase - Reword
//	Renames a single commit's message in-place. No editor is opened.
//
//	* the selected commit must not be a merge commit
//	* every commit `git rebase -i <selected>^` replays is kept; merge commits are linearized
//
//	Flow:
//	* affected range: what `git rebase -i <selected>^` replays (rev-list, merges excluded)
//	* todo: pick selected → exec amend with new message → pick the other commits
//	* GIT_SEQUENCE_EDITOR is a temp shell script that replaces the todo file non-interactively
//	* message applied via `printf ... | git commit --amend -F -` — no editor flag
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GitInteractiveRebaseReword(ctx context.Context, gitCommitInfo []CommitInfo, selectedCommitInfo CommitInfo, newCommitMessage string, newCommitDescription string) ([]string, error) {
	if !gIR.gitProcessLock.CanProceedWithGitOps() {
		return []string{gIR.gitProcessLock.OtherProcessRunningWarning()}, fmt.Errorf("%s", gIR.gitProcessLock.OtherProcessRunningWarning())
	}
	defer func() {
		gIR.gitProcessLock.ReleaseGitOpsLock()
	}()

	rewordCmd, rewordCleanup, rewordErr := gIR.interactiveRebaseReword(ctx, gitCommitInfo, selectedCommitInfo, newCommitMessage, newCommitDescription, false)
	if rewordErr != nil {
		return []string{rewordErr.Error()}, rewordErr
	}
	if rewordCleanup != nil {
		defer rewordCleanup()
	}
	gIR.logging.RegisterNewLog(logging.INTERACTIVE_REBASE_REWORD, strings.Join(rewordCmd.Args, " "), logging.INFO, "", true)
	rewordOutput, runErr := rewordCmd.CombinedOutput()
	parsedRewordOutput := processGitOpsOutputForDisplay(rewordOutput)

	if runErr != nil {
		if ctx.Err() != nil {
			return parsedRewordOutput, ctx.Err()
		}
		return parsedRewordOutput, runErr
	}

	return parsedRewordOutput, nil
}

// ------------------------------------
//
//	Interactive Rebase - Reword (Signing variant)
//	Returns the rebase cmd without running it — caller (bubbletea) suspends the TUI,
//	hands the cmd to the OS, and resumes after git finishes.
//
//	* gitti lock is released before the cmd runs — intentional
//	* git's own repo lock (.git/rebase-merge/) prevents concurrent ops during execution
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GitInteractiveRebaseRewordWithSigning(ctx context.Context, gitCommitInfo []CommitInfo, selectedCommitInfo CommitInfo, newCommitMessage string, newCommitDescription string) (*exec.Cmd, func(), error) {
	if !gIR.gitProcessLock.CanProceedWithGitOps() {
		return nil, nil, fmt.Errorf("%s", gIR.gitProcessLock.OtherProcessRunningWarning())
	}
	defer func() {
		gIR.gitProcessLock.ReleaseGitOpsLock()
	}()

	return gIR.interactiveRebaseReword(ctx, gitCommitInfo, selectedCommitInfo, newCommitMessage, newCommitDescription, true)
}

// ------------------------------------
//
//	Builds the rebase command and cleanup callback for reword; validates the selected commit,
//	generates todo and message temp files, and configures a non-interactive sequence editor
//
// ------------------------------------
func (gIR *GitInteractiveRebase) interactiveRebaseReword(ctx context.Context, gitCommitInfo []CommitInfo, selectedCommitInfo CommitInfo, newCommitMessage string, newCommitDescription string, signing bool) (*exec.Cmd, func(), error) {
	// base is merge commit, does not allow that
	if len(selectedCommitInfo.Parent) > 1 {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseRewordCommitCannotBeAMergeCommit)
	}

	// sanity check: the selection must still match the loaded commit list (latest-first)
	targetCommitPosition := selectedCommitInfo.CommitOrder
	if targetCommitPosition < 0 || targetCommitPosition >= len(gitCommitInfo) {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseRewordPositionMismatchError)
	}

	// rebase from just before the selected commit; use --root only if it has no parent
	rebaseBase := ""
	if len(selectedCommitInfo.Parent) > 0 {
		rebaseBase = selectedCommitInfo.Parent[0]
	}
	rangeHashes, rangeErr := rebaseRangeHashes(ctx, rebaseBase)
	if rangeErr != nil {
		return nil, nil, rangeErr
	}

	// build the `exec ... | git commit --amend -F -` line that applies the new message
	execAmendCommitCommandString, execErr := gIR.buildRebaseAmendExec(newCommitMessage, newCommitDescription)
	if execErr != nil {
		return nil, nil, execErr
	}
	rewordTodoString, todoErr := gIR.constructRewordTodo(rangeHashes, selectedCommitInfo, execAmendCommitCommandString)
	if todoErr != nil {
		return nil, nil, todoErr
	}

	// write todo to a temp file; the sequence editor script will cp it into git's todo path
	sequenceEditorScriptPath, cleanupFn, buildCmdErr := gIR.buildNonInteractiveTodoCmd(rewordTodoString)
	if buildCmdErr != nil {
		return nil, cleanupFn, buildCmdErr
	}

	gitArgs := rebaseInteractiveArgs(rebaseBase)
	// signing path uses no context — bubbletea owns execution, gitti must not cancel it
	rebaseCmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	if signing {
		rebaseCmd = executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	}
	// override git's sequence editor with our script so no interactive editor is ever opened
	// git runs the editor through sh, so the path must be quoted (temp dirs may contain spaces)
	rebaseCmd.Env = append(rebaseCmd.Env, "GIT_SEQUENCE_EDITOR="+shellSingleQuote(sequenceEditorScriptPath))

	return rebaseCmd, cleanupFn, nil
}

// ------------------------------------
//
//	Construct Reword Todo
//	Builds the rebase todo file content for the reword operation.
//
//	Todo structure (oldest → latest order, following rangeHashes):
//	  pick <selected>                  ← the commit whose message is being reworded
//	  exec ... git commit --amend -F - ← replace message with user's new message (no editor)
//	  pick <others>                    ← replayed unchanged, in git's own order
//
// ------------------------------------
func (gIR *GitInteractiveRebase) constructRewordTodo(rangeHashes []string, selectedCommitInfo CommitInfo, execAmendCommitCommandString string) (string, error) {
	var rewordTodoString strings.Builder

	if err := ensureHashesInRange(rangeHashes, map[string]struct{}{selectedCommitInfo.Hash: {}}); err != nil {
		return "", err
	}

	for _, hash := range rangeHashes {
		rewordTodoString.WriteString("pick " + hash + "\n")
		if hash == selectedCommitInfo.Hash {
			rewordTodoString.WriteString(execAmendCommitCommandString + "\n")
		}
	}

	return rewordTodoString.String(), nil
}

// *************************************************************************************
//                           INTERACTIVE REBASE - DROP
// *************************************************************************************

// ------------------------------------
//
//	Interactive Rebase - Drop
//	Drops one or more commits from history. No editor is opened.
//
//	* the oldest selected commit must not be a merge commit
//	* the oldest selected commit must not be the repository's first commit
//	* every commit `git rebase -i <oldest-selected>^` replays is kept; merge commits are linearized
//
//	Flow:
//	* affected range: what `git rebase -i <oldest-selected>^` replays (rev-list, merges excluded)
//	* todo: drop selected commits, pick the rest
//	* GIT_SEQUENCE_EDITOR is a temp shell script that replaces the todo file non-interactively
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GitInteractiveRebaseDrop(ctx context.Context, gitCommitInfo []CommitInfo, sortedSelectedCommitInfos []CommitInfo) ([]string, error) {
	if !gIR.gitProcessLock.CanProceedWithGitOps() {
		return []string{gIR.gitProcessLock.OtherProcessRunningWarning()}, fmt.Errorf("%s", gIR.gitProcessLock.OtherProcessRunningWarning())
	}
	defer func() {
		gIR.gitProcessLock.ReleaseGitOpsLock()
	}()

	dropCmd, dropCleanup, dropErr := gIR.interactiveRebaseDrop(ctx, gitCommitInfo, sortedSelectedCommitInfos, false)
	if dropErr != nil {
		return []string{dropErr.Error()}, dropErr
	}
	if dropCleanup != nil {
		defer dropCleanup()
	}
	gIR.logging.RegisterNewLog(logging.INTERACTIVE_REBASE_DROP, strings.Join(dropCmd.Args, " "), logging.INFO, "", true)
	dropOutput, runErr := dropCmd.CombinedOutput()
	parsedDropOutput := processGitOpsOutputForDisplay(dropOutput)

	if runErr != nil {
		if ctx.Err() != nil {
			return parsedDropOutput, ctx.Err()
		}
		return parsedDropOutput, runErr
	}

	return parsedDropOutput, nil
}

// ------------------------------------
//
//	Interactive Rebase - Drop (Signing variant)
//	Returns the rebase cmd without running it — caller (bubbletea) suspends the TUI,
//	hands the cmd to the OS, and resumes after git finishes.
//
//	* gitti lock is released before the cmd runs — intentional
//	* git's own repo lock (.git/rebase-merge/) prevents concurrent ops during execution
//
// ------------------------------------
func (gIR *GitInteractiveRebase) GitInteractiveRebaseDropWithSigning(ctx context.Context, gitCommitInfo []CommitInfo, sortedSelectedCommitInfos []CommitInfo) (*exec.Cmd, func(), error) {
	if !gIR.gitProcessLock.CanProceedWithGitOps() {
		return nil, nil, fmt.Errorf("%s", gIR.gitProcessLock.OtherProcessRunningWarning())
	}
	defer func() {
		gIR.gitProcessLock.ReleaseGitOpsLock()
	}()

	return gIR.interactiveRebaseDrop(ctx, gitCommitInfo, sortedSelectedCommitInfos, true)
}

// ------------------------------------
//
//	Builds the rebase command and cleanup callback for drop; validates the selected commits,
//	generates the todo temp file, and configures a non-interactive sequence editor
//
// ------------------------------------
func (gIR *GitInteractiveRebase) interactiveRebaseDrop(ctx context.Context, gitCommitInfo []CommitInfo, sortedSelectedCommitInfos []CommitInfo, signing bool) (*exec.Cmd, func(), error) {
	if len(sortedSelectedCommitInfos) < 1 {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseDropMustHaveAtLeastOneSelectedError)
	}

	// base is merge commit, does not allow that
	if len(sortedSelectedCommitInfos[0].Parent) > 1 {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseDropBaseCommitCannotBeAMergeCommit)
	}

	// base is the oldest commit, does not allow that
	if len(sortedSelectedCommitInfos[0].Parent) < 1 {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseDropCommitCannotBeTheOldestCommit)
	}

	// sanity check: the selection must still match the loaded commit list (latest-first)
	targetCommitPosition := sortedSelectedCommitInfos[0].CommitOrder
	if targetCommitPosition < 0 || targetCommitPosition >= len(gitCommitInfo) {
		return nil, nil, fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseDropPositionMismatchError)
	}

	// rebase from just before the oldest selected commit;
	// disallowed to drop the oldest commit. so, we will always expect to have a parent
	rebaseBase := sortedSelectedCommitInfos[0].Parent[0]
	rangeHashes, rangeErr := rebaseRangeHashes(ctx, rebaseBase)
	if rangeErr != nil {
		return nil, nil, rangeErr
	}

	dropTodoString, todoErr := gIR.constructDropTodo(rangeHashes, sortedSelectedCommitInfos)
	if todoErr != nil {
		return nil, nil, todoErr
	}

	// write todo to a temp file; the sequence editor script will cp it into git's todo path
	sequenceEditorScriptPath, cleanupFn, buildCmdErr := gIR.buildNonInteractiveTodoCmd(dropTodoString)
	if buildCmdErr != nil {
		return nil, cleanupFn, buildCmdErr
	}

	gitArgs := rebaseInteractiveArgs(rebaseBase)
	// signing path uses no context — bubbletea owns execution, gitti must not cancel it
	rebaseCmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	if signing {
		rebaseCmd = executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	}
	// override git's sequence editor with our script so no interactive editor is ever opened
	// git runs the editor through sh, so the path must be quoted (temp dirs may contain spaces)
	rebaseCmd.Env = append(rebaseCmd.Env, "GIT_SEQUENCE_EDITOR="+shellSingleQuote(sequenceEditorScriptPath))

	return rebaseCmd, cleanupFn, nil
}

// ------------------------------------
//
//	Construct Drop Todo
//	Builds the rebase todo file content for the drop operation.
//
//	Todo structure (oldest → latest order, following rangeHashes):
//	  drop <selected>   ← commits to be removed from history
//	  pick <others>     ← replayed on top unchanged
//
// ------------------------------------
func (gIR *GitInteractiveRebase) constructDropTodo(rangeHashes []string, sortedSelectedCommitInfos []CommitInfo) (string, error) {
	var dropTodoString strings.Builder

	selectedDropSet := make(map[string]struct{}, len(sortedSelectedCommitInfos))
	for _, c := range sortedSelectedCommitInfos {
		if len(c.Parent) > 1 {
			continue
		}
		selectedDropSet[c.Hash] = struct{}{}
	}
	if err := ensureHashesInRange(rangeHashes, selectedDropSet); err != nil {
		return "", err
	}

	for _, hash := range rangeHashes {
		if _, found := selectedDropSet[hash]; found {
			dropTodoString.WriteString("drop " + hash + "\n")
		} else {
			dropTodoString.WriteString("pick " + hash + "\n")
		}
	}

	return dropTodoString.String(), nil
}

// *************************************************************************************
//                                 GENERAL UTILITIES
// *************************************************************************************

// ------------------------------------
//
//	Build Non-Interactive Todo Cmd
//	Writes the todo string to a temp file, creates the sequence editor shell
//	script that will copy it into git's todo path, and returns the script path
//	with a cleanup callback that removes both temp files.
//
// ------------------------------------
func (gIR *GitInteractiveRebase) buildNonInteractiveTodoCmd(todoString string) (string, func(), error) {
	todoFile, todoFileErr := os.CreateTemp("", "gitti-rebase-todo-*")
	if todoFileErr != nil {
		return "", nil, todoFileErr
	}

	if _, writeTodoFileErr := todoFile.WriteString(todoString); writeTodoFileErr != nil {
		todoFile.Close()
		os.Remove(todoFile.Name())
		return "", nil, writeTodoFileErr
	}
	if closeTodoFileErr := todoFile.Close(); closeTodoFileErr != nil {
		os.Remove(todoFile.Name())
		return "", nil, closeTodoFileErr
	}

	sequenceEditorScriptPath, sequenceEditorScriptErr := gIR.createSequenceEditorScript(todoFile.Name())
	if sequenceEditorScriptErr != nil {
		os.Remove(todoFile.Name())
		return "", nil, sequenceEditorScriptErr
	}

	cleanupFn := func() {
		os.Remove(sequenceEditorScriptPath)
		os.Remove(todoFile.Name())
	}

	return sequenceEditorScriptPath, cleanupFn, nil
}

// ------------------------------------
//
//	Create Sequence Editor Script
//	Emits a #!/bin/sh script that copies our pre-built todo over git's generated todo path.
//
//	* .sh extension used on all platforms — git-for-windows routes GIT_SEQUENCE_EDITOR
//	  through MSYS2's sh.exe, so .bat files cannot be used here
//	* chmod 0o700 required; git exec-calls the script directly by path
//
// ------------------------------------
func (gIR *GitInteractiveRebase) createSequenceEditorScript(todoFilePath string) (string, error) {
	tempScriptFile, createErr := os.CreateTemp("", "gitti-sequence-editor-*.sh")
	if createErr != nil {
		return "", createErr
	}

	scriptPath := tempScriptFile.Name()
	escapedTodoPath := "'" + strings.ReplaceAll(todoFilePath, "'", `'\''`) + "'"
	scriptContent := "#!/bin/sh\ncp " + escapedTodoPath + " \"$1\"\n"

	if _, writeErr := tempScriptFile.WriteString(scriptContent); writeErr != nil {
		tempScriptFile.Close()
		return "", writeErr
	}
	if closeErr := tempScriptFile.Close(); closeErr != nil {
		return "", closeErr
	}

	if chmodErr := os.Chmod(scriptPath, 0o700); chmodErr != nil {
		return "", chmodErr
	}

	return scriptPath, nil
}

// ------------------------------------
//
//	Build Rebase Amend Exec Line
//	Returns the `exec` line for the todo that replaces the current commit's message.
//
//	* description appended after a blank line (git paragraph format) if non-empty
//	* the message is embedded in the line itself (printf | git commit --amend -F -), so the
//	  line still works when the rebase stops on a conflict and is continued later
//	* every message line is single-quote-escaped so it survives the shell exec line
//
// ------------------------------------
func (gIR *GitInteractiveRebase) buildRebaseAmendExec(message, description string) (string, error) {
	// combine message + description
	fullMsg := strings.TrimSpace(message)
	if utf8.RuneCountInString(fullMsg) < 1 {
		return "", fmt.Errorf("%s", i18n.LANGUAGEMAPPING.CommitMessageMustBeProvided)
	}
	if strings.TrimSpace(description) != "" {
		fullMsg += "\n\n" + strings.TrimSpace(description)
	}
	fullMsg = strings.ReplaceAll(fullMsg, "\r\n", "\n")
	fullMsg = strings.ReplaceAll(fullMsg, "\r", "\n")

	var execStr strings.Builder
	execStr.WriteString("exec printf '%s\\n'")
	for _, line := range strings.Split(fullMsg, "\n") {
		execStr.WriteString(" " + shellSingleQuote(line))
	}
	execStr.WriteString(" | git commit --amend -F -")

	return execStr.String(), nil
}

// ------------------------------------
//
//	Wrap a string in single quotes for POSIX sh, escaping embedded single quotes
//
// ------------------------------------
func shellSingleQuote(shellArgument string) string {
	return "'" + strings.ReplaceAll(shellArgument, "'", `'\''`) + "'"
}

// ------------------------------------
//
//	Build the `git rebase -i` args; an empty base means rebase from the root commit
//
// ------------------------------------
func rebaseInteractiveArgs(base string) []string {
	if base == "" {
		return []string{"rebase", "-i", "--root"}
	}
	return []string{"rebase", "-i", base}
}

// ------------------------------------
//
//	List the commits `git rebase -i <base>` (or `--root` when base is empty) replays,
//	oldest first. This matches git's own default todo: merges are excluded and commits
//	brought in by merges are linearized, so a todo built from this list loses nothing.
//
// ------------------------------------
func rebaseRangeHashes(ctx context.Context, base string) ([]string, error) {
	revisionRange := "HEAD"
	if base != "" {
		revisionRange = base + "..HEAD"
	}
	gitArgs := []string{"rev-list", "--reverse", "--topo-order", "--no-merges", revisionRange, "--"}
	output, err := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false).Output()
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(output)), nil
}

// ------------------------------------
//
//	Ensure every wanted hash is part of the rebase range
//
// ------------------------------------
func ensureHashesInRange(rangeHashes []string, wanted map[string]struct{}) error {
	inRange := make(map[string]struct{}, len(rangeHashes))
	for _, hash := range rangeHashes {
		inRange[hash] = struct{}{}
	}
	for hash := range wanted {
		if _, ok := inRange[hash]; !ok {
			return fmt.Errorf("%s", i18n.LANGUAGEMAPPING.InteractiveRebaseCommitOutOfRangeError)
		}
	}
	return nil
}
