package utils

import (
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestKeepColorsOnly(t *testing.T) {
	for _, test := range []struct{ name, text, want string }{
		{"plain", "one\ttwo\nthree é 日本 🚀", "one\ttwo\nthree é 日本 🚀"},
		{"colors", "\x1b[1;32mok\x1b[m \x1b[38:2::1:2:3mx\x1b[0m", "\x1b[1;32mok\x1b[m \x1b[38:2::1:2:3mx\x1b[0m"},
		{"clear and move", "a\x1b[2J\x1b[1;1Hb\x1b[?25lc", "abc"},
		{"keyboard mode that ends with m", "a\x1b[>4;1mb\x1b[1 mc", "abc"},
		{"title", "a\x1b]0;title\x07b\x1b]2;title\x1b\\c", "abc"},
		{"clipboard", "a\x1b]52;c;ZXZpbA==\x07b", "ab"},
		{"hyperlink", "see \x1b]8;;https://example.com\x1b\\this\x1b]8;;\x1b\\ link", "see this link"},
		{"device, application, privacy and start strings", "a\x1bPq#0\x1b\\b\x1b_G\x1b\\c\x1b^x\x1b\\d\x1bXy\x1b\\e", "abcde"},
		{"one character forms", "a\u0090q\u009cb\u009d0;t\x07c\u009b2Jd\u0085e", "abcde"},
		{"one character color", "a\u009b32mb", "ab"},
		{"not closed", "a\x1bPhidden", "ahidden"},
		{"closed in the next line", "a\x1bPone\ntwo\x1b\\b", "aone\ntwob"},
		{"reset and character set", "a\x1bcb\x1b(Bc\x1b7d", "abcd"},
		{"escape at the end", "a\x1b", "a"},
		{"escape before a line break", "a\x1b\nb\x1b[1\nc", "a\nb\nc"},
		{"escape before a sequence", "a\x1b\x1b[2Jb", "ab"},
		{"control characters", "a\rb\x08c\x00d\x7fe\x07", "abcde"},
		{"bytes that are no UTF-8", "a\xe9b\x90c\xc2", "a\xe9b\uFFFDc\xc2"},
		{"no sequence from the rest", "\x1b\x07[2J \x1b\x1b\x00]0;t\x07", "[2J ]0;t"},
	} {
		if got := KeepColorsOnly(test.text); got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}

// Any text: only colors are left, the lines stay, and a second time changes nothing.
func TestKeepColorsOnlyOfRandomText(t *testing.T) {
	pieces := []string{
		"\x1b", "\x1b", "[", "]", "P", "X", "^", "_", "\\", "\x07", "\n", "\t", "\r", "\x00", "m", "1", ";", "?", ">", " ", "J", "c", "(",
		"\u0090", "\u009b", "\u009c", "\u009d", "\xc2", "\x90", "\x9b", "é", "日", "text", "\x1b[32m", "\x1b\\", "\x7f",
	}
	color := regexp.MustCompile("\x1b\\[[0-9:;]*m")
	random := rand.New(rand.NewPCG(1, 2))
	for range 200_000 {
		var text strings.Builder
		for range 1 + random.IntN(12) {
			text.WriteString(pieces[random.IntN(len(pieces))])
		}
		got := KeepColorsOnly(text.String())
		if strings.Count(got, "\n") != strings.Count(text.String(), "\n") {
			t.Fatalf("%q lost a line: %q", text.String(), got)
		}
		if again := KeepColorsOnly(got); again != got {
			t.Fatalf("%q became %q and then %q", text.String(), got, again)
		}
		for rest := color.ReplaceAllString(got, ""); rest != ""; {
			character, size := utf8.DecodeRuneInString(rest)
			isRawControl := character == utf8.RuneError && size == 1 && rest[0] >= 0x80 && rest[0] < 0xa0
			if isRawControl || character < ' ' && character != '\n' && character != '\t' || character >= 0x7f && character < 0xa0 {
				t.Fatalf("%q still has a control character: %q", text.String(), got)
			}
			rest = rest[size:]
		}
	}
}

func TestKeepColorsOnlyOfALongLine(t *testing.T) {
	start := time.Now()
	KeepColorsOnly(strings.Repeat("\x1bP", 1_000_000))
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("took %s", took)
	}
}

func BenchmarkKeepColorsOnly(b *testing.B) {
	text := strings.Repeat("\x1b[32m+\x1b[m\x1b[32mfunc main() { fmt.Println(1) }\x1b[m\n", 1000)
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		KeepColorsOnly(text)
	}
}
