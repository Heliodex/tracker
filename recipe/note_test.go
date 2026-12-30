package recipe

import (
	"math"
	"testing"
)

func TestNoteAcceptsSpellingVariants(t *testing.T) {
	for _, name := range []string{"C-4", "C4", "c4", "C#-4", "Bb3", "A#-3"} {
		if _, err := TryNote(256, name); err != nil {
			t.Errorf("TryNote(256, %q): %v", name, err)
		}
	}

	if got, want := Note(256, "Bb3"), Note(256, "A#3"); got != want {
		t.Errorf("Note(Bb3) = %v, want %v from A#3", got, want)
	}
}

func TestNoteBadNamePanics(t *testing.T) {
	for _, name := range []string{"", "H-4", "C-", "C-8", "C-x", "..."} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Note(256, %q): expected a panic", name)
				}
			}()

			Note(256, name)
		}()
	}
}

func TestNoteIsWholeCycles(t *testing.T) {
	for _, frames := range []int{64, 256, 400, 512, 1_600, 2_000} {
		for _, name := range []string{"C-2", "C#3", "A-4", "G-5", "B-6"} {
			f := Note(frames, name)

			if cycles := f * float64(frames) / Rate; math.Abs(cycles-math.Round(cycles)) > 1e-9 || cycles < 1 {
				t.Errorf("Note(%d, %q) = %v, which is %v cycles", frames, name, f, cycles)
			}
		}
	}
}

func TestNoteSnapsToLoop(t *testing.T) {
	tests := []struct {
		frames int
		name string
		want float64
	}{
		{
			frames: 256,
			name: "C-4",
			want: 261.34375,
		},
		{
			frames: 256,
			name: "C-3",
			want: 130.671875,
		},
		{
			frames: 256,
			name: "C-5",
			want: 522.6875,
		},
		{
			frames: 256,
			name: "G-5",
			want: 784.03125,
		},
		{
			frames: 256,
			name: "C-2",
			want: 65.3359375,
		},
		{
			frames: 512,
			name: "C-4",
			want: 261.34375,
		},
		{
			frames: 2_048,
			name: "C-4",
			want: 261.34375,
		},
	}

	for _, tt := range tests {
		if got := Note(tt.frames, tt.name); got != tt.want {
			t.Errorf("Note(%d, %q) = %v, want %v", tt.frames, tt.name, got, tt.want)
		}
	}
}

func TestNoteWithinHalfCycleOfPitch(t *testing.T) {
	// A-4 is 440 Hz, and the snapped value must be within half a cycle of it
	const frames = 256

	half := Rate / float64(frames) / 2
	if got := Note(frames, "A-4"); got < 440-half || got > 440+half {
		t.Errorf("Note(%d, A-4) = %v, want within %v of 440", frames, got, half)
	}
}

func TestTryNoteReportsBadNames(t *testing.T) {
	for _, name := range []string{"", "H-4", "C-8", "...", "###"} {
		if _, err := TryNote(256, name); err == nil {
			t.Errorf("TryNote(256, %q): expected an error", name)
		}
	}

	if _, err := TryNote(0, "C-4"); err == nil {
		t.Error("TryNote with no frames: expected an error")
	}
}
