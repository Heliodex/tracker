// Command tracing-paper writes "tracing paper", a track that traces the note structure of copy.opus, as an XM module, song.xm, in this folder.
//
// The note sheets are transcribed from the rendered copy.opus: a 16th-note lead, a bass that holds
// a root for two bars, and a fifth above it. The samples are the song's own, and the lead, bass and pad
// are played with the same note structure. A "." is a rest.
//
// Build it from anywhere inside the repository with go run ./tracks/tracing-paper, or with tracker build.
package main

import (
	"encoding/binary"
	"log"
	"math"
	"strings"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/wav"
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
		// alternatePan puts each bar on alternating sides, left on even bars and right on odd ones
		alternatePan bool
	}
)

const (
	// bars is the length of the song in bars, each of song.RowsPerBar rows
	bars = 110

	// otherLevel is the volume of every instrument but the kick, so the kick stands out
	otherLevel = 16

	// leadLevel is the volume of the main melody, a little under the other instruments
	leadLevel = 13

	// synthLevel is the volume of the low synth, a little above the other instruments, so it sits on top
	synthLevel = 28

	// leftPan and rightPan are the sides the secondary melody alternates between
	leftPan = 48
	rightPan = 208
)

var (
	// the samples, all tuned to C-4 (261.34375 Hz), so 256 frames is a clean loop

	// plucked square lead with a little triangle
	pluckRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.6).Duty(0.5).Triangle(recipe.Note(256, "C-5"), 0.3)

	// triangle bass with a second harmonic
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.7).Sine(recipe.Note(256, "C-5"), 0.25)

	// loud, bright square and saw for the low background synth, with an octave sine underneath. It sits near full scale
	synthRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.5).Duty(0.25).Saw(recipe.Note(256, "C-4"), 0.4).Sine(recipe.Note(256, "C-5"), 0.1)

	// noise burst for the closed hat. It is played at C-6, so it lasts 0.08 seconds and reaches the top of the range
	hatRecipe = recipe.New(recipe.Frames(0.32)).NoiseLevel(0.35)

	// noise and a low sine body for the snare, played at C-4 so the noise stays in the snare's range
	snareRecipe = recipe.New(recipe.Frames(0.25)).NoiseLevel(0.5).Sine(190, 0.3)

	// a sharp square with a saw under it, for the secondary melody
	melodyRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.5).Duty(0.25).Saw(recipe.Note(256, "C-4"), 0.25)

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
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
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
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
	C-4 . . . . . C-4 . . . C-4 . . C-4 . .
	. . . . . . C-4 . . . C-4 . . C-4 . .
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

// hatSheet is the closed hat, one bar per line. It enters in bar 25, on the free row of each bar, and from bar 49 on the offbeat 8ths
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
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . . . . . . . C-6 . . . . . . .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
	. . C-6 . . . C-6 . . . C-6 . . . C-6 .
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
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
	. . . . . . . . . . . . . . . .
	C-4 . . . . . . . . . . . . . . .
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

// melodySheet is the secondary melody, one bar per line, from bar 33 to bar 64: five notes in each bar, on rows 0, 4, 6, 8 and 12, each held until the next starts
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
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 D4 D4 F4 F4 G4 G4 G4 G4 A#4 A#4 A#4 A#4
	D#4 D#4 D#4 D#4 F4 F4 D#4 D#4 F4 F4 F4 F4 D#4 D#4 D#4 D#4
	C#4 C#4 C#4 C#4 D#4 D#4 F4 F4 C#4 C#4 C#4 C#4 F4 F4 F4 F4
	C#4 C#4 C#4 C#4 F4 F4 G4 G4 C4 C4 C4 C4 F4 F4 F4 F4
	F#4 F#4 F#4 F#4 D#4 D#4 F4 F4 D#4 D#4 D#4 D#4 C#4 C#4 C#4 C#4
	C4 C4 C4 C4 D#4 D#4 C4 C4 C#4 C#4 C#4 C#4 D#4 D#4 D#4 D#4
	B3 B3 B3 B3 C#4 C#4 D#4 D#4 F4 F4 F4 F4 G4 G4 G4 G4
	C#4 C#4 C#4 C#4 F4 F4 G#4 G#4 C#4 C#4 C#4 C#4 F4 F4 F4 F4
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

// guitarSheet is the plucked guitar, one bar per line. It doubles the secondary melody at the same pitch, from the last two notes of pattern 5 to the end of pattern 6
const guitarSheet = `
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
	. . . . . . . . C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
	A#3 A#3 A#3 A#3 C#4 C#4 A#3 A#3 C#4 C#4 C#4 C#4 C-4 C-4 C-4 C-4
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
		return []song.Opt{song.Vol(0x10 + int(leadLevel*gain))}
	case bar >= bars-6:
		return []song.Opt{song.Vol(0x10 + otherLevel*(bars-bar)/7)}
	}

	return nil
}

// kickSample synthesises a kick in the style of a MilkySynth one: a sine whose pitch falls steeply from 200 Hz to 40 Hz,
// an amplitude that decays over about half a second, and a short noise transient on the attack.
// The last few frames fade to silence, so the decay is not cut off into a click, and the sine is left clean, as a
// soft clip turned it buzzy.
// It is written at the tracker's base rate, so it sounds at its own pitch at C-4
func kickSample() []float64 {
	const (
		rate = 8363
		frames = 4182 // half a second at the base rate
		fStart = 200.0
		fEnd = 40.0
		pitchTime = 0.05
		ampTime = 0.42
		clickTime = 0.005
		clickAmp = 0.18
		// fadeTime is the length of the fade at the end of the sample
		fadeTime = 0.012
	)

	body := make([]float64, frames)
	click := make([]float64, frames)
	phase := 0.0
	seed := uint32(0x9e3779b9)

	for i := range body {
		t := float64(i) / rate
		freq := fEnd + (fStart-fEnd)*math.Exp(-t/pitchTime)
		phase += 2 * math.Pi * freq / rate
		body[i] = math.Sin(phase) * math.Exp(-t/ampTime)

		seed = seed*1664525 + 1013904223
		noise := float64(int32(seed)) / (1 << 31)
		click[i] = noise * clickAmp * math.Exp(-t/clickTime)
	}

	// scale the body and the click together so the peak is 0.9, which uses nearly all of the sample's range
	peak := 0.0
	for i := range body {
		peak = max(peak, math.Abs(body[i]+click[i]))
	}

	samples := make([]float64, frames)
	fadeFrames := int(math.Round(fadeTime * rate))
	for i := range samples {
		samples[i] = (body[i] + click[i]) * 0.9 / peak

		if i > frames-fadeFrames {
			samples[i] *= float64(frames-1-i) / float64(fadeFrames)
		}
	}

	return samples
}

// toWAV encodes samples from -1 to 1 as a mono 16-bit WAV file
func toWAV(samples []float64) []byte {
	pcm := make([]byte, len(samples)*2)

	for i, v := range samples {
		n := int16(math.Round(math.Max(-1, math.Min(1, v)) * 32767))
		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(n))
	}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

// guitarSample synthesises a plucked string: a few harmonics that die away at different rates, with a short pick attack.
// It is written at the tracker's base rate, so it sounds at its own pitch at C-4
func guitarSample() []float64 {
	const (
		rate = 8363
		frames = 33452 // four seconds at the base rate, so a chord rings until the next
		freq = 261.63
	)

	// the harmonics of the string, with the time constant in seconds of each one's decay
	partials := []struct{ amp, decay float64 }{{1, 3.0}, {0.5, 2.0}, {0.3, 1.2}, {0.15, 0.6}, {0.08, 0.3}}
	samples := make([]float64, frames)
	seed := uint32(0x2545f491)

	for i := range samples {
		t := float64(i) / rate

		v := 0.0
		for h, p := range partials {
			v += p.amp * math.Sin(2*math.Pi*freq*float64(h+1)*t) * math.Exp(-t/p.decay)
		}

		seed = seed*1664525 + 1013904223
		noise := float64(int32(seed)) / (1 << 31)
		samples[i] = v + noise*0.2*math.Exp(-t/0.008)
	}

	// soft clip the wave, which makes it fuller and so louder over its length
	const drive = 2.5
	for i, v := range samples {
		samples[i] = math.Tanh(drive*v) / math.Tanh(drive)
	}

	// scale so the peak sits just under full scale
	peak := 0.0
	for _, v := range samples {
		peak = max(peak, math.Abs(v))
	}

	for i := range samples {
		samples[i] *= 0.95 / peak
	}

	return samples
}

func main() {
	s := song.New("tracing paper", "Claude Haiku 5.5", 9)
	s.Timing(6, 120)

	lead := s.Instrument(song.Instrument{
		Name: "pluck",
		Volume: leadLevel,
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
		Volume: otherLevel,
		Pan: 128,
	})

	synth := s.Instrument(song.Instrument{
		Name: "synth",
		Volume: synthLevel,
		Builder: synthRecipe,
		Loop: true,
		Pan: 128,
		// each chord, two bars long, swells in, holds, then fades out before the next one
		Envelope: song.Points(0, 0, 24, 64, 120, 60, 180, 0),
	})

	snare := s.Instrument(song.Instrument{
		Name: "snare",
		Volume: otherLevel,
		Builder: snareRecipe,
		Pan: 150,
		Envelope: song.Points(0, 64, 2, 40, 12, 0),
	})

	melody := s.Instrument(song.Instrument{
		Name: "melody",
		Volume: otherLevel,
		Builder: melodyRecipe,
		Loop: true,
		Envelope: song.Points(0, 64, 48, 40, 96, 16, 144, 0),
	})

	guitar := s.Instrument(song.Instrument{
		Name: "guitar",
		// the loudest part of the track, at full volume
		WAV: toWAV(guitarSample()),
		Pan: 128,
	})

	kick := s.Instrument(song.Instrument{
		Name: "kick",
		// the main percussion, at full volume, in the style of a MilkySynth kick
		WAV: toWAV(kickSample()),
		Pan: 128,
	})

	hat := s.Instrument(song.Instrument{
		Name: "hat",
		Builder: hatRecipe,
		// layered on top of the kick, at full volume
		Volume: otherLevel,
		Pan: 200,
		Envelope: song.Points(0, 64, 3, 0),
	})

	pad := s.Instrument(song.Instrument{
		Name: "pad",
		Builder: padRecipe,
		Loop: true,
		// quieter than full, so the synth can sit on top
		Volume: otherLevel / 2,
		Pan: 80,
		Envelope: song.Points(0, 0, 8, 44, 30, 52),
	})

	channels := []channel{
		{lead, 0, leadSheet, true, false, false},
		{bass, 1, bassSheet, false, false, false},
		{pad, 2, padSheet, false, false, false},
		{synth, 3, synthSheet, false, false, false},
		{melody, 4, melodySheet, false, false, true},
		{kick, 5, kickSheet, true, true, false},
		{hat, 6, hatSheet, true, true, false},
		{snare, 7, snareSheet, true, true, false},
		{guitar, 8, guitarSheet, false, true, false},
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
				opts := volume(bar)
				if c.alternatePan {
					pan := leftPan
					if bar%2 == 1 {
						pan = rightPan
					}

					opts = append(opts, song.Pan(pan))
				}

				p.Hit(prow, c.index, tok, c.ins, opts...)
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
