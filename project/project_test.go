package project

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Heliodex/tracker/load"
)

func TestSlug(t *testing.T) {
	tests := map[string]string{"": "sample", "  ": "sample", "Bass 2": "bass-2", "Kick Drum!": "kick-drum"}

	for in, want := range tests {
		if got := slug(in); got != want {
			t.Errorf("slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func loadModule(t *testing.T, path string) (data []byte) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func TestExportRefusesOverRecipe(t *testing.T) {
	orig, err := load.Read(bytes.NewBuffer(loadModule(t, "../track3.xm")))
	if err != nil {
		t.Fatal(err)
	}

	// export once to find the name the first sample is written to
	probe := filepath.Join(t.TempDir(), "probe")

	if err := Export(orig, probe, false); err != nil {
		t.Fatal(err)
	}

	matches, err := filepath.Glob(filepath.Join(probe, "samples", "*.wav"))
	if err != nil {
		t.Fatal(err)
	}

	if len(matches) == 0 {
		t.Fatal("export wrote no samples")
	}

	base := strings.TrimSuffix(matches[0], ".wav")

	rel, err := filepath.Rel(probe, base)
	if err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(t.TempDir(), "song")
	recipePath := filepath.Join(dir, rel+".txt")

	if err := os.MkdirAll(filepath.Dir(recipePath), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(recipePath, []byte("Frames: 8\nLayer: sine 100 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Export(orig, dir, true); err == nil {
		t.Error("expected an error")
	}
}

func TestExportRefusesToOverwrite(t *testing.T) {
	orig, err := load.Read(bytes.NewBuffer(loadModule(t, "../track3.xm")))
	if err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(t.TempDir(), "song")

	if err := Export(orig, dir, false); err != nil {
		t.Fatalf("first export: %v", err)
	}

	if err := Export(orig, dir, false); err == nil {
		t.Error("expected an error without force")
	}

	if err := Export(orig, dir, true); err != nil {
		t.Errorf("forced export: %v", err)
	}
}
