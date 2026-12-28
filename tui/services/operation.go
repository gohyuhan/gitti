package services

import (
	"errors"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/settings"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/layout"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Run a git operation that has no output popup in the background. A failure is shown in a popup;
//	closing it opens the input popup that started the operation again.
//
// ------------------------------------
func runGitOperation(m *types.GittiModel, operation func() error) {
	var popUp types.PopUp
	if m.IsTyping() {
		popUp = m.PopUp
	}
	runGitOperationFromInput(m, popUp, operation)
}

// ------------------------------------
//
//	Like runGitOperation, with the input popup to open again after a failure
//
// ------------------------------------
func runGitOperationFromInput(m *types.GittiModel, popUp types.PopUp, operation func() error) {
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
//	Like runGitOperation, and play an animation when the operation succeeded
//
// ------------------------------------
func runAnimatedGitOperation(m *types.GittiModel, animation string, operation func() error) {
	runGitOperation(m, animatedAfter(m, animation, operation))
}

func animatedAfter(m *types.GittiModel, animation string, operation func() error) func() error {
	played := types.Effect{Animation: animation, Component: m.CurrentSelectedComponent}
	if animation == settings.AnimationDelete {
		played.Origin = layout.SelectedRowCenter(m) // the row is gone when the operation ends
	}
	return func() error {
		err := operation()
		if err == nil {
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{Event: constant.ANIMATION_EVENT, Data: played}
		}
		return err
	}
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
