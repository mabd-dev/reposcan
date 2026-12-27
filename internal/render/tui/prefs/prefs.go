// Package prefs loads and saves the TUI state that reposcan manages itself,
// such as the selected color scheme. It is separate from config.toml, which
// belongs to the user.
package prefs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mabd-dev/reposcan/internal/config"
	"github.com/mabd-dev/reposcan/internal/utils"
	"github.com/pelletier/go-toml/v2"
)

const fileName = "tui-prefs.toml"

// Errors returned by LoadPrefs. They are wrapped, so check them with errors.Is.
var (
	// ErrPrefsNotFound means the prefs file does not exist.
	ErrPrefsNotFound = errors.New("tui prefs file not found")

	// ErrPrefsCorrupted means the prefs file exists but is not valid TOML, or
	// one of its values has the wrong type.
	ErrPrefsCorrupted = errors.New("tui prefs file is corrupted")
)

// Prefs holds the TUI preferences saved between runs.
type Prefs struct {
	// Version is the format of the prefs file, for future migrations.
	Version int `toml:"version"`

	ColorScheme string `toml:"colorscheme"`
}

// Defaults returns the preferences used when none are saved.
func Defaults() Prefs {
	return Prefs{
		Version:     1,
		ColorScheme: "catppuccin-mocha",
	}
}

// LoadPrefs reads the prefs file. Keys missing from the file keep their
// default value.
//
// On any error it returns Defaults() with the error, so the result is always
// usable. The error is ErrPrefsNotFound, ErrPrefsCorrupted, or the underlying
// error for anything else (e.g. permission denied). It never writes to disk.
func LoadPrefs() (Prefs, error) {
	path, err := filePath()
	if err != nil {
		return Defaults(), err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Defaults(), fmt.Errorf("%w: %s", ErrPrefsNotFound, path)
	}
	if err != nil {
		return Defaults(), err
	}

	prefs := Defaults()
	if err := toml.Unmarshal(data, &prefs); err != nil {
		// prefs may be partly filled at this point, so don't return it.
		return Defaults(), fmt.Errorf("%w: %s: %w", ErrPrefsCorrupted, path, err)
	}
	return prefs, nil
}

// SavePrefs writes prefs to the prefs file, replacing its content. The file
// and its parent directories are created if needed.
func SavePrefs(prefs Prefs) error {
	path, err := filePath()
	if err != nil {
		return err
	}

	data, err := toml.Marshal(prefs)
	if err != nil {
		return err
	}
	return utils.WriteToFile(data, path)
}

// filePath returns the prefs file path, in the same directory as config.toml.
func filePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, config.DefaultConfigDir, fileName), nil
}
