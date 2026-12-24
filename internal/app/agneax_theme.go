package app

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type agneaxThemeSnapshot struct {
	hasDark bool
	dark    bool
	hasSeed bool
	seed    ui.Color
}

func agneaxThemeConfPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "agneax", "theme.conf")
}

func readAgneaXTheme() agneaxThemeSnapshot {
	var snap agneaxThemeSnapshot
	path := agneaxThemeConfPath()
	if path == "" {
		return snap
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return snap
	}

	var darkMode, isDarkMode *bool
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if val, ok := strings.CutPrefix(trimmed, "DarkMode="); ok {
			b := strings.EqualFold(strings.TrimSpace(val), "true")
			darkMode = &b
		} else if val, ok := strings.CutPrefix(trimmed, "isDarkMode="); ok {
			b := strings.EqualFold(strings.TrimSpace(val), "true")
			isDarkMode = &b
		} else if val, ok := strings.CutPrefix(trimmed, "AccentColor="); ok {
			if idx, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
				snap.hasSeed = true
				snap.seed = agneaxAccentColor(idx)
			}
		}
	}
	if darkMode != nil {
		snap.hasDark, snap.dark = true, *darkMode
	} else if isDarkMode != nil {
		snap.hasDark, snap.dark = true, *isDarkMode
	}
	return snap
}

func agneaxAccentColor(idx int) ui.Color {
	switch idx {
	case 0:
		return ui.RGB(51, 133, 255) // #3385FF Blue
	case 1:
		return ui.RGB(255, 92, 109) // #FF5C6D Red
	case 2:
		return ui.RGB(53, 191, 86) // #35BF56 Green
	case 3:
		return ui.RGB(130, 102, 255) // #8266FF Purple
	case 4:
		return ui.RGB(202, 100, 172) // #CA64AC Pink
	case 5:
		return ui.RGB(255, 120, 0) // #FF7800 Orange
	case 6:
		return ui.RGB(79, 89, 107) // #4F596B Grey
	default:
		return ui.RGB(255, 120, 0) // #FF7800 Orange
	}
}

func (a *app) syncAgneaXTheme() {
	snap := readAgneaXTheme()
	t := &a.theme
	t.agneaxInit = true
	if t.hasAgneaxDark == snap.hasDark && t.agneaxDark == snap.dark &&
		t.hasAgneaxSeed == snap.hasSeed && t.agneaxSeed == snap.seed {
		return
	}
	t.hasAgneaxDark, t.agneaxDark = snap.hasDark, snap.dark
	t.hasAgneaxSeed, t.agneaxSeed = snap.hasSeed, snap.seed
	a.refresh()
}

func (a *app) watchAgneaXTheme() {
	path := agneaxThemeConfPath()
	if path == "" {
		return
	}
	a.syncAgneaXTheme()
	check := func() {
		a.update(a.syncAgneaXTheme)
	}
	a.run(func() {
		dir := filepath.Dir(path)
		_ = os.MkdirAll(dir, 0o755)
		watcher, err := newSettingsWatcher(dir, filepath.Base(path), 20*time.Millisecond, check)
		if err == nil {
			check()
			err = watcher.run(a.stop)
		}
		if err != nil {
			a.every(250*time.Millisecond, check)
		}
	})
}
