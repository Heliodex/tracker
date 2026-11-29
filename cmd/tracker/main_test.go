package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Heliodex/tracker/load"
	"github.com/Heliodex/tracker/song"
)

func TestBuildSongGo(t *testing.T) {
	// track5 is a song.go folder, which the program builds into song.xm
	const dir string = "../../tracks/track5"

	var stdout, stderr bytes.Buffer

	if err := run([]string{"build", "-no-opus", dir}, nil, &stdout, &stderr); err != nil {
		t.Fatalf("build: %v\n%s", err, stderr.String())
	}

	data, err := os.ReadFile(filepath.Join(dir, "song.xm"))
	if err != nil {
		t.Fatalf("song.xm not written: %v", err)
	}

	if _, err := load.Read(bytes.NewBuffer(data)); err != nil {
		t.Errorf("load.Read: %v", err)
	}
}

func TestBuildSongGoRejectsOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if err := run([]string{"build", "-no-opus", "-o", "x.xm", "../../tracks/track5"}, nil, &stdout, &stderr); err == nil {
		t.Error("expected an error")
	}
}

func TestBuildRejectsTextSong(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "song.txt")

	if err := os.WriteFile(in, []byte("Name: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer

	if err := run([]string{"build", "-no-opus", in}, nil, &stdout, &stderr); err == nil {
		t.Error("expected an error for a text song")
	}
}

func TestExportFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "song")

	var stdout, stderr bytes.Buffer

	if err := run([]string{"export", "-d", dir, "../../track3.xm"}, nil, &stdout, &stderr); err != nil {
		t.Fatalf("export: %v", err)
	}

	if stdout.Len() != 0 {
		t.Errorf("expected no stdout, got %d bytes", stdout.Len())
	}

	if _, err := os.Stat(filepath.Join(dir, "song.txt")); err != nil {
		t.Errorf("song.txt missing: %v", err)
	}

	if matches, _ := filepath.Glob(filepath.Join(dir, "samples", "*.wav")); len(matches) == 0 {
		t.Errorf("no WAV files written")
	}
}

func TestExportFolderAcceptsOutputFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "song")

	var stdout, stderr bytes.Buffer

	if err := run([]string{"export", "-o", dir, "../../track3.xm"}, nil, &stdout, &stderr); err != nil {
		t.Fatalf("export: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "song.txt")); err != nil {
		t.Errorf("song.txt missing: %v", err)
	}
}

func TestExportFolderRejectsBothFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if err := run([]string{"export", "-d", t.TempDir(), "-o", t.TempDir(), "../../track3.xm"}, nil, &stdout, &stderr); err == nil {
		t.Error("expected an error")
	}
}

func TestOpusCommand(t *testing.T) {
	const songGo = `package main

import (
	"log"

	"github.com/Heliodex/tracker/song"
)

func main() {
	s := song.New("tiny", "Tester", 1)
	ins := s.Instrument(song.Instrument{Name: "tone", Recipe: "Frames: 64\nLayer: sine 130 0.5\n"})
	p := s.Pattern(1)

	p.Hit(0, 0, "C-4", ins)
	s.Play(p)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
`

	if err := checkOpusTools(); err != nil {
		t.Skip(err)
	}

	// the song is built with go run, so its folder must be inside this module
	root, err := os.MkdirTemp(filepath.Join("..", "..", "tracks"), "opustest-")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		os.RemoveAll(root)
	})

	dir := filepath.Join(root, "track1")

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "song.go"), []byte(songGo), 0o644); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(root, "out")

	var stdout, stderr bytes.Buffer

	if err := run([]string{"opus", "-tracks", root, "-out", out}, nil, &stdout, &stderr); err != nil {
		t.Fatalf("opus: %v\n%s", err, stderr.String())
	}

	data, err := os.ReadFile(filepath.Join(out, "1: tiny - Tester.opus"))
	if err != nil {
		t.Fatalf("Opus file missing: %v\n%s", err, stdout.String())
	}

	if !bytes.HasPrefix(data, []byte("OggS")) {
		t.Error("the Opus file is not an Ogg stream")
	}
}

func TestRenderNeedsWavOutput(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "lead.txt")

	if err := os.WriteFile(in, []byte("Frames: 64\nLayer: sine 130 0.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer

	if err := run([]string{"render", "-o", filepath.Join(dir, "other.txt"), in}, nil, &stdout, &stderr); err == nil {
		t.Error("expected an error for a non-WAV output")
	}
}

func TestRenderRecipe(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "lead.txt")
	out := filepath.Join(dir, "preview.wav")

	if err := os.WriteFile(in, []byte("Frames: 64\nLayer: square 130 0.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer

	if err := run([]string{"render", "-o", out, in}, nil, &stdout, &stderr); err != nil {
		t.Fatalf("render: %v", err)
	}

	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.HasPrefix(data, []byte("RIFF")) {
		t.Errorf("output is not a WAV file")
	}
}

func TestRenderRefusesBesideRecipe(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "lead.txt")

	if err := os.WriteFile(in, []byte("Frames: 64\nLayer: sine 130 0.5\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer

	if err := run([]string{"render", "-o", filepath.Join(dir, "lead.wav"), in}, nil, &stdout, &stderr); err == nil {
		t.Error("expected an error")
	}
}

func TestSongOpusName(t *testing.T) {
	const want string = "10: low tide - DeepSeek V4.1 Flash.opus"

	got, err := songOpusName("tracks/track10", "low tide", "DeepSeek V4.1 Flash")
	if err != nil {
		t.Fatalf("songOpusName: %v", err)
	}

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if _, err := songOpusName("tracks/track10", "low tide", "tracker"); err == nil {
		t.Error("expected an error for a song with no creator")
	}

	if _, err := songOpusName("tracks/other", "low tide", "me"); err == nil {
		t.Error("expected an error for a folder that is not trackN")
	}
}

func TestUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if err := run([]string{"bogus"}, nil, &stdout, &stderr); err == nil {
		t.Error("expected an error")
	}
}

func TestExportTextOnlyToStdout(t *testing.T) {
	xm := filepath.Join(t.TempDir(), "plain.xm")

	s := song.New("x", "", 2)
	s.Play(s.Pattern(1))

	if err := s.Write(xm); err != nil {
		t.Fatalf("song.Write: %v", err)
	}

	var stdout, stderr bytes.Buffer

	if err := run([]string{"export", xm}, nil, &stdout, &stderr); err != nil {
		t.Fatalf("export: %v", err)
	}

	if !strings.Contains(stdout.String(), "NumChannels: 2\n") {
		t.Errorf("unexpected output:\n%s", stdout.String())
	}
}
