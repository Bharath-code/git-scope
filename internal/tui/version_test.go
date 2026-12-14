package tui

import (
	"strings"
	"testing"

	"github.com/Bharath-code/git-scope/internal/config"
)

func TestDashboardDisplaysBuildVersion(t *testing.T) {
	for _, version := range []string{"1.4.0", "2.0.0-rc.1", "dev"} {
		t.Run(version, func(t *testing.T) {
			m := NewModel(&config.Config{}, version)
			m.state = StateReady
			if view := m.View(); !strings.Contains(view, " v"+version) {
				t.Errorf("dashboard does not display build version %q", version)
			}
		})
	}
}
