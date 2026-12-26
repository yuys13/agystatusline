package renderer

import (
	"strings"
	"testing"

	"github.com/yuys13/agystatusline/types"
	"github.com/yuys13/agystatusline/widgets"
)

func hasBalancedOsc8(s string) bool {
	opened := false
	for idx := 0; idx < len(s); {
		if esc, ok := parseEscape(s, idx); ok {
			if esc.isOsc8 {
				opened = !esc.isClose
			}
			idx = esc.nextIndex
			continue
		}
		idx++
	}
	return !opened
}

func FuzzTruncateStyledText(f *testing.F) {
	seeds := []struct {
		text     string
		maxWidth int
	}{
		{"Hello World", 8},
		{"Hello", -1},
		{"Hello", 0},
		{"Hello", 1},
		{"Hello", 2},
		{"Hello", 3},
		{"\x1b[31mHello World\x1b[0m", 8},
		{"\x1b[38:2:255:128:64mTruecolor\x1b[0m", 6},
		{RenderOsc8Link("https://example.com/very/long/path", "LongHyperlinkLabelText"), 10},
		{"\x1b]8;;https://example.org/path\x07LabelText\x1b]8;;\x07", 6},
		{"\x1b]8;;https://example.net/api;\x1b\\Semicolon\x1b]8;;\x1b\\", 8},
		{"あいうえお かきくけこ", 7},
		{"🚀ステータスライン表示テスト😀", 10},
		{"\x1b[1;34m\x1b]8;;https://example.com\x1b\\リンク: \x1b[32mOK\x1b[0m\x1b]8;;\x1b\\", 8},
		{"\x1b]8;;https://example.org/unterminated", 5},
		{"\x1b[31mUnterminatedCSI", 5},
		{"\x1bあいう", 4},
		{"\u009b31mHello World\u009b0m", 8},
		{"\xff\xfeHello World", 8},
		{"⚠️警告テスト❤️", 7},
		{"fix/⚠️-warning", 8},
		{"👨‍👩‍👧‍👦family", 7},
	}
	for _, s := range seeds {
		f.Add(s.text, s.maxWidth)
	}

	f.Fuzz(func(t *testing.T, text string, maxWidth int) {
		got := TruncateStyledText(text, maxWidth)

		if maxWidth <= 0 {
			if got != "" {
				t.Fatalf("TruncateStyledText(%q, %d) = %q, want empty string", text, maxWidth, got)
			}
			return
		}

		visWidth := GetVisibleWidth(got)
		if visWidth > maxWidth {
			t.Fatalf("TruncateStyledText(%q, %d) visible width = %d > %d (got=%q)", text, maxWidth, visWidth, maxWidth, got)
		}

		inputWidth := GetVisibleWidth(text)
		if inputWidth <= maxWidth && got != text {
			t.Fatalf("TruncateStyledText(%q, %d) modified non-truncated input (inputWidth=%d, got=%q)", text, maxWidth, inputWidth, got)
		}

		s1 := StripAnsi(got)
		s2 := StripAnsi(s1)
		if s1 != s2 {
			t.Fatalf("StripAnsi not idempotent on %q: s1=%q, s2=%q", got, s1, s2)
		}

		if inputWidth > maxWidth && maxWidth > 3 {
			if !strings.HasSuffix(got, "\x1b[0m") {
				t.Fatalf("TruncateStyledText(%q, %d) truncated without SGR reset suffix: %q", text, maxWidth, got)
			}
			if !hasBalancedOsc8(got) {
				t.Fatalf("TruncateStyledText(%q, %d) left unclosed OSC 8 hyperlink: %q", text, maxWidth, got)
			}
			if !strings.HasSuffix(s1, "...") {
				t.Fatalf("TruncateStyledText(%q, %d) stripped output missing ellipsis suffix: %q", text, maxWidth, s1)
			}
			prefix := strings.TrimSuffix(s1, "...")
			if !strings.HasPrefix(StripAnsi(text), prefix) {
				t.Fatalf("TruncateStyledText(%q, %d) stripped prefix %q is not a prefix of %q", text, maxWidth, prefix, StripAnsi(text))
			}
		}
	})
}

func FuzzApplyColors(f *testing.F) {
	f.Add("Hello World", uint8(0), uint8(0))
	f.Add("\x1b[1mHi\x1b[0m!", uint8(1), uint8(2))
	f.Add(RenderOsc8Link("https://example.com/p", "リンク"), uint8(0), uint8(1))
	f.Add("A👨‍👩‍👧‍👦⚠️B", uint8(0), uint8(2))
	f.Add("\x1b]8;;https://example.org\x07OK\x1b]8;;\x07", uint8(2), uint8(2))
	f.Add("", uint8(0), uint8(0))

	colorSpecs := []string{
		"gradient:red,blue",
		"gradient:hex:FF0000,hex:00FF00,hex:0000FF",
		"gradient:hex:123456",
		"hex:112233",
		"hex:-10000",
		"ansi256:208",
		"brightCyan",
		"",
	}
	levels := []string{"ansi16", "ansi256", "truecolor"}

	f.Fuzz(func(t *testing.T, text string, colorIdx uint8, levelIdx uint8) {
		fg := colorSpecs[int(colorIdx)%len(colorSpecs)]
		level := levels[int(levelIdx)%len(levels)]
		got := ApplyColors(text, fg, "", nil, level, nil)

		if gotPlain, wantPlain := StripAnsi(got), StripAnsi(text); gotPlain != wantPlain {
			t.Fatalf("ApplyColors(%q, %q, %q) altered visible text: got=%q want=%q (raw=%q)", text, fg, level, gotPlain, wantPlain, got)
		}
		if gotW, wantW := GetVisibleWidth(got), GetVisibleWidth(text); gotW != wantW {
			t.Fatalf("ApplyColors(%q, %q, %q) altered visible width: got=%d want=%d", text, fg, level, gotW, wantW)
		}
	})
}

func FuzzRenderStatusLines(f *testing.F) {
	widgets.RegisterAll()
	themes := []string{"nord", "nord-aurora", "monokai", "solarized", "minimal", "dracula", "catppuccin", "gruvbox", "onedark", "tokyonight", "custom", ""}
	seps := []string{"", "\uE0B0", "\uE0B4", " | ", "♦"}

	f.Add(uint8(0), uint8(1), true, 40, "Gemini 2.5 Pro", true)
	f.Add(uint8(1), uint8(2), false, 20, "日本語モデル", false)
	f.Add(uint8(10), uint8(3), true, 0, "", true)
	f.Add(uint8(5), uint8(3), true, 8, "🚀", false)

	f.Fuzz(func(t *testing.T, themeIdx uint8, colorLevel uint8, powerline bool, termWidth int, modelName string, emptyWidgets bool) {
		if termWidth > 500 {
			termWidth = 500
		}
		if termWidth < -10 {
			termWidth = -10
		}
		s := types.DefaultSettings()
		s.Powerline.Enabled = powerline
		s.Powerline.Theme = themes[int(themeIdx)%len(themes)]
		s.Powerline.Separator = seps[int(colorLevel)%len(seps)]
		s.Powerline.StartCaps = seps[int(themeIdx)%len(seps)]
		s.Powerline.EndCaps = seps[(int(themeIdx)+1)%len(seps)]
		s.General.ColorLevel = int(colorLevel % 4)
		s.General.Separator = seps[int(themeIdx)%len(seps)]

		var ctx types.RenderContext
		ctx.TerminalWidth = &termWidth
		if emptyWidgets {
			s.Lines = [][]types.WidgetItem{{{Type: "quota", Key: "missing"}, {Type: "separator"}, {Type: "flex-separator"}}}
		} else {
			s.Lines = [][]types.WidgetItem{{{Type: "model"}, {Type: "custom-text", Text: modelName}, {Type: "separator"}}}
			ctx.Data = types.StatusJSON{Model: types.ModelInfo{DisplayName: modelName}}
		}

		lines := RenderStatusLines(s, ctx)
		if len(lines) != len(s.Lines) {
			t.Fatalf("RenderStatusLines returned %d lines, want %d", len(lines), len(s.Lines))
		}
		for _, line := range lines {
			s1 := StripAnsi(line)
			if s2 := StripAnsi(s1); s1 != s2 {
				t.Fatalf("StripAnsi not idempotent on rendered line %q", line)
			}
			if emptyWidgets && line != "" {
				t.Fatalf("expected empty line when all widgets render empty (no stray separators), got %q", line)
			}
			if termWidth > 0 {
				if w := GetVisibleWidth(line); w > termWidth {
					t.Fatalf("rendered line width %d exceeds termWidth %d (line=%q)", w, termWidth, line)
				}
			}
		}
	})
}
