package git

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

// MAX_LISTED_UNSEEN_COMMITS limits how many commits are named when a safe force push is stopped.
const MAX_LISTED_UNSEEN_COMMITS = 10

// PushTarget is the ref on a remote that a push updates.
type PushTarget struct {
	Remote       string
	Ref          string   // e.g. "refs/heads/main", or a name as the settings have it, see possibleRefs; "" for a mirror
	TrackingRef  string   // the local copy of a remote branch, e.g. "refs/remotes/origin/main", or ""
	SetUpstream  bool     // track the remote branch from now on
	IsConfigured bool     // named by the setting remote.<name>.push
	IsMirror     bool     // the remote gets a copy of every ref of the repository
	Exclusions   []string // the refs that remote.<name>.push excludes from every push, e.g. "^refs/heads/main"
}

// ------------------------------------
//
//	Return how git names the target: "origin/main", "origin refs/for/main" for a ref that is no
//	branch, "origin heads/main" when only the remote knows the branch, and the name of the remote
//	for a mirror
//
// ------------------------------------
func (target PushTarget) Name() string {
	if target.IsMirror {
		return target.Remote
	}
	refs := possibleRefs(target.Ref)
	if branch, isBranch := strings.CutPrefix(refs[0], branchRefPrefix); isBranch && len(refs) == 1 {
		return target.Remote + "/" + branch
	}
	return target.Remote + " " + target.Ref
}

// ------------------------------------
//
//	Return the target as a push command names it: without "refs/heads/", unless the short name can
//	mean another ref. "refs/heads/heads/main" stays, because "heads/main" can be the branch "main".
//
// ------------------------------------
func (target PushTarget) Destination() string {
	shortName := strings.TrimPrefix(target.Ref, branchRefPrefix)
	if slices.Equal(possibleRefs(shortName), []string{target.Ref}) {
		return shortName
	}
	return target.Ref
}

const branchRefPrefix = "refs/heads/"

// ------------------------------------
//
//	Return the refs that a name in the settings can mean on a remote, without tags. "heads/main" is
//	the branch "main" or a branch called "heads/main". Git decides with the refs that the remote
//	has, so a push passes the name on unchanged.
//
// ------------------------------------
func possibleRefs(name string) []string {
	switch {
	case strings.HasPrefix(name, "refs/"):
		return []string{name}
	case strings.HasPrefix(name, "heads/"):
		return []string{"refs/" + name, branchRefPrefix + name}
	default:
		return []string{branchRefPrefix + name}
	}
}

// branchUpstream is the configured upstream of a local branch.
type branchUpstream struct {
	remote      string
	ref         string // as the settings have it, see possibleRefs
	trackingRef string
}

// ------------------------------------
//
//	Return the upstream of a local branch, and false if it has none or if its remote branch was
//	never fetched or is gone
//
// ------------------------------------
func upstreamOfBranch(branchName string) (branchUpstream, bool) {
	gitArgs := []string{"for-each-ref", "--format=%(upstream:remotename)%00%(upstream:remoteref)%00%(upstream)", branchRefPrefix + branchName}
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
		ref:         parts[1],
		trackingRef: parts[2],
	}, true
}

// ------------------------------------
//
//	Return where a push of branchName to remoteName can go, the recommended target first.
//
//	There is one target, except when the upstream is, or can be, a branch of another name on this
//	remote, e.g. "feature" that was created from and tracks "origin/main", or an upstream with a
//	short name such as "heads/main", see possibleRefs. Git refuses to guess then, and so does
//	gitti: the targets are the branch of the same name and the upstream. With
//	push.default=upstream the user has already chosen the upstream.
//
//	A destination in the settings of the remote comes before all of this, as it does for git.
//	Every target carries the exclusions of these settings, and preparePush applies them.
//
// ------------------------------------
func (gc *GitCommit) PushTargets(remoteName string, branchName string) []PushTarget {
	if readConfig("--type=bool", "--get", "remote."+remoteName+".mirror") == "true" {
		return []PushTarget{{Remote: remoteName, IsMirror: true}}
	}
	upstream, hasUpstream := upstreamOfBranch(branchName)

	refspecs := strings.Split(readConfig("--get-all", "remote."+remoteName+".push"), "\n")
	var exclusions []string
	for _, refspec := range refspecs {
		if strings.HasPrefix(refspec, "^") {
			exclusions = append(exclusions, refspec)
		}
	}
	if destinations := configuredDestinations(refspecs, exclusions, branchName); len(destinations) > 0 {
		var targets []PushTarget
		for _, destination := range destinations {
			target := PushTarget{Remote: remoteName, Ref: destination, IsConfigured: true, Exclusions: exclusions}
			for _, ref := range possibleRefs(destination) {
				branch, isBranch := strings.CutPrefix(ref, branchRefPrefix)
				if !isBranch {
					continue
				}
				target.SetUpstream = !hasUpstream
				if target.TrackingRef == "" || !revisionExists(target.TrackingRef) {
					target.TrackingRef = trackingRef(remoteName, branch)
				}
			}
			targets = append(targets, target)
		}
		return targets
	}

	sameName := PushTarget{
		Remote:      remoteName,
		Ref:         branchRefPrefix + branchName,
		TrackingRef: trackingRef(remoteName, branchName),
		Exclusions:  exclusions,
	}
	if !hasUpstream {
		sameName.SetUpstream = true
		return []PushTarget{sameName}
	}
	if upstream.remote != remoteName {
		return []PushTarget{sameName}
	}

	upstreamTarget := PushTarget{Remote: remoteName, Ref: upstream.ref, TrackingRef: upstream.trackingRef, Exclusions: exclusions}
	if slices.Equal(possibleRefs(upstream.ref), []string{sameName.Ref}) {
		return []PushTarget{upstreamTarget}
	}
	switch readConfig("--get", "push.default") {
	case "upstream", "tracking":
		return []PushTarget{upstreamTarget}
	}
	sameName.SetUpstream = true
	return []PushTarget{sameName, upstreamTarget}
}

// ------------------------------------
//
//	Return the ref in which a fetch keeps the local copy of a remote branch, usually
//	"refs/remotes/<remote>/<branch>". The setting remote.<name>.fetch decides it; "" when the
//	remote branch has no local copy.
//
//	A setting with the full name of the remote branch comes first, as in git. One with a short
//	name, e.g. "main:refs/remotes/origin/main", can also mean a tag on the remote.
//
// ------------------------------------
func trackingRef(remoteName string, branchName string) string {
	shortNameDestination := ""
	for refspec := range strings.SplitSeq(readConfig("--get-all", "remote."+remoteName+".fetch"), "\n") {
		source, destination, hasDestination := strings.Cut(strings.TrimPrefix(refspec, "+"), ":")
		if wildcard, isMatch := matchRefPattern(source, branchRefPrefix+branchName); isMatch && hasDestination {
			return strings.Replace(destination, "*", wildcard, 1)
		}
		isShortName := source == branchName || source == "heads/"+branchName
		if isShortName && shortNameDestination == "" {
			shortNameDestination = destination
		}
	}
	return shortNameDestination
}

// ------------------------------------
//
//	Report whether a revision, e.g. a ref, exists in the repository
//
// ------------------------------------
func revisionExists(revision string) bool {
	return executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "--verify", "--quiet", revision}, false).Run() == nil
}

// ------------------------------------
//
//	Return the output of git config without the last line break, "" for a setting that is not set
//
// ------------------------------------
func readConfig(arguments ...string) string {
	output, _ := executor.GittiCmdExecutor.RunGitCmd(append([]string{"config"}, arguments...), false).Output()
	return strings.TrimSpace(string(output))
}

// ------------------------------------
//
//	Return the destinations that the refspecs of remote.<name>.push give the checked out branch, by
//	the rules of git and as the settings have them, see possibleRefs. None when they are only about
//	other refs. An excluded destination is left out, unless all of them are excluded.
//
// ------------------------------------
func configuredDestinations(refspecs []string, exclusions []string, branchName string) []string {
	branchRef := branchRefPrefix + branchName
	var destinations []string
	for _, refspec := range refspecs {
		source, destination, hasDestination := strings.Cut(strings.TrimPrefix(refspec, "+"), ":")
		switch source {
		case "HEAD", "@", branchName, "heads/" + branchName:
			source = branchRef
		}
		wildcard, isMatch := matchRefPattern(source, branchRef)
		switch {
		case !isMatch:
			continue
		case !hasDestination:
			destination = branchRef
		default:
			destination = strings.Replace(destination, "*", wildcard, 1)
		}
		if !slices.Contains(destinations, destination) {
			destinations = append(destinations, destination)
		}
	}
	allowed := slices.DeleteFunc(slices.Clone(destinations), func(destination string) bool {
		return isExcluded(destination, exclusions)
	})
	if len(allowed) == 0 {
		return destinations
	}
	return allowed
}

// ------------------------------------
//
//	Report whether the exclusions of remote.<name>.push, e.g. "^refs/heads/main", cover every ref
//	that a name in the settings can mean
//
// ------------------------------------
func isExcluded(name string, exclusions []string) bool {
	return len(allowedRefs(name, exclusions)) == 0
}

// ------------------------------------
//
//	Return the refs that a name in the settings can mean and that the exclusions do not cover
//
// ------------------------------------
func allowedRefs(name string, exclusions []string) []string {
	return slices.DeleteFunc(possibleRefs(name), func(ref string) bool {
		return slices.ContainsFunc(exclusions, func(exclusion string) bool {
			_, isMatch := matchRefPattern(strings.TrimPrefix(exclusion, "^"), ref)
			return isMatch
		})
	})
}

// ------------------------------------
//
//	Report whether a pattern with at most one "*" matches a ref, and return what the "*" stands for
//
// ------------------------------------
func matchRefPattern(pattern string, ref string) (wildcard string, isMatch bool) {
	before, after, hasWildcard := strings.Cut(pattern, "*")
	if !hasWildcard {
		return "", pattern == ref
	}
	rest, hasStart := strings.CutPrefix(ref, before)
	wildcard, hasEnd := strings.CutSuffix(rest, after)
	return wildcard, hasStart && hasEnd
}

// ------------------------------------
//
//	Build the git push arguments. When the push must not run, the reason is returned instead, as
//	lines for the user.
//
// ------------------------------------
func (gc *GitCommit) preparePush(target PushTarget, pushType string, branchName string) (gitArgs []string, problem []string) {
	if target.IsMirror {
		return []string{"push", "--mirror", "--progress", target.Remote}, nil
	}
	if isExcluded(target.Ref, target.Exclusions) {
		return nil, excludedProblem(target)
	}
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
		gitArgs = append(gitArgs, "--force-with-lease="+target.Ref+":"+remoteTip)
	case FORCEPUSHDANGEROUS:
		gitArgs = append(gitArgs, "--force")
	}

	// full ref names: a tag could have the same name
	gitArgs = append(gitArgs, target.Remote, branchRefPrefix+branchName+":"+target.Ref)
	// git ignores remote.<name>.push when a push names its refs, so the exclusions go along: only
	// git knows which ref a short name is on the remote
	return append(gitArgs, target.Exclusions...), nil
}

// ------------------------------------
//
//	Return the explanation for a push to a ref that the settings of the remote exclude
//
// ------------------------------------
func excludedProblem(target PushTarget) []string {
	return []string{fmt.Sprintf(i18n.LANGUAGEMAPPING.PushStoppedExcluded, target.Remote, target.Name())}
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
	reflog, _ := executor.GittiCmdExecutor.RunGitCmd([]string{"reflog", "show", "--no-show-signature", "--format=%H", branchRefPrefix + branchName, "--"}, false).Output()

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

	problem := []string{fmt.Sprintf(i18n.LANGUAGEMAPPING.PushStoppedUnseenCommits, target.Name(), len(commits)), ""}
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
//	it could not run or was cancelled, and 1 when the push was stopped before git ran or when git
//	skipped it because of the settings of the remote; the reason is in GitRemotePushOutput.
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
		return gc.reportStoppedPush(problem)
	}

	// Only some of the refs that the target can mean are excluded, and only the remote knows which
	// one it means. Git reports success also when it skips the push, but with --porcelain it names
	// the ref of every push that it did not skip, even without new commits.
	canBeSkipped := len(allowedRefs(target.Ref, target.Exclusions)) < len(possibleRefs(target.Ref))
	if canBeSkipped {
		gitArgs = slices.Insert(gitArgs, 1, "--porcelain")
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

	if canBeSkipped && !slices.ContainsFunc(gc.GitRemotePushOutput(), func(line string) bool {
		return strings.Contains(line, "\t"+branchRefPrefix+currentCheckOutBranch+":")
	}) {
		return gc.reportStoppedPush(excludedProblem(target))
	}
	return 0
}

// ------------------------------------
//
//	Show why a push did not happen as its output, and return its status
//
// ------------------------------------
func (gc *GitCommit) reportStoppedPush(problem []string) int {
	gc.SetGitRemotePushOutput(problem)
	gc.logging.RegisterNewLog(logging.GIT_PUSH_OPS, "", logging.WARN, problem[0], true)
	gc.updateChannel <- GIT_REMOTE_PUSH_OUTPUT_UPDATE
	return 1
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
