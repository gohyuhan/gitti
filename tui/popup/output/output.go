// Package output holds the one popup that shows a running git operation and its result.
package output

import (
	"context"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/keymap"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// State says how far the git operation of a popup is.
type State int

const (
	Running State = iota
	Succeeded
	Failed
)

const defaultHeight = 10

// ------------------------------------
//
//	PopUp shows the output of a git operation: a waiting text while it runs, then a green or red
//	border. ReadOutput is set for an operation that prints while it runs. Without CanCancel the
//	popup stays open until the operation ends. Animation is played when it succeeds.
//
// ------------------------------------
type PopUp struct {
	Title      string
	Waiting    string
	Height     int
	CanCancel  bool
	ReadOutput func() []string
	Animation  string // a name from settings, or ""

	State    State
	viewport viewport.Model
	spinner  spinner.Model
	cancel   context.CancelFunc
}

// Result is the end of the operation that PopUp shows. Lines is unused when PopUp has a ReadOutput.
type Result struct {
	PopUp   *PopUp
	Lines   []string
	Success bool
}

func (popUp *PopUp) FocusedViewport() *viewport.Model { return &popUp.viewport }

// ------------------------------------
//
//	Open the popup. The returned context ends when the user cancels the operation.
//
// ------------------------------------
func Open(m *types.GittiModel, popUp *PopUp) (context.Context, tea.Cmd) {
	popUp.viewport = viewport.New(viewport.WithHeight(max(popUp.Height, defaultHeight)))
	popUp.viewport.SoftWrap = true
	popUp.viewport.MouseWheelDelta = 1
	popUp.spinner = spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(style.SpinnerStyle))

	var ctx context.Context
	ctx, popUp.cancel = context.WithCancel(context.Background())
	m.PopUp = popUp
	return ctx, popUp.spinner.Tick
}

// ------------------------------------
//
//	Open the popup for an operation that failed before it started
//
// ------------------------------------
func OpenFailed(m *types.GittiModel, title string, reason []string) {
	popUp := &PopUp{Title: title}
	Open(m, popUp)
	popUp.finish(m, reason, false)
}

// ------------------------------------
//
//	Close the popup and cancel its operation. An operation that cannot be cancelled keeps the
//	popup open until it ends.
//
// ------------------------------------
func Close(m *types.GittiModel) {
	popUp, ok := m.PopUp.(*PopUp)
	if !ok || (popUp.State == Running && !popUp.CanCancel) {
		return
	}
	popUp.cancel()
	m.PopUp = nil
}

// ------------------------------------
//
//	Show what the running operation printed so far
//
// ------------------------------------
func UpdateOutput(m *types.GittiModel) {
	if popUp, ok := m.PopUp.(*PopUp); ok && popUp.ReadOutput != nil {
		popUp.showLines(m, popUp.ReadOutput())
	}
}

// ------------------------------------
//
//	Show the end of an operation, unless its popup was closed
//
// ------------------------------------
func ShowResult(m *types.GittiModel, result Result) {
	if m.PopUp != result.PopUp {
		return
	}
	lines := result.Lines
	if result.PopUp.ReadOutput != nil {
		lines = result.PopUp.ReadOutput()
	}
	result.PopUp.finish(m, lines, result.Success)
}

func (popUp *PopUp) finish(m *types.GittiModel, lines []string, success bool) {
	popUp.State = Failed
	if success {
		popUp.State = Succeeded
	}
	popUp.cancel()
	popUp.showLines(m, lines)
}

func (popUp *PopUp) showLines(m *types.GittiModel, lines []string) {
	textview.SetText(m, &popUp.viewport, strings.Join(lines, "\n"))
	popUp.viewport.GotoBottom()
}

// ------------------------------------
//
//	Turn the spinner of the popup while its operation runs
//
// ------------------------------------
func UpdateSpinner(m *types.GittiModel, msg tea.Msg) tea.Cmd {
	popUp, ok := m.PopUp.(*PopUp)
	if !ok || popUp.State != Running {
		return nil
	}
	var cmd tea.Cmd
	popUp.spinner, cmd = popUp.spinner.Update(msg)
	return cmd
}

// ------------------------------------
//
//	Render the title, the waiting text while the operation runs, and the output
//
// ------------------------------------
func (popUp *PopUp) Render(m *types.GittiModel) string {
	popUpWidth := utils.PopUpWidth(m)
	popUp.viewport.SetWidth(popUpWidth - 4)

	border := style.PanelBorderStyle.Width(popUpWidth - 2)
	switch popUp.State {
	case Succeeded:
		border = border.BorderForeground(style.ColorGreenSoft)
	case Failed:
		border = border.BorderForeground(style.ColorError)
	}
	parts := []string{style.TitleStyle.Render(popUp.Title)}
	if popUp.State == Running {
		parts = append(parts, style.SpinnerStyle.Render(popUp.spinner.View()+" "+popUp.Waiting))
	}
	parts = append(parts, border.Render(utils.PopUpPart(m, &popUp.viewport)))
	return style.PopUpBorderStyle.Width(popUpWidth).Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func (popUp *PopUp) Hints() []keymap.Hint {
	switch {
	case popUp.State != Running:
		return []keymap.Hint{
			keymap.UpDown.As(i18n.LANGUAGEMAPPING.HintScroll),
			keymap.StartSearch.Hint(),
			keymap.Close.As(i18n.LANGUAGEMAPPING.HintClose),
		}
	case popUp.CanCancel:
		return []keymap.Hint{
			keymap.UpDown.As(i18n.LANGUAGEMAPPING.HintScroll),
			keymap.Close.As(i18n.LANGUAGEMAPPING.HintCancel),
		}
	}
	return []keymap.Hint{{Label: "..."}}
}
