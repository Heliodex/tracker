package recipe

import (
	"fmt"
	"math"

	"github.com/Heliodex/tracker/types"
)

// snap returns the nearest whole-cycle frequency over a loop of frames, and never less than one cycle
func snap(frames int, freq float64) float64 {
	cycles := max(math.Round(freq*float64(frames)/Rate), 1)

	return cycles * Rate / float64(frames)
}

// TryNote returns the frequency of a note in Hz, snapped to a whole number of cycles over a loop of frames.
// A layer at that frequency loops cleanly, since it holds the same number of cycles as the sample.
//
// The name follows types.ParseNote, so "C-4", "C4", "F#3" and "Bb3" are all accepted.
//
// The result is the nearest multiple of Rate / frames to the equal-tempered pitch, so it can differ slightly from it.
func TryNote(frames int, name string) (float64, error) {
	if frames < 1 {
		return 0, fmt.Errorf("recipe: frames must be at least 1, got %d", frames)
	}

	n, err := types.ParseNote(name)
	if err != nil {
		return 0, fmt.Errorf("recipe: %w", err)
	}

	if n < 1 || n > 96 {
		return 0, fmt.Errorf("recipe: %q is not a pitched note", name)
	}

	// types.Note 1 is C-0, so adding 11 gives the MIDI note number, where A-4 is 69
	midi := int(n) + 11
	pitch := 440 * math.Pow(2, float64(midi-69)/12)

	return snap(frames, pitch), nil
}

// Note returns the frequency of a note in Hz, snapped to a whole number of cycles over a loop of frames.
// A layer at that frequency loops cleanly, since it holds the same number of cycles as the sample.
//
// The name follows types.ParseNote, so "C-4", "C4", "F#3" and "Bb3" are all accepted. Note panics on a
// bad name, since that is a mistake in the code; use TryNote to handle the error instead.
//
// The result is the nearest multiple of Rate / frames to the equal-tempered pitch, so it can differ slightly from it.
func Note(frames int, name string) float64 {
	freq, err := TryNote(frames, name)
	if err != nil {
		panic(err)
	}

	return freq
}
