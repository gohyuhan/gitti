package git

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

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
	// --no-column: column.ui or column.branch could put several branches on one line
	gitArgs := []string{"branch", "--no-column", "--format=%(HEAD)%(refname)"}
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

	// a unique message marks the stash made for this switch: after a failed checkout only that
	// entry is restored, never an older unrelated one (stash push can succeed without saving
	// anything, e.g. when only a submodule has untracked files), and it never hashes like an older one
	switchStashMessage := fmt.Sprintf("WIP before switching to %s (%s)", branchName, time.Now().Format("2006-01-02 15:04:05.000"))
	headBefore := currentHeadPosition()
	headTarget := switchTargetHeadPosition(branchName, detach)
	gitArgs := []string{"stash", "push", "-u", "-m", switchStashMessage}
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
		// HEAD already at the target (e.g. between two tags on one commit, where git records
		// nothing) also counts as switched: the checkout's effect is complete whatever the error
		if currentHeadPosition() == headBefore && headBefore != headTarget && strings.HasSuffix(newestStashMessage(), ": "+switchStashMessage) {
			gitOpsOutput = append(gitOpsOutput, gb.restoreSwitchStash()...)
		}
		return gitOpsOutput, false
	}
	return gitOpsOutput, true
}

// ------------------------------------
//
//	Bring back the changes stashed for a branch switch that did not happen.
//	The caller checked that stash@{0} is the entry this switch created.
//
// ------------------------------------
func (gb *GitBranch) restoreSwitchStash() []string {
	popGitArgs := []string{"stash", "pop", "--index", "stash@{0}"}
	popOutput, popErr := executor.GittiCmdExecutor.RunGitCmd(popGitArgs, false).CombinedOutput()
	gb.logging.RegisterNewLog(logging.STASH_POP, strings.Join(popGitArgs, " "), logging.INFO, "", true)
	if popErr != nil {
		gb.logging.RegisterNewLog(logging.STASH_POP, strings.Join(popGitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.STASH_POP, popErr.Error()), true)
	}
	return processGitOpsOutputForDisplay(popOutput)
}

// ------------------------------------
//
//	Return the reflog subject of the newest stash entry ("On <branch>: <message>"), or ""
//
// ------------------------------------
func newestStashMessage() string {
	output, err := executor.GittiCmdExecutor.RunGitCmd([]string{"log", "-g", "-1", "--no-show-signature", "--format=%gs", "refs/stash", "--"}, false).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// ------------------------------------
//
//	Describe where HEAD will be after switching to name, in the same form as currentHeadPosition
//	("" when the target cannot be resolved)
//
// ------------------------------------
func switchTargetHeadPosition(name string, detach bool) string {
	ref, revision := "refs/heads/"+name, "refs/heads/"+name
	if detach {
		ref, revision = "HEAD", "refs/tags/"+name+"^{commit}"
	}
	output, err := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "-q", "--verify", revision}, false).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output)) + "\n" + ref
}

// ------------------------------------
//
//	Describe where HEAD is (the commit, then its branch ref or "HEAD" when detached) to detect a move
//
// ------------------------------------
func currentHeadPosition() string {
	// the commit first: --symbolic-full-name applies to every argument after it
	output, _ := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "HEAD", "--symbolic-full-name", "HEAD"}, false).Output()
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
	gitArgs := gb.mergeArgs(branchesName)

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
	return gb.mergeArgs(branchesName)
}

// ------------------------------------
//
//	Build the git merge arguments for the given branches
//
// ------------------------------------
func (gb *GitBranch) mergeArgs(branchesName []string) []string {
	gitArgs := []string{"merge", "--no-ff"}
	if gb.FfMerge {
		gitArgs = []string{"merge", "--ff"}
	}

	branches := make([]string, 0, len(branchesName))
	isAnyAmbiguous := false
	for _, branchName := range branchesName {
		branch := branchRevision(branchName)
		isAnyAmbiguous = isAnyAmbiguous || branch != branchName
		branches = append(branches, branch)
	}
	if isAnyAmbiguous {
		// git would write the full ref name into the merge message
		if message := mergeMessage(branches, branchesName); message != "" {
			gitArgs = append(gitArgs, "-m", message)
		}
	}
	return append(gitArgs, branches...)
}

// ------------------------------------
//
//	Return the message git writes for a merge of branches, with the names of branchesName;
//	empty when git cannot tell
//
// ------------------------------------
func mergeMessage(branches []string, branchesName []string) string {
	var mergeHeads strings.Builder
	for index, branch := range branches {
		hash, err := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "--verify", "--quiet", branch + "^{commit}"}, false).Output()
		if err != nil {
			return ""
		}
		// the format of .git/FETCH_HEAD, which git fmt-merge-msg reads
		kind := "branch"
		if strings.HasPrefix(branch, "refs/remotes/") {
			kind = "remote-tracking branch"
		}
		fmt.Fprintf(&mergeHeads, "%s\t\t%s '%s' of .\n", strings.TrimSpace(string(hash)), kind, branchesName[index])
	}
	messageCmd := executor.GittiCmdExecutor.RunGitCmd([]string{"fmt-merge-msg"}, false)
	messageCmd.Stdin = strings.NewReader(mergeHeads.String())
	message, err := messageCmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(message))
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
