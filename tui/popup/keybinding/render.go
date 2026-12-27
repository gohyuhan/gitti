package keybinding

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/style"
	"github.com/gohyuhan/gitti/tui/textview"
	"github.com/gohyuhan/gitti/tui/types"
	"github.com/gohyuhan/gitti/tui/utils"
)

// ------------------------------------
//
//	Render the popup at 80% of the size of the terminal, but not below a minimum. The text is
//	wrapped again when the width changes.
//
// ------------------------------------
func (popUp *KeybindingAndFeatureInstructionsPopUpModel) Render(m *types.GittiModel) string {
	height := max(constant.PopUpGlobalKeyBindingViewPortHeight, int(float64(m.Height)*0.8))
	width := utils.PopUpWidth(m) - 4
	text := &popUp.GlobalKeyBindingViewport
	text.SetHeight(height)
	if width != text.Width() {
		text.SetWidth(width)
		text.SetContent(popUp.text(width))
		textview.RefreshSearch(m, text)
	}
	return style.KeyBindingPopUpStyle.Render(utils.PopUpPart(m, text))
}

// ------------------------------------
//
//	Return the text of the popup in lines of at most width cells: the keys of the panel, the keys
//	that work everywhere, and the features with their steps
//
// ------------------------------------
func (popUp *KeybindingAndFeatureInstructionsPopUpModel) text(width int) string {
	const sectionEnd = "\n\n\n"
	var text strings.Builder
	text.WriteRune('\n')
	if popUp.PanelKeys != nil {
		writeKeys(&text, popUp.PanelKeys, width)
		text.WriteString(sectionEnd)
	}
	writeKeys(&text, i18n.LANGUAGEMAPPING.GlobalKeyBinding, width)
	text.WriteString(sectionEnd)
	writeFeatures(&text, width)
	text.WriteString(sectionEnd)
	return text.String()
}

// ------------------------------------
//
//	Return the key instructions of the focused panel, nil if it has none
//
// ------------------------------------
func keysOfFocusedPanel(m *types.GittiModel) []i18n.KeyBindingMappingFormat {
	switch m.CurrentSelectedComponent {
	case constant.LocalBranchOrTagOrRemoteOrWorktreeComponentPanel:
		switch m.CurrentLocalBranchOrTagOrRemoteOrWorktreeComponentShowing {
		case constant.SHOW_LOCAL_BRANCH:
			return i18n.LANGUAGEMAPPING.LocalBranchComponentKeyBinding
		case constant.SHOW_TAG:
			return i18n.LANGUAGEMAPPING.TagComponentKeyBinding
		case constant.SHOW_REMOTE:
			return i18n.LANGUAGEMAPPING.RemoteComponentKeyBinding
		case constant.SHOW_WORKTREE:
			return i18n.LANGUAGEMAPPING.WorktreeComponentKeyBinding
		}
	case constant.ModifiedFilesComponentPanel:
		return i18n.LANGUAGEMAPPING.ModifiedFilesComponentKeyBinding
	case constant.CommitLogOrRefLogComponentPanel:
		switch m.CurrentCommitLogOrRefLogComponentShowing {
		case constant.SHOW_COMMITLOG:
			return i18n.LANGUAGEMAPPING.CommitLogComponentKeyBinding
		case constant.SHOW_REFLOG:
			return i18n.LANGUAGEMAPPING.RefLogComponentKeyBinding
		}
	case constant.CommitFilesComponentPanel:
		return i18n.LANGUAGEMAPPING.CommitFilesComponentKeyBinding
	case constant.StashComponentPanel:
		return i18n.LANGUAGEMAPPING.StashComponentKeyBinding
	case constant.DetailComponentPanel, constant.DetailComponentPanelTwo:
		return i18n.LANGUAGEMAPPING.DetailComponentKeyBinding
	case constant.LogComponentPanel:
		return i18n.LANGUAGEMAPPING.LogComponentKeyBinding
	}
	return nil
}

// ------------------------------------
//
//	Write one key per line, with what the keys do in a column of its own
//
// ------------------------------------
func writeKeys(text *strings.Builder, keys []i18n.KeyBindingMappingFormat, width int) {
	column := 0
	for _, key := range keys {
		column = max(column, ansi.StringWidth(key.KeyBindingLine))
	}
	indent := strings.Repeat(" ", column+3)
	for _, key := range keys {
		pad := strings.Repeat(" ", column-ansi.StringWidth(key.KeyBindingLine)+2)
		switch key.LineType {
		case i18n.TITLE:
			write(text, " "+key.KeyBindingLine+pad, indent, key.TitleOrInfoLine, style.KeyBindingAndFeatureInstructionsTitleLineStyle.Render, width)
		case i18n.INFO:
			write(text, " "+style.KeyBindingKeyMappingInfoStyle.Render(key.KeyBindingLine)+pad, indent, key.TitleOrInfoLine, nil, width)
		case i18n.WARN:
			write(text, " "+style.KeyBindingKeyMappingInfoStyle.Render(key.KeyBindingLine), " ", key.TitleOrInfoLine, style.KeyBindingAndFeatureInstructionsWarnStyle.Render, width)
		}
	}
}

func writeFeatures(text *strings.Builder, width int) {
	for _, feature := range i18n.LANGUAGEMAPPING.FeatureInstructions {
		lines := strings.Join(feature.InstructionLines, " ")
		switch feature.LineType {
		case i18n.TITLE:
			write(text, " "+feature.Feature+"       ", " ", lines, style.KeyBindingAndFeatureInstructionsTitleLineStyle.Render, width)
		case i18n.INFO:
			write(text, " ", " ", "// "+feature.Feature+" //", style.FeatureInfoLineStyle.Bold(true).Render, width)
			for _, line := range feature.InstructionLines {
				write(text, "   ", "      ", line, nil, width)
			}
			text.WriteRune('\n')
		case i18n.WARN:
			write(text, " "+style.FeatureInfoLineStyle.Render(feature.Feature), " ", lines, style.KeyBindingAndFeatureInstructionsWarnStyle.Render, width)
		}
	}
}

// ------------------------------------
//
//	Write content after start, on as many lines as it needs. The lines after the first begin with
//	indent.
//
// ------------------------------------
func write(text *strings.Builder, start string, indent string, content string, render func(...string) string, width int) {
	room := max(10, width-max(ansi.StringWidth(start), ansi.StringWidth(indent))-1)
	for i, line := range strings.Split(ansi.Wrap(content, room, ""), "\n") {
		if i > 0 {
			start = indent
		}
		if render != nil {
			line = render(line)
		}
		text.WriteString(start)
		text.WriteString(line)
		text.WriteRune('\n')
	}
}

func (popUp *KeybindingAndFeatureInstructionsPopUpModel) Hints() []string {
	return i18n.LANGUAGEMAPPING.KeyBindingForKeybindingAndFeatureInstructionsPopUp
}
