package main

import (
	"fmt"
	"maps"
	"slices"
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

func cloneSettings(s types.Settings) types.Settings {
	cloned := s
	if s.Lines != nil {
		cloned.Lines = make([][]types.WidgetItem, len(s.Lines))
		for i, line := range s.Lines {
			cloned.Lines[i] = slices.Clone(line)
		}
	}
	cloned.Quota.Order = slices.Clone(s.Quota.Order)
	cloned.Quota.Exclude = slices.Clone(s.Quota.Exclude)
	cloned.Quota.Labels = maps.Clone(s.Quota.Labels)
	return cloned
}

func optionalStringField(m map[string]any, key string) (string, bool, error) {
	raw, exists := m[key]
	if !exists {
		return "", false, nil
	}
	str, ok := raw.(string)
	if !ok {
		return "", false, fmt.Errorf("invalid widget field %q: expected string, got %T", key, raw)
	}
	return str, true, nil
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
		t, ok, err := optionalStringField(v, "type")
		if err != nil {
			return w, err
		}
		if ok {
			w.Type = strings.TrimSpace(t)
		}
		k, ok, err := optionalStringField(v, "key")
		if err != nil {
			return w, err
		}
		if ok {
			w.Key = strings.TrimSpace(k)
		}
		txt, ok, err := optionalStringField(v, "text")
		if err != nil {
			return w, err
		}
		if ok {
			w.Text = txt
		}
		sym, ok, err := optionalStringField(v, "symbol")
		if err != nil {
			return w, err
		}
		if ok {
			w.Symbol = sym
		}
		c, ok, err := optionalStringField(v, "color")
		if err != nil {
			return w, err
		}
		if ok {
			w.Color = strings.TrimSpace(c)
		}
		if rawVal, exists := v["raw"]; exists {
			b, isBool := rawVal.(bool)
			if !isBool {
				return w, fmt.Errorf("invalid widget field %q: expected bool, got %T", "raw", rawVal)
			}
			w.Raw = b
		}
		h, ok, err := optionalStringField(v, "hint")
		if err != nil {
			return w, err
		}
		if ok {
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
	strict := cloneSettings(*dst)
	strictErr := toml.Unmarshal(data, &strict)
	if strictErr == nil {
		*dst = strict
		return nil
	}

	base := cloneSettings(*dst)
	legacy := legacySettings{
		Powerline:   base.Powerline,
		General:     base.General,
		PayloadDump: base.PayloadDump,
		Quota:       base.Quota,
	}
	if legacyErr := toml.Unmarshal(data, &legacy); legacyErr != nil {
		return strictErr
	}

	lines := base.Lines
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
