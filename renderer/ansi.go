package renderer

import (
	"regexp"
	"strings"

	"github.com/clipperhouse/uax29/v2/graphemes"
	"github.com/mattn/go-runewidth"
)

const ansiPattern = `\x1b\][0-9]*;.*?(?:\x07|\x1b\\|$)|[\x1b\x9b][[()#;?]*[0-9;:.]*[@-~]|\x1b[A-Za-z0-9=><]`

// ansiRegexp matches ANSI escape sequences including CSI, OSC (even unterminated at EOF), and 2-byte escape codes.
var ansiRegexp = regexp.MustCompile(ansiPattern)

// ansiPrefixRegexp anchors ansiPattern at the start of the input slice to avoid O(N^2) scanning in parseEscape.
var ansiPrefixRegexp = regexp.MustCompile(`\A(?:` + ansiPattern + `)`)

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

	loc := ansiPrefixRegexp.FindStringIndex(rest)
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
	var plainBuf strings.Builder
	currentWidth := 0
	didTruncate := false
	osc8Opened := false
	afterEscape := false

	for idx := 0; idx < len(text) && !didTruncate; {
		if esc, ok := parseEscape(text, idx); ok {
			output.WriteString(esc.sequence)
			if esc.isOsc8 {
				osc8Opened = !esc.isClose
			}
			idx = esc.nextIndex
			afterEscape = true
			continue
		}

		// Find the end of the current non-escape segment.
		segEnd := len(text)
		for scan := idx + 1; scan < len(text); scan++ {
			if text[scan] == '\x1b' || strings.HasPrefix(text[scan:], "\u009b") {
				if _, ok := parseEscape(text, scan); ok {
					segEnd = scan
					break
				}
			}
		}

		seg := text[idx:segEnd]
		g := graphemes.FromString(seg)
		for g.Next() {
			cluster := g.Value()
			var nextWidth int
			if afterEscape && plainBuf.Len() > 0 {
				nextWidth = runewidth.StringWidth(plainBuf.String() + cluster)
			} else {
				nextWidth = currentWidth + runewidth.StringWidth(cluster)
			}
			afterEscape = false

			if nextWidth > targetWidth {
				didTruncate = true
				break
			}

			output.WriteString(cluster)
			plainBuf.WriteString(cluster)
			currentWidth = nextWidth
		}
		idx = segEnd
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
