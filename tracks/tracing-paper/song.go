// Command tracing-paper writes "tracing paper", a track that traces the note structure of copy.opus, as an XM module, song.xm, in this folder.
//
// The note sheets are transcribed from the rendered copy.opus: a 16th-note lead, a bass that holds
// a root for two bars, and a fifth above it. The samples are the song's own, and the lead, bass and pad
// are played with the same note structure. A "." is a rest.
//
// Build it from anywhere inside the repository with go run ./tracks/tracing-paper, or with tracker build.
package main

import (
	"log"
	"math"
	"strings"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// channel is one part of the song: its instrument, its channel number, and its note sheet
	channel struct {
		ins *song.Instrument
		index int
		sheet string
		// strikeEvery strikes the note on every row it has, rather than only where the note changes
		strikeEvery bool
		// oneShot is a drum: a rest does not send a note off, so the sound plays out on its own
		oneShot bool
	}
)

const (
	// bars is the length of the song in bars, each of song.RowsPerBar rows
	bars = 110
)

var (
	// the samples, all tuned to C-4 (261.34375 Hz), so 256 frames is a clean loop

	// plucked square lead with a little triangle
	pluckRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.6).Duty(0.5).Triangle(recipe.Note(256, "C-5"), 0.3)

	// triangle bass with a second harmonic
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.7).Sine(recipe.Note(256, "C-5"), 0.25)

	// loud, bright square and saw for the low background synth, with an octave sine underneath. It sits near full scale
	synthRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.6).Duty(0.5).Saw(recipe.Note(256, "C-4"), 0.3).Sine(recipe.Note(256, "C-5"), 0.1)

	// noise burst for the closed hat. It is played at C-6, so it lasts 0.08 seconds and reaches the top of the range
	hatRecipe = recipe.New(recipe.Frames(0.32)).NoiseLevel(0.35)

	// noise and a low sine body for the snare, played at C-4 so the noise stays in the snare's range
	snareRecipe = recipe.New(recipe.Frames(0.25)).NoiseLevel(0.5).Sine(190, 0.3)

	// punchy sine for the kick, around C3 when played at C-4, with a little second harmonic for its click
	kickRecipe = recipe.New(recipe.Frames(0.3)).Sine(130.8, 0.85).Sine(261.6, 0.15)

	// mellow triangle with a second harmonic for the secondary melody
	fluteRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.5).Sine(recipe.Note(256, "C-5"), 0.2)

	// soft saw pad
	padRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.4).Sine(recipe.Note(256, "C-5"), 0.2)
)

// leadSheet is the lead, one bar per line
const leadSheet = `
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	. A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3
	. A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3
	. A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3
	. A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3
	. A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3 A#3 A#3 A#3 A#3
	. A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 A#3 A#3 . A#3 . A#3
	. . A#3 A#3 . . . A#3 . . . A#3 . . A#3 A#3
	. . A#3 F4 . . A#3 A#3 . . . . . . . .
	. A#3 C#4 C#4 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3
	A#3 A#3 F4 A#3 A#3 F4 F4 F4 A#3 A#3 F4 C#4 F4 F4 F4 F4
	F4 F4 F4 C#4 . . . F4 . . . . . F4 D#4 .
	. . . . . F4 C#4 C#4 . C4 D#4 D#5 . F4 C#4 C#4
	. . C#4 C#4 . D#4 F4 . . D#4 . . F4 F4 F4 F4
	. A#4 C#4 C#4 . D#4 F4 F4 . . C#4 C#4 . . . C#4
	. . C#4 C#4 . . F4 F4 . D#4 . . . F4 D#4 .
	. C#4 . . . F4 C#4 C#4 . . D#4 D#5 . F4 . .
	A#3 A#4 C#5 C#5 D#5 D#5 . F5 . D#5 D#5 A#3 A#3 F4 A#3 F5
	. A#3 . C#5 D#5 D#5 F5 F5 . . C#5 C#5 . . . C#5
	. A#4 . C#5 . D#5 F5 F5 . D#5 . G#5 . . . .
	. C#4 D#5 D#5 . . . . C5 . . . . . . .
	. . . C#5 . D#5 F5 . . D#5 . . . . . .
	. A#4 C#5 C#5 . D#5 F5 F5 . D#5 C#5 C#5 . . . .
	. A#4 . C#5 . D#5 F5 F5 . D#5 . G#5 . . . .
	. C#5 D#5 D#5 . . . C#4 C5 . A#4 A#4 . G#4 . F4
	. . . C#4 . . F4 F4 . A#3 . A#3 . . . .
	A#3 A#3 C#4 C#4 . D#4 F4 F4 . . C#4 C#4 . A#3 . C#4
	. . C#4 C#4 . . F4 F4 . . G#4 G#4 . F4 D#4 D#4
	. C#4 . . F4 F4 C#4 C#4 C4 C4 D#4 D#4 F4 . . C#4
	. . C#4 C#4 . . . F4 . . G#4 . F4 F4 F4 F4
	. A#3 . . . D#4 . F4 . D#4 C#4 . . . . .
	. . C#4 C#4 . . F4 F4 . . . G#4 . F4 D#4 D#5
	. C#4 D#4 . . F4 . C#4 . C4 D#4 D#4 . . . .
	A#3 A#4 . . . . F5 F5 D#5 D#5 D#5 A#3 . A#3 . F5
	. A#3 C#5 C#5 D#5 D#5 . F5 . . . C#5 A#4 A#4 . C#5
	. A#4 . C#5 . . F5 F5 . D#5 . G#5 . . . D#5
	. C#5 D#5 D#5 . F5 . C#4 . . . D#5 . . . .
	. A#4 . C#5 . D#5 F5 . . D#5 . . . . . .
	. . . . . D#5 F5 F5 . . C#5 . A#4 . . C#5
	. . . . . . . F5 . . . . . . . D#5
	. C#5 D#5 A#3 . F5 C#4 A#3 . C4 C5 C5 . . C#5 C#5
	. A#4 . A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 F4
	. A#3 F4 F4 F4 F4 F4 F4 A#3 A#3 A#3 F4 F4 F4 F4 F4
	F4 F4 F4 . . . . . . . . . . . . .
	. . . . . . . . . . . D#4 . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . A#3 A#3 . . . . . . . C#5 . G4 C5 .
	. A#3 . . A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3
	F4 F4 F4 A#3 F4 A#3 A#3 A#3 . A#3 A#3 F4 F4 F4 F4 F4
	F4 F4 F4 F4 . . . . . . . D#4 . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . A#3 F4 . . . A#3 . . . . . . . .
	. A#3 . . A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3 A#3
	A#3 F4 F4 A#3 A#3 F4 A#3 A#3 A#3 A#3 A#3 F4 F4 F4 F4 F4
	A#3 F4 F4 A#3 A#3 . A#3 . A#3 . A#3 . . A#4 . A#3
	. A#3 . A#3 . A#3 . A#3 . . . . . . . .
	A#3 A#5 A#3 A#3 A#3 A#4 C#5 C#4 A#4 A#4 A#4 C#5 A#4 A#4 C#4 C#5
	A#4 A#3 F5 C#5 A#3 C#4 A#3 A#3 A#4 A#4 A#3 A#3 A#3 A#4 A#4 F4
`

// bassSheet is the bass, one bar per line
const bassSheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// padSheet is the fifth above the bass, one bar per line
const padSheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// kickSheet is the kick, one bar per line. It enters in bar 25, and falls on the quarter notes of bars 49 to 64
const kickSheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	C-4 . . . C-4 . . . C-4 . . . C-4 . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// hatSheet is the closed hat, one bar per line. It enters in bar 25, is sparse until bar 49, then sits on the 8th notes
const hatSheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	C-6 . . . . . C-6 . C-6 . C-6 . . C-6 . .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . C-6 . C-6 . C-6 . . . C-6 . C-6 . C-6 .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// synthSheet is the low background synth, on the same notes as the sub, one bar per line, from bar 17
const synthSheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// snareSheet is the snare, one bar per line. It enters in bar 25 and stops at bar 48
const snareSheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// melodySheet is the secondary melody, one bar per line, from bar 33 to bar 64
const melodySheet = `
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	A#3 C#4 A#3 B3 A#3 C#4 A#3 C#4 D#4 A#3 C#4 A#3 B3 A#3 D#4 A#3
	B3 A#3 B3 A#3 D#4 A#3 D#4 C#4 A#3 C#4 A#3 B3 A#3 C#4 A#3 C#4
	A#3 C4 C#4 D#4 C#4 C4 D#4 C4 C#4 D#4 C#4 D#4 C#4 C4 C#4 D#4
	C#4 C4 A#3 D#4 G#4 D#4 C#4 C4 C#4 C4 C#4 D#4 C#4 C4 C#4 C4
	C#4 A#3 C4 C#4 C4 C#4 D4 A#3 C4 A#3 C4 A#3 C#4 A#3 C4 C#4
	C4 A#3 C#4 A#3 C4 C#4 C4 A#3 C#4 A#3 C4 C#4 C4 A#3 C4 A#3
	C#4 C4 C#4 D#4 C#4 C4 D#4 C4 C#4 D#4 C#4 C4 C#4 D#4 C#4 D#4
	A#3 C4 A#3 C4 C#4 D#4 A#3 C4 C#4 C4 C#4 G#4 G4 C4 C#4 C4
	A#3 B3 A#3 F4 A#3 B3 A#3 F4 D#4 F4 A#3 B3 A#3 D4 A#3 F4
	D#4 F4 D#4 A#3 F4 A#3 B3 A#3 D4 F4 A#3 F4 D#4 F4 C#4 A#3
	F4 A#3 F4 D#4 C#4 D#4 C#4 C4 C#4 D#4 C#4 C4 C#4 D#4 C#4 D#4
	C#4 A#3 C4 A#3 C4 C#4 C4 A#3 C#4 F4 C#4 D#4 C#4 C4 C#4 C4
	A#3 C#4 A#3 B3 A#3 B3 A#3 B3 A#3 C#4 A#3 B3 A#3 F4 A#3 B3
	A#3 F4 A#3 F4 A#3 C#4 F4 A#3 C#4 A#3 F4 A#3 F4 A#3 C#4 A#3
	F4 A#3 F4 D#4 C#4 C4 D#4 C4 C#4 D#4 C#4 C4 C#4 C4 C#4 D#4
	F4 D#4 A#3 D#4 F4 D#4 C#4 A#3 C#4 F4 C#4 D#4 C#4 C4 C#4 C4
	A#3 C#4 F4 D4 A#3 C#4 F4 D4 A#3 F4 D#4 F4 A#3 F4 D4 F4
	A#3 F4 D4 C#4 A#3 F4 D#4 F4 A#3 F4 D#4 F4 A#3 C#4 F4 C#4
	A#3 F4 D#4 F4 A#3 F4 D#4 F4 A#3 F4 D#4 F4 A#3 F4 D4 F4
	A#3 F4 D#4 F4 A#3 F4 D#4 F4 A#3 F4 D#4 C#4 A#3 C#4 F4 D4
	A#3 F4 D4 C#4 A#3 F4 C#4 D4 A#3 F4 D4 C#4 F4 C#4 F4 D4
	A#3 F4 D4 C#4 A#3 C#4 F4 C#4 A#3 C#4 F4 D4 A#3 F4 A#3 D4
	B3 A#3 F4 D4 A#3 B3 A#3 C4 A#3 B3 A#3 C4 B3 A#3 F4 C#4
	F4 A#3 D4 A#3 C#4 F4 C#4 D4 A#3 C#4 A#3 C#4 A#3 C4 A#3 C4
	A#3 C#4 A#3 F4 D4 D#4 F4 C#4 F4 D#4 F4 G#4 A#4 F4 D#4 F4
	D#4 F4 A#3 C#4 F4 A#3 D#4 A#3 F4 D#4 C#4 F4 D#4 A#3 C#4 A#3
	C#4 A#3 C#4 F4 C#4 D#4 F4 C4 C#4 D#4 C#4 G#4 F4 C4 C#4 D#4
	C#4 C4 C#4 D#4 F4 D#4 F4 D#4 C4 D#4 C#4 D#4 F4 C4 D#4 G#4
	F#4 A#4 C5 C#5 D#4 A#3 D#4 F4 D#4 C#4 D#4 G#4 C#4 A#3 C4 A#3
	C4 A#3 B3 A#3 D#4 C#4 C4 A#3 C#4 D#4 F4 A#3 C#4 A#3 C#4 A#3
	B3 A#3 B3 D#4 C#4 D#4 C#4 C4 D#4 A#3 C#4 G#4 F4 C4 C#4 D#4
	C#4 D#4 C#4 D#4 F4 D#4 G#4 F4 C#4 C4 C#4 D#4 F4 C4 C#4 G#4
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
`

// parseSheet splits a note sheet into one token per row, over all the bars
func parseSheet(sheet string) []string {
	var rows []string

	for line := range strings.SplitSeq(strings.TrimSpace(sheet), "\n") {
		rows = append(rows, strings.Fields(line)...)
	}

	return rows
}

// volume fades the lead in over the first pattern and out over the last bars, using the volume column.
// The fade-in rises by the same number of decibels each bar, from -30 dB at the first bar to full at the eighth
func volume(bar int) []song.Opt {
	switch {
	case bar < 8:
		gain := math.Pow(10, (-30+30*float64(bar)/7)/20)
		return []song.Opt{song.Vol(0x10 + int(64*gain))}
	case bar >= bars-6:
		return []song.Opt{song.Vol(0x10 + 64*(bars-bar)/7)}
	}

	return nil
}

func main() {
	s := song.New("tracing paper", "Claude Haiku 5.5", 8)
	s.Timing(6, 120)

	lead := s.Instrument(song.Instrument{
		Name: "pluck",
		Builder: pluckRecipe,
		Loop: true,
		Pan: 176,
		Envelope: song.Points(0, 64, 18, 44, 24, 0),
	})

	bass := s.Instrument(song.Instrument{
		Name: "sub",
		Builder: bassRecipe,
		Loop: true,
		// quieter than full, so the synth can sit on top
		Volume: 40,
		Pan: 128,
	})

	synth := s.Instrument(song.Instrument{
		Name: "synth",
		Builder: synthRecipe,
		Loop: true,
		Pan: 128,
		// each chord, two bars long, swells in, holds, then fades out before the next one
		Envelope: song.Points(0, 0, 24, 64, 120, 60, 180, 0),
	})

	snare := s.Instrument(song.Instrument{
		Name: "snare",
		Builder: snareRecipe,
		Pan: 150,
		Envelope: song.Points(0, 64, 2, 40, 12, 0),
	})

	melody := s.Instrument(song.Instrument{
		Name: "flute",
		Builder: fluteRecipe,
		Loop: true,
		Pan: 110,
		Envelope: song.Points(0, 64, 10, 48, 22, 0),
	})

	kick := s.Instrument(song.Instrument{
		Name: "kick",
		Builder: kickRecipe,
		// the main percussion, at full volume
		Pan: 128,
		Envelope: song.Points(0, 64, 6, 28, 14, 0),
	})

	hat := s.Instrument(song.Instrument{
		Name: "hat",
		Builder: hatRecipe,
		// layered on top of the kick, at full volume
		Volume: 64,
		Pan: 200,
		Envelope: song.Points(0, 64, 3, 0),
	})

	pad := s.Instrument(song.Instrument{
		Name: "pad",
		Builder: padRecipe,
		Loop: true,
		// quieter than full, so the synth can sit on top
		Volume: 24,
		Pan: 80,
		Envelope: song.Points(0, 0, 8, 44, 30, 52),
	})

	channels := []channel{
		{lead, 0, leadSheet, true, false},
		{bass, 1, bassSheet, false, false},
		{pad, 2, padSheet, false, false},
		{synth, 3, synthSheet, false, false},
		{melody, 4, melodySheet, true, false},
		{kick, 5, kickSheet, true, true},
		{hat, 6, hatSheet, true, true},
		{snare, 7, snareSheet, true, true},
	}

	// a pattern holds barsPerPattern bars, which is one 16-second phrase, and the last one holds what is left
	const barsPerPattern = 8

	pats := make([]*song.Pattern, (bars+barsPerPattern-1)/barsPerPattern)
	for p := range pats {
		pats[p] = s.Pattern(min(barsPerPattern, bars-p*barsPerPattern) * song.RowsPerBar)
	}

	s.Play(pats...)

	for _, c := range channels {
		rows := parseSheet(c.sheet)
		if len(rows) != bars*song.RowsPerBar {
			log.Fatalf("channel %d has %d rows, want %d", c.index, len(rows), bars*song.RowsPerBar)
		}

		// unless strikeEvery is set, a note is only struck where the sheet changes, so a held note sounds on through its row
		prev := "."
		for i, tok := range rows {
			if tok == prev && (tok == "." || !c.strikeEvery) {
				continue
			}

			bar, row := i/song.RowsPerBar, i%song.RowsPerBar
			p, prow := pats[bar/barsPerPattern], (bar%barsPerPattern)*song.RowsPerBar+row
			switch {
			case tok != ".":
				p.Hit(prow, c.index, tok, c.ins, volume(bar)...)
			case !c.oneShot:
				p.Hit(prow, c.index, "###", c.ins)
			}

			prev = tok
		}
	}

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
