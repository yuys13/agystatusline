package tui

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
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

func lineMultisetKey(line []types.WidgetItem) string {
	var out string
	for _, w := range line {
		out += w.Type + "|" + w.Text + ","
	}
	return out
}

func assertModelInvariants(t *testing.T, m Model) {
	t.Helper()

	_ = m.View()

	if m.cursor < 0 {
		t.Fatalf("cursor became negative: %d (menu=%q)", m.cursor, m.activeMenu)
	}
	if m.themeIndex < 0 || m.themeIndex >= len(m.themes) {
		t.Fatalf("themeIndex out of bounds: %d (len=%d)", m.themeIndex, len(m.themes))
	}
	if m.themes[m.themeIndex].value != m.settings.Powerline.Theme {
		t.Fatalf("theme mismatch: themes[%d]=%q != %q", m.themeIndex, m.themes[m.themeIndex].value, m.settings.Powerline.Theme)
	}
	if m.separatorIndex < 0 || m.separatorIndex >= len(m.separators) {
		t.Fatalf("separatorIndex out of bounds: %d (len=%d)", m.separatorIndex, len(m.separators))
	}
	if m.startCapIndex < 0 || m.startCapIndex >= len(m.startCaps) {
		t.Fatalf("startCapIndex out of bounds: %d (len=%d)", m.startCapIndex, len(m.startCaps))
	}
	if m.endCapIndex < 0 || m.endCapIndex >= len(m.endCaps) {
		t.Fatalf("endCapIndex out of bounds: %d (len=%d)", m.endCapIndex, len(m.endCaps))
	}
	if m.colorLevelIndex < 0 || m.colorLevelIndex >= len(colorLevelsList) {
		t.Fatalf("colorLevelIndex out of bounds: %d (len=%d)", m.colorLevelIndex, len(colorLevelsList))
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
		maxCursor = len(m.themes) - 1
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

func isSelectMenu(menu string) bool {
	switch menu {
	case menuSelectTheme, menuSelectSeparator, menuSelectStartCap, menuSelectEndCap, menuSelectColorLevel:
		return true
	default:
		return false
	}
}

func FuzzModelUpdate(f *testing.F) {
	f.Add(uint8(0), []byte{7, 4, 1, 7, 8, 8, 9})
	f.Add(uint8(0), []byte{1, 7, 0, 7, 1, 7, 1, 7, 8, 1, 1, 7})
	f.Add(uint8(1), []byte{7, 4, 7, 5, 8, 9})
	f.Add(uint8(2), []byte{1, 0, 7, 7, 4, 6, 1, 7, 8, 8, 10})
	f.Add(uint8(3), []byte{1, 7, 1, 1, 7, 8})
	f.Add(uint8(4), []byte{1, 7, 1, 7, 1, 7, 8})
	f.Add(uint8(5), []byte{1, 1, 7, 8, 9})
	f.Add(uint8(6), []byte{1, 1, 1, 7, 1, 7})

	f.Fuzz(func(t *testing.T, initialMode uint8, keyOps []byte) {
		tmpDir := t.TempDir()
		cfgPath := filepath.Join(tmpDir, "settings.toml")

		var m Model
		switch initialMode % 7 {
		case 0:
			m = NewModel(types.DefaultSettings(), cfgPath)
		case 1:
			s := types.DefaultSettings()
			s.Lines = [][]types.WidgetItem{}
			m = NewModel(s, cfgPath)
		case 2:
			s := types.DefaultSettings()
			s.Powerline.Theme = "custom-corrupt"
			s.Powerline.Separator = "♦"
			s.General.ColorLevel = 3
			m = NewModel(s, cfgPath, "settings.toml is not valid TOML")
		case 3:
			s := types.DefaultSettings()
			s.Powerline.Separator = "\uE0B0 "
			m = NewModel(s, cfgPath)
		case 4:
			s := types.DefaultSettings()
			s.Powerline.Theme = "custom"
			s.Powerline.Separator = "★"
			s.Powerline.StartCaps = "<<"
			s.Powerline.EndCaps = ">>"
			m = NewModel(s, cfgPath)
		case 5:
			s := types.DefaultSettings()
			s.General.ColorLevel = 99
			m = NewModel(s, cfgPath)
		case 6:
			blocker := filepath.Join(tmpDir, "blocker")
			_ = os.WriteFile(blocker, []byte("x"), 0644)
			cfgPath = filepath.Join(blocker, "settings.toml")
			m = NewModel(types.DefaultSettings(), cfgPath)
		}

		assertModelInvariants(t, m)

		limit := min(len(keyOps), 64)
		for i := range limit {
			if m.quitting {
				beforeQuit := m
				afterExtra, extraCmd := m.Update(keyCode(tea.KeyDown))
				if extraCmd != nil || !reflect.DeepEqual(afterExtra.(Model), beforeQuit) {
					t.Fatalf("model mutated after quitting")
				}
				break
			}

			key := fuzzKeyPress(keyOps[i])
			prevMenu := m.activeMenu
			prevMove := m.moveMode
			prevSettings := m.settings
			var prevLinesKeys []string
			var prevWidgets []types.WidgetItem
			if prevMove && prevMenu == menuLines {
				prevLinesKeys = make([]string, len(m.settings.Lines))
				for li, l := range m.settings.Lines {
					prevLinesKeys[li] = lineMultisetKey(l)
				}
				slices.Sort(prevLinesKeys)
			} else if prevMove && prevMenu == menuItems && m.selectedLine >= 0 && m.selectedLine < len(m.settings.Lines) {
				prevWidgets = slices.Clone(m.settings.Lines[m.selectedLine])
			}

			next, cmd := m.Update(key)
			m = next.(Model)
			if (cmd != nil) != m.quitting {
				t.Fatalf("expected (cmd != nil) == quitting, got cmd!=nil=%v quitting=%v (menu=%q)", cmd != nil, m.quitting, m.activeMenu)
			}
			assertModelInvariants(t, m)

			// Pressing Esc inside any select submenu must leave settings unchanged.
			if key.Code == tea.KeyEscape && isSelectMenu(prevMenu) && !reflect.DeepEqual(m.settings, prevSettings) {
				t.Fatalf("Esc in %q mutated settings", prevMenu)
			}

			// Moving up/down in moveMode must preserve element multiset.
			if prevMove && (key.Code == tea.KeyUp || key.Code == tea.KeyDown || key.Text == "k" || key.Text == "j") {
				if prevMenu == menuLines {
					gotKeys := make([]string, len(m.settings.Lines))
					for li, l := range m.settings.Lines {
						gotKeys[li] = lineMultisetKey(l)
					}
					slices.Sort(gotKeys)
					if !reflect.DeepEqual(gotKeys, prevLinesKeys) {
						t.Fatalf("moveMode in lines changed multiset: got %v want %v", gotKeys, prevLinesKeys)
					}
				} else if prevMenu == menuItems && m.selectedLine >= 0 && m.selectedLine < len(m.settings.Lines) {
					gotW := slices.Clone(m.settings.Lines[m.selectedLine])
					cmp := func(a, b types.WidgetItem) int {
						if a.Type < b.Type {
							return -1
						}
						if a.Type > b.Type {
							return 1
						}
						if a.Text < b.Text {
							return -1
						}
						if a.Text > b.Text {
							return 1
						}
						return 0
					}
					slices.SortFunc(gotW, cmp)
					slices.SortFunc(prevWidgets, cmp)
					if !reflect.DeepEqual(gotW, prevWidgets) {
						t.Fatalf("moveMode in items changed multiset: got %v want %v", gotW, prevWidgets)
					}
				}
			}
		}

		// Discard/quit without saving must not create a config file.
		if !m.saved && initialMode%7 != 6 {
			if _, err := os.Stat(cfgPath); err == nil {
				t.Fatalf("config file created even though saved=false")
			}
		}

		// Liveness: bounded Esc presses followed by 'q' must always reach quitting=true.
		probe := m
		for range 5 {
			if probe.quitting {
				break
			}
			next, _ := probe.Update(keyCode(tea.KeyEscape))
			probe = next.(Model)
		}
		if !probe.quitting {
			next, _ := probe.Update(keyRune('q'))
			probe = next.(Model)
		}
		if !probe.quitting {
			t.Fatalf("failed to exit TUI via bounded Esc+q from menu=%q moveMode=%v", m.activeMenu, m.moveMode)
		}
	})
}
