package song

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Heliodex/tracker/load"
	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/wav"
)

const squareRecipe = "Frames: 256\nLayer: square 261.34375 0.5\n"

func TestBadNoteIsReported(t *testing.T) {
	s := New("x", "", 1)
	ins := s.Instrument(Instrument{
		Name: "a",
		Recipe: squareRecipe,
	})
	p := s.Pattern(4)

	p.Hit(0, 0, "H-4", ins)
	s.Play(p)

	if _, err := s.Build(); err == nil {
		t.Error("expected an error for a bad note")
	}
}

func TestBadRecipeIsReported(t *testing.T) {
	s := New("x", "", 1)

	s.Instrument(Instrument{
		Name: "a",
		Recipe: "Frames: nope\n",
	})

	if _, err := s.Build(); err == nil {
		t.Error("expected an error for a bad recipe")
	}
}

func TestBuildReportsEveryError(t *testing.T) {
	s := New("x", "", 1)
	p := s.Pattern(2)

	p.Hit(0, 0, "H-4", nil)
	p.Hit(1, 0, "C-8", nil)

	_, err := s.Build()
	if err == nil {
		t.Fatal("expected an error")
	}

	for _, want := range []string{"H-4", "C-8"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestCreatorIsWritten(t *testing.T) {
	s := New("demo", "me", 1)

	f, err := s.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if got := strings.TrimRight(string(f.Head.TrackerName[:]), "\x00"); got != "me" {
		t.Errorf("got tracker name %q, want %q", got, "me")
	}
}

func TestEnvelopeLoopMustBeBetweenPoints(t *testing.T) {
	s := New("demo", "", 1)

	s.Instrument(Instrument{
		Name: "pad",
		Recipe: squareRecipe,
		EnvelopeLoop: true,
		EnvelopeLoopStart: 1,
		EnvelopeLoopEnd: 5,
		Envelope: Points(0, 64, 16, 0),
	})

	if _, err := s.Build(); err == nil {
		t.Fatal("envelope loop past the last point built without error")
	}
}

func TestErrorsNameTheSongLine(t *testing.T) {
	s := New("x", "", 1)

	s.Pattern(1).Hit(0, 0, "H-4", nil)

	_, err := s.Build()
	if err == nil {
		t.Fatal("expected an error")
	}

	if !strings.Contains(err.Error(), "song_test.go:") {
		t.Errorf("error %q does not name the song line", err)
	}
}

func TestHitBar(t *testing.T) {
	s := New("x", "", 1)
	p := s.Pattern(32)

	p.HitBar(1, 5, 0, "C-4", nil)

	if p.rows[RowsPerBar+5][0].Note == 0 {
		t.Error("HitBar did not write the row")
	}
}

func TestHitBarOutOfRange(t *testing.T) {
	s := New("x", "", 1)
	p := s.Pattern(32)

	p.HitBar(2, 0, 0, "C-4", nil)

	_, err := s.Build()
	if err == nil {
		t.Fatal("expected an error")
	}

	if !strings.Contains(err.Error(), "bar 2 row 0") {
		t.Errorf("error %q does not name the bar and row", err)
	}
}

func TestHitReplacesTheCell(t *testing.T) {
	s := New("x", "", 1)
	ins := s.Instrument(Instrument{
		Name: "a",
		Recipe: squareRecipe,
	})
	p := s.Pattern(2)

	p.Hit(0, 0, "C-4", ins, Pan(0x30))
	p.Hit(0, 0, "E-4", ins)

	if c := p.rows[0][0]; c.Effect != 0 || c.EffectParameter != 0 {
		t.Errorf("second hit kept the earlier effect: %+v", c)
	}
}

func TestInstrumentWithoutEnvelopeGetsFlatEnvelope(t *testing.T) {
	s := New("x", "", 1)
	ins := s.Instrument(Instrument{
		Name: "a",
		Recipe: squareRecipe,
	})
	p := s.Pattern(2)

	p.Hit(0, 0, "C-4", ins)
	s.Play(p)

	f, err := s.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if ih := f.Instruments[0]; ih.VolFlags&1 == 0 || ih.VolPoints != 1 || ih.VolEnv[0].Y != 64 {
		t.Errorf("got flags %d, %d points, first point %+v; want a flat envelope at 64", ih.VolFlags, ih.VolPoints, ih.VolEnv[0])
	}
}

func TestLineErrorsNameTheSongLine(t *testing.T) {
	s := New("x", "", 1)
	p := s.Pattern(1)

	p.Line(0, 0, 1, []string{"H-4"}, nil)

	_, err := s.Build()
	if err == nil {
		t.Fatal("expected an error")
	}

	if !strings.Contains(err.Error(), "song_test.go:") {
		t.Errorf("error %q does not name the song line", err)
	}
}

func TestLongCreatorIsReported(t *testing.T) {
	s := New("demo", strings.Repeat("a", 21), 1)

	if _, err := s.Build(); err == nil {
		t.Error("expected an error for a creator longer than 20 characters")
	}
}

func TestLoopWithOffCycleLayerIsReported(t *testing.T) {
	const detuned = "Frames: 256\nLayer: saw 262.4 0.3\n"

	s := New("x", "", 1)

	s.Instrument(Instrument{
		Name: "a",
		Recipe: detuned,
		Loop: true,
	})

	if _, err := s.Build(); err == nil {
		t.Error("expected an error for a looping off-cycle layer")
	}
}

func TestOffCycleAllowsDetunedLoop(t *testing.T) {
	const detuned = "Frames: 256\nLayer: saw 262.4 0.3\n"

	s := New("x", "", 1)

	s.Instrument(Instrument{
		Name: "a",
		Recipe: detuned,
		Loop: true,
		OffCycle: true,
	})

	if _, err := s.Build(); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

func TestOneShotOffCycleIsAllowed(t *testing.T) {
	const detuned = "Frames: 256\nLayer: saw 262.4 0.3\n"

	s := New("x", "", 1)

	s.Instrument(Instrument{
		Name: "a",
		Recipe: detuned,
	})

	if _, err := s.Build(); err != nil {
		t.Errorf("got %v, want no error for a one-shot", err)
	}
}

func TestOutOfRangeHitIsReported(t *testing.T) {
	s := New("x", "", 2)
	ins := s.Instrument(Instrument{
		Name: "a",
		Recipe: squareRecipe,
	})
	p := s.Pattern(4)

	p.Hit(0, 2, "C-4", ins)

	_, err := s.Build()
	if err == nil {
		t.Fatal("expected an error for a channel out of range")
	}

	for _, want := range []string{"4 rows (0-3)", "2 channels (0-1)"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestPatternRowsAndChannels(t *testing.T) {
	s := New("x", "", 3)
	p := s.Pattern(32)

	if got := p.Rows(); got != 32 {
		t.Errorf("Rows() = %d, want 32", got)
	}

	if got := p.Channels(); got != 3 {
		t.Errorf("Channels() = %d, want 3", got)
	}
}

func TestPingPongLoopMode(t *testing.T) {
	s := New("demo", "", 1)

	s.Instrument(Instrument{
		Name: "pad",
		Recipe: squareRecipe,
		Loop: true,
		PingPong: true,
	})

	p := s.Pattern(16)

	s.Play(p)

	path := filepath.Join(t.TempDir(), "demo.xm")

	if err := s.Write(path); err != nil {
		t.Fatalf("Write: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	f, err := load.Read(bytes.NewBuffer(data))
	if err != nil {
		t.Fatalf("load.Read: %v", err)
	}

	if s := f.Instruments[0].Samples[0]; s.Flags&0x03 != 2 {
		t.Errorf("got flags %#x, want ping-pong loop mode 2", s.Flags)
	}
}

func TestPingPongNeedsLoop(t *testing.T) {
	s := New("demo", "", 1)

	s.Instrument(Instrument{
		Name: "pad",
		Recipe: squareRecipe,
		PingPong: true,
	})

	if _, err := s.Build(); err == nil {
		t.Fatal("PingPong without Loop built without error")
	}
}

func TestRangeChecksAreReported(t *testing.T) {
	tests := map[string]func(s *Song){
		"volume too high": func(s *Song) {
			s.Instrument(Instrument{
				Name: "a",
				Recipe: squareRecipe,
				Volume: 65,
			})
		},
		"pan too high": func(s *Song) {
			s.Instrument(Instrument{
				Name: "a",
				Recipe: squareRecipe,
				Pan: 256,
			})
		},
		"fadeout negative": func(s *Song) {
			s.Instrument(Instrument{
				Name: "a",
				Recipe: squareRecipe,
				Fadeout: -1,
			})
		},
		"vol column too high": func(s *Song) {
			ins := s.Instrument(Instrument{
				Name: "a",
				Recipe: squareRecipe,
			})

			s.Pattern(2).Hit(0, 0, "C-4", ins, Vol(256))
		},
		"pan effect too high": func(s *Song) {
			ins := s.Instrument(Instrument{
				Name: "a",
				Recipe: squareRecipe,
			})

			s.Pattern(2).Hit(0, 0, "C-4", ins, Pan(-1))
		},
		"vibrato too deep": func(s *Song) {
			ins := s.Instrument(Instrument{
				Name: "a",
				Recipe: squareRecipe,
			})

			s.Pattern(2).Hit(0, 0, "C-4", ins, Vibrato(4, 16))
		},
	}

	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			s := New("x", "", 1)

			setup(s)

			if _, err := s.Build(); err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestRecipeAndWAVTogetherAreReported(t *testing.T) {
	s := New("x", "", 1)

	s.Instrument(Instrument{
		Name: "a",
		Recipe: squareRecipe,
		WAV: []byte("RIFF"),
	})

	if _, err := s.Build(); err == nil {
		t.Error("expected an error for both a recipe and a WAV")
	}
}

func TestBuilderMatchesRecipeText(t *testing.T) {
	s := New("x", "", 1)

	fromBuilder := s.Instrument(Instrument{
		Name: "a",
		Builder: recipe.New(256).Eight().Square(261.34375, 0.5),
	})
	fromText := s.Instrument(Instrument{
		Name: "b",
		Recipe: squareRecipe,
	})

	if !reflect.DeepEqual(fromBuilder.pcm, fromText.pcm) || fromBuilder.sixteen != fromText.sixteen || fromBuilder.frames != fromText.frames {
		t.Error("a Builder should give the same sample as its recipe text")
	}
}

func TestBuilderAndRecipeTogetherAreReported(t *testing.T) {
	s := New("x", "", 1)

	s.Instrument(Instrument{
		Name: "a",
		Recipe: squareRecipe,
		Builder: recipe.New(256).Square(261.34375, 0.5),
	})

	if _, err := s.Build(); err == nil {
		t.Error("expected an error for both a recipe and a builder")
	}
}

func TestSampleAndEnvelopeLoops(t *testing.T) {
	s := New("demo", "", 1)

	s.Instrument(Instrument{
		Name: "pad",
		Recipe: squareRecipe,
		Loop: true,
		LoopStart: 32,
		LoopLength: 128,
		EnvelopeLoop: true,
		EnvelopeLoopStart: 1,
		EnvelopeLoopEnd: 2,
		Envelope: Points(0, 64, 16, 40, 32, 0),
	})
	s.Play(s.Pattern(16))

	path := filepath.Join(t.TempDir(), "demo.xm")

	if err := s.Write(path); err != nil {
		t.Fatalf("Write: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	f, err := load.Read(bytes.NewBuffer(data))
	if err != nil {
		t.Fatalf("load.Read: %v", err)
	}

	ins := f.Instruments[0]
	if ins.VolFlags&4 == 0 || ins.VolLoopStartPoint != 1 || ins.VolLoopEndPoint != 2 {
		t.Errorf("got envelope flags %#x, loop %d to %d; want loop from point 1 to 2", ins.VolFlags, ins.VolLoopStartPoint, ins.VolLoopEndPoint)
	}

	if smp := ins.Samples[0]; smp.LoopStart != 32 || smp.LoopLength != 128 || smp.Flags&0x03 != 1 {
		t.Errorf("got loop start %d, length %d, flags %#x; want forward loop from 32 for 128", smp.LoopStart, smp.LoopLength, smp.Flags)
	}
}

func TestTriad(t *testing.T) {
	tests := map[string][]string{
		"A": {"A-3", "C#4", "E-4"},
		"Am": {"A-3", "C-4", "E-4"},
		"C": {"C-3", "E-3", "G-3"},
		"F#m": {"F#3", "A-3", "C#4"},
	}

	for chord, want := range tests {
		if got := Triad(chord, 3); !reflect.DeepEqual(got, want) {
			t.Errorf("Triad(%q, 3) = %v, want %v", chord, got, want)
		}
	}
}

func TestTriadPanicsOnBadChord(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic")
		}
	}()

	Triad("H", 3)
}

func TestWAVSampleIsUsed(t *testing.T) {
	// two 16-bit frames, 0x4000 and -0x4000 in little-endian signed form
	pcm := []uint8{0x00, 0x40, 0x00, 0xC0}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	s := New("x", "", 1)
	ins := s.Instrument(Instrument{
		Name: "a",
		WAV: file,
		Loop: true,
	})
	p := s.Pattern(2)

	p.Hit(0, 0, "C-4", ins)
	s.Play(p)

	f, err := s.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	smp := f.Instruments[0].Samples[0]
	// the loop length is in bytes, which is 4 for two 16-bit frames
	if !reflect.DeepEqual(smp.SampleData, pcm) || smp.LoopLength != 4 || smp.Flags&0x03 != 1 {
		t.Errorf("got data %v, loop length %d, flags %d; want %v, a loop of 4 bytes, looping", smp.SampleData, smp.LoopLength, smp.Flags, pcm)
	}
}

func TestWriteLoadsBack(t *testing.T) {
	s := New("demo", "", 2)

	s.Timing(4, 150)

	lead := s.Instrument(Instrument{
		Name: "lead",
		Recipe: squareRecipe,
		Loop: true,
		Pan: 64,
		Envelope: []Point{
			{
				X: 0,
				Y: 64,
			},
			{
				X: 20,
				Y: 0,
			},
		},
	})
	kick := s.Instrument(Instrument{
		Name: "kick",
		Recipe: "Frames: 100\nLayer: sine 55 1\n",
	})
	p := s.Pattern(16)

	p.Line(0, 0, 4, Triad("Am", 4), lead, Vol(0x40))
	p.Hit(0, 1, "C-2", kick, Pan(0x80))
	p.Hit(8, 0, "###", nil)
	s.Play(p, p)

	path := filepath.Join(t.TempDir(), "demo.xm")

	if err := s.Write(path); err != nil {
		t.Fatalf("Write: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	f, err := load.Read(bytes.NewBuffer(data))
	if err != nil {
		t.Fatalf("load.Read: %v", err)
	}

	if f.Head.DefaultSpeed != 4 || f.Head.DefaultTempo != 150 {
		t.Errorf("got speed %d, tempo %d", f.Head.DefaultSpeed, f.Head.DefaultTempo)
	}

	if f.Head.SongLength != 2 || f.Head.OrderTable[0] != 0 || f.Head.OrderTable[1] != 0 {
		t.Errorf("got order length %d", f.Head.SongLength)
	}

	if len(f.Instruments) != 2 || len(f.Instruments[0].Samples) != 1 {
		t.Fatalf("got %d instruments", len(f.Instruments))
	}

	// the recipe is 8-bit, so loop lengths are in bytes, one per frame
	if s := f.Instruments[0].Samples[0]; s.LoopLength != 256 || s.Flags&0x03 != 1 {
		t.Errorf("got flags %#x, loop length %d, want forward loop of length 256", s.Flags, s.LoopLength)
	}
}
