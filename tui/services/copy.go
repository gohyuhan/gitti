package services

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/atotto/clipboard"

	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/utils"
)

// StartCopy allows one clipboard write at a time so an earlier write cannot
// finish after a later one and replace the user's most recent selection.
func StartCopy(m *types.GittiModel, value string) (tea.Cmd, bool) {
	if value == "" {
		return nil, false
	}
	if m.CopyInProgress {
		m.GittiLogger.RegisterNewLog(logging.COPY_VALUE_OPS, "", logging.WARN, i18n.LANGUAGEMAPPING.CopyInProgress, false)
		return nil, false
	}
	m.CopyInProgress = true
	return func() tea.Msg {
		return types.CopyFinishedMsg{Value: value, Err: clipboard.WriteAll(value)}
	}, true
}

// ------------------------------------
//
//	Report the end of a copy. The text is also sent to the terminal, which can put it into the
//	clipboard of the user's own computer, when this one has no clipboard or gitti runs over SSH.
//	A terminal never says whether it did.
//
// ------------------------------------
func FinishCopy(m *types.GittiModel, copied types.CopyFinishedMsg) tea.Cmd {
	labels := i18n.LANGUAGEMAPPING
	isRemote := os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != ""
	switch {
	case isRemote:
		m.GittiLogger.RegisterNewLog(logging.COPY_VALUE_OPS, labels.CopySentToTerminal, logging.INFO, "", false)
	case copied.Err != nil:
		reason := fmt.Sprintf(labels.CopyFailed, utils.EscapeControlCharacters(copied.Err.Error()))
		m.GittiLogger.RegisterNewLog(logging.COPY_VALUE_OPS, "", logging.WARN, reason+"\n"+labels.CopySentToTerminal, false)
	default:
		result := fmt.Sprintf(labels.CopySucceeded, utils.EscapeControlCharacters(copied.Value))
		if lines := 1 + strings.Count(copied.Value, "\n"); lines > 1 {
			result = fmt.Sprintf(labels.CopyLinesSucceeded, lines)
		}
		m.GittiLogger.RegisterNewLog(logging.COPY_VALUE_OPS, result, logging.INFO, "", false)
		return nil
	}
	return tea.SetClipboard(copied.Value)
}
