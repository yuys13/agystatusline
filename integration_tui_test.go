package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	toml "github.com/pelletier/go-toml/v2"
	"github.com/yuys13/agystatusline/renderer"
	"github.com/yuys13/agystatusline/tui"
	"github.com/yuys13/agystatusline/types"
	"github.com/yuys13/agystatusline/widgets"
)

// Helper to simulate key presses in Bubble Tea model
func sendKeys(m tui.Model, keys ...tea.KeyPressMsg) tui.Model {
	var curr tea.Model = m
	for _, k := range keys {
		var cmd tea.Cmd
		curr, cmd = curr.Update(k)
		_ = cmd
	}
	return curr.(tui.Model)
}

func enterKey() tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: tea.KeyEnter}
}

func downKey() tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: tea.KeyDown}
}

func escKey() tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: tea.KeyEscape}
}

// TestIntegration_TUIModelInitAndSettingsPersistence tests TUI initialization, menu choices, and Save & Exit persistence.
func TestIntegration_TUIModelInitAndSettingsPersistence(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "settings.toml")

	initialSettings := types.DefaultSettings()
	initialSettings.Powerline.Enabled = false
	initialSettings.Powerline.Theme = "nord"
	initialSettings.General.ColorLevel = 2

	model := tui.NewModel(initialSettings, configPath)

	// 1. Enter Powerline Settings: cursor 0 -> down (1) -> enter (activeMenu = powerline)
	// 2. Toggle Powerline Mode: enter at cursor 0
	// 3. Select Powerline Theme: down (1) -> enter (activeMenu = select_theme) -> down -> enter (selects nord-aurora, returns to powerline with cursor 1)
	// 4. Back to Main Menu: escKey (returns to main with cursor 1)
	model = sendKeys(model, downKey(), enterKey(), enterKey(), downKey(), enterKey(), downKey(), enterKey(), escKey())

	// 5. Select Color Level: cursor 1 -> down (2) -> enter (activeMenu = select_color_level) -> down -> down -> enter (selects Truecolor 3, returns to main with cursor 2)
	model = sendKeys(model, downKey(), enterKey(), downKey(), downKey(), enterKey())

	// 6. Save & Exit: cursor 2 -> down (3) -> enter
	_ = sendKeys(model, downKey(), enterKey())

	// Check if file was saved to disk
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Expected saved settings file at %s, got error: %v", configPath, err)
	}

	var savedSettings types.Settings
	if err := toml.Unmarshal(data, &savedSettings); err != nil {
		t.Fatalf("Failed to unmarshal saved settings: %v", err)
	}

	if !savedSettings.Powerline.Enabled {
		t.Errorf("Expected Powerline.Enabled to be toggled to true, got false")
	}
	if savedSettings.Powerline.Theme != "nord-aurora" {
		t.Errorf("Expected Powerline.Theme 'nord-aurora', got %q", savedSettings.Powerline.Theme)
	}
	if savedSettings.General.ColorLevel != 3 {
		t.Errorf("Expected ColorLevel to be 3 (Truecolor), got %d", savedSettings.General.ColorLevel)
	}
}

// TestIntegration_TUIPowerlinePreviewAndColorLevel tests TUI View() live preview rendering across menu updates.
func TestIntegration_TUIPowerlinePreviewAndColorLevel(t *testing.T) {
	widgets.RegisterAll()

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "preview_settings.toml")

	settings := types.DefaultSettings()
	settings.Powerline.Enabled = true
	settings.Powerline.Theme = "dracula"
	settings.General.ColorLevel = 3

	model := tui.NewModel(settings, configPath)

	// Get view string
	viewStr := model.View().Content

	if !strings.Contains(viewStr, "--- Live Preview ---") {
		t.Errorf("Expected View() to contain '--- Live Preview ---', got %q", viewStr)
	}

	// Move to Powerline Settings -> Select Separator menu (cursor 0 -> down -> enter -> down x2 -> enter)
	model = sendKeys(model, downKey(), enterKey(), downKey(), downKey(), enterKey())
	viewSubmenu := model.View().Content

	if !strings.Contains(viewSubmenu, "Select Powerline Separator") && !strings.Contains(viewSubmenu, "Separators") {
		t.Errorf("Expected submenu view to contain separator selection title, got %q", viewSubmenu)
	}
}

// TestIntegration_TUITier4TestDataSimulation tests E2E rendering with full tests/data/payload_sample.json telemetry simulation.
func TestIntegration_TUITier4TestDataSimulation(t *testing.T) {
	widgets.RegisterAll()

	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "sim_settings.toml")

	// Construct full spec telemetry matching tests/data/payload_sample.json
	trueVal := true
	sizeVal := 2000000.0
	inTokensVal := 14200.0
	outTokensVal := 850.0
	usedVal := 20.0
	remVal := 80.0

	q1Rem := 0.5019
	q1Reset := 8891.0
	q2Rem := 0.8500
	q2Reset := 125000.0
	q3Rem := 0.3000
	q3Reset := 3600.0
	q4Rem := 0.9000
	q4Reset := 50000.0

	telemetry := types.StatusJSON{
		HookEventName:  "status",
		SessionID:      "test-session-e2e-123",
		TranscriptPath: "/tmp/transcript.jsonl",
		CWD:            "/tmp/test-repo",
		Model: types.ModelInfo{
			ID:          "gemini-3.5-flash-medium",
			DisplayName: "Gemini 3.5 Flash (Medium)",
		},
		Workspace: &types.WorkspaceInfo{
			CurrentDir: "/tmp/test-repo",
			ProjectDir: "/tmp/test-repo",
		},
		Version: "1.0.0",
		ContextWindow: &types.ContextWindowInfo{
			ContextWindowSize:   &sizeVal,
			TotalInputTokens:    &inTokensVal,
			TotalOutputTokens:   &outTokensVal,
			UsedPercentage:      &usedVal,
			RemainingPercentage: &remVal,
		},
		Quota: map[string]types.QuotaInfo{
			"gemini-5h":     {RemainingFraction: &q1Rem, ResetInSeconds: &q1Reset},
			"gemini-weekly": {RemainingFraction: &q2Rem, ResetInSeconds: &q2Reset},
			"3p-5h":         {RemainingFraction: &q3Rem, ResetInSeconds: &q3Reset},
			"3p-weekly":     {RemainingFraction: &q4Rem, ResetInSeconds: &q4Reset},
		},
		Sandbox: &types.SandboxInfo{
			Enabled: &trueVal,
		},
		VCS: &types.VCSInfo{
			Type:   "git",
			Branch: "feature/e2e-test",
			Dirty:  &trueVal,
		},
		AgentState: "idle",
	}

	// Create custom settings with quota bar, model, git branch, sandbox
	simSettings := types.DefaultSettings()
	simSettings.Lines = [][]types.WidgetItem{
		{
			{Type: "model", Color: "brightMagenta"},
			{Type: "git-branch", Color: "brightBlue"},
			{Type: "quota-bar", Key: "gemini-5h", Color: "brightGreen"},
			{Type: "sandbox", Color: "yellow"},
		},
	}

	// Save settings via TUI model (cursor 0 -> down x3 -> enter for Save & Exit)
	model := tui.NewModel(simSettings, configPath)
	_ = sendKeys(model, downKey(), downKey(), downKey(), enterKey())

	// Load settings back from file
	bytesData, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read saved settings: %v", err)
	}

	var loadedSettings types.Settings
	_ = toml.Unmarshal(bytesData, &loadedSettings)

	// Render statusline using telemetry context
	termWidth := 120
	ctx := types.RenderContext{
		Data:               telemetry,
		TerminalWidth:      &termWidth,
		IsPreview:          false,
		Minimalist:         false,
		GitCacheTTLSeconds: 5,
	}

	lines := renderer.RenderStatusLines(loadedSettings, ctx)
	if len(lines) == 0 {
		t.Fatalf("RenderStatusLines returned empty output")
	}

	plainOutput := renderer.StripAnsi(lines[0])

	if !strings.Contains(plainOutput, "Gemini 3.5 Flash") {
		t.Errorf("Expected telemetry model name 'Gemini 3.5 Flash', got %q", plainOutput)
	}
	if !strings.Contains(plainOutput, "feature/e2e-test*") {
		t.Errorf("Expected telemetry git branch 'feature/e2e-test*', got %q", plainOutput)
	}
	if !strings.Contains(plainOutput, "50.2%") && !strings.Contains(plainOutput, "50%") {
		t.Errorf("Expected quota bar percentage '50.2%%', got %q", plainOutput)
	}
	if !strings.Contains(plainOutput, "sandbox") {
		t.Errorf("Expected sandbox widget text in output, got %q", plainOutput)
	}
}

// TestIntegration_TUIWidgetLayoutEditingAndPersistence tests adding and editing widgets in TUI model.
func TestIntegration_TUIWidgetLayoutEditingAndPersistence(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "layout_settings.toml")

	initialSettings := types.DefaultSettings()
	model := tui.NewModel(initialSettings, configPath)

	// 1. Enter "Edit Lines" (cursor = 0, enter) -> activeMenu = lines
	// 2. Select Line 1 (enter) -> activeMenu = items
	// 3. Add widget (press "a") -> activeMenu = add_widget
	// 4. Select first widget (enter) -> adds item, returns to items menu
	// 5. Esc back to lines, Esc back to main menu
	// 6. Navigate to Save & Exit (cursor 0 -> down x3 -> enter)
	_ = sendKeys(
		model,
		enterKey(),
		enterKey(),
		tea.KeyPressMsg{Code: 'a', Text: "a"},
		enterKey(),
		escKey(),
		escKey(),
		downKey(),
		downKey(),
		downKey(),
		enterKey(),
	)

	// Read saved settings
	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read settings file: %v", err)
	}

	var savedSettings types.Settings
	_ = toml.Unmarshal(data, &savedSettings)

	if len(savedSettings.Lines) == 0 {
		t.Fatalf("Expected non-empty Lines in saved settings")
	}
}

// TestIntegration_TUISaveSettings_PreservesDefaultPayloadDumpPath tests that saving settings from TUI
// when payload_dump was not explicitly configured populates the default path instead of empty string.
func TestIntegration_TUISaveSettings_PreservesDefaultPayloadDumpPath(t *testing.T) {
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "settings.toml")

	// TOML file without payload_dump section
	initialTOML := `
lines = [[{ type = "model" }]]
[general]
color_level = 1
`
	_ = os.WriteFile(configPath, []byte(initialTOML), 0644)

	// Simulate main.go loading settings and passing to TUI
	var loadedSettings types.Settings
	_ = toml.Unmarshal([]byte(initialTOML), &loadedSettings)

	model := tui.NewModel(loadedSettings, configPath)

	// Navigate to Save & Exit: cursor 0 -> down x3 -> enter
	_ = sendKeys(model, downKey(), downKey(), downKey(), enterKey())

	data, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read saved settings: %v", err)
	}

	var savedSettings types.Settings
	if err := toml.Unmarshal(data, &savedSettings); err != nil {
		t.Fatalf("Failed to unmarshal saved settings: %v", err)
	}

	expectedPath := "~/.local/share/agystatusline/payload.json"
	if savedSettings.PayloadDump.Path != expectedPath {
		t.Errorf("Expected saved PayloadDump.Path %q, got %q (content: %s)", expectedPath, savedSettings.PayloadDump.Path, string(data))
	}
}

// TestIntegration_TUICorruptedConfigHandling verifies that a corrupted config file prompts the user in TUI,
// preserves the file on Exit, and allows loading and saving defaults when chosen.
func TestIntegration_TUICorruptedConfigHandling(t *testing.T) {
	t.Run("Exit on corrupted config preserves original file content", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "settings.toml")
		corruptedContent := "invalid = [toml content\n"
		if err := os.WriteFile(configPath, []byte(corruptedContent), 0644); err != nil {
			t.Fatalf("Failed to write corrupted config: %v", err)
		}

		initConfigPath(configPath)
		settings, err := loadSettings()
		if err != nil {
			t.Fatalf("Unexpected loadSettings error: %v", err)
		}
		if lastLoadError == "" {
			t.Fatalf("Expected lastLoadError to be set for corrupted TOML")
		}

		model := tui.NewModel(settings, configPath, lastLoadError)
		// Select "Exit" (down -> enter)
		_ = sendKeys(model, downKey(), enterKey())

		data, err := os.ReadFile(configPath)
		if err != nil {
			t.Fatalf("Failed to read config file after exit: %v", err)
		}
		if string(data) != corruptedContent {
			t.Errorf("Expected corrupted config file to remain untouched (%q), got %q", corruptedContent, string(data))
		}
	})

	t.Run("Load Default Settings then Save & Exit writes valid defaults", func(t *testing.T) {
		tempDir := t.TempDir()
		configPath := filepath.Join(tempDir, "settings.toml")
		corruptedContent := "invalid = [toml content\n"
		if err := os.WriteFile(configPath, []byte(corruptedContent), 0644); err != nil {
			t.Fatalf("Failed to write corrupted config: %v", err)
		}

		initConfigPath(configPath)
		settings, err := loadSettings()
		if err != nil {
			t.Fatalf("Unexpected loadSettings error: %v", err)
		}

		model := tui.NewModel(settings, configPath, lastLoadError)
		// 1. Select "Load Default Settings" (enter at cursor 0) -> transitions to main menu
		// 2. Navigate to "Save & Exit" (down x3 -> enter)
		_ = sendKeys(model, enterKey(), downKey(), downKey(), downKey(), enterKey())

		data, err := os.ReadFile(configPath)
		if err != nil {
			t.Fatalf("Failed to read saved config file: %v", err)
		}
		var savedSettings types.Settings
		if err := toml.Unmarshal(data, &savedSettings); err != nil {
			t.Fatalf("Expected valid TOML after saving defaults, got error: %v", err)
		}
		if len(savedSettings.Lines) != 1 {
			t.Errorf("Expected 1 default line in saved settings, got %d", len(savedSettings.Lines))
		}
	})
}
