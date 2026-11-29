# Track notes

## Creating a new song

Never copy an existing song folder. Start from the command:

    go run ./cmd/tracker new -name "my song" -channels 4 -rows 64 tracks/my-song

This writes `tracks/my-song/song.txt` with one empty pattern and no instruments. Then edit `song.txt`.

Build with `go run ./cmd/tracker build tracks/my-song`, which writes `tracks/my-song/song.xm`.

## Adding a pattern

1. Add a `Pattern N` block after the last pattern, with `Rows:` and one `Row NNN:` line per row. Each row has one cell per channel, separated by ` | `.
2. Increase `NumPatterns` by one.
3. Add the pattern number to `Order:`.

## Adding an instrument

1. Add an `Instrument N` block after the last instrument, numbered from 0. Copy an existing block's layout, and set `Keymap:` to 96 sample numbers, one per note.
2. Increase `NumInstruments` by one.
3. Under the instrument, add a `Sample N` block for each sample, numbered from 0, and set `Samples:` to the count.
4. Set `File:` to the sample path **without an extension**, e.g. `samples/01-00-lead`.
5. Create that sample as **one** of:
   - `samples/01-00-lead.txt`, a recipe (see `recipe/recipe.go` for the syntax), or
   - `samples/01-00-lead.wav`, mono 8-bit or 16-bit PCM.

   Never have both. Build fails if both exist.

To listen to a recipe, render it to a WAV outside the song folder:

    go run ./cmd/tracker render -o /tmp/lead.wav tracks/my-song/samples/01-00-lead.txt

## Rules

- Keep `NumPatterns`, `NumInstruments`, `Rows:` and `Samples:` in step with the blocks they count.
- Names are at most 22 characters for instruments and samples, and 20 for the song.
- Loop points in `song.txt` are in frames, not bytes.
- Stereo samples are not supported.

## Writing a song as Go code

A song can be written as a Go program instead of `song.txt`. Use the `song` package (`song/`) and put the program in the song folder as `song.go`, with `package main`. See `tracks/track3/song.go` for a full example.

Build it with `go run ./cmd/tracker build tracks/my-song`, which runs the program. The program writes its own `song.xm`, so `-o` doesn't apply. Don't write a generator script outside the repo to produce `song.txt`.

A `song.go` can also synthesise its samples in memory and pass WAV bytes to `song.Instrument`, so the folder needs no sample files at all. Keep looping samples to whole cycles, as for a recipe: see `tracks/track15/song.go`.

## Song API traps

- Note names are a letter A-G, an optional `#` or `b`, an optional `-`, and an octave 0-7. `C-4`, `C4`, `A#-4` and `Bb3` all parse; output always uses the three-character form, such as `C-4` or `A#3`. `Triad` and `recipe.Note` panic on a bad name; use `TryTriad` or `TryNote` when the name is data rather than a literal.
- Recipe layers are limited to `recipe.MaxFrequency` (4181 Hz, or `Rate/2`). A higher frequency aliases. Write sample lengths with `recipe.Frames(seconds)`, not `int(seconds * rate)`, which truncates and fails for untyped constants.
- Noise has no pitch, so its frequency is ignored. Write `Layer: noise 0.4`, or use `recipe.New(frames).NoiseLevel(0.4)`.
- `VolOpts` returns `[]song.Opt`, so spread it: `song.VolOpts(vol, pan)...`. For the common case, `song.VolPan(vol, pan)` returns one `Opt` and needs no spread.
- `song.At(bar, row)` does not check the pattern length. Prefer `p.HitBar(bar, row, ch, ...)`, and use `p.Rows()` and `p.Channels()` for bounds.
- `Instrument.Volume`, `Pan` and `Fadeout` treat zero as their default (`FullVolume` 64, `CentrePan` 128, `DefaultFadeout` 256), not as a literal zero.
- `recipe.Builder.New` starts at 16-bit, while a text recipe defaults to 8-bit. Call `Eight()` if 8-bit matters.
- `tracker export -o` names a folder when the module has instruments, as `-d` does. `tracker build` rebuilds its default output over an old one; an explicit `-o` still needs `-f`.

## Creator and exported audio

Keep the creator in the song's data, not in a comment. `song.New` takes the name, the creator and the number of channels, e.g. `song.New("low tide", "DeepSeek V4.1 Flash", 17)`. The creator is at most 20 characters and is written as the module header's tracker name. In `song.txt`, the optional `Tracker:` line carries it.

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
