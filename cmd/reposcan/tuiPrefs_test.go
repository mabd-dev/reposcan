package reposcan

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/mabd-dev/reposcan/internal/render/tui/prefs"
)

func TestLoadTuiPrefs_MissingFileIsCreatedWithDefaults(t *testing.T) {
	isolateHome(t)

	if got := loadTuiPrefs(); got != prefs.Defaults() {
		t.Errorf("got %+v, want defaults", got)
	}
	if saved, err := prefs.LoadPrefs(); err != nil || saved != prefs.Defaults() {
		t.Errorf("saved prefs = %+v, err = %v, want defaults", saved, err)
	}
}

func TestLoadTuiPrefs_ExistingFileIsNotChanged(t *testing.T) {
	tests := []struct {
		name, content, want string
	}{
		{"valid", "# mine\ncolorscheme = 'dracula'\n", "dracula"},
		{"corrupted", "colorscheme = [", prefs.Defaults().ColorScheme},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(isolateHome(t), ".config", "reposcan", "tui-prefs.toml")
			if err := errors.Join(
				os.MkdirAll(filepath.Dir(path), 0o755),
				os.WriteFile(path, []byte(tt.content), 0o644),
			); err != nil {
				t.Fatal(err)
			}

			if got := loadTuiPrefs(); got.ColorScheme != tt.want {
				t.Errorf("ColorScheme = %q, want %q", got.ColorScheme, tt.want)
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != tt.content {
				t.Errorf("file changed: %q, err = %v", after, err)
			}
		})
	}
}
