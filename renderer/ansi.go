package renderer

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// ansiRegexp matches ANSI escape sequences including CSI, OSC (even unterminated at EOF), and 2-byte escape codes.
var ansiRegexp = regexp.MustCompile(`\x1b\][0-9]*;.*?(?:\x07|\x1b\\|$)|[\x1b\x9b][[()#;?]*[0-9;:.]*[@-~]|\x1b[A-Za-z0-9=><]`)

// StripAnsi removes ANSI escape sequences from a string.
func StripAnsi(str string) string {
	for {
		cleaned := ansiRegexp.ReplaceAllString(str, "")
		if cleaned == str {
			return cleaned
		}
		str = cleaned
	}
}

// GetVisibleWidth returns the visible width of a string in terminal cells,
// ignoring ANSI codes and taking double-width characters into account.
func GetVisibleWidth(str string) int {
	clean := StripAnsi(str)
	return runewidth.StringWidth(clean)
}

// RenderOsc8Link generates an OSC 8 terminal hyperlink.
func RenderOsc8Link(url, text string) string {
	return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}

type parsedEscape struct {
	nextIndex int
	sequence  string
	isOsc8    bool
	isClose   bool
}

func isOsc8Sequence(body string) (bool, bool) {
	if !strings.HasPrefix(body, "8;") {
		return false, false
	}
	rest := body[2:]
	if _, after, ok := strings.Cut(rest, ";"); ok {
		return true, after == ""
	}
	return true, true
}

func parseEscape(text string, index int) (parsedEscape, bool) {
	if index >= len(text) {
		return parsedEscape{}, false
	}
	rest := text[index:]
	if rest[0] != '\x1b' && !strings.HasPrefix(rest, "\u009b") {
		return parsedEscape{}, false
	}

	loc := ansiRegexp.FindStringIndex(rest)
	if loc == nil || loc[0] != 0 || loc[1] == 0 {
		return parsedEscape{}, false
	}

	seq := rest[:loc[1]]
	nextIdx := index + loc[1]

	if strings.HasPrefix(seq, "\x1b]") {
		if strings.HasSuffix(seq, "\x07") {
			body := seq[2 : len(seq)-1]
			isOsc8, isClose := isOsc8Sequence(body)
			return parsedEscape{nextIndex: nextIdx, sequence: seq, isOsc8: isOsc8, isClose: isClose}, true
		}
		if strings.HasSuffix(seq, "\x1b\\") {
			body := seq[2 : len(seq)-2]
			isOsc8, isClose := isOsc8Sequence(body)
			return parsedEscape{nextIndex: nextIdx, sequence: seq, isOsc8: isOsc8, isClose: isClose}, true
		}
		// Unterminated OSC sequence at EOF
		return parsedEscape{nextIndex: nextIdx, sequence: seq}, true
	}

	return parsedEscape{nextIndex: nextIdx, sequence: seq}, true
}

// TruncateStyledText truncates styled terminal text preserving ANSI sequences.
func TruncateStyledText(text string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if GetVisibleWidth(text) <= maxWidth {
		return text
	}

	ellipsis := "..."
	ellipsisWidth := GetVisibleWidth(ellipsis)
	if maxWidth <= ellipsisWidth {
		return strings.Repeat(".", maxWidth)
	}

	targetWidth := maxWidth - ellipsisWidth
	var output strings.Builder
	currentWidth := 0
	didTruncate := false
	osc8Opened := false

	for idx := 0; idx < len(text); {
		if esc, ok := parseEscape(text, idx); ok {
			output.WriteString(esc.sequence)
			if esc.isOsc8 {
				osc8Opened = !esc.isClose
			}
			idx = esc.nextIndex
			continue
		}

		r, size := utf8.DecodeRuneInString(text[idx:])
		width := runewidth.RuneWidth(r)

		if currentWidth+width > targetWidth {
			didTruncate = true
			break
		}

		output.WriteString(text[idx : idx+size])
		currentWidth += width
		idx += size
	}

	if !didTruncate {
		return text
	}

	if osc8Opened {
		output.WriteString("\x1b]8;;\x1b\\")
	}

	output.WriteString(ellipsis)
	output.WriteString("\x1b[0m")
	return output.String()
}
