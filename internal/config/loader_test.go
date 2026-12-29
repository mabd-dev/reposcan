package config

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWriteToFileAndLoad_RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reposcan", "config.toml")
	want := Defaults()
	want.Roots = []string{"/tmp/a", "/tmp/b"}
	want.DirIgnore = []string{"**/node_modules/**", "**/.git/**"}
	want.Only = OnlyUnpulled
	want.Output = Output{
		Type:     OutputJson,
		JSONPath: "/tmp/out",
	}
	want.CountStashAsDirty = true
	want.MaxWorkers = 16
	want.Debug = true
	want.NoTelemetry = true
	want.Version = 2

	if err := writeToFile(want, path); err != nil {
		t.Fatalf("write configs: %v", err)
	}

	var got Config
	if err := Load(&got, path); err != nil {
		t.Fatalf("load configs: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("config mismatch:\n got: %+v\nwant: %+v", got, want)
	}
}

func TestLoad_WhenFileIsMissing_ReturnsError(t *testing.T) {
	var cfg Config
	if err := Load(&cfg, filepath.Join(t.TempDir(), "missing.toml")); err == nil {
		t.Fatal("expected error for missing config file")
	}
}

func TestWriteToFile_WhenMarshalFails_ReturnsError(t *testing.T) {
	marshalErr := errors.New("marshal failed")
	originalMarshal := tomlMarshal
	tomlMarshal = func(any) ([]byte, error) {
		return nil, marshalErr
	}
	t.Cleanup(func() {
		tomlMarshal = originalMarshal
	})

	err := writeToFile(Defaults(), filepath.Join(t.TempDir(), "config.toml"))
	if !errors.Is(err, marshalErr) {
		t.Fatalf("expected marshal error, got %v", err)
	}
}

func TestCreateOrReadConfigs_WhenPathStatFails_ReturnsError(t *testing.T) {
	// NUL is rejected by filesystem APIs on all supported platforms.
	if _, err := CreateOrReadConfigs("\x00"); err == nil {
		t.Fatal("expected error for invalid config path")
	}
}

// Failing to save the defaults must not stop the run, only warn on stderr.
func TestCreateOrReadConfigs_WhenDefaultsCannotBeWritten_WarnsAndReturnsDefaults(t *testing.T) {
	originalMarshal := tomlMarshal
	tomlMarshal = func(any) ([]byte, error) { return nil, errors.New("write failed") }
	t.Cleanup(func() { tomlMarshal = originalMarshal })

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	originalStderr := os.Stderr
	os.Stderr = w
	path := filepath.Join(t.TempDir(), "config.toml")
	got, err := CreateOrReadConfigs(path)
	os.Stderr = originalStderr
	w.Close()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	stderr, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	if want := Defaults(); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want defaults %+v", got, want)
	}
	for _, want := range []string{"Warning:", path, "write failed"} {
		if !strings.Contains(string(stderr), want) {
			t.Errorf("stderr does not mention %q: %q", want, stderr)
		}
	}
}
