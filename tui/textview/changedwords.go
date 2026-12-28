package textview

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// a deleted and an added line are two versions of one line when they share this part of their text
	minCommonPercent = 40

	// Bounds of the work for one diff. Over them, lines are paired by their place in the change, and
	// everything between the first and the last difference of a line counts as changed.
	maxLinePairs   = 2_500
	maxTokenPairs  = 40_000
	maxLineLength  = 2_000 // a longer line, e.g. of a minified file, is not compared
	startHighlight = "\x1b[7m"
	endHighlight   = "\x1b[27m"
)

// span is a range of bytes of a line without its colors
type span struct{ start, end int }

// changedLine is a line of a diff that starts with "+" or "-"
type changedLine struct {
	index  int     // in the diff
	tokens []token // the words, and the single characters between them
	length int     // of the text without spaces
}

// token is the index of a word in a vocabulary. Equal words have the same one.
type token int32

type vocabulary struct {
	tokens  map[string]token
	words   []string
	lengths []int // in characters, 0 for a space
	counts  []int // for sharedLength, all 0 between two calls of pairLines
}

// ------------------------------------
//
//	Highlight the words that differ between the deleted and the added version of a line. lines is
//	what git printed for a diff or a commit, and stays as it is.
//
// ------------------------------------
func HighlightChangedWords(lines []string) []string {
	var highlighted []string
	var deleted, added []int
	words := &vocabulary{tokens: map[string]token{}}
	compareBlock := func() {
		if len(deleted) > 0 && len(added) > 0 {
			if highlighted == nil {
				highlighted = slices.Clone(lines)
			}
			words.highlightBlock(highlighted, deleted, added)
		}
		deleted, added = deleted[:0], added[:0]
	}

	isInHunk := false
	for i, line := range lines {
		text := skipColors(line)
		switch sign := text[:min(1, len(text))]; {
		case strings.HasPrefix(text, "@@ "):
			compareBlock()
			isInHunk = true
		case !isInHunk:
		case sign == "-":
			if len(added) > 0 {
				compareBlock()
			}
			deleted = append(deleted, i)
		case sign == "+":
			added = append(added, i)
		case sign == "\\": // "\ No newline at end of file"
		default:
			compareBlock()
			isInHunk = sign == " " || sign == ""
		}
	}
	compareBlock()
	if highlighted == nil {
		return lines
	}
	return highlighted
}

func (words *vocabulary) highlightBlock(lines []string, deleted []int, added []int) {
	oldLines, newLines := words.tokenize(lines, deleted), words.tokenize(lines, added)
	for _, pair := range words.pairLines(oldLines, newLines) {
		oldLine, newLine := oldLines[pair[0]], newLines[pair[1]]
		oldSpans, newSpans, common := words.compareTokens(oldLine.tokens, newLine.tokens)
		if !isSimilar(common, oldLine, newLine) {
			continue
		}
		lines[oldLine.index] = highlightSpans(lines[oldLine.index], oldSpans)
		lines[newLine.index] = highlightSpans(lines[newLine.index], newSpans)
	}
}

func isSimilar(common int, a changedLine, b changedLine) bool {
	return common > 0 && 200*common >= minCommonPercent*(a.length+b.length)
}

// ------------------------------------
//
//	Return the pairs of a deleted and an added line that share the most text. Pairs never cross.
//
// ------------------------------------
func (words *vocabulary) pairLines(deleted []changedLine, added []changedLine) (pairs [][2]int) {
	if len(deleted)*len(added) > maxLinePairs {
		for i := range min(len(deleted), len(added)) {
			pairs = append(pairs, [2]int{i, i})
		}
		return pairs
	}

	// best[i][j] is the most text that the lines from deleted[i] and added[j] on can share
	common := make([][]int, len(deleted))
	best := make([][]int, len(deleted)+1)
	best[len(deleted)] = make([]int, len(added)+1)
	for i := len(deleted) - 1; i >= 0; i-- {
		common[i], best[i] = make([]int, len(added)), make([]int, len(added)+1)
		for _, word := range deleted[i].tokens {
			words.counts[word]++
		}
		for j := len(added) - 1; j >= 0; j-- {
			if isSimilar(min(deleted[i].length, added[j].length), deleted[i], added[j]) {
				if shared := words.sharedLength(added[j].tokens); isSimilar(shared, deleted[i], added[j]) {
					common[i][j] = shared
				}
			}
			best[i][j] = max(best[i+1][j], best[i][j+1], best[i+1][j+1]+common[i][j])
		}
		for _, word := range deleted[i].tokens {
			words.counts[word]--
		}
	}
	for i, j := 0, 0; i < len(deleted) && j < len(added); {
		switch {
		case common[i][j] > 0 && best[i][j] == best[i+1][j+1]+common[i][j]:
			pairs = append(pairs, [2]int{i, j})
			i, j = i+1, j+1
		case best[i][j] == best[i+1][j]:
			i++
		default:
			j++
		}
	}
	return pairs
}

// ------------------------------------
//
//	Return how much text of the line that is counted in v.counts is in tokens too, wherever it
//	stands
//
// ------------------------------------
func (words *vocabulary) sharedLength(tokens []token) (length int) {
	for _, word := range tokens {
		if words.counts[word] > 0 {
			length += words.lengths[word]
		}
		words.counts[word]--
	}
	for _, word := range tokens {
		words.counts[word]++
	}
	return length
}

// ------------------------------------
//
//	Return the spans of two lines that differ, and the length of the text that does not
//
// ------------------------------------
func (words *vocabulary) compareTokens(a []token, b []token) (inA []span, inB []span, common int) {
	start := 0
	for start < min(len(a), len(b)) && a[start] == b[start] {
		common += words.lengths[a[start]]
		start++
	}
	endA, endB := len(a), len(b)
	for endA > start && endB > start && a[endA-1] == b[endB-1] {
		endA, endB = endA-1, endB-1
		common += words.lengths[a[endA]]
	}

	isKeptInA, isKeptInB := make([]bool, len(a)), make([]bool, len(b))
	for i := range a {
		isKeptInA[i] = i < start || i >= endA
	}
	for i := range b {
		isKeptInB[i] = i < start || i >= endB
	}
	if rows, columns := endA-start, endB-start; rows*columns <= maxTokenPairs {
		// longest[i][j] is the most text that a[start+i:endA] and b[start+j:endB] have in common, in
		// the same order. Spaces count a little, so that they are kept too.
		weight := func(word token) int { return 1 + 1000*words.lengths[word] }
		longest := make([][]int, rows+1)
		for i := range longest {
			longest[i] = make([]int, columns+1)
		}
		for i := rows - 1; i >= 0; i-- {
			for j := columns - 1; j >= 0; j-- {
				longest[i][j] = max(longest[i+1][j], longest[i][j+1])
				if a[start+i] == b[start+j] {
					longest[i][j] = max(longest[i][j], longest[i+1][j+1]+weight(a[start+i]))
				}
			}
		}
		for i, j := 0, 0; i < rows && j < columns; {
			switch {
			case a[start+i] == b[start+j] && longest[i][j] == longest[i+1][j+1]+weight(a[start+i]):
				isKeptInA[start+i], isKeptInB[start+j] = true, true
				common += words.lengths[a[start+i]]
				i, j = i+1, j+1
			case longest[i][j] == longest[i+1][j]:
				i++
			default:
				j++
			}
		}
	}
	return words.changedSpans(a, isKeptInA), words.changedSpans(b, isKeptInB), common
}

// ------------------------------------
//
//	Return the spans of the tokens that are not kept. Spaces between two of them belong to them.
//
// ------------------------------------
func (words *vocabulary) changedSpans(tokens []token, isKept []bool) (spans []span) {
	offset, isOnlySpace := 0, false // since the last span
	for i, word := range tokens {
		end := offset + len(words.words[word])
		switch {
		case isKept[i]:
			isOnlySpace = isOnlySpace && words.lengths[word] == 0
		case isOnlySpace:
			spans[len(spans)-1].end = end
		default:
			spans = append(spans, span{offset, end})
			isOnlySpace = true
		}
		offset = end
	}
	return spans
}

func (words *vocabulary) tokenize(lines []string, indexes []int) []changedLine {
	result := make([]changedLine, len(indexes))
	for i, index := range indexes {
		result[i].index = index
		if len(lines[index]) > maxLineLength {
			continue
		}
		text := strings.TrimSuffix(withoutColors(lines[index])[1:], "\r")
		if strings.ContainsRune(text, '\x1b') {
			continue // the file itself has escape sequences, which must stay whole
		}
		for text != "" {
			end := strings.IndexFunc(text, func(r rune) bool { return !isWordRune(r) })
			switch {
			case end < 0:
				end = len(text)
			case end == 0:
				_, end = utf8.DecodeRuneInString(text)
			}
			word := words.token(text[:end])
			result[i].tokens = append(result[i].tokens, word)
			result[i].length += words.lengths[word]
			text = text[end:]
		}
	}
	return result
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsDigit(r) || unicode.IsMark(r) ||
		unicode.IsLetter(r) && !unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

func (words *vocabulary) token(word string) token {
	known, ok := words.tokens[word]
	if !ok {
		length := utf8.RuneCountInString(word)
		if r, _ := utf8.DecodeRuneInString(word); unicode.IsSpace(r) {
			length = 0
		}
		known = token(len(words.words))
		words.tokens[word] = known
		words.words, words.lengths, words.counts = append(words.words, word), append(words.lengths, length), append(words.counts, 0)
	}
	return known
}

// ------------------------------------
//
//	Highlight spans of the text behind the sign of a line, which has the colors of git
//
// ------------------------------------
func highlightSpans(line string, spans []span) string {
	var result strings.Builder
	offset := -1 // in the text, which starts behind the sign
	isOn, isUnknown := false, false
	for line != "" {
		if length := colorLength(line); length > 0 {
			result.WriteString(line[:length])
			isUnknown = isOn // a reset ends the highlight
			line = line[length:]
			continue
		}
		if len(spans) > 0 && offset == spans[0].end {
			spans = spans[1:]
		}
		isChanged := len(spans) > 0 && offset >= spans[0].start
		switch {
		case isChanged && (!isOn || isUnknown):
			result.WriteString(startHighlight)
		case !isChanged && isOn:
			result.WriteString(endHighlight)
		}
		isOn, isUnknown = isChanged, false
		result.WriteByte(line[0])
		line = line[1:]
		offset++
	}
	if isOn {
		result.WriteString(endHighlight)
	}
	return result.String()
}

// ------------------------------------
//
//	Return the length of the color sequence, e.g. "\x1b[32m", at the start of a text
//
// ------------------------------------
func colorLength(text string) int {
	if !strings.HasPrefix(text, "\x1b[") {
		return 0
	}
	parameters := strings.TrimLeft(text[2:], "0123456789;:")
	if !strings.HasPrefix(parameters, "m") {
		return 0
	}
	return len(text) - len(parameters) + 1
}

func skipColors(text string) string {
	for length := colorLength(text); length > 0; length = colorLength(text) {
		text = text[length:]
	}
	return text
}

func withoutColors(text string) string {
	var result strings.Builder
	for text != "" {
		text = skipColors(text)
		end := 1 + strings.IndexByte(text[min(1, len(text)):], '\x1b')
		if end == 0 {
			end = len(text)
		}
		result.WriteString(text[:end])
		text = text[end:]
	}
	return result.String()
}
