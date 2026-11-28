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

type GitRebase struct {
	gitRebaseOutput   []string
	gitRebaseOutputMu sync.RWMutex
	gitProcessLock    *GitProcessLock
	updateChannel     chan string
	logging           *logging.GittiLogging
}

// ------------------------------------
//
//	Initialize the git rebase handler with shared dependencies
//
// ------------------------------------
func InitGitRebase(updateChannel chan string, gitProcessLock *GitProcessLock, logging *logging.GittiLogging) *GitRebase {
	gitRebase := &GitRebase{
		gitRebaseOutput: []string{},
		updateChannel:   updateChannel,
		gitProcessLock:  gitProcessLock,
		logging:         logging,
	}

	return gitRebase
}

// ------------------------------------
//
//	Return a copy of the latest git rebase output lines
//
// ------------------------------------
func (gr *GitRebase) GetGitRebaseOutput() []string {
	gr.gitRebaseOutputMu.RLock()
	defer gr.gitRebaseOutputMu.RUnlock()

	copied := make([]string, len(gr.gitRebaseOutput))
	copy(copied, gr.gitRebaseOutput)
	return copied
}

// ------------------------------------
//
//	Execute explicit rebase target flow:
//	rebase local branch directly when remote empty, otherwise pull --rebase from selected remote/branch
//
// ------------------------------------
func (gr *GitRebase) GitRebase(ctx context.Context, remote string, branchName string) int {
	if !gr.gitProcessLock.CanProceedWithGitOps() {
		return -1
	}
	defer func() {
		gr.gitProcessLock.ReleaseGitOpsLock()
	}()

	gr.ClearGitRebaseOutput()

	var gitArgs []string
	if remote == "" {
		gitArgs = []string{"rebase", branchName, "--autostash"}
	} else {
		gitArgs = []string{"pull", remote, branchName, "--progress", "--rebase", "--autostash", "--no-edit"}
	}
	cmdExecutor := executor.GittiCmdExecutor.RunGitCmdWithContext(ctx, gitArgs, true)

	// Combine stderr into stdout
	stdout, err := streamedCmdPipe(cmdExecutor)
	if err != nil {
		gr.logging.RegisterNewLog(logging.REBASE_OPS, "", logging.ERROR, fmt.Sprintf("[PIPE ERROR]: %s", err.Error()), false)
		return -1
	}

	// Start the process
	if err := cmdExecutor.Start(); err != nil {
		stdout.Close()
		gr.logging.RegisterNewLog(logging.REBASE_OPS, "", logging.ERROR, fmt.Sprintf("[START ERROR]: %s", err.Error()), false)
		return -1
	} else {
		gr.logging.RegisterNewLog(logging.REBASE_OPS, strings.Join(gitArgs, " "), logging.INFO, "", true)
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
				gr.gitRebaseOutputMu.Lock()
				updatedCursorIndex, updatedGitRebaseOutput := handleProgressOutputStream(cursorIndex, scanner, gr.gitRebaseOutput)
				gr.gitRebaseOutput = updatedGitRebaseOutput
				cursorIndex = updatedCursorIndex
				gr.gitRebaseOutputMu.Unlock()
				if time.Since(lastSent) >= STREAMUPDATETHROTTLEMS*time.Millisecond {
					select {
					case gr.updateChannel <- GIT_REBASE_OUTPUT_UPDATE:
						lastSent = time.Now()
					default:
					}
				}
			}
		}
		// keep reading if the scanner stopped early (e.g. a read error) so git never blocks
		io.Copy(io.Discard, stdout)
		// trigger an update once it ends
		gr.updateChannel <- GIT_REBASE_OUTPUT_UPDATE
	}()

	waitErr := waitForStreamedCmd(ctx, cmdExecutor, &wg, stdout)

	if ctx.Err() != nil {
		gr.logging.RegisterNewLog(logging.REBASE_OPS, strings.Join(gitArgs, " "), logging.WARN, fmt.Sprintf("[%s CANCELLED]: %s", logging.REBASE_OPS, ctx.Err().Error()), true)
		return -1
	}

	if waitErr != nil {
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			status := exitErr.ExitCode()
			gr.logging.RegisterNewLog(logging.REBASE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REBASE_OPS, waitErr.Error()), true)
			return status
		}
		gr.logging.RegisterNewLog(logging.REBASE_OPS, strings.Join(gitArgs, " "), logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", logging.REBASE_OPS, waitErr.Error()), true)
		return -1
	}
	return 0
}

// ------------------------------------
//
//	Build git rebase args for signing-required terminal execution path
//
// ------------------------------------
func (gr *GitRebase) GitRebaseWithSigning(remote string, branchName string) []string {
	var gitArgs []string
	if remote == "" {
		gitArgs = []string{"rebase", branchName, "--autostash"}
	} else {
		gitArgs = []string{"pull", remote, branchName, "--progress", "--rebase", "--autostash", "--no-edit"}
	}
	return gitArgs
}

// ------------------------------------
//
//	Clear cached git rebase output lines
//
// ------------------------------------
func (gr *GitRebase) ClearGitRebaseOutput() {
	gr.gitRebaseOutputMu.Lock()
	defer gr.gitRebaseOutputMu.Unlock()
	gr.gitRebaseOutput = []string{}
}
