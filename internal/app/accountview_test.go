package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccountAndExternalServiceSetupAreNotExposed(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1440, 4400)
	tt.Frame()

	for _, label := range []string{"Account", "Sign in", "Sign out", "Raagnix Connect"} {
		if tt.HasText(label) {
			t.Errorf("home exposes removed control %q", label)
		}
	}

	a.router.Push("/settings")
	tt.Frame()
	for _, label := range []string{"Sign in", "Sign out", "API key", "Last.fm", "Extensions", "AI Control", "Raagnix Connect"} {
		if tt.HasText(label) {
			t.Errorf("settings exposes removed control %q", label)
		}
	}
	if !tt.HasText("Appearance") || !tt.HasText("Audio quality") || !tt.HasText("Playback") {
		t.Fatalf("core settings disappeared: %q", tt.Texts())
	}
	for _, query := range []string{"sign in", "api key", "last.fm", "mcp", "extensions", "raagnix connect"} {
		if rows := settingsRowsFor(query); len(rows) != 0 {
			t.Errorf("settings search %q still exposes hidden controls: %+v", query, rows)
		}
	}
}
