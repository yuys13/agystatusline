package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yuys13/agystatusline/types"
)

func TestUnmarshalSettingsWithLegacyFallback_ValidLegacy(t *testing.T) {
	tests := []struct {
		name      string
		tomlDoc   string
		wantLines [][]types.WidgetItem
	}{
		{
			name:    "plain shorthand strings",
			tomlDoc: `lines = [["agent-state", "model", "context-bar"]]`,
			wantLines: [][]types.WidgetItem{
				{
					{Type: "agent-state"},
					{Type: "model"},
					{Type: "context-bar"},
				},
			},
		},
		{
			name: "colon parameter shorthands",
			tomlDoc: `lines = [
  ["quota:gemini-5h", "quota-bar:gemini-weekly", "custom-text:PROD", "custom:DEV"],
  ["git-branch:🌿 ", "git-ahead-behind:⇅ ", "git-repo:📦 ", "custom-text:http://example.com:8080/api"]
]`,
			wantLines: [][]types.WidgetItem{
				{
					{Type: "quota", Key: "gemini-5h"},
					{Type: "quota-bar", Key: "gemini-weekly"},
					{Type: "custom-text", Text: "PROD"},
					{Type: "custom-text", Text: "DEV"},
				},
				{
					{Type: "git-branch", Symbol: "🌿 "},
					{Type: "git-ahead-behind", Symbol: "⇅ "},
					{Type: "git-repo", Symbol: "📦 "},
					{Type: "custom-text", Text: "http://example.com:8080/api"},
				},
			},
		},
		{
			name:    "mixed inline tables and shorthand strings",
			tomlDoc: `lines = [[{ type = "agent-state", hint = "esc to cancel" }, "model", "quota:gemini-5h"]]`,
			wantLines: [][]types.WidgetItem{
				{
					{Type: "agent-state", Hint: "esc to cancel"},
					{Type: "model"},
					{Type: "quota", Key: "gemini-5h"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := types.DefaultSettings()
			if err := unmarshalSettingsWithLegacyFallback([]byte(tt.tomlDoc), &settings); err != nil {
				t.Fatalf("unmarshalSettingsWithLegacyFallback() unexpected error: %v", err)
			}
			if !reflect.DeepEqual(settings.Lines, tt.wantLines) {
				t.Errorf("Lines mismatch:\ngot:  %+v\nwant: %+v", settings.Lines, tt.wantLines)
			}
			if settings.Powerline.Theme != "nord-aurora" {
				t.Errorf("Expected default Powerline.Theme %q, got %q", "nord-aurora", settings.Powerline.Theme)
			}
			if settings.General.ColorLevel != 1 {
				t.Errorf("Expected default General.ColorLevel 1, got %d", settings.General.ColorLevel)
			}
		})
	}
}

func TestUnmarshalSettingsWithLegacyFallback_InvalidTOML(t *testing.T) {
	tests := []struct {
		name    string
		tomlDoc string
	}{
		{
			name:    "broken TOML syntax",
			tomlDoc: "invalid = toml [ broken",
		},
		{
			name:    "non-string non-table widget value",
			tomlDoc: "lines = [[42]]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := types.DefaultSettings()
			if err := unmarshalSettingsWithLegacyFallback([]byte(tt.tomlDoc), &settings); err == nil {
				t.Errorf("Expected error for %q, got nil", tt.tomlDoc)
			}
		})
	}
}

func TestLoadSettings_LegacyShorthandFallback(t *testing.T) {
	origPath := settingsPath
	origErr := lastLoadError
	defer func() {
		settingsPath = origPath
		lastLoadError = origErr
	}()

	tempDir := t.TempDir()
	customPath := filepath.Join(tempDir, "settings.toml")
	initConfigPath(customPath)
	lastLoadError = ""

	tomlContent := `lines = [["agent-state", "model", "quota:gemini-5h"]]`
	if err := os.WriteFile(customPath, []byte(tomlContent), 0644); err != nil {
		t.Fatalf("Failed to write settings.toml: %v", err)
	}

	settings, err := loadSettings()
	if err != nil {
		t.Fatalf("loadSettings() unexpected error: %v", err)
	}
	if lastLoadError != "" {
		t.Errorf("Expected empty lastLoadError on legacy fallback, got %q", lastLoadError)
	}

	wantLines := [][]types.WidgetItem{
		{
			{Type: "agent-state"},
			{Type: "model"},
			{Type: "quota", Key: "gemini-5h"},
		},
	}
	if !reflect.DeepEqual(settings.Lines, wantLines) {
		t.Errorf("Lines mismatch:\ngot:  %+v\nwant: %+v", settings.Lines, wantLines)
	}
}

func TestUnmarshalSettingsWithLegacyFallback_FailureAtomicity(t *testing.T) {
	tests := []struct {
		name    string
		tomlDoc string
	}{
		{
			name: "toml unmarshal failure under quota.labels",
			tomlDoc: `
[quota.labels]
custom-key = "MUTATED"
lines = [[42]]
`,
		},
		{
			name: "legacy widget item parse failure with top-level lines",
			tomlDoc: `
lines = [[42]]

[quota.labels]
custom-key = "MUTATED"
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := types.DefaultSettings()
			dst.Quota.Labels["custom-key"] = "Keep Me"
			before := cloneSettings(dst)

			err := unmarshalSettingsWithLegacyFallback([]byte(tt.tomlDoc), &dst)
			if err == nil {
				t.Fatalf("expected error for invalid TOML payload, got nil")
			}
			if !reflect.DeepEqual(dst, before) {
				t.Errorf("dst was mutated on error:\ngot:  %+v\nwant: %+v", dst, before)
			}
		})
	}
}

func TestUnmarshalSettingsWithLegacyFallback_RejectsMistypedFields(t *testing.T) {
	tests := []struct {
		name    string
		tomlDoc string
	}{
		{
			name:    "raw field as string",
			tomlDoc: `lines = [[{ type = "model", raw = "yes" }]]`,
		},
		{
			name:    "type field as int",
			tomlDoc: `lines = [[{ type = 123 }]]`,
		},
		{
			name:    "key field as bool",
			tomlDoc: `lines = [[{ type = "quota", key = true }]]`,
		},
		{
			name:    "color field as int",
			tomlDoc: `lines = [[{ type = "model", color = 42 }]]`,
		},
		{
			name:    "hint field as bool",
			tomlDoc: `lines = [[{ type = "agent-state", hint = true }]]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := types.DefaultSettings()
			if err := unmarshalSettingsWithLegacyFallback([]byte(tt.tomlDoc), &dst); err == nil {
				t.Errorf("expected error for mistyped field in %q, got nil", tt.tomlDoc)
			}
		})
	}
}
