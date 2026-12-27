package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/gohyuhan/gitti/logging"
)

// ErrGitBusy is returned by an operation that did not run because another one holds the lock.
var ErrGitBusy = errors.New("another git operation is still running")

// OperationError is a git command that failed, with what git printed.
type OperationError struct {
	Command string   // e.g. "git branch topic"
	Output  []string // may be empty
	Err     error
}

func (operationErr *OperationError) Error() string {
	return strings.TrimSpace(fmt.Sprintf("%s %s", operationErr.Err.Error(), strings.Join(operationErr.Output, " ")))
}

func (operationErr *OperationError) Unwrap() error {
	return operationErr.Err
}

// ------------------------------------
//
//	Run cmd, the git command gitArgs that the user asked for, and log it. A failure is logged with
//	git's own words and returned as an *OperationError.
//
// ------------------------------------
func runOperation(gittiLogger *logging.GittiLogging, operationType string, cmd *exec.Cmd, gitArgs []string) error {
	output, err := cmd.CombinedOutput()
	command := strings.Join(gitArgs, " ")
	gittiLogger.RegisterNewLog(operationType, command, logging.INFO, "", true)
	if err == nil {
		return nil
	}
	operationErr := &OperationError{Command: "git " + command, Output: processGitOpsOutputForDisplay(output), Err: err}
	gittiLogger.RegisterNewLog(operationType, command, logging.ERROR, fmt.Sprintf("[%s ERROR]: %s", operationType, operationErr.Error()), true)
	return operationErr
}
