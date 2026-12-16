package types

import (
	"encoding/json"
	"testing"
)

func FuzzParseStatusJSON(f *testing.F) {
	seeds := [][]byte{
		[]byte(`{"model":"Claude 3.5 Sonnet","session_id":"s1","cwd":"/tmp"}`),
		[]byte(`{"model":{"id":"gemini-2.5-pro","display_name":"Gemini 2.5 Pro"},"context_window":{"current_usage":1200}}`),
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
		_ = ctx.GetCwd()
		_ = ctx.GetWorkspaceCurrentDir()
		_ = ctx.GetWorkspaceProjectDir()
	})
}
