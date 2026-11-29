package main

import (
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/yuys13/agystatusline/types"
)

// Deprecated: legacy_settings.go isolates backward-compatibility fallback
// parsing for deprecated shorthand string widget syntax in settings.toml
// (e.g. "model", "quota:gemini-5h", "custom-text:PROD", "git-branch:🌿 ").
//
// To remove shorthand support completely in a future release:
//  1. Delete legacy_settings.go and legacy_settings_test.go.
//  2. Replace unmarshalSettingsWithLegacyFallback(data, &settings) in
//     main.go with toml.Unmarshal(data, &settings).
//  3. Remove the deprecation notice from README.md.

type legacySettings struct {
	Lines       [][]any                 `toml:"lines"`
	Powerline   types.PowerlineConfig   `toml:"powerline"`
	General     types.GeneralConfig     `toml:"general"`
	PayloadDump types.PayloadDumpConfig `toml:"payload_dump"`
	Quota       types.QuotaConfig       `toml:"quota"`
}

func parseLegacyWidgetItem(raw any) (types.WidgetItem, error) {
	var w types.WidgetItem
	switch v := raw.(type) {
	case string:
		if strings.Contains(v, ":") {
			parts := strings.SplitN(v, ":", 2)
			w.Type = strings.TrimSpace(parts[0])
			param := parts[1]
			switch w.Type {
			case "quota", "quota-bar":
				w.Key = strings.TrimSpace(param)
			case "custom-text", "custom":
				w.Type = "custom-text"
				w.Text = param
			case "git-branch", "git-ahead-behind", "git-repo":
				w.Symbol = param
			default:
				w.Key = strings.TrimSpace(param)
			}
		} else {
			w.Type = strings.TrimSpace(v)
		}
		if w.Type == "custom" {
			w.Type = "custom-text"
		}
		return w, nil

	case map[string]any:
		if t, ok := v["type"].(string); ok {
			w.Type = strings.TrimSpace(t)
		}
		if k, ok := v["key"].(string); ok {
			w.Key = strings.TrimSpace(k)
		}
		if txt, ok := v["text"].(string); ok {
			w.Text = txt
		}
		if sym, ok := v["symbol"].(string); ok {
			w.Symbol = sym
		}
		if c, ok := v["color"].(string); ok {
			w.Color = strings.TrimSpace(c)
		}
		if r, ok := v["raw"].(bool); ok {
			w.Raw = r
		}
		if h, ok := v["hint"].(string); ok {
			w.Hint = h
		}
		if w.Type == "custom" {
			w.Type = "custom-text"
		}
		return w, nil

	default:
		return w, fmt.Errorf("invalid widget format: expected string or table, got %T", raw)
	}
}

// unmarshalSettingsWithLegacyFallback attempts strict inline-table TOML
// unmarshaling first and silently falls back to legacy shorthand string
// parsing if strict decoding fails.
func unmarshalSettingsWithLegacyFallback(data []byte, dst *types.Settings) error {
	strict := *dst
	strictErr := toml.Unmarshal(data, &strict)
	if strictErr == nil {
		*dst = strict
		return nil
	}

	legacy := legacySettings{
		Powerline:   dst.Powerline,
		General:     dst.General,
		PayloadDump: dst.PayloadDump,
		Quota:       dst.Quota,
	}
	if legacyErr := toml.Unmarshal(data, &legacy); legacyErr != nil {
		return strictErr
	}

	lines := dst.Lines
	if legacy.Lines != nil {
		lines = make([][]types.WidgetItem, len(legacy.Lines))
		for i, row := range legacy.Lines {
			lines[i] = make([]types.WidgetItem, len(row))
			for j, raw := range row {
				item, err := parseLegacyWidgetItem(raw)
				if err != nil {
					return strictErr
				}
				lines[i][j] = item
			}
		}
	}

	*dst = types.Settings{
		Lines:       lines,
		Powerline:   legacy.Powerline,
		General:     legacy.General,
		PayloadDump: legacy.PayloadDump,
		Quota:       legacy.Quota,
	}
	return nil
}
