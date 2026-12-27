package git

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

// MAX_LISTED_UNSEEN_COMMITS limits how many commits are named when a safe force push is stopped.
const MAX_LISTED_UNSEEN_COMMITS = 10

// PushTarget is the branch on a remote that a push updates.
type PushTarget struct {
	Remote      string
	Branch      string
	TrackingRef string // the local copy of the remote branch, e.g. "refs/remotes/origin/main"
	SetUpstream bool   // track the remote branch from now on
}

// branchUpstream is the configured upstream of a local branch.
type branchUpstream struct {
	remote      string
	branch      string
	trackingRef string
}

// ------------------------------------
//
//	Return the upstream of a local branch, and false if it has none or if its remote branch was
//	never fetched or is gone
//
// ------------------------------------
func upstreamOfBranch(branchName string) (branchUpstream, bool) {
	gitArgs := []string{"for-each-ref", "--format=%(upstream:remotename)%00%(upstream:remoteref)%00%(upstream)", "refs/heads/" + branchName}
	output, err := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false).Output()
	if err != nil {
		return branchUpstream{}, false
	}
	// the pattern also matches the branches of a folder named like this one, but git allows no
	// such folder next to the branch, so there is at most one line
	parts := strings.Split(strings.TrimRight(string(output), "\n"), "\x00")
	if len(parts) != 3 || parts[2] == "" {
		return branchUpstream{}, false
	}
	if executor.GittiCmdExecutor.RunGitCmd([]string{"show-ref", "--verify", "--quiet", parts[2]}, false).Run() != nil {
		return branchUpstream{}, false
	}
	return branchUpstream{
		remote:      parts[0],
		branch:      strings.TrimPrefix(parts[1], "refs/heads/"),
		trackingRef: parts[2],
	}, true
}

// ------------------------------------
//
//	Return where a push of branchName to remoteName can go, the recommended target first.
//
//	There is one target, except when the upstream is a branch of another name on this remote,
//	e.g. "feature" that was created from and tracks "origin/main". Git refuses to guess then, and
//	so does gitti: the targets are the branch of the same name and the upstream. With
//	push.default=upstream the user has already chosen the upstream.
//
// ------------------------------------
func (gc *GitCommit) PushTargets(remoteName string, branchName string) []PushTarget {
	sameName := PushTarget{
		Remote:      remoteName,
		Branch:      branchName,
		TrackingRef: "refs/remotes/" + remoteName + "/" + branchName,
	}
	upstream, hasUpstream := upstreamOfBranch(branchName)
	if !hasUpstream {
		sameName.SetUpstream = true
		return []PushTarget{sameName}
	}
	if upstream.remote != remoteName {
		return []PushTarget{sameName}
	}

	upstreamTarget := PushTarget{Remote: remoteName, Branch: upstream.branch, TrackingRef: upstream.trackingRef}
	if upstream.branch == branchName {
		return []PushTarget{upstreamTarget}
	}
	pushDefault, _ := executor.GittiCmdExecutor.RunGitCmd([]string{"config", "--get", "push.default"}, false).Output()
	switch strings.TrimSpace(string(pushDefault)) {
	case "upstream", "tracking":
		return []PushTarget{upstreamTarget}
	}
	sameName.SetUpstream = true
	return []PushTarget{sameName, upstreamTarget}
}

// ------------------------------------
//
//	Build the git push arguments. When the push must not run, the reason is returned instead, as
//	lines for the user.
//
// ------------------------------------
func (gc *GitCommit) preparePush(target PushTarget, pushType string, branchName string) (gitArgs []string, problem []string) {
	gitArgs = []string{"push"}
	if target.SetUpstream {
		gitArgs = append(gitArgs, "-u")
	}
	gitArgs = append(gitArgs, "--progress")

	switch pushType {
	case FORCEPUSHSAFE:
		remoteTip := ""
		output, err := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "--verify", "--quiet", target.TrackingRef}, false).Output()
		if err == nil {
			remoteTip = strings.TrimSpace(string(output))
			if problem := gc.unseenRemoteCommits(target, remoteTip, branchName); len(problem) > 0 {
				return nil, problem
			}
		}
		// git refuses the push if the remote branch is not at this commit any more; without a
		// commit, if the remote branch exists at all
		gitArgs = append(gitArgs, "--force-with-lease=refs/heads/"+target.Branch+":"+remoteTip)
	case FORCEPUSHDANGEROUS:
		gitArgs = append(gitArgs, "--force")
	}

	// full ref names: a tag could have the same name
	return append(gitArgs, target.Remote, "refs/heads/"+branchName+":refs/heads/"+target.Branch), nil
}

// ------------------------------------
//
//	Return an explanation when remoteTip holds commits that branchName never contained, neither
//	now nor in its reflog; nothing otherwise.
//
//	The lease of git alone does not protect them: gitti fetches in the background, which makes a
//	new commit of someone else the expected state of the remote branch.
//
// ------------------------------------
func (gc *GitCommit) unseenRemoteCommits(target PushTarget, remoteTip string, branchName string) []string {
	// a branch without reflog fails here and counts as one that contained only its own commits
	reflog, _ := executor.GittiCmdExecutor.RunGitCmd([]string{"reflog", "show", "--no-show-signature", "--format=%H", "refs/heads/" + branchName, "--"}, false).Output()

	var revisions strings.Builder
	fmt.Fprintf(&revisions, "%s\n^refs/heads/%s\n", remoteTip, branchName)
	for hash := range strings.FieldsSeq(string(reflog)) {
		fmt.Fprintf(&revisions, "^%s\n", hash)
	}
	unseenCmd := executor.GittiCmdExecutor.RunGitCmd([]string{"log", "--no-show-signature", "--no-color", "--format=%h %an: %s", "--ignore-missing", "--stdin"}, false)
	unseenCmd.Stdin = strings.NewReader(revisions.String())
	output, err := unseenCmd.Output()
	if err != nil {
		return []string{fmt.Sprintf(i18n.LANGUAGEMAPPING.PushSafetyCheckFailed, err.Error())}
	}
	commits := processGeneralGitOpsOutputIntoStringArray(output)
	if len(commits) == 0 {
		return nil
	}

	remoteBranch := target.Remote + "/" + target.Branch
	problem := []string{fmt.Sprintf(i18n.LANGUAGEMAPPING.PushStoppedUnseenCommits, remoteBranch, len(commits)), ""}
	for _, commit := range commits[:min(len(commits), MAX_LISTED_UNSEEN_COMMITS)] {
		problem = append(problem, "  "+commit)
	}
	if len(commits) > MAX_LISTED_UNSEEN_COMMITS {
		problem = append(problem, "  ...")
	}
	return append(problem, "", fmt.Sprintf(i18n.LANGUAGEMAPPING.PushStoppedUnseenCommitsAdvice, i18n.LANGUAGEMAPPING.ForcePushDangerous))
}

// ------------------------------------
//
//	Push currentCheckOutBranch to target. Returns the exit status of git (0 on success), -1 when
//	it could not run or was cancelled, and 1 when the push was stopped before git ran; the reason
//	is in GitRemotePushOutput.
//
// ------------------------------------
func (gc *GitCommit) GitPush(ctx context.Context, target PushTarget, pushType string, currentCheckOutBranch string) int {
	if !gc.gitProcessLock.CanProceedWithGitOps() {
		return -1
	}
	defer func() {
		gc.gitProcessLock.ReleaseGitOpsLock()
	}()

	gc.ClearGitRemotePushOutput()

	gitArgs, problem := gc.preparePush(target, pushType, currentCheckOutBranch)
	if len(problem) > 0 {
		gc.SetGitRemotePushOutput(problem)
		gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, "", logging.WARN, problem[0], true)
		gc.updateChannel <- GIT_REMOTE_PUSH_OUTPUT_UPDATE
		return 1
	}

	cmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)

	// Combine stderr into stdout
	stdout, err := streamedCmdPipe(cmd)
	if err != nil {
		gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[PIPE ERROR]: %s", err.Error()), false)
		return -1
	}

	// Start the process
	if err := cmd.Start(); err != nil {
		stdout.Close()
		gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[START ERROR]: %s", err.Error()), false)
		return -1
	} else {
		gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	}

	// Stream combined output
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 2*MAX_STREAMED_LINE_LENGTH)
		scanner.Split(limitTokenLength(splitOnCarriageReturnOrNewline, MAX_STREAMED_LINE_LENGTH))
		cursorIndex := 0
		lastSent := time.Time{}
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return // Stop immediately on cancel
			default:
				gc.gitRemotePushOutputMu.Lock()
				updatedCursorIndex, updatedGitRemotePushOutput := handleProgressOutputStream(cursorIndex, scanner, gc.gitRemotePushOutput)
				gc.gitRemotePushOutput = updatedGitRemotePushOutput
				cursorIndex = updatedCursorIndex
				gc.gitRemotePushOutputMu.Unlock()
				if time.Since(lastSent) >= STREAMUPDATETHROTTLEMS*time.Millisecond {
					select {
					case gc.updateChannel <- GIT_REMOTE_PUSH_OUTPUT_UPDATE:
						lastSent = time.Now()
					default:
					}
				}
			}
		}
		// keep reading if the scanner stopped early (e.g. a read error) so git never blocks
		io.Copy(io.Discard, stdout)
		// trigger an update once it ends
		gc.updateChannel <- GIT_REMOTE_PUSH_OUTPUT_UPDATE
	}()

	waitErr := waitForStreamedCmd(ctx, cmd, &wg, stdout)

	if ctx.Err() != nil {
		gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, strings.Join(gitArgs, " "), logging.WARN, fmt.Sprintf("[%s CANCELLED]", logging.GIT_PUSH_OPS), true)
		return -1
	}

	if waitErr != nil {
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			status := exitErr.ExitCode()
			gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.GIT_PUSH_OPS, exitErr.Error()), true)
			return status
		}
		gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[UNEXPECTED ERROR]: %s", waitErr.Error()), false)
		return -1
	}

	return 0
}

// ------------------------------------
//
//	GitPushWithSigning constructs a git push command for terminal execution when signing is required.
//	When push signing is enabled, gitti UI is suspended and the push is executed directly in the terminal,
//	allowing the user to interact with the signing prompt (e.g., GPG passphrase).
//	When the push must not run it returns false, and the reason is in GitRemotePushOutput.
//
// ------------------------------------
func (gc *GitCommit) GitPushWithSigning(target PushTarget, pushType string, currentCheckOutBranch string) ([]string, bool) {
	gitArgs, problem := gc.preparePush(target, pushType, currentCheckOutBranch)
	gc.SetGitRemotePushOutput(problem)
	return gitArgs, len(problem) == 0
}

// ------------------------------------
//
//	Replace the output of the last push with lines
//
// ------------------------------------
func (gc *GitCommit) SetGitRemotePushOutput(lines []string) {
	gc.gitRemotePushOutputMu.Lock()
	defer gc.gitRemotePushOutputMu.Unlock()
	gc.gitRemotePushOutput = lines
}
