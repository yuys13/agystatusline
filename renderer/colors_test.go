package renderer

import (
	"strings"
	"testing"
)

func TestGetColorAnsiCode(t *testing.T) {
	tests := []struct {
		name       string
		colorName  string
		colorLevel string
		isBg       bool
		expected   string
	}{
		{"red foreground ansi16", "red", "ansi16", false, "\x1b[31m"},
		{"red background ansi16", "bgRed", "ansi16", true, "\x1b[41m"},
		{"brightRed foreground ansi16", "brightRed", "ansi16", false, "\x1b[91m"},
		{"brightRed background ansi16", "bgBrightRed", "ansi16", true, "\x1b[101m"},
		{"ansi256 foreground", "ansi256:160", "ansi256", false, "\x1b[38;5;160m"},
		{"hex truecolor foreground", "hex:ff0000", "truecolor", false, "\x1b[38;2;255;0;0m"},
		{"hex truecolor background", "hex:00ff00", "truecolor", true, "\x1b[48;2;0;255;0m"},
		{"invalid hex string", "hex:invalid", "truecolor", false, ""},
		{"short hex string", "hex:12", "truecolor", false, ""},
		{"non-hex characters", "hex:zzzzzz", "truecolor", false, ""},
		{"unknown color name", "unknown_color", "truecolor", false, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := GetColorAnsiCode(tc.colorName, tc.colorLevel, tc.isBg)
			if actual != tc.expected {
				t.Errorf("For (%q, %q, %t) expected ANSI %q, got %q", tc.colorName, tc.colorLevel, tc.isBg, tc.expected, actual)
			}
		})
	}
}

func TestApplyColors(t *testing.T) {
	t.Run("bold and red foreground", func(t *testing.T) {
		text := "Test"
		bold := true
		actual := ApplyColors(text, "red", "", &bold, "ansi16", nil)

		if !strings.Contains(actual, "Test") {
			t.Errorf("Expected result to contain 'Test', got %q", actual)
		}
		if !strings.HasPrefix(actual, "\x1b[1m\x1b[31m") && !strings.HasPrefix(actual, "\x1b[31m\x1b[1m") {
			t.Errorf("Expected bold and red prefix, got %q", actual)
		}
		if !strings.HasSuffix(actual, "\x1b[39m\x1b[22m") && !strings.HasSuffix(actual, "\x1b[22m\x1b[39m") {
			t.Errorf("Expected bold and red reset suffixes, got %q", actual)
		}
	})

	t.Run("invalid gradient fallback", func(t *testing.T) {
		res := ApplyColors("Text", "gradient:hex:invalid,hex:0000FF", "ansi16", nil, "truecolor", nil)
		if res == "" {
			t.Errorf("Expected ApplyColors to handle invalid gradient gracefully, got empty string")
		}
	})
}

func TestBgToFg(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"bgRed to red", "bgRed", "red"},
		{"bgBrightGreen to brightGreen", "bgBrightGreen", "brightGreen"},
		{"bgBrightRed to brightRed", "bgBrightRed", "brightRed"},
		{"bgBlack to black", "bgBlack", "black"},
		{"bgBrightBlack to brightBlack", "bgBrightBlack", "brightBlack"},
		{"empty string", "", ""},
		{"bg prefix only", "bg", "bg"},
		{"bgBright prefix only", "bgBright", "bgBright"},
		{"ansi256 unchanged (123)", "ansi256:123", "ansi256:123"},
		{"ansi256 unchanged (100)", "ansi256:100", "ansi256:100"},
		{"hex unchanged (ffffff)", "hex:ffffff", "hex:ffffff"},
		{"hex unchanged (123456)", "hex:123456", "hex:123456"},
		{"gradient unchanged", "gradient:red,blue", "gradient:red,blue"},
		{"customColor unchanged", "customColor", "customColor"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := BgToFg(tc.input)
			if actual != tc.expected {
				t.Errorf("Expected BgToFg(%q) -> %q, got %q", tc.input, tc.expected, actual)
			}
		})
	}
}

func TestGetPowerlineTheme(t *testing.T) {
	tests := []struct {
		id   string
		name string
	}{
		{"nord", "Nord"},
		{"nord-aurora", "Nord Aurora"},
		{"monokai", "Monokai"},
		{"solarized", "Solarized"},
		{"minimal", "Minimal"},
		{"dracula", "Dracula"},
		{"catppuccin", "Catppuccin"},
		{"gruvbox", "Gruvbox"},
		{"onedark", "One Dark"},
		{"tokyonight", "Tokyo Night"},
	}

	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			theme := GetPowerlineTheme(tc.id)
			if theme == nil {
				t.Fatalf("Expected %q theme to exist, got nil", tc.id)
			}
			if theme.Name != tc.name {
				t.Errorf("Expected %q theme name, got %q", tc.name, theme.Name)
			}
			if theme.Colors16 == nil {
				t.Errorf("Expected Colors16 defined for %q", tc.id)
			} else if len(theme.Colors16.Fg) != 5 || len(theme.Colors16.Bg) != 5 {
				t.Errorf("Expected 5 Colors16 levels for %q, got Fg:%d, Bg:%d", tc.id, len(theme.Colors16.Fg), len(theme.Colors16.Bg))
			}

			if theme.Colors256 == nil {
				t.Errorf("Expected Colors256 defined for %q", tc.id)
			} else if len(theme.Colors256.Fg) != 5 || len(theme.Colors256.Bg) != 5 {
				t.Errorf("Expected 5 Colors256 levels for %q, got Fg:%d, Bg:%d", tc.id, len(theme.Colors256.Fg), len(theme.Colors256.Bg))
			}

			if theme.Truecolor == nil {
				t.Errorf("Expected Truecolor defined for %q", tc.id)
			} else if len(theme.Truecolor.Fg) != 5 || len(theme.Truecolor.Bg) != 5 {
				t.Errorf("Expected 5 Truecolor levels for %q, got Fg:%d, Bg:%d", tc.id, len(theme.Truecolor.Fg), len(theme.Truecolor.Bg))
			}
		})
	}

	t.Run("nonexistent fallback", func(t *testing.T) {
		theme := GetPowerlineTheme("nonexistent-theme-name")
		if theme != nil {
			t.Errorf("Expected nil for nonexistent powerline theme, got %v", theme)
		}
	})
}

func TestApplyGradientToText_EmptyText(t *testing.T) {
	stops := []RGB{{R: 255, G: 0, B: 0}, {R: 0, G: 255, B: 0}}
	res := applyGradientToText("", stops, "truecolor")
	if res != "" {
		t.Errorf("Expected empty string for empty text gradient, got %q", res)
	}
}

func TestApplyGradientToText_Characters(t *testing.T) {
	stops := []RGB{{R: 255, G: 0, B: 0}, {R: 0, G: 255, B: 0}}

	tests := []struct {
		name          string
		input         string
		expectedChars []string
	}{
		{
			name:          "single character text",
			input:         "X",
			expectedChars: []string{"X"},
		},
		{
			name:          "multi-character text",
			input:         "BoldText",
			expectedChars: []string{"B", "t"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := applyGradientToText(tt.input, stops, "truecolor")
			for _, expected := range tt.expectedChars {
				if !strings.Contains(res, expected) {
					t.Errorf("Expected result to contain %q, got %q", expected, res)
				}
			}
		})
	}
}

func TestWrapSolidColor(t *testing.T) {
	c := RGB{R: 255, G: 128, B: 0}

	tests := []struct {
		name       string
		colorLevel string
		wantSub    string
	}{
		{
			name:       "truecolor mode",
			colorLevel: "truecolor",
			wantSub:    "255;128;0",
		},
		{
			name:       "ansi256 mode",
			colorLevel: "ansi256",
			wantSub:    "\x1b[38;5;",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := wrapSolidColor("test", c, tc.colorLevel)
			if !strings.Contains(res, tc.wantSub) || !strings.Contains(res, "test") {
				t.Errorf("wrapSolidColor() = %q, want substring %q and 'test'", res, tc.wantSub)
			}
		})
	}
}

func TestGetColorAnsiCode_InvalidColorsAndLevels(t *testing.T) {
	invalidColors := []string{
		"ansi256:-1",
		"ansi256:256",
		"ansi256:99999",
		"ansi256:abc",
		"ansi256:",
		"hex:",
		"hex:123",
		"hex:ZZZZZZ",
		"hex:1234567",
		"hex:-10000",
		"hex: 1 2 3",
		"hex:+12345",
		"gradient:",
		"gradient:invalid",
		"gradient:hex:123",
		"gradient:hex:-10000",
		"nonexistent_color",
		"",
	}

	levels := []string{"ansi16", "ansi256", "truecolor", "invalid_level", ""}

	for _, c := range invalidColors {
		for _, lvl := range levels {
			for _, isBg := range []bool{false, true} {
				code := GetColorAnsiCode(c, lvl, isBg)
				if code != "" {
					t.Errorf("GetColorAnsiCode(%q, %q, %v) = %q; want empty string", c, lvl, isBg, code)
				}
			}
		}
	}
}

func TestGetColorAnsiCode_Ansi16BgFgConsistency(t *testing.T) {
	tests := []struct {
		name      string
		colorName string
		isBg      bool
		want      string
	}{
		{"fg name requested as bg", "red", true, "\x1b[41m"},
		{"bright fg name requested as bg", "brightRed", true, "\x1b[101m"},
		{"bg name requested as fg", "bgRed", false, "\x1b[31m"},
		{"bright bg name requested as fg", "bgBrightCyan", false, "\x1b[96m"},
		{"fg name requested as fg", "blue", false, "\x1b[34m"},
		{"bg name requested as bg", "bgBlue", true, "\x1b[44m"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := GetColorAnsiCode(tc.colorName, "ansi16", tc.isBg)
			if got != tc.want {
				t.Errorf("GetColorAnsiCode(%q, %q, %v) = %q, want %q", tc.colorName, "ansi16", tc.isBg, got, tc.want)
			}
		})
	}
}

func TestApplyGradientToText_WithAnsiSequences(t *testing.T) {
	stops := parseGradientStops("gradient:red,blue")
	tests := []struct {
		name       string
		input      string
		wantPlain  string
		wantSubstr string
	}{
		{
			name:      "plain text",
			input:     "Hello World",
			wantPlain: "Hello World",
		},
		{
			name:       "SGR styled text preserves escape sequence",
			input:      "\x1b[1mHi\x1b[0m!",
			wantPlain:  "Hi!",
			wantSubstr: "\x1b[1m",
		},
		{
			name:       "OSC 8 hyperlink preserves link sequence intact",
			input:      RenderOsc8Link("https://example.com/a", "Link"),
			wantPlain:  "Link",
			wantSubstr: "\x1b]8;;https://example.com/a\x1b\\",
		},
		{
			name:       "ZWJ emoji stays intact as single grapheme",
			input:      "A👨‍👩‍👧‍👦B",
			wantPlain:  "A👨‍👩‍👧‍👦B",
			wantSubstr: "👨‍👩‍👧‍👦",
		},
		{
			name:       "VS16 emoji stays intact as single grapheme",
			input:      "⚠️ok",
			wantPlain:  "⚠️ok",
			wantSubstr: "⚠️",
		},
		{
			name:      "escape-only input returned unchanged",
			input:     "\x1b[31m\x1b[0m",
			wantPlain: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := applyGradientToText(tc.input, stops, "truecolor")
			if gotPlain := StripAnsi(res); gotPlain != tc.wantPlain {
				t.Errorf("StripAnsi(applyGradientToText(%q)) = %q, want %q (raw=%q)", tc.input, gotPlain, tc.wantPlain, res)
			}
			if gotW, wantW := GetVisibleWidth(res), GetVisibleWidth(tc.input); gotW != wantW {
				t.Errorf("GetVisibleWidth(res) = %d, want %d (raw=%q)", gotW, wantW, res)
			}
			if tc.wantSubstr != "" && !strings.Contains(res, tc.wantSubstr) {
				t.Errorf("expected output to preserve %q intact, got %q", tc.wantSubstr, res)
			}
		})
	}
}

func TestApplyColors_DimTypes(t *testing.T) {
	bTrue := true

	tests := []struct {
		name    string
		text    string
		color   string
		bgColor string
		bold    *bool
		level   string
		dim     any
		wantSeq string
	}{
		{
			name:    "Boolean true dim type",
			text:    "test",
			color:   "red",
			bgColor: "",
			bold:    &bTrue,
			level:   "truecolor",
			dim:     true,
			wantSeq: "\x1b[2m",
		},
		{
			name:    "Boolean false dim type",
			text:    "test",
			color:   "red",
			bgColor: "",
			bold:    &bTrue,
			level:   "truecolor",
			dim:     false,
			wantSeq: "\x1b[1m",
		},
		{
			name:    "Nil dim type",
			text:    "test",
			color:   "red",
			bgColor: "",
			bold:    &bTrue,
			level:   "truecolor",
			dim:     nil,
			wantSeq: "\x1b[1m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ApplyColors(tt.text, tt.color, tt.bgColor, tt.bold, tt.level, tt.dim)
			if !strings.Contains(got, tt.wantSeq) {
				t.Errorf("ApplyColors(%q) = %q; want sequence %q contained in output", tt.text, got, tt.wantSeq)
			}
		})
	}
}
