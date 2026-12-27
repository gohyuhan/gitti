package services

import (
	"errors"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Run a git operation that has no output popup in the background. A failure is shown in a popup;
//	closing it opens the input popup that started the operation again.
//
// ------------------------------------
func runGitOperation(m *types.GittiModel, operation func() error) {
	popUp := utils.CurrentPopUp(m)
	if !popUp.IsTyping {
		popUp = types.PopUpState{Type: constant.NoPopUp}
	}
	runGitOperationFromInput(m, popUp, operation)
}

// ------------------------------------
//
//	Like runGitOperation, with the input popup to open again after a failure
//
// ------------------------------------
func runGitOperationFromInput(m *types.GittiModel, popUp types.PopUpState, operation func() error) {
	go func() {
		if err := operation(); err != nil {
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
				Event: constant.GIT_OPERATION_FAILED_EVENT,
				Data:  types.GitOperationFailure{Err: err, PopUp: popUp},
			}
		}
	}()
}

// ------------------------------------
//
//	Like runGitOperation, for staging: a key press that comes while git is still busy with the
//	one before is ignored, so holding the key down does not open a popup
//
// ------------------------------------
func runStageOperation(m *types.GittiModel, operation func() error) {
	motion.StageStarted(m)
	runGitOperation(m, func() error {
		err := operation()
		if errors.Is(err, git.ErrGitBusy) {
			return nil
		}
		return err
	})
}
