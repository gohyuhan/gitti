package failure

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	"charm.land/lipgloss/v2"

	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/types"
	tuiutils "github.com/gohyuhan/gitti/tui/utils"
	"github.com/gohyuhan/gitti/utils"
)

// ------------------------------------
//
//	GitOperationFailedPopUpModel shows a failed git command with git's own words
//
// ------------------------------------
type GitOperationFailedPopUpModel struct {
	Title    string
	Reason   string
	Viewport viewport.Model

	popUp types.PopUpState
}

func (p *GitOperationFailedPopUpModel) FocusedViewport() *viewport.Model { return &p.Viewport }

// ------------------------------------
//
//	Open the oldest failure that the user has not seen, unless a popup is open
//
// ------------------------------------
func ShowNext(m *types.GittiModel) {
	if m.ShowPopUp.Load() || len(m.UnseenGitOperationFailures) == 0 {
		return
	}
	failure := m.UnseenGitOperationFailures[0]
	m.UnseenGitOperationFailures = m.UnseenGitOperationFailures[1:]

	title, reason := describe(failure.Err)
	vp := viewport.New()
	vp.SoftWrap = true
	vp.MouseWheelEnabled = true
	vp.MouseWheelDelta = 1
	popUp := &GitOperationFailedPopUpModel{Title: title, Reason: reason, Viewport: vp, popUp: failure.PopUp}
	tuiutils.RestorePopUp(m, types.PopUpState{Type: constant.GitOperationFailedPopUp, Model: popUp})
}

// ------------------------------------
//
//	Return the failed command and the reason, for display
//
// ------------------------------------
func describe(err error) (title string, reason string) {
	var operationErr *git.OperationError
	if errors.As(err, &operationErr) {
		lines := make([]string, 0, len(operationErr.Output))
		for _, line := range operationErr.Output {
			lines = append(lines, utils.EscapeControlCharacters(strings.ReplaceAll(line, "\t", "    ")))
		}
		reason = strings.TrimSpace(strings.Join(lines, "\n"))
		if reason == "" {
			reason = operationErr.Err.Error()
		}
		return fmt.Sprintf(i18n.LANGUAGEMAPPING.GitOperationFailedTitle, utils.EscapeControlCharacters(operationErr.Command)), reason
	}
	if errors.Is(err, git.ErrGitBusy) {
		return i18n.LANGUAGEMAPPING.GitOperationNotStartedTitle, i18n.LANGUAGEMAPPING.OtherGitOpsIsRunningWarning
	}
	return i18n.LANGUAGEMAPPING.GitOperationNotStartedTitle, utils.EscapeControlCharacters(err.Error())
}

// ------------------------------------
//
//	Close the failure popup and open the input popup that started the operation again, if any
//
// ------------------------------------
func Close(m *types.GittiModel) {
	if popUp, ok := m.PopUpModel.(*GitOperationFailedPopUpModel); ok {
		tuiutils.RestorePopUp(m, popUp.popUp)
	}
}

// ------------------------------------
//
//	Render the failed command as the title and git's words below it, scrollable when long
//
// ------------------------------------
func Render(m *types.GittiModel) string {
	popUp, ok := m.PopUpModel.(*GitOperationFailedPopUpModel)
	if !ok {
		return ""
	}
	popUpWidth := min(constant.MaxGitOperationFailedPopUpWidth, int(float64(m.Width)*0.8))
	contentWidth := popUpWidth - 2
	wrappedReason := lipgloss.NewStyle().Width(contentWidth).Render(popUp.Reason)
	popUp.Viewport.SetWidth(contentWidth)
	popUp.Viewport.SetHeight(min(lipgloss.Height(wrappedReason), m.Height/2))
	popUp.Viewport.SetContent(popUp.Reason)

	title := style.TitleStyle.Foreground(style.ColorError).Render(tuiutils.TruncateString(popUp.Title, contentWidth))
	return style.PopUpBorderStyle.
		BorderForeground(style.ColorError).
		Width(popUpWidth).
		Render(lipgloss.JoinVertical(lipgloss.Left, title, "", popUp.Viewport.View()))
}
