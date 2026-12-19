package tui

import (
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/yuys13/agystatusline/types"
)

func fuzzKeyPress(op byte) tea.KeyPressMsg {
	keys := []tea.KeyPressMsg{
		keyCode(tea.KeyUp),
		keyCode(tea.KeyDown),
		keyRune('k'),
		keyRune('j'),
		keyRune('a'),
		keyRune('d'),
		keyRune('m'),
		keyCode(tea.KeyEnter),
		keyCode(tea.KeyEscape),
		keyRune('q'),
		keyCtrl('c'),
	}
	return keys[int(op)%len(keys)]
}

func assertModelInvariants(t *testing.T, m Model) {
	t.Helper()

	_ = m.View()

	if m.cursor < 0 {
		t.Fatalf("cursor became negative: %d (menu=%q)", m.cursor, m.activeMenu)
	}

	var maxCursor int
	switch m.activeMenu {
	case menuCorruptedConfig:
		maxCursor = 1
	case menuMain:
		maxCursor = 4
	case menuPowerline:
		maxCursor = 5
	case menuLines:
		if len(m.settings.Lines) > 0 {
			maxCursor = len(m.settings.Lines) - 1
		}
	case menuItems:
		if m.selectedLine < 0 || m.selectedLine >= len(m.settings.Lines) {
			t.Fatalf("selectedLine out of range in menuItems: %d (len=%d)", m.selectedLine, len(m.settings.Lines))
		}
		if len(m.settings.Lines[m.selectedLine]) > 0 {
			maxCursor = len(m.settings.Lines[m.selectedLine]) - 1
		}
	case menuAddWidget:
		if m.selectedLine < 0 || m.selectedLine >= len(m.settings.Lines) {
			t.Fatalf("selectedLine out of range in menuAddWidget: %d (len=%d)", m.selectedLine, len(m.settings.Lines))
		}
		maxCursor = len(widgetTypes) - 1
	case menuSelectTheme:
		maxCursor = len(themesList) - 1
	case menuSelectSeparator:
		maxCursor = len(m.separators) - 1
	case menuSelectStartCap:
		maxCursor = len(m.startCaps) - 1
	case menuSelectEndCap:
		maxCursor = len(m.endCaps) - 1
	case menuSelectColorLevel:
		maxCursor = len(colorLevelsList) - 1
	default:
		t.Fatalf("unexpected activeMenu: %q", m.activeMenu)
	}

	if m.cursor > maxCursor {
		t.Fatalf("cursor %d out of bounds [0, %d] in menu %q", m.cursor, maxCursor, m.activeMenu)
	}

	if m.moveMode {
		validLinesMove := m.activeMenu == menuLines && len(m.settings.Lines) > 1
		validItemsMove := m.activeMenu == menuItems && m.selectedLine >= 0 && m.selectedLine < len(m.settings.Lines) && len(m.settings.Lines[m.selectedLine]) > 1
		if !validLinesMove && !validItemsMove {
			t.Fatalf("moveMode=true in invalid state: menu=%q, lines=%d, selectedLine=%d", m.activeMenu, len(m.settings.Lines), m.selectedLine)
		}
	}
}

func FuzzModelUpdate(f *testing.F) {
	f.Add(uint8(0), []byte{7, 4, 1, 7, 8, 8, 9})
	f.Add(uint8(0), []byte{1, 7, 0, 7, 1, 7, 1, 7, 8, 1, 1, 7})
	f.Add(uint8(1), []byte{7, 4, 7, 5, 8, 9})
	f.Add(uint8(2), []byte{1, 0, 7, 7, 4, 6, 1, 7, 8, 8, 10})

	f.Fuzz(func(t *testing.T, initialMode uint8, keyOps []byte) {
		cfgPath := filepath.Join(t.TempDir(), "settings.toml")

		var m Model
		switch initialMode % 3 {
		case 0:
			m = NewModel(types.DefaultSettings(), cfgPath)
		case 1:
			s := types.DefaultSettings()
			s.Lines = [][]types.WidgetItem{}
			m = NewModel(s, cfgPath)
		case 2:
			m = NewModel(types.DefaultSettings(), cfgPath, "settings.toml is not valid TOML")
		}

		assertModelInvariants(t, m)

		limit := min(len(keyOps), 64)
		for i := range limit {
			if m.quitting {
				break
			}
			next, cmd := m.Update(fuzzKeyPress(keyOps[i]))
			m = next.(Model)
			if (cmd != nil) != m.quitting {
				t.Fatalf("expected (cmd != nil) == quitting, got cmd!=nil=%v quitting=%v (menu=%q)", cmd != nil, m.quitting, m.activeMenu)
			}
			assertModelInvariants(t, m)
		}
	})
}
