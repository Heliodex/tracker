# Track notes

## Creating a new song

Songs are Go programs in `tracks/<name>/song.go`. Never copy an existing song folder; start from this minimal file:

```go
package main

import (
	"log"

	"github.com/Heliodex/tracker/song"
)

func main() {
	s := song.New("my song", "me", 4)

	lead := s.Instrument(song.Instrument{
		Name:   "lead",
		Recipe: "Frames: 256\nBits: 16\nLayer: square 261.34375 0.5\n",
	})

	p := s.Pattern(64)
	p.HitBar(0, 0, 0, "C-4", lead)
	s.Play(p)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
```

Build with `go run ./cmd/tracker build tracks/my-song`, which runs the program, writes `song.xm`, and renders `song.opus` beside it. Use `-no-opus` to skip the render.

The text format is now write-only: `tracker export` writes it for inspection, but it is not read back into a module.

## Writing a song as Go code

- `s.Instrument` adds a sample and its playback settings. A recipe is inline text; see `recipe/recipe.go` for the syntax. A `song.go` can also synthesise samples in memory and pass WAV bytes to `song.Instrument`, so a folder needs no sample files. Keep looping samples to whole cycles, as for a recipe: see `tracks/track15/song.go`.
- `s.Pattern` adds a fixed-size grid. `Hit`, `HitBar`, `Line` and `HitRows` write cells; `Play` appends patterns to the order. `RowsPerBar` is 16.
- Existing tracks use `//go:embed samples` for WAV files that are not recipes; track2 and track13 are examples.
- To listen to a recipe alone, render it outside the song folder: `go run ./cmd/tracker render -o /tmp/lead.wav path/to/recipe.txt`.

## Rules

- Names are at most 22 characters for instruments and samples, and 20 for the song.
- Stereo samples are not supported.

## Song API traps

- Note names are a letter A-G, an optional `#` or `b`, an optional `-`, and an octave 0-7. `C-4`, `C4`, `A#-4` and `Bb3` all parse; output always uses the three-character form, such as `C-4` or `A#3`. `Triad` and `recipe.Note` panic on a bad name; use `TryTriad` or `TryNote` when the name is data rather than a literal.
- Recipe layers are limited to `recipe.MaxFrequency` (4181 Hz, or `Rate/2`). A higher frequency aliases. Write sample lengths with `recipe.Frames(seconds)`, not `int(seconds * rate)`, which truncates and fails for untyped constants.
- Noise has no pitch, so its frequency is ignored. Write `Layer: noise 0.4`, or use `recipe.New(frames).NoiseLevel(0.4)`.
- `VolOpts` returns `[]song.Opt`, so spread it: `song.VolOpts(vol, pan)...`. For the common case, `song.VolPan(vol, pan)` returns one `Opt` and needs no spread.
- `song.At(bar, row)` does not check the pattern length. Prefer `p.HitBar(bar, row, ch, ...)`, and use `p.Rows()` and `p.Channels()` for bounds.
- `Instrument.Volume`, `Pan` and `Fadeout` treat zero as their default (`FullVolume` 64, `CentrePan` 128, `DefaultFadeout` 256), not as a literal zero.
- `recipe.Builder.New` starts at 16-bit, while a text recipe defaults to 8-bit. Call `Eight()` if 8-bit matters.
- `tracker export -o` names a folder when the module has instruments, as `-d` does. `tracker build` runs `song.go` and overwrites `song.xm` and `song.opus`.

## Creator and exported audio

Keep the creator in the song's data, not in a comment. `song.New` takes the name, the creator and the number of channels, e.g. `song.New("low tide", "DeepSeek V4.1 Flash", 17)`. The creator is at most 20 characters and is written as the module header's tracker name; `tracker export` shows it as the optional `Tracker:` line.

Export every song to the top-level `opus/` folder with:

    go run ./cmd/tracker opus -f

This builds each song folder in `tracks/` and writes `opus/N: name - creator.opus`, where N is the number in the folder name, such as `track10`.

## Samples and mixing

- A volume-column value (`song.Vol`) replaces the sample's own volume for that note. The instrument's `Volume` is only the default when the cell has no volume column, so raising it alone changes nothing on notes that set a volume.
- A looping sample must hold a whole number of cycles of every layer, or it clicks at the loop point. Write pitched layers with `recipe.Note(frames, "C-4")`, which snaps to a whole number of cycles for that frame count, e.g. `recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.3)`. Don't copy the raw frequency between frame counts: 261.34375 is whole cycles for 256 frames but not for 1600.
- Two copies of a wave with `Phase(0.5)` cancel all odd harmonics, the fundamental included: a saw pad made that way sounds an octave up and hollow. Use harmonic multiples for thickness instead, or a small phase offset when a little beating is wanted.
- The kick is tuned by note: a 200 Hz sine played at `C-2` sounds at 50 Hz. Don't write the wanted frequency into the recipe if the note is transposed.

# Code style guidelines

## Go

- Use range-over-number `for i := range 5` instead of classic for loops `for i := 0; i < 5; i++` when the index is not mutated inside the loops
	- Same for range-over-slice `for i := range slice` instead of `for i := 0; i < len(slice); i++`
- Use guard clauses where possible to reduce nesting and improve readability
- Put function declarations above their usage in the same file, never below

## Commits

Avoid using conventional commits.
