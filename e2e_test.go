package main_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sync"
	"testing"

	"github.com/mattn/go-runewidth"
	"github.com/pelletier/go-toml/v2"
)

var (
	binaryOnce    sync.Once
	binaryTempDir string
	binaryPath    string
	binaryErr     error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if binaryTempDir != "" {
		_ = os.RemoveAll(binaryTempDir)
	}
	os.Exit(code)
}

func ensureBinary(t *testing.T) string {
	t.Helper()
	binaryOnce.Do(func() {
		tempDir, err := os.MkdirTemp("", "agystatusline-e2e-bin-*")
		if err != nil {
			binaryErr = fmt.Errorf("creating temp dir for binary: %w", err)
			return
		}
		binaryTempDir = tempDir

		binName := "agystatusline"
		if runtime.GOOS == "windows" {
			binName += ".exe"
		}
		binPath := filepath.Join(tempDir, binName)

		buildCmd := exec.Command("go", "build", "-o", binPath, ".")
		out, err := buildCmd.CombinedOutput()
		if err != nil {
			binaryErr = fmt.Errorf("building agystatusline binary: %w\n%s", err, out)
			return
		}
		binaryPath = binPath
	})
	if binaryErr != nil {
		t.Fatalf("Failed to build E2E binary: %v", binaryErr)
	}
	return binaryPath
}

func runCLI(t *testing.T, stdinData string, args ...string) (string, string, int) {
	t.Helper()
	return runCLIWithDir(t, stdinData, "", args...)
}

func runCLIWithDir(t *testing.T, stdinData string, workingDir string, args ...string) (string, string, int) {
	t.Helper()

	binPath := ensureBinary(t)

	cmd := exec.Command(binPath, args...)
	if workingDir != "" {
		cmd.Dir = workingDir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if stdinData != "" {
		cmd.Stdin = bytes.NewReader([]byte(stdinData))
	}

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("Unexpected process execution error: %v", err)
		}
	}

	return stdout.String(), stderr.String(), exitCode
}

var ansiEscapeRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]|\x1b\([a-zA-Z]`)

func stripANSI(s string) string {
	return ansiEscapeRegex.ReplaceAllString(s, "")
}

func getVisibleWidth(s string) int {
	return runewidth.StringWidth(stripANSI(s))
}

func writeTOMLConfig(t *testing.T, dir string, filename string, configData any) string {
	t.Helper()
	filePath := filepath.Join(dir, filename)
	data, err := toml.Marshal(configData)
	if err != nil {
		t.Fatalf("Failed to marshal config TOML: %v", err)
	}
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		t.Fatalf("Failed to write config file %s: %v", filePath, err)
	}
	return filePath
}

func standardStatusJSON() string {
	return `{
  "hook_event_name": "status",
  "session_id": "e2e-session-001",
  "transcript_path": "/tmp/transcript.jsonl",
  "cwd": "/tmp/test-repo",
  "model": {
    "id": "gemini-3.5-flash-medium",
    "display_name": "Gemini 3.5 Flash (Medium)"
  },
  "workspace": {
    "current_dir": "/tmp/test-repo",
    "project_dir": "/tmp/test-repo"
  },
  "version": "1.0.0",
  "context_window": {
    "context_window_size": 2000000.0,
    "total_input_tokens": 14200.0,
    "total_output_tokens": 850.0,
    "used_percentage": 20.0,
    "remaining_percentage": 80.0
  },
  "vcs": {
    "type": "git",
    "branch": "feature/e2e-testing",
    "dirty": false
  },
  "quota": {
    "gemini-5h": {
      "remaining_fraction": 0.5019,
      "reset_in_seconds": 8891.0
    }
  },
  "terminal_width": 120,
  "agent_state": "idle",
  "artifact_count": 3,
  "subagents": ["subagent-1", "subagent-2"],
  "task_count": 1,
  "sandbox": {
    "enabled": true
  }
}`
}
