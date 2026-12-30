// Command half-remembered writes "half remembered", a track in A minor, as an XM module, song.xm, in this folder.
//
// Its beat and note layout follow copy.opus: 120 BPM with 16 rows to a bar, a kick on rows 0, 3, 7 and 10, a snare on the backbeat and accented hats on every second row. Every sample is a recipe written here.
//
// Build it from anywhere inside the repository with go run ./tracks/half-remembered, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// hit is one lead note at a row within the bar
	hit struct {
		row int
		note string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		pad, bass, lead, kick, snare, hat *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers of a four-bar pattern. A nil phrase plays no lead, and nil chords play the progression. fill rolls the snare into the next pattern, and release fades the pads out at the end
	section struct {
		padVol, bassVol, drumStyle, leadVol int
		chords []string
		phrase [][]hit
		fill, release bool
	}
)

// channels, in the order they appear in the tracker
const (
	chPad = iota // three pad voices, chPad to chPad+2
	chBass = 3
	chKick = 4
	chSnare = 5
	chHat = 6
	chLead = 7
	numChannels = 8
)

const (
	rows = 64
	speed = 6
	tempo = 120
)

var (
	padRecipe = recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.14).Sine(recipe.Note(512, "C-5"), 0.05)
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.22).Sine(recipe.Note(256, "C-3"), 0.12)
	leadRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.16).Duty(0.4).Triangle(recipe.Note(256, "C-5"), 0.08)
	kickRecipe = recipe.New(2_400).Sine(55, 0.9).Sine(110, 0.15).NoiseLevel(0.03)
	snareRecipe = recipe.New(2_000).NoiseLevel(0.4).Triangle(180, 0.25)
	hatRecipe = recipe.New(360).NoiseLevel(0.32)
	// progression is vi - IV - I - V, a minor loop that lands on the dominant
	progression = []string{"Am", "F", "C", "G"}
	// question is the first lead: it opens on the chord tones and climbs to C-6 in the second bar
	question = [][]hit{
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 3,
				note: "A-5",
			},
			{
				row: 4,
				note: "G-5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 6,
				note: "C-6",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 12,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 6,
				note: "C-5",
			},
			{
				row: 8,
				note: "G-5",
			},
			{
				row: 12,
				note: "E-5",
			},
			{
				row: 14,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 3,
				note: "D-5",
			},
			{
				row: 4,
				note: "G-5",
			},
			{
				row: 8,
				note: "B-5",
			},
			{
				row: 12,
				note: "G-5",
			},
			{
				row: 14,
				note: "D-5",
			},
		},
	}
	// answer repeats the shape of question an octave higher and ends on the top of the chord
	answer = [][]hit{
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 2,
				note: "C-6",
			},
			{
				row: 4,
				note: "E-6",
			},
			{
				row: 8,
				note: "C-6",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 4,
				note: "F-5",
			},
			{
				row: 6,
				note: "A-5",
			},
			{
				row: 8,
				note: "C-6",
			},
			{
				row: 12,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "G-5",
			},
			{
				row: 8,
				note: "C-6",
			},
			{
				row: 10,
				note: "G-5",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 4,
				note: "G-5",
			},
			{
				row: 6,
				note: "B-5",
			},
			{
				row: 8,
				note: "D-6",
			},
			{
				row: 12,
				note: "B-5",
			},
			{
				row: 14,
				note: "G-5",
			},
		},
	}
	// sparse leaves only a note on each downbeat and one on the off-beat, for the breakdown
	sparse = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 8,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
			},
			{
				row: 8,
				note: "A-4",
			},
		},
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 8,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 8,
				note: "B-4",
			},
		},
	}
	// bridgeChords and bridge lift the track into E minor before it turns back to A
	bridgeChords = []string{"F", "G", "Em", "Am"}
	bridge = [][]hit{
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 8,
				note: "C-6",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 6,
				note: "B-4",
			},
			{
				row: 8,
				note: "D-5",
			},
			{
				row: 12,
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "G-5",
			},
			{
				row: 8,
				note: "B-5",
			},
			{
				row: 12,
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 2,
				note: "C-6",
			},
			{
				row: 4,
				note: "E-6",
			},
			{
				row: 8,
				note: "C-6",
			},
			{
				row: 12,
				note: "A-5",
			},
			{
				row: 14,
				note: "E-5",
			},
		},
	}
)

// bass plays the root of the chord on the kick's rhythm, with the octave above on the second and last kick
func (w pattern) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	low := song.Triad(chord, 2)[0]
	high := song.Triad(chord, 3)[0]

	for _, r := range []int{0, 3, 7, 10} {
		note := low

		if r == 3 || r == 10 {
			note = high
		}

		w.p.Hit(song.At(b, r), chBass, note, w.k.bass, song.VolOpts(vol)...)
	}
}

// drums plays a kick, snare and hats. Style 0 is silent, 1 is a sparse groove and 2 is a full one
func (w pattern) drums(b, style int) {
	if style == 0 {
		return
	}

	kicks := []int{0, 10}

	if style == 2 {
		kicks = []int{0, 3, 7, 10}
	}

	for _, r := range kicks {
		w.p.Hit(song.At(b, r), chKick, "C-2", w.k.kick, song.VolOpts(0x40)...)
	}

	for _, r := range []int{4, 12} {
		w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x40)...)
	}

	for r := range song.RowsPerBar {
		if r%2 != 0 {
			continue
		}

		vol := 0x18

		if r == 0 || r == 4 || r == 12 {
			vol = 0x26
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol*3/2, song.Pan(0x40+r*6))...)
	}
}

// fill rolls the snare into the next pattern over the last beat of bar b
func (w pattern) fill(b int) {
	for i, r := range []int{12, 13, 14, 15} {
		w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x30+i*6)...)
	}
}

// melody plays a phrase of lead notes in bar b, each held until the next note
func (w pattern) melody(b int, phrase []hit, vol int) {
	if vol == 0 {
		return
	}

	for i, h := range phrase {
		w.p.Hit(song.At(b, h.row), chLead, h.note, w.k.lead, song.VolOpts(vol, song.Vibrato(5, 1))...)

		off := song.RowsPerBar - 1

		if i+1 < len(phrase) {
			off = phrase[i+1].row - 1
		}

		if off > h.row {
			w.p.Hit(song.At(b, off), chLead, "###", nil)
		}
	}
}

// pads holds the chord of bar b on the three pad voices, spread across the stereo field
func (w pattern) pads(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	pans := [3]int{0x48, 0x80, 0xb8}

	for i, note := range song.Triad(chord, 3) {
		w.p.Hit(song.At(b, 0), chPad+i, note, w.k.pad, song.VolOpts(vol, song.Pan(pans[i]))...)
	}
}

// arrange lays out a four-bar section, with the layers that section asks for
func (w pattern) arrange(sec section) {
	chords := sec.chords
	if chords == nil {
		chords = progression
	}

	for b, chord := range chords {
		w.pads(b, chord, sec.padVol)
		w.bass(b, chord, sec.bassVol)
		w.drums(b, sec.drumStyle)

		if sec.phrase != nil {
			w.melody(b, sec.phrase[b], sec.leadVol)
		}
	}

	if sec.fill {
		w.fill(3)
	}

	if sec.release {
		for i := range 3 {
			w.p.Hit(song.At(3, 8), chPad+i, "###", nil)
		}
	}
}

// newSection starts a pattern of four bars and lays out the section in it
func newSection(s *song.Song, k *kit, sec section) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(sec)

	return w.p
}

func main() {
	s := song.New("half remembered", "Claude Haiku 5.5", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		pad: s.Instrument({
			Name: "pad",
			Builder: padRecipe,
			Loop: true,
			Volume: 28,
			Pan: 128,
			Envelope: song.Points(0, 0, 24, 64),
			Fadeout: 1_024,
		}),
		bass: s.Instrument({
			Name: "bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 60,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		lead: s.Instrument({
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 44,
			Pan: 96,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 512,
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 64,
			Pan: 128,
			Envelope: song.Points(0, 64, 14, 0),
		}),
		snare: s.Instrument({
			Name: "snare",
			Builder: snareRecipe,
			Volume: 56,
			Pan: 136,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument({
			Name: "hat",
			Builder: hatRecipe,
			Volume: 44,
			Pan: 128,
			Envelope: song.Points(0, 64, 3, 0),
		}),
	}
	intro := newSection(s, k, {
		padVol: 0x22,
		bassVol: 0x26,
	})
	groove := newSection(s, k, {
		padVol: 0x24,
		bassVol: 0x30,
		drumStyle: 1,
		leadVol: 0x34,
		phrase: question,
	})
	groove2 := newSection(s, k, {
		padVol: 0x28,
		bassVol: 0x34,
		drumStyle: 2,
		leadVol: 0x3a,
		phrase: answer,
		fill: true,
	})
	breakP := newSection(s, k, {
		padVol: 0x22,
		leadVol: 0x2c,
		phrase: sparse,
	})
	bridgeP := newSection(s, k, {
		padVol: 0x28,
		bassVol: 0x30,
		drumStyle: 2,
		leadVol: 0x38,
		chords: bridgeChords,
		phrase: bridge,
		fill: true,
	})
	final := newSection(s, k, {
		padVol: 0x30,
		bassVol: 0x38,
		drumStyle: 2,
		leadVol: 0x42,
		phrase: question,
		fill: true,
	})
	outro := newSection(s, k, {
		padVol: 0x22,
		bassVol: 0x26,
		drumStyle: 1,
		leadVol: 0x2a,
		phrase: sparse,
	})
	tail := newSection(s, k, {
		padVol: 0x1c,
		chords: {"Am", "Am", "Am", "Am"},
		release: true,
	})

	s.Play(intro, groove, groove2, groove, groove2, breakP, bridgeP, groove2, final, outro, tail)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
