package services

import (
	"github.com/gohyuhan/gitti/logging"
	"github.com/gohyuhan/gitti/tui/motion"
	"github.com/gohyuhan/gitti/tui/types"
)

// ------------------------------------
//
//	Tell the result of an action in the log, and for a short time in the hint line
//
// ------------------------------------
func Inform(m *types.GittiModel, operation string, text string) {
	m.GittiLogger.RegisterNewLog(operation, text, logging.INFO, "", false)
	motion.Notify(m, text, false)
}

func Warn(m *types.GittiModel, operation string, text string) {
	m.GittiLogger.RegisterNewLog(operation, "", logging.WARN, text, false)
	motion.Notify(m, text, true)
}
