package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/mabd-dev/reposcan/internal/utils"
	"github.com/pelletier/go-toml/v2"
)

// tomlMarshal is a test seam for forcing marshal failures from writeToFile.
var tomlMarshal = toml.Marshal

// writeToFile serializes config to TOML and writes it to path.
// Parent directories are created if necessary.
func writeToFile(config Config, path string) error {

	data, err := tomlMarshal(config)
	if err != nil {
		return err
	}

	return utils.WriteToFile(data, path)
}

// Load reads a TOML configuration file from path into conf.
func Load(conf *Config, path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return toml.Unmarshal(b, conf)
}

// CreateOrReadConfigs loads configuration from the user's home directory.
// If the config file does not exist, it writes a Defaults() config to disk
// and returns that default configuration. A file that cannot be read or parsed
// is an error, so a run never continues with half-applied settings.
func CreateOrReadConfigs(path string) (Config, error) {
	configFileExists, err := utils.FileExists(path)
	if err != nil {
		fmt.Println("Failed to read user config file, error=", err)
		return Config{}, err
	}

	// Start from Defaults() so keys missing from the file keep their default.
	// A key present in the file replaces the default, so `dirIgnore = []` still clears it.
	configs := Defaults()
	if configFileExists {
		if err := Load(&configs, path); err != nil {
			return Config{}, describeLoadError(path, err)
		}
	} else if err := writeToFile(configs, path); err != nil {
		// The defaults still work without a file, so warn and continue.
		// stderr keeps the JSON report on stdout valid.
		fmt.Fprintf(os.Stderr, "Warning: could not create config file %s: %v\n", path, err)
	}
	// "table" was the default before v1.3.7 and may still be in older config files.
	if configs.Output.Type == OutputTable {
		configs.OutputTypeFromLegacyTable = true
		configs.Output.Type = OutputInteractive
	}

	return configs, nil

}

// describeLoadError adds the config path to err and, for TOML errors, the
// position and an excerpt of the offending lines.
func describeLoadError(path string, err error) error {
	var decodeErr *toml.DecodeError
	if errors.As(err, &decodeErr) {
		line, column := decodeErr.Position()
		return fmt.Errorf("invalid config file %s (line %d, column %d): %w\n\n%s",
			path, line, column, err, decodeErr.String())
	}
	return fmt.Errorf("failed to load config file %s: %w", path, err)
}
