package utils

import (
	"strings"
	"unicode/utf8"
)

const escape = 0x1b

// ------------------------------------
//
//	Return text without control characters and escape sequences, except line breaks, tabs and the
//	sequences that set colors. A file, a commit, a hook or a remote can print anything, and a
//	terminal obeys what it is sent. The number of lines stays the same.
//
// ------------------------------------
func KeepColorsOnly(text string) string {
	var kept strings.Builder
	start := 0       // of the text that is not written yet
	unclosedEnd := 0 // no sequence before this index has an end
	for index := 0; index < len(text); {
		character := text[index]
		if character >= ' ' && character < 0x7f || character == '\n' || character == '\t' {
			index++
			continue
		}
		size, replacement := 1, ""
		introducer := 0 // the length of what starts a sequence, its last byte tells the kind
		var kind byte
		switch {
		case character == escape:
			if index+1 < len(text) {
				introducer, kind = 2, text[index+1]
			}
		case character >= utf8.RuneSelf:
			var decoded rune
			decoded, size = utf8.DecodeRuneInString(text[index:])
			switch {
			case size == 2 && decoded < 0xa0:
				introducer, kind = 2, byte(decoded)-0x40 // the one character form of ESC and kind
			case size == 1 && character < 0xa0:
				replacement = string(utf8.RuneError)
			default:
				index += size
				continue
			}
		}
		if introducer > 0 {
			switch {
			case kind == '[':
				var isColor bool
				size, isColor = controlSequence(text[index:])
				if isColor && character == escape {
					index += size
					continue
				}
			case strings.IndexByte("]PX^_", kind) >= 0:
				size = introducer
				if index >= unclosedEnd {
					length, isClosed := stringSequence(text[index:])
					if isClosed {
						size = length
					} else {
						unclosedEnd = index + length
					}
				}
			case character == escape:
				size = shortSequence(text[index:])
			}
		}
		kept.WriteString(text[start:index])
		kept.WriteString(replacement)
		index += size
		start = index
	}
	if start == 0 {
		return text
	}
	kept.WriteString(text[start:])
	return kept.String()
}

// ------------------------------------
//
//	Return the length of a sequence like "ESC [ 1 ; 32 m", and whether it sets colors
//
// ------------------------------------
func controlSequence(text string) (length int, isColor bool) {
	length, isColor = 2, true
	for ; length < len(text) && text[length] >= 0x20 && text[length] <= 0x3f; length++ {
		isColor = isColor && (text[length] >= '0' && text[length] <= ';')
	}
	if length == len(text) || text[length] < 0x40 || text[length] > 0x7e {
		return length, false
	}
	return length + 1, isColor && text[length] == 'm'
}

// ------------------------------------
//
//	Return the length of a sequence that holds a string, like a title or a hyperlink. When it does
//	not end in its line, return the length up to the end of the line.
//
// ------------------------------------
func stringSequence(text string) (length int, isClosed bool) {
	for i := 2; i < len(text); i++ {
		switch text[i] {
		case '\n':
			return i, false
		case 0x07:
			return i + 1, true
		case escape:
			if strings.HasPrefix(text[i:], "\x1b\\") {
				return i + 2, true
			}
		case 0xc2:
			if strings.HasPrefix(text[i:], "\u009c") {
				return i + 2, true
			}
		}
	}
	return len(text), false
}

// ------------------------------------
//
//	Return the length of a sequence like "ESC c" or "ESC ( B", and 1 when ESC starts none
//
// ------------------------------------
func shortSequence(text string) int {
	length := 1
	for length < len(text) && text[length] >= 0x20 && text[length] <= 0x2f {
		length++
	}
	if length == len(text) || text[length] < 0x30 || text[length] > 0x7e {
		return 1
	}
	return length + 1
}
