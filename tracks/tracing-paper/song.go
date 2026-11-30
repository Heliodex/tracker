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
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 F3 A#2 A#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	F#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 C#3 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2 G#2 F#2 G#2 G#2 D#3 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 . . A#2 A#2 .
	A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 D#3 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 C#3 C#3 F#2 F#2 F#2 F#2 F#2
	F#3 C#3 C#3 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 D#3 G#2 G#2 G#2 D#3 G#2 G#2 D#3 D#3
	E3 G#2 D#3 G#2 G#2 G#2 F#2 G#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2
	. . A#2 A#2 A#2 . A#2 A#2 A#2 . . . . . . A#2
	A#2 A#2 A#2 . A#2 . . . A#2 . . A#2 A#2 A#2 A#2 .
	. G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 D#3 G#2 D#3 D#3
	E3 G#2 D#3 G#2 C#3 D#3 G#2 G#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2
	F#2 F#2 F#2 F#2 . . . . . . . . . . . .
	. . F#2 . F#2 F#2 . . . . F#2 F#2 . . F#2 F#2
	. G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 D#3 D#3 G#2 D#3 D#3
	G#2 G#2 D#3 G#2 C#3 D#3 G#2 G#2 C#3 G#2 G#2 G#2 G#2 F#2 G#2 G#2
	A#2 . . . F#2 . . . F#2 . . . F#2 . . .
	F#2 . . . F#2 . . . F#2 . . . A#2 . . .
	A#2 . . . F#2 . . . F#2 . . . A#2 . . .
	F#2 . . . F#2 . . . F#2 . . . A#2 . . .
	F#2 . . . F#2 . . . F#2 . . . . . . .
	F#2 . . . F#2 . . . F#2 . . . F#2 . F#2 .
	F#2 F#2 . . F#2 F#2 F#2 . A#2 F#2 F#2 . F#2 F#2 . .
	F#2 A#2 . . A#2 A#2 . . A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
	A#2 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . G#2 G#2 G#2 . G#2 D#3 G#2 G#2 G#2 . . G#2
	G#2 G#3 D#3 D#3 F#2 . . . F#2 . . . F#2 . . .
	F#2 F#2 . . F#2 . . F#2 G#2 . F#2 F#2 . . . .
	F#2 . . . F#2 . . . G#2 F#2 . . F#2 F#2 F#2 .
	G#3 G#2 . . G#2 G#2 . . G#2 . G#2 G#2 G#2 . . G#2
	G#2 . D#3 D#3 G#2 . . . G#2 G#2 . . F#2 . G#2 G#2
	. . . . . . A#2 . G#2 . . . . . . .
	F#2 . A#2 . . . . . G#2 A#2 . . A#2 A#2 A#2 .
	G#2 . G#2 . F#2 . . . F#2 . G#3 . F#2 G#2 D#3 D#3
	F#2 . . . A#2 G#2 G#2 G#2 . G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 F#2 F#2 . F#2 . . F3 F#2 . F#2 F#2 F#2 F#2 C#3 F#2
	G#2 . . . F#2 . . . F#2 . . . F#2 F#2 F#2 F#2
	G#2 . G#2 . G#2 . . . F#2 . G#2 . F#2 D#3 D#3 D#3
	F#2 . . . F#2 G#2 G#2 . . G#2 . . G#2 . G#2 .
	F#2 A#2 A#2 . G#2 A#2 . . A#2 . A#2 . F3 F3 F3 F3
	. . . . G#2 . . . A#2 A#2 . . A#2 . A#2 .
	G#2 G#2 . . G#2 G#2 . . F#2 D#3 . . F#2 . . .
	F#2 . D#3 D#3 . . . . . . . . . G#2 G#2 .
	F#2 F#2 . . F#2 F#2 F#2 . F#2 F#2 . F#2 . . . .
	C3 . C#3 C#3 F#2 . F#2 . F#2 . . F#2 G#2 F#2 F#2 F#2
	G#2 G#2 . . G#2 G#2 . . G#2 D#3 G#3 . F#2 . . .
	F#2 . . D#3 F#2 . G#2 . F#2 . . . F#2 G#2 G#2 G#2
	. . A#2 A#2 A#2 A#2 . . . . . . F#2 . A#2 .
	G#2 . . . . . A#2 . A#2 A#2 A#2 . . . A#2 .
	G#2 . G#2 . G#2 G#2 . . G#2 . G#2 . G#2 D#3 D#3 .
	F#2 . . . F#2 . D#3 . F#2 G#2 G#2 . F#2 G#2 G#2 G#2
	F#2 . F#2 . F#2 . . F#2 F#2 . F#2 F#2 F3 F#2 C#3 F#2
	F#2 F#2 C#3 C#3 F#2 . . . F#2 F#2 . F#2 . F#2 F#2 .
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 . G#2 G#2 G#2 G#2 G#2 G#2 D#3 .
	G#2 . . . F#2 . . . F#2 . . . C3 G#2 . .
	A#2 . A#2 . . . . . . . . . . . . .
	G#2 . . . . . . . . . . . . . . .
	. . . G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 G#2 G#2 G#3 F#2 G#2 G#2 G#2 F#2 G#2 G#2 . F#2 G#2 G#2 G#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 G#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 G#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	A#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 D#3 . . G#2 G#2 G#2 G#2 G#2 G#2 G#2 . F#2 . . G#2
	A#2 . A#2 A#2 . . . . . . . . . . . .
	. . . . . . . . A#2 . . . . . . .
	. . . . F#2 G#2 G#2 G#2 F#2 G#2 G#2 . F#2 G#2 G#2 G#2
	F#2 G#2 G#2 G#2 A#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2
	G#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2 F#2
	G#2 G#2 G#2 G#2 G#2 G#2 G#2 G#2 F#2 G#2 G#2 D#3 F#2 G#2 G#2 D#3
	F#2 G#2 . . C#3 D#3 G#2 . C#3 G#2 G#2 G#2 C3 G#2 G#2 G#2
	F#2 . A#2 A#2 . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . A#2 . A#2 . A#2 . A#2 A#2 . F3 .
	A#2 . A#2 . A#2 . A#2 . A#2 A#2 A#2 A#2 A#2 A#2 A#2 A#2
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
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 . F3 F3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	. D#3 D#3 D#3 D#3 D#3 . D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 . C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 D#3 D#3 D#3 D#3 D#3 . . . . . . . . D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 . . . . .
	F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3 F3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 . D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 D#3 D#3 D#3 . D#3 D#3 D#3 D#3 D#3 D#3 . . .
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 . . C#3 C#3 C#3 C#3 C#3
	. . . C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 . . . . . . . . .
	. . . . . . . D#3 D#3 D#3 D#3 D#3 D#3 . . .
	. . . . . . . . . . . . . . . F3
	F3 F3 F3 . . . . . . . . F3 F3 F3 F3 .
	. D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 . . . .
	. . . . . . D#3 D#3 D#3 D#3 D#3 D#3 D#3 . . .
	C#3 C#3 C#3 C#3 . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 . . . . .
	. . . . . . . . . D#3 D#3 D#3 D#3 . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . F3 F3 F3 F3 F3 F3 F3 F3
	F3 . . . . . . . . . . . . . . .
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
	. . . . . . . . . D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 . . . . . . . . . C#3 C#3 C#3 C#3 . .
	. . . . . . . . . . . . C#3 C#3 C#3 C#3
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . C4 C4 C4 C4
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . F3 F3 F3 F3 . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 . D#3 D#3 D#3 D#3 D#3 D#3 . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 D#3 D#3 . . . . . . . . . . . . .
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 . C#3 C#3 C#3 C#3 C#3 C#3 C#3
	C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 . C#3 C#3 C#3 C#3 C#3 C#3 C#3
	. D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 . . . D#3 D#3 D#3 D#3 D#3 D#3 D#3 . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3
	D#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	. C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3 C#3
	D#3 D#3 D#3 D#3 D#3 D#3 D#3 D#3 . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	. . . . . . . . F3 F3 F3 F3 F3 F3 F3 F3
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

// volume ramps the song in over its first two patterns and out over its last bars, using the volume column.
// The fade-in rises by the same number of decibels each bar, from -30 dB at the first bar to full at the sixteenth
func volume(bar int) []song.Opt {
	switch {
	case bar < 16:
		gain := math.Pow(10, (-30+30*float64(bar)/15)/20)
		return []song.Opt{song.Vol(0x10 + int(64*gain))}
	case bar >= bars-6:
		return []song.Opt{song.Vol(0x10 + 64*(bars-bar)/7)}
	}

	return nil
}

func main() {
	s := song.New("tracing paper", "Claude Haiku 5.5", 3)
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
		Pan: 128,
	})

	pad := s.Instrument(song.Instrument{
		Name: "pad",
		Builder: padRecipe,
		Loop: true,
		Pan: 80,
		Envelope: song.Points(0, 0, 8, 44, 30, 52),
	})

	channels := []channel{
		{lead, 0, leadSheet, true},
		{bass, 1, bassSheet, false},
		{pad, 2, padSheet, false},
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
			if tok == "." {
				p.Hit(prow, c.index, "###", c.ins)
			} else {
				p.Hit(prow, c.index, tok, c.ins, volume(bar)...)
			}

			prev = tok
		}
	}

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
