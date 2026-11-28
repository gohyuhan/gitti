package git

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/logging"
)

type BranchInfo struct {
	BranchName   string
	IsCheckedOut bool
	IsDetached   bool // HEAD is not on a branch, e.g. after a tag checkout; BranchName is then git's "(HEAD detached at ...)" text
}

type GitBranch struct {
	stateMu         sync.RWMutex
	isRepoUnborn    bool // meaning this is a newly init repo, no commit on any branch yet
	currentCheckOut BranchInfo
	allBranches     []BranchInfo // this refer to all local branch
	remoteBranches  []BranchInfo
	logging         *logging.GittiLogging
	gitProcessLock  *GitProcessLock
	FfMerge         bool // determine when merge it was fast forward or not, fast forward will not have the merge commit and non fast forward will have one
}

// ------------------------------------
//
//	Initialize the git branch handler with shared dependencies
//
// ------------------------------------
func InitGitBranch(gitProcessLock *GitProcessLock, ffMerge bool, logging *logging.GittiLogging) *GitBranch {
	gitBranch := GitBranch{
		isRepoUnborn:   false,
		gitProcessLock: gitProcessLock,
		logging:        logging,
		FfMerge:        ffMerge,
	}
	return &gitBranch
}

// ------------------------------------
//
//	Return current branch
//
// ------------------------------------
func (gb *GitBranch) CurrentCheckOut() BranchInfo {
	gb.stateMu.RLock()
	defer gb.stateMu.RUnlock()
	return gb.currentCheckOut
}

// ------------------------------------
//
//	Return a copy of all local branches
//
// ------------------------------------
func (gb *GitBranch) AllBranches() []BranchInfo {
	gb.stateMu.RLock()
	defer gb.stateMu.RUnlock()
	copied := make([]BranchInfo, len(gb.allBranches))
	copy(copied, gb.allBranches)
	return copied
}

// ------------------------------------
//
//	Return a copy of all remote branches
//
// ------------------------------------
func (gb *GitBranch) RemoteBranches() []BranchInfo {
	gb.stateMu.RLock()
	defer gb.stateMu.RUnlock()
	copied := make([]BranchInfo, len(gb.remoteBranches))
	copy(copied, gb.remoteBranches)
	return copied
}

// ------------------------------------
//
//	Return true if the repo has no commits yet (newly initialised, unborn branch)
//
// ------------------------------------
func (gb *GitBranch) IsRepoUnborn() bool {
	gb.stateMu.RLock()
	defer gb.stateMu.RUnlock()
	return gb.isRepoUnborn
}

// ------------------------------------
//
//		Retrieve Branches Info
//	 * Passive, this should only be trigger by system
//
// ------------------------------------
func (gb *GitBranch) GetLatestBranchesInfo() {
	gitArgs := []string{"branch", "--format=%(HEAD)%(refname)"}
	allBranches := []BranchInfo{}
	var currentCheckOut BranchInfo
	isRepoUnborn := false

	branchCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	gitOutput, err := branchCmdExecutor.Output()
	if err != nil {
		gb.logging.RegisterNewLog(logging.GET_LATEST_BRANCH_INFO_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.GET_LATEST_BRANCH_INFO_OPS, err.Error()), true)
		return
	}

	gitBranches := processGeneralGitOpsOutputIntoStringArray(gitOutput)

	hasCurrent := false
	for _, line := range gitBranches {
		isCurrent := strings.HasPrefix(line, "*")
		ref := strings.TrimSpace(strings.TrimPrefix(line, "*"))
		// a branch is always refs/heads/<name>; any other ref is a detached HEAD, e.g. "(HEAD detached at v1.0.0)"
		branchName, isBranch := strings.CutPrefix(ref, "refs/heads/")

		if isCurrent {
			hasCurrent = true
			currentCheckOut = BranchInfo{
				BranchName:   branchName,
				IsCheckedOut: true,
				IsDetached:   !isBranch,
			}
		} else {
			allBranches = append(allBranches, BranchInfo{
				BranchName:   branchName,
				IsCheckedOut: false,
			})
		}
	}

	// no branch is marked as current: HEAD points at a branch without any commit yet,
	// either a newly init repo or an orphan branch (git checkout --orphan)
	if !hasCurrent {
		gitArgs := []string{"symbolic-ref", "--short", "HEAD"}
		branchCmdExecutor = executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
		gitOutput, err := branchCmdExecutor.Output()
		if err != nil {
			gb.logging.RegisterNewLog(logging.GET_LATEST_BRANCH_INFO_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.GET_LATEST_BRANCH_INFO_OPS, err.Error()), true)
			return
		}
		unbornBranch := processGeneralGitOpsOutputIntoStringArray(gitOutput)
		if len(unbornBranch) < 1 {
			return
		}
		currentCheckOut = BranchInfo{
			BranchName:   unbornBranch[0],
			IsCheckedOut: true,
		}
		isRepoUnborn = true
	}

	gb.stateMu.Lock()
	gb.currentCheckOut = currentCheckOut
	gb.isRepoUnborn = isRepoUnborn
	gb.allBranches = allBranches
	gb.stateMu.Unlock()
}

// ------------------------------------
//
//	Set The Global Default Branch Name when git init
//
// ------------------------------------
func SetGitInitDefaultBranch(branchName string, cwd string) {
	gitArgs := []string{"config", "--global", "init.defaultBranch", branchName}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	_ = cmdExecutor.Run()
}

// ------------------------------------
//
//	Related to Create New Branch ( only create, remain at current branch )
//
// ------------------------------------
func (gb *GitBranch) GitCreateNewBranch(branchName string) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	gitArgs := []string{"branch", branchName}

	// an unborn branch has no commit to branch from, so it is renamed instead; -m (not -M)
	// so an existing branch with that name is never taken over by the unborn HEAD
	if gb.IsRepoUnborn() {
		gitArgs = []string{"branch", "-m", branchName}
	}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	err := cmdExecutor.Run()
	gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CREATE_NEW_BRANCH_OPS, err.Error()), true)
		return
	}
}

// ------------------------------------
//
//	Related to Create New Branch and Move All Changes to new Branch ( create, then switch to new branch )
//
// ------------------------------------
func (gb *GitBranch) GitCreateNewBranchAndSwitch(branchName string) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	createAndSwitchBranchGitArgs := []string{"checkout", "-b", branchName}
	createAndSwitchBranchCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(createAndSwitchBranchGitArgs, false)
	createAndSwitchBranchErr := createAndSwitchBranchCmdExecutor.Run()
	gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_AND_SWITCH_OPS, strings.Join(createAndSwitchBranchGitArgs, " "), logging.INFO, "", true)
	if createAndSwitchBranchErr != nil {
		gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_AND_SWITCH_OPS, strings.Join(createAndSwitchBranchGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CREATE_NEW_BRANCH_AND_SWITCH_OPS, createAndSwitchBranchErr.Error()), true)
		return
	}
}

// ------------------------------------
//
//	Related to Create New Branch based on a remote branch
//
// ------------------------------------
func (gb *GitBranch) GitCreateNewBranchBasedOnRemote(remoteName string, branchName string) ([]string, bool) {
	success := false
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return []string{gb.gitProcessLock.OtherProcessRunningWarning()}, success
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	gitFetch(gb.logging, false)

	remoteBranchName := fmt.Sprintf("%s/%s", remoteName, branchName)

	createBranchBasedOnRemoteGitArgs := []string{"branch", branchName, remoteBranchName}
	createBranchBasedOnRemoteCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(createBranchBasedOnRemoteGitArgs, false)
	gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_BASED_ON_REMOTE_BRANCH_OPS, strings.Join(createBranchBasedOnRemoteGitArgs, " "), logging.INFO, "", true)
	createBranchBasedOnRemoteOutput, createBranchBasedOnRemoteErr := createBranchBasedOnRemoteCmdExecutor.CombinedOutput()

	parsedCreateBranchBasedOnRemoteOutput := processGitOpsOutputForDisplay(createBranchBasedOnRemoteOutput)

	if createBranchBasedOnRemoteErr != nil {
		gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_BASED_ON_REMOTE_BRANCH_OPS, strings.Join(createBranchBasedOnRemoteGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CREATE_NEW_BRANCH_BASED_ON_REMOTE_BRANCH_OPS, createBranchBasedOnRemoteErr.Error()), true)
	} else {
		success = true
	}

	return parsedCreateBranchBasedOnRemoteOutput, success
}

// ------------------------------------
//
//	Related to Switch Branch ( Does not bring the changes over )
//
// ------------------------------------
func (gb *GitBranch) GitSwitchBranch(branchName string, detach bool) ([]string, bool) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return []string{gb.gitProcessLock.OtherProcessRunningWarning()}, false
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	var gitOpsOutput []string

	// recorded before stashing, to tell after a failed checkout whether anything needs restoring
	hadChanges := hasStashableChanges()
	stashCountBefore := stashEntryCount()
	headBefore := currentHeadPosition()
	gitArgs := []string{"stash", "push", "-u"}
	stashChangesCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	stashChangesOutput, stashChangesErr := stashChangesCmdExecutor.CombinedOutput()
	gb.logging.RegisterNewLog(logging.STASH_ALL_FILE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	gitOpsOutput = append(gitOpsOutput, processGitOpsOutputForDisplay(stashChangesOutput)...)
	if stashChangesErr != nil {
		gb.logging.RegisterNewLog(logging.STASH_ALL_FILE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.STASH_ALL_FILE_OPS, stashChangesErr.Error()), true)
		return gitOpsOutput, false
	}

	gitArgs = checkoutArgs(branchName, detach)
	switchBranchCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	switchBranchOutput, switchBranchErr := switchBranchCmdExecutor.CombinedOutput()
	gb.logging.RegisterNewLog(logging.SWITCH_BRANCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	gitOpsOutput = append(gitOpsOutput, processGitOpsOutputForDisplay(switchBranchOutput)...)
	if switchBranchErr != nil {
		gb.logging.RegisterNewLog(logging.SWITCH_BRANCH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.SWITCH_BRANCH_OPS, switchBranchErr.Error()), true)
		// checkout can fail after it already switched (e.g. a post-checkout hook exiting non-zero);
		// then the stash is kept, as the user chose to switch without their changes
		if hadChanges && currentHeadPosition() == headBefore {
			gitOpsOutput = append(gitOpsOutput, gb.restoreSwitchStash(stashCountBefore)...)
		}
		return gitOpsOutput, false
	}
	return gitOpsOutput, true
}

// ------------------------------------
//
//	Bring back the changes stashed for a branch switch that did not happen.
//	`stash push` of work identical to the newest entry (same content, parents and second)
//	adds no entry, so the entry is only dropped when the switch really added one.
//
// ------------------------------------
func (gb *GitBranch) restoreSwitchStash(stashCountBefore int) []string {
	applyGitArgs := []string{"stash", "apply", "--index"}
	applyOutput, applyErr := executor.GittiCmdExecutor.RunGitCmd(applyGitArgs, false).CombinedOutput()
	gb.logging.RegisterNewLog(logging.STASH_APPLY, strings.Join(applyGitArgs, " "), logging.INFO, "", true)
	restoreOutput := processGitOpsOutputForDisplay(applyOutput)
	if applyErr != nil {
		gb.logging.RegisterNewLog(logging.STASH_APPLY, strings.Join(applyGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.STASH_APPLY, applyErr.Error()), true)
		return restoreOutput
	}
	if stashEntryCount() > stashCountBefore {
		dropGitArgs := []string{"stash", "drop", "-q"}
		if dropOutput, dropErr := executor.GittiCmdExecutor.RunGitCmd(dropGitArgs, false).CombinedOutput(); dropErr != nil {
			gb.logging.RegisterNewLog(logging.STASH_DROP, strings.Join(dropGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s %s", logging.STASH_DROP, dropErr.Error(), strings.TrimSpace(string(dropOutput))), true)
		}
	}
	return restoreOutput
}

// ------------------------------------
//
//	Report whether `git stash push -u` has anything to save (tracked or untracked, not ignored)
//
// ------------------------------------
func hasStashableChanges() bool {
	output, err := executor.GittiCmdExecutor.RunGitCmd([]string{"status", "--porcelain", "-z", "--untracked-files=all"}, false).Output()
	return err == nil && len(output) > 0
}

// ------------------------------------
//
//	Count the stash entries
//
// ------------------------------------
func stashEntryCount() int {
	output, err := executor.GittiCmdExecutor.RunGitCmd([]string{"stash", "list", "--format=%gd"}, false).Output()
	if err != nil {
		return 0
	}
	return len(processGeneralGitOpsOutputIntoStringArray(output))
}

// ------------------------------------
//
//	Describe where HEAD is (branch ref, or "HEAD" when detached, plus the commit) to detect a move
//
// ------------------------------------
func currentHeadPosition() string {
	output, _ := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "--symbolic-full-name", "HEAD", "HEAD"}, false).Output()
	return strings.TrimSpace(string(output))
}

// ------------------------------------
//
//	Build the git checkout args for a switch. When detach is true, name is a bare tag
//	name, so it always gets the "refs/tags/" prefix (a tag can itself be named "refs/tags/x")
//
// ------------------------------------
func checkoutArgs(name string, detach bool) []string {
	if detach {
		return []string{"checkout", "--detach", "refs/tags/" + name}
	}
	return []string{"checkout", name}
}

// ------------------------------------
//
//		Related to Create New Branch based on commit hash ( only create, remain at current branch )
//	 * used to create branch based on commit hash on reflog
//
// ------------------------------------
func (gb *GitBranch) GitCreateNewBranchBasedOnCommitHash(branchName string, commitHash string) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	gitArgs := []string{"branch", branchName, commitHash}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	err := cmdExecutor.Run()
	gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_BASED_ON_COMMIT_HASH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_BASED_ON_COMMIT_HASH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CREATE_NEW_BRANCH_BASED_ON_COMMIT_HASH_OPS, err.Error()), true)
		return
	}
}

// ------------------------------------
//
//	Related to Switch Branch with the changes ( bring the changes over )
//
// ------------------------------------
func (gb *GitBranch) GitSwitchBranchWithChanges(branchName string, detach bool) ([]string, bool) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return []string{gb.gitProcessLock.OtherProcessRunningWarning()}, false
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()
	var gitOpsOutput []string

	switchBranchGitArgs := checkoutArgs(branchName, detach)
	switchBranchCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(switchBranchGitArgs, false)
	switchBranchOutput, switchBranchErr := switchBranchCmdExecutor.CombinedOutput()
	gb.logging.RegisterNewLog(logging.SWITCH_BRANCH_OPS, strings.Join(switchBranchGitArgs, " "), logging.INFO, "", true)

	gitOpsOutput = append(gitOpsOutput, processGitOpsOutputForDisplay(switchBranchOutput)...)

	if switchBranchErr != nil {
		gb.logging.RegisterNewLog(logging.SWITCH_BRANCH_OPS, strings.Join(switchBranchGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.SWITCH_BRANCH_OPS, switchBranchErr.Error()), true)
		return gitOpsOutput, false
	}
	return gitOpsOutput, true
}

// ------------------------------------
//
//	Related to delete branch in local
//
// ------------------------------------
func (gb *GitBranch) DeleteLocalBranch(branchName string) ([]string, bool) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return []string{gb.gitProcessLock.OtherProcessRunningWarning()}, false
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()
	gitArgs := []string{"branch", "-D", branchName}
	branchDeleteExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	branchDeleteOutput, branchDeleteErr := branchDeleteExecutor.CombinedOutput()
	gb.logging.RegisterNewLog(logging.DELETE_LOCAL_BRANCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	gitOpsOutput := processGitOpsOutputForDisplay(branchDeleteOutput)

	if branchDeleteErr != nil {
		gb.logging.RegisterNewLog(logging.DELETE_LOCAL_BRANCH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.DELETE_LOCAL_BRANCH_OPS, branchDeleteErr.Error()), true)
		return gitOpsOutput, false
	}
	return gitOpsOutput, true
}

// ------------------------------------
//
//	Related to rename local branch. Return true when the branch refs show the rename (old
//	name gone, new name present), whatever git's exit code: some failures, such as "Branch is
//	renamed, but update of config-file failed", still rename the branch.
//
// ------------------------------------
func (gb *GitBranch) GitRenameBranch(oldBranchName string, newBranchName string) bool {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return false
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	// -m (not -M) so git refuses when a branch named newBranchName already exists
	gitArgs := []string{"branch", "-m", oldBranchName, newBranchName}
	renameOutput, renameErr := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false).CombinedOutput()
	gb.logging.RegisterNewLog(logging.RENAME_LOCAL_BRANCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if renameErr != nil {
		gb.logging.RegisterNewLog(logging.RENAME_LOCAL_BRANCH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.RENAME_LOCAL_BRANCH_OPS, strings.TrimSpace(string(renameOutput))), true)
	} else {
		// the rename is local only, so tell the user the branch still tracks the old remote branch
		// (an INFO log shows only its command text, so the note goes there)
		upstreamGitArgs := []string{"rev-parse", "--abbrev-ref", newBranchName + "@{u}"}
		upstreamOutput, upstreamErr := executor.GittiCmdExecutor.RunGitCmd(upstreamGitArgs, false).Output()
		if upstreamErr == nil {
			gb.logging.RegisterNewLog(logging.RENAME_LOCAL_BRANCH_OPS, fmt.Sprintf("upstream still %s", strings.TrimSpace(string(upstreamOutput))), logging.INFO, "", false)
		}
	}

	oldBranchRef := "refs/heads/" + oldBranchName
	newBranchRef := "refs/heads/" + newBranchName
	refGitArgs := []string{"for-each-ref", "--format=%(refname)", oldBranchRef, newBranchRef}
	refOutput, refErr := executor.GittiCmdExecutor.RunGitCmd(refGitArgs, false).Output()
	if refErr != nil {
		gb.logging.RegisterNewLog(logging.RENAME_LOCAL_BRANCH_OPS, strings.Join(refGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.RENAME_LOCAL_BRANCH_OPS, refErr.Error()), true)
		return false
	}
	// for-each-ref also lists refs below a pattern (refs/heads/a/b for refs/heads/a), so compare whole names
	existingBranchRefs := strings.Split(strings.TrimSpace(string(refOutput)), "\n")
	if slices.Contains(existingBranchRefs, oldBranchRef) {
		return false
	}
	if slices.Contains(existingBranchRefs, newBranchRef) {
		return true
	}
	// an unborn branch has no ref until its first commit; it was renamed if HEAD now points at the new name
	headOutput, headErr := executor.GittiCmdExecutor.RunGitCmd([]string{"symbolic-ref", "-q", "HEAD"}, false).Output()
	return renameErr == nil && headErr == nil && strings.TrimSpace(string(headOutput)) == newBranchRef
}

// ------------------------------------
//
//		Related to get remote branch
//	 * this run passively and will not be triggered by user manually, this will be trigger after passive and manual git fetch
//
// ------------------------------------
func (gb *GitBranch) GetLatestRemoteBranchesInfo() {
	// lstrip=2 gives "<remote>/<branch>"; symref is set only for "<remote>/HEAD" style aliases
	gitArgs := []string{"for-each-ref", "--format=%(refname:lstrip=2)%00%(symref)", "refs/remotes"}
	remoteBranchExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	remoteBranchOutput, remoteBranchErr := remoteBranchExecutor.CombinedOutput()

	parsedRemoteBranchOutput := processGeneralGitOpsOutputIntoStringArray(remoteBranchOutput)

	var remoteBranches []BranchInfo
	if remoteBranchErr != nil {
		gb.logging.RegisterNewLog(logging.RETRIEVE_LATEST_REMOTE_BRANCH_INFO, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.RETRIEVE_LATEST_REMOTE_BRANCH_INFO, remoteBranchErr.Error()), true)
		return
	}

	for _, parsedRemote := range parsedRemoteBranchOutput {
		remoteBranchName, symRef, _ := strings.Cut(parsedRemote, "\x00")
		if symRef != "" || remoteBranchName == "" {
			continue
		}
		remoteBranch := BranchInfo{
			BranchName:   remoteBranchName,
			IsCheckedOut: false,
		}

		remoteBranches = append(remoteBranches, remoteBranch)
	}

	gb.stateMu.Lock()
	gb.remoteBranches = remoteBranches
	gb.stateMu.Unlock()
}

// ------------------------------------
//
//	Merge the given branches into the current branch; respects the FfMerge flag to choose fast-forward or no-ff strategy
//
// ------------------------------------
func (gb *GitBranch) GitMerge(ctx context.Context, branchesName []string) ([]string, bool) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return []string{gb.gitProcessLock.OtherProcessRunningWarning()}, false
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()
	var gitArgs []string
	if gb.FfMerge {
		gitArgs = []string{"merge", "--ff"}
	} else {
		gitArgs = []string{"merge", "--no-ff"}
	}
	gitArgs = append(gitArgs, branchesName...)

	mergeExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)
	gb.logging.RegisterNewLog(logging.MERGE_BRANCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	mergeOutput, mergeErr := mergeExecutor.CombinedOutput()

	gitMergeOpsOutput := processGitOpsOutputForDisplay(mergeOutput)

	if mergeErr != nil {
		gb.logging.RegisterNewLog(logging.MERGE_BRANCH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.MERGE_BRANCH_OPS, mergeErr.Error()), true)
		return gitMergeOpsOutput, false
	}
	return gitMergeOpsOutput, true
}

// ------------------------------------
//
//	GitMergeWithSigning constructs a git merge command for terminal execution when signing is required.
//	When commit signing is enabled, gitti UI is suspended and the commit is executed directly in the terminal,
//	allowing the user to interact with the signing prompt (e.g., GPG passphrase).
//
// ------------------------------------
func (gb *GitBranch) GitMergeWithSigning(branchesName []string) []string {
	var gitArgs []string
	if gb.FfMerge {
		gitArgs = []string{"merge", "--ff"}
	} else {
		gitArgs = []string{"merge", "--no-ff"}
	}
	gitArgs = append(gitArgs, branchesName...)

	return gitArgs
}

// ------------------------------------
//
//	Create a new branch based on a tag and switch to it
//
// ------------------------------------
func (gb *GitBranch) GitCreateNewBranchBasedOnTagAndSwitch(branchName string, tagName string) {
	if !gb.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer gb.gitProcessLock.ReleaseGitOpsLock()

	gitArgs := []string{"checkout", "-b", branchName, "refs/tags/" + tagName}
	cmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	output, err := cmdExecutor.CombinedOutput()
	gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_AND_SWITCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	if err != nil {
		gb.logging.RegisterNewLog(logging.CREATE_NEW_BRANCH_AND_SWITCH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s (%s)", logging.CREATE_NEW_BRANCH_AND_SWITCH_OPS, err.Error(), strings.TrimSpace(string(output))), true)
		return
	}
}
