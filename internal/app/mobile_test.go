package app

import (
	"testing"

	"github.com/agneax/raagnix/internal/youtube"
)

func TestMobileResponsiveLayout(t *testing.T) {
	a := newTestApp(t)
	a.current = youtube.MusicItem{
		VideoID:  "mobile-track",
		Title:    "Ember Drift",
		Subtitle: "Kavya Rao",
	}
	tt, _ := sizedWindow(t, a, 390, 844)
	tt.Frame()

	// Desktop navigation rail toggle should not be rendered on mobile.
	if _, ok := tt.Find("Expand navigation"); ok {
		t.Fatalf("desktop rail rendered on mobile viewport (390x844)")
	}

	// Bottom navigation items should be present.
	for _, label := range []string{"Home", "Explore", "Podcasts", "Saved", "Settings"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("bottom navigation missing %q", label)
		}
	}

	// Compact player bar should show essential transport and hide secondary bar controls.
	for _, label := range []string{"Open the player", "Previous", "Play", "Next"} {
		if _, ok := tt.Find(label); !ok {
			t.Errorf("mobile player bar missing %q", label)
		}
	}
	for _, hidden := range []string{"Shuffle", "Repeat", "Full screen", "Up next"} {
		if _, ok := tt.Find(hidden); ok {
			t.Errorf("mobile player bar should hide %q", hidden)
		}
	}

	// Tapping Explore in the bottom bar navigates to /explore.
	tt.Click("Explore")
	tt.Frame()
	if r, _ := a.route(); r.id != routeExplore {
		t.Errorf("route after tapping Explore = %v, want routeExplore", r.id)
	}
}
