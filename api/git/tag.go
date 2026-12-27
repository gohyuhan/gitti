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
	"github.com/gohyuhan/gitti/logging"
)

type TagInfo struct {
	TagName string
}

type GitTag struct {
	updateChannel    chan string
	allTagMu         sync.RWMutex
	allTag           []TagInfo
	logging          *logging.GittiLogging
	gitProcessLock   *GitProcessLock
	tagPushOutput    []string
	tagPushOutputMu  sync.RWMutex
	tagFetchOutput   []string
	tagFetchOutputMu sync.RWMutex
}

// ------------------------------------
//
//	Initialize the git tag handler with shared dependencies
//
// ------------------------------------
func InitGitTag(updateChannel chan string, gitProcessLock *GitProcessLock, logging *logging.GittiLogging) *GitTag {
	gitTag := GitTag{
		updateChannel:  updateChannel,
		gitProcessLock: gitProcessLock,
		logging:        logging,
	}
	return &gitTag
}

// ------------------------------------
//
//	Return all tag
//
// ------------------------------------
func (gt *GitTag) AllTag() []TagInfo {
	gt.allTagMu.RLock()
	defer gt.allTagMu.RUnlock()
	copied := make([]TagInfo, len(gt.allTag))
	copy(copied, gt.allTag)
	return copied
}

// ------------------------------------
//
//	Return git tag push output
//
// ------------------------------------
func (gt *GitTag) PushTagOutput() []string {
	gt.tagPushOutputMu.RLock()
	defer gt.tagPushOutputMu.RUnlock()

	copied := make([]string, len(gt.tagPushOutput))
	copy(copied, gt.tagPushOutput)
	return copied
}

// ------------------------------------
//
//	Return git tag fetch output
//
// ------------------------------------
func (gt *GitTag) FetchTagOutput() []string {
	gt.tagFetchOutputMu.RLock()
	defer gt.tagFetchOutputMu.RUnlock()

	copied := make([]string, len(gt.tagFetchOutput))
	copy(copied, gt.tagFetchOutput)
	return copied
}

// ------------------------------------
//
//	Fetch the latest tag available
//
// ------------------------------------
func (gt *GitTag) GetLatestGitTag() {
	var latestTags []TagInfo
	// --no-column: column.ui or column.tag could put several tags on one line
	gitArgs := []string{"tag", "--no-column"}

	getLatestGitTagCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, false)
	getLatestGitTagCmdOutput, getLatestGitTagCmdErr := getLatestGitTagCmdExecutor.Output()

	if getLatestGitTagCmdErr != nil {
		gt.logging.RegisterNewLog(logging.GET_LATEST_TAG_INFO_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.GET_LATEST_TAG_INFO_OPS, getLatestGitTagCmdErr.Error()), true)
		return
	}

	parsedOutput := processGeneralGitOpsOutputIntoStringArray(getLatestGitTagCmdOutput)
	if len(parsedOutput) < 1 {
		gt.allTagMu.Lock()
		gt.allTag = []TagInfo{}
		gt.allTagMu.Unlock()
		return
	}
	for index := range parsedOutput {
		tag := TagInfo{
			TagName: parsedOutput[index],
		}

		latestTags = append(latestTags, tag)
	}

	gt.allTagMu.Lock()
	gt.allTag = latestTags
	gt.allTagMu.Unlock()
}

// ------------------------------------
//
//	Create a new git tag, return the output and is success boolean
//
// ------------------------------------
func (gt *GitTag) CreateNewTag(commitHash string, newTagName string, tagMessage string) {
	if !gt.gitProcessLock.CanProceedWithGitOps() {
		return
	}
	defer func() {
		gt.gitProcessLock.ReleaseGitOpsLock()
	}()

	gitArgs := []string{"tag", "-a", newTagName, commitHash, "-m", tagMessage}
	createNewTagCmdExecutor := executor.GittiCmdExecutor.RunGitCmd(gitArgs, true)
	gt.logging.RegisterNewLog(logging.CREATE_NEW_TAG_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	createNewTagCmdErr := createNewTagCmdExecutor.Run()
	if createNewTagCmdErr != nil {
		gt.logging.RegisterNewLog(logging.CREATE_NEW_TAG_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.CREATE_NEW_TAG_OPS, createNewTagCmdErr.Error()), true)
	}
}

// ------------------------------------
//
//	CreateNewTagWithSigning constructs a git tag command for terminal execution when signing is required.
//	When tag signing is enabled, gitti UI is suspended and the tag is created directly in the terminal,
//	allowing the user to interact with the signing prompt (e.g., GPG passphrase).
//
// ------------------------------------
func (gt *GitTag) CreateNewTagWithSigning(commitHash string, newTagName string, tagMessage string) []string {
	gitArgs := []string{"tag", "-a", newTagName, commitHash, "-m", tagMessage}

	return gitArgs
}

// ------------------------------------
//
//	Fetch the detail associate with the provided tag
//
// ------------------------------------
func (gt *GitTag) ShowGitTagDetail(ctx context.Context, tagName string) []string {
	// full ref so a branch with the same name is never shown instead of the tag
	gitArgs := []string{"-c", "core.quotePath=false", "show", "refs/tags/" + tagName, "--"}

	tagDetailCmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)
	tagDetailCmdOutput, tagDetailCmdErr := tagDetailCmdExecutor.Output()

	if tagDetailCmdErr != nil {
		if ctx.Err() != nil {
			// This catches context.Canceled
			gt.logging.RegisterNewLog(logging.TAG_DETAIL_OPS, "", logging.WARN, fmt.Sprintf("[%s CANCELLED]", logging.TAG_DETAIL_OPS), true)
			return nil
		} else {
			gt.logging.RegisterNewLog(logging.TAG_DETAIL_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.TAG_DETAIL_OPS, tagDetailCmdErr.Error()), true)
			return nil
		}
	}

	tagDetail := processGeneralGitOpsOutputIntoStringArray(tagDetailCmdOutput)

	return tagDetail
}

// ------------------------------------
//
//	Push new tag to remote
//
// ------------------------------------
func (gt *GitTag) GitPushTag(ctx context.Context, originName string, tagName string, pushType string) int {
	if !gt.gitProcessLock.CanProceedWithGitOps() {
		return -1
	}
	defer func() {
		gt.gitProcessLock.ReleaseGitOpsLock()
	}()

	// Reset the output buffer
	gt.ClearGitPushTagOutput()

	var gitArgs []string
	switch pushType {
	case TAGPUSH:
		gitArgs = []string{"push", "--progress", originName, "refs/tags/" + tagName}
	case TAGPUSHALL:
		gitArgs = []string{"push", "--progress", originName, "--tags"}
	case TAGPUSHFORCE:
		gitArgs = []string{"push", "--progress", originName, "refs/tags/" + tagName, "--force"}
	case TAGPUSHALLFORCE:
		gitArgs = []string{"push", "--progress", originName, "--tags", "--force"}
	default:
		// default will be same as TAGPUSHALL
		gitArgs = []string{"push", "--progress", originName, "--tags"}
	}

	cmd := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)

	// Combine stderr into stdout
	stdout, err := streamedCmdPipe(cmd)
	if err != nil {
		gt.logging.RegisterNewLog(logging.TAG_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[PIPE ERROR]: %s", err.Error()), false)
		return -1
	}

	// Start the process
	if err := cmd.Start(); err != nil {
		stdout.Close()
		gt.logging.RegisterNewLog(logging.TAG_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[START ERROR]: %s", err.Error()), false)
		return -1
	} else {
		gt.logging.RegisterNewLog(logging.TAG_PUSH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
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
				gt.tagPushOutputMu.Lock()
				updatedCursorIndex, updatedPushTagOutput := handleProgressOutputStream(cursorIndex, scanner, gt.tagPushOutput)
				gt.tagPushOutput = updatedPushTagOutput
				cursorIndex = updatedCursorIndex
				gt.tagPushOutputMu.Unlock()
				if time.Since(lastSent) >= STREAMUPDATETHROTTLEMS*time.Millisecond {
					select {
					case gt.updateChannel <- GIT_TAG_PUSH_OUTPUT_UPDATE:
						lastSent = time.Now()
					default:
					}
				}
			}
		}
		// keep reading if the scanner stopped early (e.g. a read error) so git never blocks
		io.Copy(io.Discard, stdout)
		// trigger an update once it ends
		gt.updateChannel <- GIT_TAG_PUSH_OUTPUT_UPDATE
	}()

	waitErr := waitForStreamedCmd(ctx, cmd, &wg, stdout)

	if ctx.Err() != nil {
		gt.logging.RegisterNewLog(logging.TAG_PUSH_OPS, "", logging.WARN, fmt.Sprintf("[%s CANCELLED]", logging.TAG_PUSH_OPS), true)
		return -1
	}

	if waitErr != nil {
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			status := exitErr.ExitCode()
			gt.logging.RegisterNewLog(logging.TAG_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.TAG_PUSH_OPS, exitErr.Error()), true)
			return status
		}
		gt.logging.RegisterNewLog(logging.TAG_PUSH_OPS, "", logging.ERROR, fmt.Sprintf("[UNEXPECTED ERROR]: %s", waitErr.Error()), false)
		return -1
	}

	return 0
}

// ------------------------------------
//
//	Clear the stored tag push output buffer
//
// ------------------------------------
func (gt *GitTag) ClearGitPushTagOutput() {
	gt.tagPushOutputMu.Lock()
	defer gt.tagPushOutputMu.Unlock()
	gt.tagPushOutput = []string{}
}

// ------------------------------------
//
//	GitPushTagWithSigning constructs a git push tag command for terminal execution when signing is required.
//	When tag signing is enabled, gitti UI is suspended and the push is executed directly in the terminal,
//	allowing the user to interact with the signing prompt (e.g., GPG passphrase).
//
// ------------------------------------
func (gt *GitTag) GitPushTagWithSigning(originName string, tagName string, pushType string) []string {
	var gitArgs []string

	switch pushType {
	case TAGPUSH:
		gitArgs = []string{"push", "--progress", originName, "refs/tags/" + tagName}
	case TAGPUSHALL:
		gitArgs = []string{"push", "--progress", originName, "--tags"}
	case TAGPUSHFORCE:
		gitArgs = []string{"push", "--progress", originName, "refs/tags/" + tagName, "--force"}
	case TAGPUSHALLFORCE:
		gitArgs = []string{"push", "--progress", originName, "--tags", "--force"}
	default:
		// default will be same as TAGPUSHALL
		gitArgs = []string{"push", "--progress", originName, "--tags"}
	}

	return gitArgs
}

// ------------------------------------
//
//	Fetch tags from remote
//
// ------------------------------------
func (gt *GitTag) GitFetchTag(ctx context.Context, originName string, fetchType string) int {
	if !gt.gitProcessLock.CanProceedWithGitOps() {
		return -1
	}
	defer func() {
		gt.gitProcessLock.ReleaseGitOpsLock()
	}()

	gt.ClearGitFetchTagOutput()
	var gitArgs []string
	switch fetchType {
	case TAGFETCH:
		gitArgs = []string{"fetch", "--progress", originName, "--tags"}
	case TAGFETCHOVERWRITE:
		gitArgs = []string{"fetch", "--progress", originName, "--tags", "--force"}
	case TAGFETCHPRUNE:
		gitArgs = []string{"fetch", "--progress", originName, "--tags", "--prune-tags"}
	case TAGFETCHMIRROR:
		gitArgs = []string{"fetch", "--progress", originName, "--tags", "--force", "--prune-tags"}
	default:
		// default will be same as TAGFETCH
		gitArgs = []string{"fetch", "--progress", originName, "--tags"}
	}

	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)

	// Combine stderr into stdout
	stdout, err := streamedCmdPipe(cmdExecutor)
	if err != nil {
		gt.logging.RegisterNewLog(logging.TAG_FETCH_OPS, "", logging.ERROR, fmt.Sprintf("[PIPE ERROR]: %s", err.Error()), false)
		return -1
	}

	// Start the process
	if err := cmdExecutor.Start(); err != nil {
		stdout.Close()
		gt.logging.RegisterNewLog(logging.TAG_FETCH_OPS, "", logging.ERROR, fmt.Sprintf("[START ERROR]: %s", err.Error()), false)
		return -1
	} else {
		gt.logging.RegisterNewLog(logging.TAG_FETCH_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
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
				gt.tagFetchOutputMu.Lock()
				updatedCursorIndex, updatedFetchTagOutput := handleProgressOutputStream(cursorIndex, scanner, gt.tagFetchOutput)
				gt.tagFetchOutput = updatedFetchTagOutput
				cursorIndex = updatedCursorIndex
				gt.tagFetchOutputMu.Unlock()
				if time.Since(lastSent) >= STREAMUPDATETHROTTLEMS*time.Millisecond {
					select {
					case gt.updateChannel <- GIT_TAG_FETCH_OUTPUT_UPDATE:
						lastSent = time.Now()
					default:
					}
				}
			}
		}
		// keep reading if the scanner stopped early (e.g. a read error) so git never blocks
		io.Copy(io.Discard, stdout)
		// trigger an update once it ends
		gt.updateChannel <- GIT_TAG_FETCH_OUTPUT_UPDATE
	}()

	waitErr := waitForStreamedCmd(ctx, cmdExecutor, &wg, stdout)

	if ctx.Err() != nil {
		gt.logging.RegisterNewLog(logging.TAG_FETCH_OPS, "", logging.WARN, fmt.Sprintf("[%s CANCELLED]: %s", logging.TAG_FETCH_OPS, ctx.Err().Error()), true)
		return -1
	}

	if waitErr != nil {
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			status := exitErr.ExitCode()
			gt.logging.RegisterNewLog(logging.TAG_FETCH_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.TAG_FETCH_OPS, waitErr.Error()), true)
			return status
		}
		gt.logging.RegisterNewLog(logging.TAG_FETCH_OPS, "", logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.TAG_FETCH_OPS, waitErr.Error()), true)
		return -1
	}
	return 0
}

// ------------------------------------
//
//	Clear the stored tag fetch output buffer
//
// ------------------------------------
func (gt *GitTag) ClearGitFetchTagOutput() {
	gt.tagFetchOutputMu.Lock()
	defer gt.tagFetchOutputMu.Unlock()
	gt.tagFetchOutput = []string{}
}

// ------------------------------------
//
//	Delete tags from local/remote
//
// ------------------------------------
func (gt *GitTag) GitDeleteTag(ctx context.Context, originName string, tagName string, deleteType string) ([]string, bool) {
	if !gt.gitProcessLock.CanProceedWithGitOps() {
		return []string{gt.gitProcessLock.OtherProcessRunningWarning()}, false
	}
	defer func() {
		gt.gitProcessLock.ReleaseGitOpsLock()
	}()

	var gitArgs []string
	switch deleteType {
	case TAGDELETELOCAL:
		gitArgs = []string{"tag", "-d", tagName}
	case TAGDELETEREMOTE:
		gitArgs = []string{"push", originName, "--delete", "refs/tags/" + tagName}
	default:
		gitArgs = []string{"tag", "-d", tagName}
	}

	deleteTagCmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)
	gt.logging.RegisterNewLog(logging.TAG_DELETE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
	deleteTagCmdOutput, deleteTagCmdErr := deleteTagCmdExecutor.CombinedOutput()

	parsedDeleteTagOutput := processGeneralGitOpsOutputIntoStringArray(deleteTagCmdOutput)

	if deleteTagCmdErr != nil {
		if ctx.Err() != nil {
			// This catches context.Canceled
			gt.logging.RegisterNewLog(logging.TAG_DELETE_OPS, "", logging.WARN, fmt.Sprintf("[%s CANCELLED]", logging.TAG_DELETE_OPS), true)
			return parsedDeleteTagOutput, false
		} else {
			gt.logging.RegisterNewLog(logging.TAG_DELETE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.TAG_DELETE_OPS, deleteTagCmdErr.Error()), true)
			return parsedDeleteTagOutput, false
		}
	}

	return parsedDeleteTagOutput, true
}

// ------------------------------------
//
//	Construct args for signing-required remote tag deletion in the terminal
//
// ------------------------------------
func (gt *GitTag) GitDeleteRemoteTagWithSigning(originName string, tagName string) []string {
	return []string{"push", originName, "--delete", "refs/tags/" + tagName}
}
