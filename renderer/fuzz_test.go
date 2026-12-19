package renderer

import (
	"strings"
	"testing"
)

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

		if inputWidth > maxWidth && maxWidth > 3 && !strings.HasSuffix(got, "\x1b[0m") {
			t.Fatalf("TruncateStyledText(%q, %d) truncated without SGR reset suffix: %q", text, maxWidth, got)
		}
	})
}
