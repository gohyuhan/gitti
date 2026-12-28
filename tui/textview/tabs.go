package textview

import "strings"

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
