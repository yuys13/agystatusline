package types

import (
	"bytes"
	"encoding/json"
	"testing"
)

func FuzzParseStatusJSON(f *testing.F) {
	seeds := [][]byte{
		[]byte(`{"model":"Claude 3.5 Sonnet","session_id":"s1","cwd":"/tmp"}`),
		[]byte(`{"model":123}`),
		[]byte(`{"model":{"id":"gemini-2.5-pro","display_name":"Gemini 2.5 Pro"},"context_window":{"current_usage":1200}}`),
		[]byte(`{"context_window":{"current_usage":"bad"}}`),
		[]byte(`{"context_window":{"current_usage":{"input_tokens":100,"output_tokens":50}}}`),
		[]byte(`{"quota":{"gemini-5h":{"remaining_fraction":0.5,"reset_in_seconds":300}},"sandbox":{"enabled":true},"vcs":{"type":"git","branch":"main","dirty":false}}`),
		[]byte(`{"workspace":{"current_dir":"/a","project_dir":"/b"},"terminal_width":120}`),
		[]byte(`{invalid json`),
		[]byte(`null`),
		[]byte(``),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var status StatusJSON
		if err := json.Unmarshal(data, &status); err != nil {
			return
		}
		ctx := RenderContext{Data: status}
		if got := ctx.GetCwd(); got != status.CWD {
			t.Fatalf("GetCwd() = %q, want %q", got, status.CWD)
		}
		if status.Workspace == nil {
			if got := ctx.GetWorkspaceCurrentDir(); got != "" {
				t.Fatalf("GetWorkspaceCurrentDir() = %q with nil Workspace, want empty", got)
			}
			if got := ctx.GetWorkspaceProjectDir(); got != "" {
				t.Fatalf("GetWorkspaceProjectDir() = %q with nil Workspace, want empty", got)
			}
		} else {
			if got := ctx.GetWorkspaceCurrentDir(); got != status.Workspace.CurrentDir {
				t.Fatalf("GetWorkspaceCurrentDir() = %q, want %q", got, status.Workspace.CurrentDir)
			}
			if got := ctx.GetWorkspaceProjectDir(); got != status.Workspace.ProjectDir {
				t.Fatalf("GetWorkspaceProjectDir() = %q, want %q", got, status.Workspace.ProjectDir)
			}
		}

		marshaled, err := json.Marshal(status)
		if err != nil {
			t.Fatalf("json.Marshal(status) failed: %v", err)
		}
		var roundTrip StatusJSON
		if err := json.Unmarshal(marshaled, &roundTrip); err != nil {
			t.Fatalf("json.Unmarshal(marshaled) failed: %v (json=%s)", err, string(marshaled))
		}
		remarshaled, err := json.Marshal(roundTrip)
		if err != nil {
			t.Fatalf("json.Marshal(roundTrip) failed: %v", err)
		}
		if !bytes.Equal(marshaled, remarshaled) {
			t.Fatalf("JSON round-trip mismatch:\nfirst:  %s\nsecond: %s", string(marshaled), string(remarshaled))
		}
	})
}
