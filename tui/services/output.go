package services

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/gohyuhan/gitti/tui/constant"
	outputPopUp "github.com/gohyuhan/gitti/tui/popup/output"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Open popUp and run a git operation in the background. It returns its output, which is unused
//	when popUp has a ReadOutput, and whether it succeeded.
//
// ------------------------------------
func showGitOperation(m *types.GittiModel, popUp *outputPopUp.PopUp, operation func(ctx context.Context) ([]string, bool)) tea.Cmd {
	ctx, startSpinner := outputPopUp.Open(m, popUp)
	go func() {
		lines, success := operation(ctx)
		m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
			Event: constant.GIT_OPERATION_RESULT_EVENT,
			Data:  outputPopUp.Result{PopUp: popUp, Lines: lines, Success: success},
		}
		if success && popUp.Animation != "" {
			m.TuiUpdateChannel <- types.GittiTuiUpdateMsg{
				Event: constant.ANIMATION_EVENT,
				Data:  types.Effect{Animation: popUp.Animation, PopUp: popUp},
			}
		}
	}()
	return startSpinner
}
