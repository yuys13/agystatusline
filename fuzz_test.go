package main

import (
	"reflect"
	"testing"

	"github.com/pelletier/go-toml/v2"
	"github.com/yuys13/agystatusline/types"
)

func FuzzUnmarshalSettingsWithLegacyFallback(f *testing.F) {
	seeds := [][]byte{
		[]byte(`lines = [[{ type = "agent-state" }, { type = "model" }]]`),
		[]byte(`lines = [["agent-state", "model", "quota:gemini-5h"]]`),
		[]byte(`lines = [[{ type = "agent-state", hint = "esc to cancel" }, "custom-text:PROD"]]`),
		[]byte("[powerline]\nenabled = true\ntheme = \"nord\"\n[general]\ncolor_level = 3\n"),
		[]byte(`invalid = toml [ broken`),
		[]byte(`lines = [[42]]`),
		[]byte(`lines = [[{ type = "model", raw = "yes" }]]`),
		[]byte("[quota.labels]\ngemini-5h = \"X\"\nlines = [[42]]\n"),
		[]byte("lines = [[42]]\n[quota.labels]\ngemini-5h = \"X\"\n"),
		[]byte(``),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		s1 := types.DefaultSettings()
		before := cloneSettings(s1)
		err := unmarshalSettingsWithLegacyFallback(data, &s1)
		if err != nil {
			if !reflect.DeepEqual(s1, before) {
				t.Fatalf("unmarshalSettingsWithLegacyFallback mutated dst on error:\nbefore: %+v\nafter:  %+v", before, s1)
			}
			return
		}

		s1.ApplyDefaults()
		marshaledBefore, mErr1 := toml.Marshal(s1)
		if mErr1 != nil {
			t.Fatalf("failed to marshal settings after first ApplyDefaults: %v", mErr1)
		}
		s1.ApplyDefaults()
		marshaledAfter, mErr2 := toml.Marshal(s1)
		if mErr2 != nil {
			t.Fatalf("failed to marshal settings after second ApplyDefaults: %v", mErr2)
		}
		if string(marshaledBefore) != string(marshaledAfter) {
			t.Fatalf("ApplyDefaults is not idempotent:\nbefore:\n%s\nafter:\n%s", string(marshaledBefore), string(marshaledAfter))
		}

		s2 := types.DefaultSettings()
		if err2 := unmarshalSettingsWithLegacyFallback(marshaledAfter, &s2); err2 != nil {
			t.Fatalf("failed to re-unmarshal marshaled settings: %v\ntoml:\n%s", err2, string(marshaledAfter))
		}
		s2.ApplyDefaults()
		if !reflect.DeepEqual(s1, s2) {
			t.Fatalf("round-trip mismatch:\ns1: %+v\ns2: %+v\ntoml:\n%s", s1, s2, string(marshaledAfter))
		}
	})
}
