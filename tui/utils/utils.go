package utils

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/api/git"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/types"
	"golang.org/x/text/width"
)

// ------------------------------------
//
//	ExpandTabs replaces tabs with 4 spaces before content goes into a viewport. The
//	viewport cuts lines to its width counting a tab as 0 columns, then lipgloss renders
//	each tab as 4 spaces, so a long line with tabs wraps and the viewport grows by a
//	line while it is visible. Keep the raw text (e.g. diff lines for line staging) as is.
//
// ------------------------------------
func ExpandTabs(content string) string {
	return strings.ReplaceAll(content, "\t", "    ")
}

// ------------------------------------
//
//	TruncateString trims string s to fit within given display width,
//	accounting for wide CJK characters, and appends "…" if truncated.
//
// ------------------------------------
func TruncateString(s string, maxWidth int) string {
	displayWidth := 0
	runes := []rune(s)
	var result []rune

	for _, r := range runes {
		prop := width.LookupRune(r)
		k := 1
		if prop.Kind() == width.EastAsianWide || prop.Kind() == width.EastAsianFullwidth {
			k = 2
		}

		if displayWidth+k > maxWidth {
			break
		}

		displayWidth += k
		result = append(result, r)
	}

	if len(result) < len(runes) {
		// Add ellipsis if we have room
		if len(result) >= 2 {
			result = append(result[:len(result)-1], '…')
		} else if len(result) == 1 {
			result = []rune{'…'}
		}
	}

	return string(result)
}

// ------------------------------------
//
//	Cut s from the left to maxWidth, for paths, where the end tells them apart
//
// ------------------------------------
func TruncateStringLeft(s string, maxWidth int) string {
	width := ansi.StringWidth(s)
	if width <= maxWidth {
		return s
	}
	if maxWidth < 1 {
		return ""
	}
	// a wide character at the cut stays whole, so one more column can be needed
	for cut := width - maxWidth + 1; cut < width; cut++ {
		if truncated := ansi.TruncateLeft(s, cut, "…"); ansi.StringWidth(truncated) <= maxWidth {
			return truncated
		}
	}
	return "…"
}

// ------------------------------------
//
//	CurrentPanelFilterKey returns the panel filter query map key for the list that is
//	currently focused (resolving the shared branch/tag/remote/worktree and
//	commitlog/reflog panel slots to the component actually showing). Returns ""
//	when the focused component has no filterable list.
//
// ------------------------------------
func CurrentPanelFilterKey(m *types.GittiModel) string {
	switch m.CurrentSelectedComponent {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		return m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing
	case constant.ModifiedFilesComponentPanel:
		return constant.ModifiedFilesComponentPanel
	case constant.CommitLogOrRefLogComponentPanel:
		return m.CurrentCommitLogOrRefLogComponentShowing
	case constant.CommitFilesComponentPanel:
		return constant.CommitFilesComponentPanel
	case constant.StashComponentPanel:
		return constant.StashComponentPanel
	}
	return ""
}

// ------------------------------------
//
//	FilterListItems filters list items by a case-insensitive substring match of the
//	query against each item's FilterValue(). It also recomputes the position of the
//	previously selected item within the filtered result (matched by FilterValue, as
//	some item types are not comparable). An empty query returns the input unchanged.
//
// ------------------------------------
func FilterListItems(items []list.Item, query string, previousSelected list.Item, previousPosition int) ([]list.Item, int) {
	if query == "" {
		return items, previousPosition
	}
	loweredQuery := strings.ToLower(query)
	filtered := make([]list.Item, 0, len(items))
	position := -1
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.FilterValue()), loweredQuery) {
			if previousSelected != nil && item.FilterValue() == previousSelected.FilterValue() {
				position = len(filtered)
			}
			filtered = append(filtered, item)
		}
	}
	return filtered, position
}

// ------------------------------------
//
//	ListCounterHelper returns a function that generates a counter display e.g. ("3/10")
//	showing the current item position in the list for the main left panel. When a panel
//	filter query is set for filterKey, it is appended as "/query". While the query is
//	being typed, the panel filter text input is shown beside the counter instead.
//
// ------------------------------------
func ListCounterHelper(m *types.GittiModel, list *list.Model, filterKey string) func() []key.Binding {
	return func() []key.Binding {
		currentIndex := list.Index() + 1
		totalCount := len(list.Items())
		countStr := fmt.Sprintf("%d/%d", currentIndex, totalCount)
		if totalCount == 0 {
			countStr = "0/0"
		}
		if m.IsPanelFiltering.Load() && CurrentPanelFilterKey(m) == filterKey {
			countStr = ListCounterWithFilterInput(list, &m.PanelFilterInput, m.WindowLeftPanelWidth)
		} else {
			if query := m.PanelFilterQuery[filterKey]; query != "" {
				countStr = fmt.Sprintf("%s /%s", countStr, query)
			}
			countStr = TruncateString(countStr, m.WindowLeftPanelWidth-constant.ListItemOrTitleWidthPad-2)
		}
		return []key.Binding{
			key.NewBinding(
				key.WithKeys(countStr),
				key.WithHelp(countStr, ""),
			),
		}
	}
}

// ------------------------------------
//
//	ListCounterWithFilterInput returns the counter e.g. ("3/10") of the list's visible
//	(filtered) items with the filter text input beside it. The input width is set to
//	maxWidth - 6 - counter width - 1 space, so the line stays within the panel or
//	pop-up width given as maxWidth.
//
// ------------------------------------
func ListCounterWithFilterInput(list *list.Model, filterInput *textinput.Model, maxWidth int) string {
	countStr := "0/0"
	if totalCount := len(list.VisibleItems()); totalCount > 0 {
		countStr = fmt.Sprintf("%d/%d", list.Index()+1, totalCount)
	}
	// floor of 1: textinput treats width 0 as unlimited, and a negative width panics in its placeholder view
	filterInput.SetWidth(max(1, maxWidth-6-len(countStr)-1))
	// textinput only refits its horizontal scroll window to the width when the cursor
	// moves, so move it to the end and back to refit the window to the width just set
	cursorPosition := filterInput.Position()
	filterInput.CursorEnd()
	filterInput.SetCursor(cursorPosition)
	return countStr + " " + filterInput.View()
}

// ------------------------------------
//
//	PopUpListCounterHelper returns a function that generates a counter display e.g. ("3/10")
//	showing the current item position in the list for pop-up dialogs.
//
// ------------------------------------
func PopUpListCounterHelper(m *types.GittiModel, list *list.Model, maxWidth int) func() []key.Binding {
	return func() []key.Binding {
		currentIndex := list.Index() + 1
		totalCount := len(list.Items())
		countStr := fmt.Sprintf("%d/%d", currentIndex, totalCount)
		width := (min(maxWidth, int(float64(m.Width)*0.8)) - 4)
		countStr = TruncateString(countStr, width-constant.ListItemOrTitleWidthPad-2)
		if totalCount == 0 {
			countStr = "0/0"
		}
		return []key.Binding{
			key.NewBinding(
				key.WithKeys(countStr),
				key.WithHelp(countStr, ""),
			),
		}
	}
}

// ------------------------------------
//
//	ReturnEditorLaunchCommand creates a command to launch the specified editor with the given file.
//	Returns the exec.Cmd to run and a boolean indicating if it's a non-terminal editor (true for GUI editors like VS Code).
//
// ------------------------------------
func ReturnEditorLaunchCommand(fileName string, userSetEditor string) (*exec.Cmd, bool) {
	filepath := "."
	if fileName != "" {
		filepath = fileName
	}
	var isNonTerminalEditor bool
	var editorCommand string

	switch strings.ToLower(userSetEditor) {
	case "nano":
		editorCommand = "nano"
		isNonTerminalEditor = false
	case "vim":
		editorCommand = "vim"
		isNonTerminalEditor = false
	case "neovim":
		editorCommand = "nvim"
		isNonTerminalEditor = false
	case "vscode":
		editorCommand = "code"
		isNonTerminalEditor = true
	case "zed":
		editorCommand = "zed"
		isNonTerminalEditor = true
	case "cursor":
		editorCommand = "cursor"
		isNonTerminalEditor = true
	case "windsurf":
		editorCommand = "windsurf"
		isNonTerminalEditor = true
	case "antigravity":
		editorCommand = "antigravity"
		isNonTerminalEditor = true
	default:
		editorCommand = "vi"
		isNonTerminalEditor = false
	}

	cmd := exec.Command(editorCommand, []string{filepath}...)
	return cmd, isNonTerminalEditor
}

// ------------------------------------
//
//	ReinitCherryPickedCommitInfo resets the cherry-pick tracking information in the model,
//	clearing all previously stored cherry-pick data.
//
// ------------------------------------
func ReinitCherryPickedCommitInfo(m *types.GittiModel) {
	m.CherryPickedCommitInfo.LatestSequenceCounter = 0
	m.CherryPickedCommitInfo.CherryPickedCommitMap = make(map[string]git.CherryPickedCommitLog)
}

// ------------------------------------
//
//	Suspend the Gitti UI and hand control to a git command that requires GPG
//	signing (e.g. signed commits/tags). Runs the command via tea.ExecProcess,
//	captures stderr silently (no direct terminal passthrough), sanitizes it, and
//	returns a GitOperationRequiredSigningFinishedMsg with the cleaned error output.
//
// ------------------------------------
func SuspendGittiUIForGitOperationRequireSigning(m *types.GittiModel, gitCommand []string, GitOperationOpsTypeForLogging string) (*types.GittiModel, tea.Cmd) {
	cmd := exec.Command("git", gitCommand...)
	var stderr bytes.Buffer
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	m.GittiLogger.RegisterNewLog(GitOperationOpsTypeForLogging, strings.Join(gitCommand, " "), logging.INFO, "", true)
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return buildSigningFinishedMsg(GitOperationOpsTypeForLogging, err, sanitizeGitSigningStderr(strings.TrimSpace(stderr.String())))
	})
}

// ------------------------------------
//
//	Suspend the Gitti UI and hand control to a pre-built exec.Cmd that requires
//	GPG signing. Runs cleanUpFunc after the process exits regardless of outcome,
//	captures stderr silently (no direct terminal passthrough), sanitizes it, then
//	returns a GitOperationRequiredSigningFinishedMsg with the cleaned error output.
//
// ------------------------------------
func SuspendGittiUIForGitOperationRequireSigningWithExecAndCleanUp(m *types.GittiModel, executor *exec.Cmd, cleanUpFunc func(), GitOperationOpsTypeForLogging string) (*types.GittiModel, tea.Cmd) {
	var stderr bytes.Buffer
	executor.Stderr = io.MultiWriter(os.Stderr, &stderr)

	m.GittiLogger.RegisterNewLog(GitOperationOpsTypeForLogging, strings.Join(executor.Args, " "), logging.INFO, "", true)
	return m, tea.ExecProcess(executor, func(err error) tea.Msg {
		cleanUpFunc()
		return buildSigningFinishedMsg(GitOperationOpsTypeForLogging, err, sanitizeGitSigningStderr(strings.TrimSpace(stderr.String())))
	})
}

var (
	ansiEscapePattern     *regexp.Regexp
	ansiEscapePatternOnce sync.Once
)

// ------------------------------------
//
//	Lazily initialize and return the compiled regex for ANSI escape sequence stripping.
//
// ------------------------------------
func getAnsiEscapePattern() *regexp.Regexp {
	ansiEscapePatternOnce.Do(func() {
		ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	})
	return ansiEscapePattern
}

// ------------------------------------
//
//	Normalize git signing stderr for safe TUI rendering. Strips ANSI escapes,
//	converts CR/CRLF to LF, removes null bytes, and compresses repeated blank lines.
//
// ------------------------------------
func sanitizeGitSigningStderr(raw string) string {
	if raw == "" {
		return ""
	}
	raw = getAnsiEscapePattern().ReplaceAllString(raw, "")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	raw = strings.ReplaceAll(raw, "\x00", "")

	lines := strings.Split(raw, "\n")
	cleaned := make([]string, 0, len(lines))
	prevEmpty := false
	for _, line := range lines {
		line = strings.TrimRight(line, " \t")
		isEmpty := strings.TrimSpace(line) == ""
		if isEmpty {
			if prevEmpty {
				continue
			}
			prevEmpty = true
			cleaned = append(cleaned, "")
			continue
		}
		prevEmpty = false
		cleaned = append(cleaned, line)
	}

	return strings.TrimSpace(strings.Join(cleaned, "\n"))
}

// ------------------------------------
//
//	Build a GitOperationRequiredSigningFinishedMsg, appending stderr to the error
//	if present. Used by both signing functions to consolidate error-building logic.
//
// ------------------------------------
func buildSigningFinishedMsg(opsType string, err error, stderrStr string) types.GitOperationRequiredSigningFinishedMsg {
	if stderrStr != "" && err != nil {
		err = fmt.Errorf("%w\n\n%s", err, stderrStr)
	}
	return types.GitOperationRequiredSigningFinishedMsg{
		GitOperationOpsTypeForLogging: opsType,
		Err:                           err,
	}
}

// ------------------------------------
//
//	Clear the active popup after a GPG-signing operation completes. Hides the
//	popup, exits typing mode, and resets PopUpModel and PopUpType to their
//	no-popup defaults.
//
// ------------------------------------
func ResetPopUpModelStateForGitSigningOps(m *types.GittiModel) {
	m.ShowPopUp.Store(false)
	m.IsTyping.Store(false)
	m.PopUpModel = nil
	m.PopUpType = constant.NoPopUp
}
