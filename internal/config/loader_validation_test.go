package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// helper to temporarily change HOME for tests
func withTempHome(t *testing.T) (restore func(), tempHome string) {
	t.Helper()
	dir := t.TempDir()

	// On Windows, os.UserHomeDir() resolves the home directory by checking USERPROFILE first, then falling back to HOMEDRIVE+HOMEPATH. It only checks HOME as a last resort.
	oldHome := os.Getenv("HOME")
	oldUserProfile := os.Getenv("USERPROFILE")

	os.Setenv("HOME", dir)
	os.Setenv("USERPROFILE", dir)

	restoreEnv := func(key, val string) {
		if val == "" {
			os.Unsetenv(key)
		} else {
			os.Setenv(key, val)
		}
	}

	return func() {
		restoreEnv("HOME", oldHome)
		restoreEnv("USERPROFILE", oldUserProfile)
	}, dir
}

func TestCreateOrReadConfigs_CreatesWhenMissingAndWritesFile(t *testing.T) {
	restore, _ := withTempHome(t)
	defer restore()

	// pick a nested config file path like ~/.config/reposcan/config.toml
	cfgPath, err := DefaultPaths().GetConfigFullPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	cfg, err := CreateOrReadConfigs(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should return defaults and create file
	if len(cfg.Roots) == 0 {
		t.Fatalf("expected defaults with at least one root if HOME is set")
	}

	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected config file created at %s, got err: %v", cfgPath, err)
	}
}

func TestCreateOrReadConfigs_ReadsExistingFile(t *testing.T) {
	restore, _ := withTempHome(t)
	defer restore()

	cfgPath, err := DefaultPaths().GetConfigFullPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Seed a custom config
	seeded := Defaults()
	seeded.Roots = []string{"/tmp/foo", "/tmp/bar"}
	seeded.Output.Type = OutputJson
	if err := writeToFile(seeded, cfgPath); err != nil {
		t.Fatalf("seed write error: %v", err)
	}

	// loader should read without overwriting
	got, err := CreateOrReadConfigs(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Join(got.Roots, ",") != strings.Join(seeded.Roots, ",") || got.Output.Type != OutputJson {
		t.Fatalf("expected to read seeded config, got: %+v", got)
	}
}

// The config path is resolved from the home dir and read as-is, so writes
// must use it as-is too. A home dir with a literal "$" used to be
// env-expanded on write only, sending new configs to a
// different file than the one read back.
func TestCreateOrReadConfigs_HomeWithDollarSign(t *testing.T) {
	home := filepath.Join(t.TempDir(), "dev$REPOSCAN_TEST_VAR")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	t.Setenv("REPOSCAN_TEST_VAR", "expanded")

	cfgPath, err := DefaultPaths().GetConfigFullPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := CreateOrReadConfigs(cfgPath); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected config created at %s: %v", cfgPath, err)
	}

	// A written change must be read back.
	cfg := Defaults()
	cfg.MaxWorkers = 3
	if err := writeToFile(cfg, cfgPath); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := CreateOrReadConfigs(cfgPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if got.MaxWorkers != 3 {
		t.Fatalf("expected written maxWorkers to be read back, got %d", got.MaxWorkers)
	}
}

// Config files written before the theme moved to tui-prefs.toml still have
// output.colorscheme. It must be ignored without affecting the other keys.
func TestCreateOrReadConfigs_IgnoresOldColorscheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	content := "[output]\ncolorscheme = 'dracula'\ntype = 'json'\n\n[tui]\nshowVCS = false\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := CreateOrReadConfigs(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Output.Type != OutputJson || got.ShowVCSColumn() {
		t.Fatalf("keys after colorscheme not loaded: %+v", got)
	}
}

func TestValidate(t *testing.T) {
	cfg := Defaults()
	// Force an invalid root path to trigger an error
	cfg.Roots = []string{"/path/that/does/not/exist"}

	v := Validate(cfg)
	if len(v.Errors) == 0 {
		t.Fatalf("expected errors when roots do not exist")
	}

	// JsonOutputPath: expect warning when dir missing (non-empty)
	cfg = Defaults()
	cfg.Output.JSONPath = "/definitely/missing/dir"
	v = Validate(cfg)
	if len(v.Warnings) == 0 {
		t.Fatalf("expected a warning when JsonOutputPath does not exist")
	}
}

func TestCreateOrReadConfigs_PartialFileKeepsDefaults(t *testing.T) {
	restore, _ := withTempHome(t)
	defer restore()

	cfgPath, err := DefaultPaths().GetConfigFullPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		toml  string
		check func(t *testing.T, got Config)
	}{
		{
			name: "only roots set",
			toml: `roots = ["/x"]`,
			check: func(t *testing.T, got Config) {
				def := Defaults()
				if strings.Join(got.Roots, ",") != "/x" {
					t.Errorf("roots = %v, want [/x]", got.Roots)
				}
				if got.Only != def.Only || got.Output.Type != def.Output.Type {
					t.Errorf("only/output = %q/%q, want defaults %q/%q", got.Only, got.Output.Type, def.Only, def.Output.Type)
				}
				if len(got.DirIgnore) != len(def.DirIgnore) {
					t.Errorf("dirIgnore has %d entries, want %d defaults", len(got.DirIgnore), len(def.DirIgnore))
				}
				if got.MaxWorkers != def.MaxWorkers || !got.ShowVCSColumn() {
					t.Errorf("maxWorkers=%d showVCS=%v, want defaults", got.MaxWorkers, got.ShowVCSColumn())
				}
				if got.Version != def.Version {
					t.Errorf("version = %d, want default %d", got.Version, def.Version)
				}
			},
		},
		{
			name: "no roots key falls back to home",
			toml: `only = "all"`,
			check: func(t *testing.T, got Config) {
				if want := Defaults().Roots; strings.Join(got.Roots, ",") != strings.Join(want, ",") {
					t.Errorf("roots = %v, want default %v", got.Roots, want)
				}
			},
		},
		{
			name: "dirIgnore list replaces defaults, not merged",
			toml: `dirIgnore = ["**/app/**"]`,
			check: func(t *testing.T, got Config) {
				if strings.Join(got.DirIgnore, ",") != "**/app/**" {
					t.Errorf("dirIgnore = %v, want only [**/app/**]", got.DirIgnore)
				}
			},
		},
		{
			name: "lowercase dirignore from older config files still works",
			toml: `dirignore = ["**/app/**"]`,
			check: func(t *testing.T, got Config) {
				if strings.Join(got.DirIgnore, ",") != "**/app/**" {
					t.Errorf("dirIgnore = %v, want only [**/app/**]", got.DirIgnore)
				}
			},
		},
		{
			name: "explicit empty dirIgnore clears defaults",
			toml: "dirIgnore = []",
			check: func(t *testing.T, got Config) {
				if len(got.DirIgnore) != 0 {
					t.Errorf("dirIgnore = %v, want empty", got.DirIgnore)
				}
			},
		},
		{
			name: "output table with only type keeps other fields",
			toml: "[output]\ntype = \"json\"\n[tui]\nshowVCS = false",
			check: func(t *testing.T, got Config) {
				if got.Output.Type != OutputJson || got.ShowVCSColumn() {
					t.Errorf("output=%q showVCS=%v, want json/false", got.Output.Type, got.ShowVCSColumn())
				}
				if got.Only != Defaults().Only {
					t.Errorf("only = %q, want default", got.Only)
				}
			},
		},
		{
			// run() has no case for "table", so an unmapped value prints nothing.
			name: "pre-v1.3.7 output type table maps to interactive",
			toml: "[output]\ntype = \"table\"",
			check: func(t *testing.T, got Config) {
				if got.Output.Type != OutputInteractive {
					t.Errorf("output = %q, want %q", got.Output.Type, OutputInteractive)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(cfgPath, []byte(tt.toml), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := CreateOrReadConfigs(cfgPath)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tt.check(t, got)
		})
	}
}

func TestCreateOrReadConfigs_InvalidFile_ReturnsError(t *testing.T) {
	tests := []struct {
		name string
		toml string
		// want lists what the message must contain besides the file path.
		want []string
	}{
		{
			name: "syntax error",
			toml: "only = \"all\"\nroots = = [\"/x\"]\n",
			want: []string{"line 2", "column 9", "toml:", "roots = = "},
		},
		{
			name: "unclosed array",
			toml: "roots = [",
			want: []string{"line 1", "toml:"},
		},
		{
			name: "wrong value type",
			toml: "only = \"all\"\nmaxWorkers = \"abc\"\n",
			want: []string{"line 2", "toml:", "maxWorkers"},
		},
		{
			name: "output as a string, the format before [output]",
			toml: "output = \"json\"\n",
			want: []string{"line 1", "toml:", "output"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(tt.toml), 0o644); err != nil {
				t.Fatal(err)
			}

			_, err := CreateOrReadConfigs(path)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			for _, want := range append(tt.want, path) {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error does not mention %q:\n%v", want, err)
				}
			}

			after, readErr := os.ReadFile(path)
			if readErr != nil || string(after) != tt.toml {
				t.Errorf("config file changed: %q, err = %v", after, readErr)
			}
		})
	}
}

func TestCreateOrReadConfigs_UnreadableFile_ReturnsError(t *testing.T) {
	// A directory exists but cannot be read as a file, on every platform.
	path := t.TempDir()
	_, err := CreateOrReadConfigs(path)
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("expected an error mentioning %s, got %v", path, err)
	}
}

// Files that are valid TOML must keep loading, even with nothing useful in them.
func TestCreateOrReadConfigs_HarmlessFile_Loads(t *testing.T) {
	tests := []struct{ name, toml string }{
		{name: "empty", toml: ""},
		{name: "only comments", toml: "# nothing here\n"},
		{name: "unknown keys", toml: "nope = 1\n[other]\nkey = \"x\"\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, []byte(tt.toml), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := CreateOrReadConfigs(path)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if want := Defaults(); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want defaults %+v", got, want)
			}
		})
	}
}

func TestCreateOrReadConfigs_SampleConfigLoads(t *testing.T) {
	if _, err := CreateOrReadConfigs(filepath.Join("..", "..", "sample", "config.toml")); err != nil {
		t.Fatalf("sample config does not load: %v", err)
	}
}
