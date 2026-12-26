package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yuys13/agystatusline/utils"
)

func TestParseConfigArg(t *testing.T) {
	tests := []struct {
		name          string
		args          []string
		wantPath      string
		wantRemaining []string
	}{
		{
			name:          "Config flag present with value",
			args:          []string{"./agystatusline", "--config", "/tmp/custom.toml"},
			wantPath:      "/tmp/custom.toml",
			wantRemaining: []string{"./agystatusline"},
		},
		{
			name:          "No config flag present",
			args:          []string{"./agystatusline", "--other"},
			wantPath:      "",
			wantRemaining: []string{"./agystatusline", "--other"},
		},
		{
			name:          "Config flag without value",
			args:          []string{"./agystatusline", "--config"},
			wantPath:      "",
			wantRemaining: []string{"./agystatusline", "--config"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settingsPath = "default_settings.toml"
			path, remaining := parseConfigArg(tt.args)
			if path != tt.wantPath {
				t.Errorf("parseConfigArg() path = %q, want %q", path, tt.wantPath)
			}
			if len(remaining) != len(tt.wantRemaining) {
				t.Fatalf("parseConfigArg() remaining length = %d, want %d", len(remaining), len(tt.wantRemaining))
			}
			for i := range remaining {
				if remaining[i] != tt.wantRemaining[i] {
					t.Errorf("parseConfigArg() remaining[%d] = %q, want %q", i, remaining[i], tt.wantRemaining[i])
				}
			}
		})
	}
}

func TestLoadSettings(t *testing.T) {
	t.Run("valid settings", func(t *testing.T) {
		t.Run("Return default settings without creating file when file does not exist", func(t *testing.T) {
			tempDir := t.TempDir()
			customPath := filepath.Join(tempDir, "settings.toml")
			initConfigPath(customPath)
			lastLoadError = ""

			settings, err := loadSettings()
			if err != nil {
				t.Fatalf("loadSettings() unexpected error: %v", err)
			}
			if len(settings.Lines) != 1 {
				t.Errorf("loadSettings() lines count = %d, want 1", len(settings.Lines))
			}
			if _, statErr := os.Stat(customPath); !os.IsNotExist(statErr) {
				t.Errorf("Settings file was expected NOT to exist at %q, but exists", customPath)
			}
			if lastLoadError != "" {
				t.Errorf("Expected empty lastLoadError, got %q", lastLoadError)
			}
		})

		tests := []struct {
			name           string
			tomlContent    string
			wantLinesCount int
		}{
			{
				name:           "Omitted lines in TOML preserves default lines",
				tomlContent:    "[general]\ncolor_level = 1\n",
				wantLinesCount: 1,
			},
			{
				name:           "Explicit empty lines in TOML sets zero lines",
				tomlContent:    "lines = []\n",
				wantLinesCount: 0,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tempDir := t.TempDir()
				customPath := filepath.Join(tempDir, "settings.toml")
				initConfigPath(customPath)
				lastLoadError = ""

				_ = os.WriteFile(customPath, []byte(tt.tomlContent), 0644)

				settings, err := loadSettings()
				if err != nil {
					t.Fatalf("loadSettings() unexpected error: %v", err)
				}
				if len(settings.Lines) != tt.wantLinesCount {
					t.Errorf("loadSettings() lines count = %d, want %d", len(settings.Lines), tt.wantLinesCount)
				}
				if _, statErr := os.Stat(customPath); os.IsNotExist(statErr) {
					t.Errorf("Settings file was expected to exist at %q, but does not", customPath)
				}
				if lastLoadError != "" {
					t.Errorf("Expected empty lastLoadError, got %q", lastLoadError)
				}
			})
		}
	})

	t.Run("error handling", func(t *testing.T) {
		const errPrefix = "settings.toml is not valid TOML: "
		tests := []struct {
			name        string
			tomlContent string
		}{
			{
				name:        "Fallback to default settings on invalid TOML",
				tomlContent: "invalid = toml [ broken",
			},
			{
				name:        "Fallback to default settings on non-table widget value",
				tomlContent: `lines = [[42]]`,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tempDir := t.TempDir()
				customPath := filepath.Join(tempDir, "settings.toml")
				initConfigPath(customPath)
				lastLoadError = ""

				if err := os.WriteFile(customPath, []byte(tt.tomlContent), 0644); err != nil {
					t.Fatalf("Failed to write test settings: %v", err)
				}

				settings, err := loadSettings()
				if err != nil {
					t.Fatalf("loadSettings() unexpected error: %v", err)
				}
				if len(settings.Lines) != 1 {
					t.Errorf("loadSettings() lines count = %d, want 1", len(settings.Lines))
				}
				if _, statErr := os.Stat(customPath); os.IsNotExist(statErr) {
					t.Errorf("Settings file was expected to exist at %q, but does not", customPath)
				}
				if !strings.HasPrefix(lastLoadError, errPrefix) {
					t.Errorf("Expected lastLoadError to start with %q, got %q", errPrefix, lastLoadError)
				}
				if strings.TrimSpace(strings.TrimPrefix(lastLoadError, errPrefix)) == "" {
					t.Errorf("Expected non-empty error detail after prefix in lastLoadError, got %q", lastLoadError)
				}
			})
		}
	})
}

func TestLoadSettings_PayloadDumpDefaults(t *testing.T) {
	tests := []struct {
		name         string
		tomlContent  string
		expectedPath string
	}{
		{
			name: "toml without payload_dump populates default path",
			tomlContent: `
lines = [[{ type = "model" }]]
[general]
color_level = 1
`,
			expectedPath: "~/.local/share/agystatusline/payload.json",
		},
		{
			name: "toml with payload_dump but no path populates default path",
			tomlContent: `
lines = [[{ type = "model" }]]
[payload_dump]
enabled = true
`,
			expectedPath: "~/.local/share/agystatusline/payload.json",
		},
		{
			name: "toml with explicit empty path populates default path",
			tomlContent: `
lines = [[{ type = "model" }]]
[payload_dump]
enabled = true
path = ""
`,
			expectedPath: "~/.local/share/agystatusline/payload.json",
		},
		{
			name: "toml with whitespace only path populates default path",
			tomlContent: `
lines = [[{ type = "model" }]]
[payload_dump]
enabled = true
path = "   "
`,
			expectedPath: "~/.local/share/agystatusline/payload.json",
		},
		{
			name: "toml with explicit custom path preserves custom path",
			tomlContent: `
lines = [[{ type = "model" }]]
[payload_dump]
enabled = true
path = "/custom/status.json"
`,
			expectedPath: "/custom/status.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tempDir := t.TempDir()
			customPath := filepath.Join(tempDir, "settings.toml")
			initConfigPath(customPath)
			_ = os.WriteFile(customPath, []byte(tt.tomlContent), 0644)

			settings, err := loadSettings()
			if err != nil {
				t.Fatalf("loadSettings() unexpected error: %v", err)
			}

			if settings.PayloadDump.Path != tt.expectedPath {
				t.Errorf("Expected PayloadDump.Path %q, got %q", tt.expectedPath, settings.PayloadDump.Path)
			}
		})
	}
}

func TestLoadSettings_QuotaLabels(t *testing.T) {
	origPath := settingsPath
	defer func() {
		settingsPath = origPath
	}()

	tempDir := t.TempDir()
	customPath := filepath.Join(tempDir, "settings.toml")
	initConfigPath(customPath)

	tomlContent := `
lines = [[{ type = "quota-all" }]]

[quota]
order = ["3p-5h", "gemini-5h"]
exclude = ["3p-weekly"]

[quota.labels]
gemini-5h = "Custom G5h"
`
	if err := os.WriteFile(customPath, []byte(tomlContent), 0600); err != nil {
		t.Fatalf("Failed to write settings.toml: %v", err)
	}

	settings, err := loadSettings()
	if err != nil {
		t.Fatalf("loadSettings() unexpected error: %v", err)
	}

	if settings.Quota.Labels["gemini-5h"] != "Custom G5h" {
		t.Errorf("Expected user override 'Custom G5h' for gemini-5h, got %q", settings.Quota.Labels["gemini-5h"])
	}
	if settings.Quota.Labels["3p-5h"] != "Claude 5h" {
		t.Errorf("Expected default 'Claude 5h' for omitted 3p-5h key, got %q", settings.Quota.Labels["3p-5h"])
	}
	wantOrder := []string{"3p-5h", "gemini-5h"}
	if len(settings.Quota.Order) != len(wantOrder) || settings.Quota.Order[0] != "3p-5h" || settings.Quota.Order[1] != "gemini-5h" {
		t.Errorf("Expected Quota.Order %v, got %v", wantOrder, settings.Quota.Order)
	}
	wantExclude := []string{"3p-weekly"}
	if len(settings.Quota.Exclude) != 1 || settings.Quota.Exclude[0] != "3p-weekly" {
		t.Errorf("Expected Quota.Exclude %v, got %v", wantExclude, settings.Quota.Exclude)
	}
}

func TestRunMain_ResolvesGitCwdFromWorkspace(t *testing.T) {
	origPath := settingsPath
	origErr := lastLoadError
	defer func() {
		settingsPath = origPath
		lastLoadError = origErr
	}()

	cacheDir := t.TempDir()
	utils.SetCacheDir(cacheDir)
	utils.ClearGitCache()
	t.Cleanup(func() {
		utils.ClearGitCache()
		utils.SetCacheDir("")
	})

	repoDir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	runGit("init", "-b", "workspace-branch")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("hello\n"), 0644); err != nil {
		t.Fatalf("failed to write README: %v", err)
	}
	runGit("add", "README.md")
	runGit("commit", "-m", "init")

	cfgDir := t.TempDir()
	cfgPath := filepath.Join(cfgDir, "settings.toml")
	cfg := `lines = [[{ type = "git-branch", raw = true }]]`
	if err := os.WriteFile(cfgPath, []byte(cfg), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	payload := fmt.Sprintf(`{"cwd":"","workspace":{"current_dir":%q}}`, repoDir)
	var stdout, stderr bytes.Buffer
	code := runMain([]string{"agystatusline", "--config", cfgPath}, strings.NewReader(payload), &stdout, &stderr, func(uintptr) bool { return false })
	if code != 0 {
		t.Fatalf("runMain returned %d, stderr=%s", code, stderr.String())
	}
	got := stdout.String()
	if !strings.Contains(got, "workspace-branch") {
		t.Errorf("expected output to contain %q via Workspace.CurrentDir fallback, got %q", "workspace-branch", got)
	}
}
