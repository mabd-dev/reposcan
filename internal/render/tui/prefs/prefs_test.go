package prefs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// setTestHome points the prefs file at a temp home and returns its path.
func setTestHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	return filepath.Join(home, ".config", "reposcan", "tui-prefs.toml")
}

func TestLoadPrefs(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    Prefs
		wantErr error
	}{
		{"valid", "version = 2\ncolorscheme = \"dracula\"", Prefs{Version: 2, ColorScheme: "dracula"}, nil},
		{"missing version keeps default", `colorscheme = "dracula"`, Prefs{Version: 1, ColorScheme: "dracula"}, nil},
		{"missing keys keep defaults", "# my notes\n", Defaults(), nil},
		{"invalid toml", "version = 2\ncolorscheme = \"dracula\"\nbroken = [", Defaults(), ErrPrefsCorrupted},
		{"wrong type", "version = 2\ncolorscheme = 5", Defaults(), ErrPrefsCorrupted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := setTestHome(t)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}

			got, err := LoadPrefs()
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}

			after, err := os.ReadFile(path)
			if err != nil || string(after) != tt.content {
				t.Errorf("file changed by load: %q, err = %v", after, err)
			}
		})
	}
}

func TestLoadPrefs_NotFound(t *testing.T) {
	path := setTestHome(t)

	got, err := LoadPrefs()
	if !errors.Is(err, ErrPrefsNotFound) {
		t.Errorf("err = %v, want ErrPrefsNotFound", err)
	}
	if got != Defaults() {
		t.Errorf("got %+v, want defaults", got)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("load must not create the file, stat err = %v", err)
	}
}

func TestLoadPrefs_OtherReadError(t *testing.T) {
	// A directory in place of the file exists but cannot be read as a file.
	if err := os.MkdirAll(setTestHome(t), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := LoadPrefs()
	if err == nil || errors.Is(err, ErrPrefsNotFound) || errors.Is(err, ErrPrefsCorrupted) {
		t.Errorf("err = %v, want the underlying read error", err)
	}
	if got != Defaults() {
		t.Errorf("got %+v, want defaults", got)
	}
}

func TestSavePrefs_RoundTrip(t *testing.T) {
	path := setTestHome(t)

	// The first save creates the file, the second replaces it.
	for _, scheme := range []string{"dracula", "nord"} {
		want := Prefs{Version: 2, ColorScheme: scheme}
		if err := SavePrefs(want); err != nil {
			t.Fatalf("save: %v", err)
		}
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("prefs not saved at the expected path: %v", err)
		}
		got, err := LoadPrefs()
		if err != nil || got != want {
			t.Errorf("got %+v, err = %v, want %+v", got, err, want)
		}
	}
}

func TestPrefs_HomeDirNotFound(t *testing.T) {
	for _, key := range []string{"HOME", "USERPROFILE", "HOMEDRIVE", "HOMEPATH"} {
		t.Setenv(key, "")
	}

	got, err := LoadPrefs()
	if err == nil || errors.Is(err, ErrPrefsNotFound) || errors.Is(err, ErrPrefsCorrupted) {
		t.Errorf("load err = %v, want the home lookup error", err)
	}
	if got != Defaults() {
		t.Errorf("got %+v, want defaults", got)
	}
	if err := SavePrefs(Defaults()); err == nil {
		t.Error("save: want an error when the home dir is not found")
	}
}

func TestSavePrefs_WriteFails(t *testing.T) {
	path := setTestHome(t)
	// A regular file where ~/.config should be makes creating the dirs fail.
	configDir := filepath.Dir(filepath.Dir(path))
	if err := os.WriteFile(configDir, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SavePrefs(Defaults()); err == nil {
		t.Error("want an error when the prefs file cannot be written")
	}
}
