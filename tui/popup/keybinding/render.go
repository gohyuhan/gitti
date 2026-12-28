package keybinding

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/gohyuhan/gitti/i18n"
	"github.com/gohyuhan/gitti/tui/constant"
	"github.com/gohyuhan/gitti/tui/keymap"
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
		textview.SetText(m, text, popUp.text(width))
	}
	return style.KeyBindingPopUpStyle.Render(utils.PopUpPart(m, text))
}

// ------------------------------------
//
//	Return the text of the popup in lines of at most width cells: the keys and the features with
//	their steps
//
// ------------------------------------
func (popUp *KeybindingAndFeatureInstructionsPopUpModel) text(width int) string {
	const sectionEnd = "\n\n\n"
	var text strings.Builder
	text.WriteRune('\n')
	column := 0
	for _, section := range popUp.Sections {
		for _, row := range section.Rows {
			column = max(column, ansi.StringWidth(row.Key))
		}
	}
	for _, section := range popUp.Sections {
		writeSection(&text, section, min(column, width/3), width)
		text.WriteString(sectionEnd)
	}
	writeFeatures(&text, width)
	text.WriteString(sectionEnd)
	return text.String()
}

// ------------------------------------
//
//	Write the title and the notes of a section, and one line per row with what its keys do in a
//	column of its own
//
// ------------------------------------
func writeSection(text *strings.Builder, section Section, column int, width int) {
	write(text, " ", " ", section.Title, style.KeyBindingAndFeatureInstructionsTitleLineStyle.Render, width)
	for _, note := range section.Notes {
		write(text, " ", " ", note, style.KeyBindingAndFeatureInstructionsWarnStyle.Render, width)
	}
	text.WriteRune('\n')
	indent := strings.Repeat(" ", column+3)
	for _, row := range section.Rows {
		pad := strings.Repeat(" ", max(0, column-ansi.StringWidth(row.Key))+2)
		write(text, " "+style.KeyBindingKeyMappingInfoStyle.Render(row.Key)+pad, indent, row.Text, nil, width)
	}
}

func writeFeatures(text *strings.Builder, width int) {
	fill := func(line string) string { return keymap.Current.Fill(line, i18n.LANGUAGEMAPPING.KeyNotSet) }
	for _, feature := range i18n.LANGUAGEMAPPING.FeatureInstructions {
		lines := fill(strings.Join(feature.InstructionLines, " "))
		switch feature.LineType {
		case i18n.TITLE:
			write(text, " "+feature.Feature+"       ", " ", lines, style.KeyBindingAndFeatureInstructionsTitleLineStyle.Render, width)
		case i18n.INFO:
			write(text, " ", " ", "// "+feature.Feature+" //", style.FeatureInfoLineStyle.Bold(true).Render, width)
			for _, line := range feature.InstructionLines {
				write(text, "   ", "      ", fill(line), nil, width)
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

func (popUp *KeybindingAndFeatureInstructionsPopUpModel) Hints() []keymap.Hint {
	return []keymap.Hint{keymap.StartSearch.Hint(), keymap.Close.As(i18n.LANGUAGEMAPPING.HintClose)}
}
