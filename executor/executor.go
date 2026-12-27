package executor

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// CANCEL_GRACE_PERIOD is how long a cancelled git gets to clean up before it is killed.
const CANCEL_GRACE_PERIOD = 3 * time.Second

type CmdExecutor struct {
	repoPath string
}

var GittiCmdExecutor *CmdExecutor

// ------------------------------------
//
//	Initialize the global command executor with the given repo path
//
// ------------------------------------
func InitCmdExecutor(repoPath string) {
	GittiCmdExecutor = &CmdExecutor{
		repoPath: repoPath,
	}
}

// ------------------------------------
//
//	Execute a git command with the given arguments
//
// ------------------------------------
func (c *CmdExecutor) RunGitCmd(gitArgs []string, colorized bool) *exec.Cmd {
	return RunGitCmdAt(c.repoPath, gitArgs, colorized)
}

// RunGitCmdAt runs Git in a fixed worktree even if the global executor switches worktrees.
func RunGitCmdAt(repoPath string, gitArgs []string, colorized bool) *exec.Cmd {
	return prepareGitCmd(exec.Command("git", withDefaultGitArgs(gitArgs, colorized)...), repoPath)
}

// ------------------------------------
//
//	Create a git command that respects context cancellation and terminates automatically.
//	A cancelled git is asked to stop, so it can remove its lock files (e.g. index.lock); it is
//	killed only if it is still running after CANCEL_GRACE_PERIOD.
//
// ------------------------------------
func (c *CmdExecutor) RunGitCmdWithContext(ctx context.Context, gitArgs []string, colorized bool) *exec.Cmd {
	cmd := prepareGitCmd(exec.CommandContext(ctx, "git", withDefaultGitArgs(gitArgs, colorized)...), c.repoPath)
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			// Windows has no such signal
			return cmd.Process.Kill()
		}
		// cmd.WaitDelay would do this too, but it also turns a finished command into a failed one
		// when a git hook leaves a background job that holds the output open
		time.AfterFunc(CANCEL_GRACE_PERIOD, func() { _ = cmd.Process.Kill() })
		return nil
	}
	return cmd
}

func withDefaultGitArgs(gitArgs []string, colorized bool) []string {
	defaultArgs := []string{
		"-c", "core.whitespace=cr-at-eol",
		"-c", "diff.ignore-cr-at-eol=true",
		// SUPPRESS EDITOR (No interactive message editing)
		"-c", "core.editor=true",
		"--no-optional-locks",
	}
	if colorized {
		defaultArgs = append(defaultArgs, "-c", "color.ui=always")
	}
	return append(defaultArgs, gitArgs...)
}

func prepareGitCmd(cmd *exec.Cmd, repoPath string) *exec.Cmd {
	cmd.Dir = repoPath
	cmd.Env = append(os.Environ(), "GIT_ASKPASS=true", "GIT_TERMINAL_PROMPT=0")
	return cmd
}

// ------------------------------------
//
//	Update the working directory for all subsequent command executions
//
// ------------------------------------
func (c *CmdExecutor) UpdateRepoPath(updatedRepoPath string) {
	c.repoPath = updatedRepoPath
}
