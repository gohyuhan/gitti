package git

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"github.com/gohyuhan/gitti/executor"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
)

type GitRemote struct {
	stateMu                       sync.RWMutex
	updateChannel                 chan string
	gitProcessLock                *GitProcessLock
	remote                        []GitRemoteInfo // all remote info
	fetchRemote                   []GitRemoteInfo // if the url is for fetch
	pushRemote                    []GitRemoteInfo // if the url is for push
	remoteSyncStatus              RemoteSyncStatus
	upStreamRemoteIcon            string
	currentBranchUpStream         string
	currentBranchUpStreamWithIcon string
	logging                       *logging.GittiLogging
}

type GitRemoteInfo struct {
	Name  string
	Url   string
	Fetch bool
	Push  bool
}

type RemoteSyncStatus struct {
	Local  string
	Remote string
}

// ------------------------------------
//
//	Initialize the git remote handler with shared dependencies
//
// ------------------------------------
func InitGitRemote(updateChannel chan string, gitProcessLock *GitProcessLock, logging *logging.GittiLogging) *GitRemote {
	gitRemote := GitRemote{
		updateChannel:                 updateChannel,
		gitProcessLock:                gitProcessLock,
		remote:                        []GitRemoteInfo{},
		remoteSyncStatus:              RemoteSyncStatus{},
		upStreamRemoteIcon:            "",
		currentBranchUpStream:         "",
		currentBranchUpStreamWithIcon: "",
		logging:                       logging,
	}

	return &gitRemote
}

// ------------------------------------
//
//	Return remote
//
// ------------------------------------
func (gr *GitRemote) Remote() []GitRemoteInfo {
	gr.stateMu.RLock()
	defer gr.stateMu.RUnlock()
	return append([]GitRemoteInfo(nil), gr.remote...)
}

// ------------------------------------
//
//	Return fetch related remote only
//
// ------------------------------------
func (gr *GitRemote) FetchRemote() []GitRemoteInfo {
	gr.stateMu.RLock()
	defer gr.stateMu.RUnlock()
	return append([]GitRemoteInfo(nil), gr.fetchRemote...)
}

// ------------------------------------
//
//	Return push related remote only
//
// ------------------------------------
func (gr *GitRemote) PushRemote() []GitRemoteInfo {
	gr.stateMu.RLock()
	defer gr.stateMu.RUnlock()
	return append([]GitRemoteInfo(nil), gr.pushRemote...)
}

// ------------------------------------
//
//	Return remote sync status
//
// ------------------------------------
func (gr *GitRemote) RemoteSyncStatus() RemoteSyncStatus {
	gr.stateMu.RLock()
	defer gr.stateMu.RUnlock()
	return gr.remoteSyncStatus
}

// ------------------------------------
//
//	Return current upstream icon
//
// ------------------------------------
func (gr *GitRemote) UpStreamRemoteIcon() string {
	gr.stateMu.RLock()
	defer gr.stateMu.RUnlock()
	return gr.upStreamRemoteIcon
}

// ------------------------------------
//
//	Return current branch upstream
//
// ------------------------------------
func (gr *GitRemote) CurrentBranchUpStream() string {
	gr.stateMu.RLock()
	defer gr.stateMu.RUnlock()
	return gr.currentBranchUpStream
}

// ------------------------------------
//
//	Related to add Remote
//
// ------------------------------------
func (gr *GitRemote) GitAddRemote(ctx context.Context, originName string, url string) ([]string, int) {
	if !gr.gitProcessLock.CanProceedWithGitOps() {
		return []string{gr.gitProcessLock.OtherProcessRunningWarning()}, -1
	}
	defer func() {
		gr.gitProcessLock.ReleaseGitOpsLock()
	}()

	// the value comes from a text input; validate and store the same trimmed url
	url = strings.TrimSpace(url)
	if !isValidGitRemoteURL(url) {
		errMsg := "Invalid remote URL format"
		if i18n.LANGUAGEMAPPING != nil {
			errMsg = i18n.LANGUAGEMAPPING.AddRemotePopUpInvalidRemoteUrlFormat
		}
		return []string{errMsg}, -1
	}

	gitArgs := []string{"remote", "add", originName, url}
	cmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, false)

	// CombinedOutput starts and waits for the command
	gitOutput, err := cmd.CombinedOutput()
	gr.logging.RegisterNewLog(logging.ADD_REMOTE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	gitAddRemoteOutput := processGeneralGitOpsOutputIntoStringArray(gitOutput)
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			status := exitErr.ExitCode()
			gr.logging.RegisterNewLog(logging.ADD_REMOTE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.ADD_REMOTE_OPS, err.Error()), true)
			return gitAddRemoteOutput, status
		}
		gr.logging.RegisterNewLog(logging.ADD_REMOTE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.ADD_REMOTE_OPS, err.Error()), true)
		return gitAddRemoteOutput, -1

	}
	return gitAddRemoteOutput, 0
}

// ------------------------------------
//
//	Related to delete Remote
//
// ------------------------------------
func (gr *GitRemote) GitRemoveRemote(remoteName string) {
	if !gr.gitProcessLock.CanProceedWithGitOps() {
		gr.logging.RegisterNewLog(logging.REMOVE_REMOTE_OPS, "", logging.WARN, fmt.Sprintf("[WARN]: %s", gr.gitProcessLock.OtherProcessRunningWarning()), false)
		return
	}
	defer func() {
		gr.gitProcessLock.ReleaseGitOpsLock()
	}()

	gitArgs := []string{"remote", "remove", remoteName}
	cmd := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	gr.logging.RegisterNewLog(logging.REMOVE_REMOTE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	err := cmd.Run()
	if err != nil {
		gr.logging.RegisterNewLog(logging.REMOVE_REMOTE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REMOVE_REMOTE_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
//		Related to set remote as tracking upStream for current branch
//	   * currently we always assume the local branch and remote branch will be the same identical name
//	     so it will be something like git branch --set-upstream-to=origin/<main> <main>
//	   * when <remote>/<branch> does not exist yet, branch.<branch>.remote/merge are set directly
//
// ------------------------------------
func (gr *GitRemote) GitSetRemoteAsTrackingUpstream(remoteName string, branchName string) {
	if !gr.gitProcessLock.CanProceedWithGitOps() {
		gr.logging.RegisterNewLog(logging.SET_REMOTE_AS_TRACKING_UPSTREAM_OPS, "", logging.WARN, fmt.Sprintf("[WARN]: %s", gr.gitProcessLock.OtherProcessRunningWarning()), false)
		return
	}
	defer func() {
		gr.gitProcessLock.ReleaseGitOpsLock()
	}()

	// --set-upstream-to needs the remote branch to exist; for a branch not pushed yet, write the
	// same tracking config `git push -u` would, so the next push goes to <remote>/<branch>
	// only a real local branch can track an upstream: with a detached HEAD the caller passes
	// git's "(HEAD detached at ...)" text, which must not end up as a [branch] section in the config
	localBranchRef := "refs/heads/" + branchName
	localBranchExists := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "-q", "--verify", localBranchRef}, false).Run() == nil
	if !localBranchExists {
		headOutput, headErr := executor.GittiCmdExecutor.RunGitCmd([]string{"symbolic-ref", "-q", "HEAD"}, false).Output()
		localBranchExists = headErr == nil && strings.TrimSpace(string(headOutput)) == localBranchRef // unborn branch
	}
	if !localBranchExists {
		gr.logging.RegisterNewLog(logging.SET_REMOTE_AS_TRACKING_UPSTREAM_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.SET_REMOTE_AS_TRACKING_UPSTREAM_OPS, i18n.LANGUAGEMAPPING.SetUpstreamRequiresLocalBranch), true)
		return
	}

	remoteBranchRef := fmt.Sprintf("refs/remotes/%s/%s", remoteName, branchName)
	remoteBranchExists := executor.GittiCmdExecutor.RunGitCmd([]string{"rev-parse", "-q", "--verify", remoteBranchRef}, false).Run() == nil

	var gitArgsList [][]string
	if remoteBranchExists {
		gitArgsList = [][]string{{"branch", fmt.Sprintf("--set-upstream-to=%s/%s", remoteName, branchName), branchName}}
	} else {
		// merge first: if it fails (e.g. several merge values) no half-written remote is left behind
		gitArgsList = [][]string{
			{"config", fmt.Sprintf("branch.%s.merge", branchName), "refs/heads/" + branchName},
			{"config", fmt.Sprintf("branch.%s.remote", branchName), remoteName},
		}
	}

	for _, gitArgs := range gitArgsList {
		gr.logging.RegisterNewLog(logging.SET_REMOTE_AS_TRACKING_UPSTREAM_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
		output, err := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false).CombinedOutput()
		if err != nil {
			gr.logging.RegisterNewLog(logging.SET_REMOTE_AS_TRACKING_UPSTREAM_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s %s", logging.SET_REMOTE_AS_TRACKING_UPSTREAM_OPS, err.Error(), strings.TrimSpace(string(output))), true)
			return
		}
	}
}

// ------------------------------------
//
//	Related to change remote name
//
// ------------------------------------
func (gr *GitRemote) GitChangeRemoteName(oldRemoteName string, newRemoteName string) {
	if !gr.gitProcessLock.CanProceedWithGitOps() {
		gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_NAME_OPS, "", logging.WARN, fmt.Sprintf("[WARN]: %s", gr.gitProcessLock.OtherProcessRunningWarning()), false)
		return
	}
	defer func() {
		gr.gitProcessLock.ReleaseGitOpsLock()
	}()

	gitArgs := []string{"remote", "rename", oldRemoteName, newRemoteName}
	cmd := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_NAME_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	err := cmd.Run()
	if err != nil {
		gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_NAME_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CHANGE_REMOTE_NAME_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
//	Related to change remote url
//
// ------------------------------------
func (gr *GitRemote) GitChangeRemoteUrl(remoteName string, newRemoteUrl string) {
	if !gr.gitProcessLock.CanProceedWithGitOps() {
		gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_URL_OPS, "", logging.WARN, fmt.Sprintf("[WARN]: %s", gr.gitProcessLock.OtherProcessRunningWarning()), false)
		return
	}
	defer func() {
		gr.gitProcessLock.ReleaseGitOpsLock()
	}()

	// the value comes from a text input; validate and store the same trimmed url
	newRemoteUrl = strings.TrimSpace(newRemoteUrl)
	if !isValidGitRemoteURL(newRemoteUrl) {
		errMsg := "Invalid remote URL format"
		if i18n.LANGUAGEMAPPING != nil {
			errMsg = i18n.LANGUAGEMAPPING.AddRemotePopUpInvalidRemoteUrlFormat
		}
		gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_URL_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CHANGE_REMOTE_URL_OPS, errMsg), false)
		return
	}

	gitArgs := []string{"remote", "set-url", remoteName, newRemoteUrl}
	cmd := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_URL_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)

	err := cmd.Run()
	if err != nil {
		gr.logging.RegisterNewLog(logging.CHANGE_REMOTE_URL_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CHANGE_REMOTE_URL_OPS, err.Error()), true)
	}
}

// ------------------------------------
//
//	CheckRemoteExist checks for existing remotes by running 'git remote -v'.
//	It parses the output to identify unique remote name-URL combinations and
//	determines if they are intended for fetching, pushing, or both.
//	It populates the gr.remote, gr.fetchRemote, and gr.pushRemote slices accordingly.
//
// ------------------------------------
func (gr *GitRemote) CheckRemoteExist(passiveRunning bool) bool {
	gitArgs := []string{"remote", "-v"}
	cmd := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	gitOutput, err := cmd.Output()
	if !passiveRunning {
		gr.logging.RegisterNewLog(logging.CHECK_REMOTE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	}
	if err != nil {
		if !passiveRunning {
			gr.logging.RegisterNewLog(logging.CHECK_REMOTE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CHECK_REMOTE_OPS, err.Error()), true)
		}
		return false
	}

	remotes := strings.SplitSeq(strings.TrimSpace(string(gitOutput)), "\n")
	var remoteStruct []GitRemoteInfo
	var fetchRemoteStruct []GitRemoteInfo
	var pushRemoteStruct []GitRemoteInfo

	// keep git's order (sorted by remote name) so the list does not jump around between refreshes
	var uniqueRemotes []GitRemoteInfo
	uniqueRemoteIndex := make(map[string]int)

	for remote := range remotes {
		// each line is "<name>\t<url> (fetch|push)"; the url may contain spaces
		remoteName, urlAndType, found := strings.Cut(remote, "\t")
		if !found {
			continue
		}
		separatorIndex := strings.LastIndex(urlAndType, " ")
		if separatorIndex < 0 {
			continue
		}
		remoteUrl := urlAndType[:separatorIndex]
		typePart := strings.TrimSpace(urlAndType[separatorIndex+1:])

		// check if the remote unique combination (remote name + url) already exist
		// if not create one
		key := remoteName + "\x00" + remoteUrl
		index, ok := uniqueRemoteIndex[key]
		if !ok {
			index = len(uniqueRemotes)
			uniqueRemoteIndex[key] = index
			uniqueRemotes = append(uniqueRemotes, GitRemoteInfo{
				Name:  remoteName,
				Url:   remoteUrl,
				Fetch: false,
				Push:  false,
			})
		}

		// check if the remote is fetch or push and update the info
		if typePart == "(fetch)" {
			uniqueRemotes[index].Fetch = true
		}
		if typePart == "(push)" {
			uniqueRemotes[index].Push = true
		}
	}

	for _, r := range uniqueRemotes {
		remoteStruct = append(remoteStruct, r)
		if r.Fetch {
			fetchRemoteStruct = append(fetchRemoteStruct, r)
		}
		if r.Push {
			pushRemoteStruct = append(pushRemoteStruct, r)
		}
	}
	gr.stateMu.Lock()
	gr.remote = remoteStruct
	gr.fetchRemote = fetchRemoteStruct
	gr.pushRemote = pushRemoteStruct
	gr.stateMu.Unlock()
	return len(remoteStruct) > 0
}

// ------------------------------------
//
//	Related to Git Remote sync status and upstream, will be call by system
//
// ------------------------------------
func (gr *GitRemote) GetLatestRemoteSyncStatusAndUpstream(needFetch bool, userTriggered bool) {
	upstreamIcon, upstream, _ := hasUpstreamWithIcon()
	gr.stateMu.Lock()
	gr.upStreamRemoteIcon = upstreamIcon
	gr.currentBranchUpStream = upstream
	gr.stateMu.Unlock()

	if needFetch {
		gitFetch(gr.logging, userTriggered)
	}

	gitArgs := []string{"rev-list", "--left-right", "--count", "HEAD...@{upstream}"}

	remoteSyncStatusCmd := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	remoteSyncStatusOutput, remoteSyncStatusErr := remoteSyncStatusCmd.Output()
	if remoteSyncStatusErr != nil {
		gr.stateMu.Lock()
		gr.remoteSyncStatus = RemoteSyncStatus{}
		gr.stateMu.Unlock()
		return
	}

	parsedOutput := strings.TrimSpace(string(remoteSyncStatusOutput))
	parts := strings.Fields(parsedOutput)

	if len(parts) < 2 {
		gr.logging.RegisterNewLog(logging.CHECK_REMOTE_SYNC_STATUS_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: Invalid output format", logging.CHECK_REMOTE_SYNC_STATUS_OPS), true)
		gr.stateMu.Lock()
		gr.remoteSyncStatus = RemoteSyncStatus{}
		gr.stateMu.Unlock()
		return
	}

	gr.stateMu.Lock()
	gr.remoteSyncStatus = RemoteSyncStatus{
		Local:  parts[0],
		Remote: parts[1],
	}
	gr.stateMu.Unlock()
}
