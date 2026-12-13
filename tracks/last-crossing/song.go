// Command last-crossing writes "last crossing", a slow track in A minor, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/last-crossing, or with tracker build.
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
		pad, bass, lead, bell, kick, snare, hat *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers of a four-bar pattern. A nil phrase plays no lead, and nil chords play the progression.
	// release fades the pads out at the end of the last bar
	section struct {
		padVol, bassVol, drumStyle, leadVol, bellVol int
		chords []string
		phrase [][]hit
		release bool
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
	chBell = 8
	numChannels = 9
)

const (
	rows = 64
	speed = 6
	tempo = 92
)

var (
	padRecipe = recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.26).Sine(recipe.Note(512, "C-5"), 0.09).Sine(recipe.Note(512, "C-3"), 0.08)
	bassRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.5).Triangle(recipe.Note(256, "C-4"), 0.18).Saw(recipe.Note(256, "C-4"), 0.1)
	leadRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.55).Sine(recipe.Note(256, "C-5"), 0.18).Square(recipe.Note(256, "C-4"), 0.07).Duty(0.25)
	bellRecipe = recipe.New(2400).Sine(recipe.Note(2400, "C-4"), 0.22).Sine(recipe.Note(2400, "G-4"), 0.07)
	kickRecipe = recipe.New(2000).Sine(150, 0.9).Sweep(45, 0.035).Sine(55, 0.45).NoiseLevel(0.04)
	snareRecipe = recipe.New(2400).NoiseLevel(0.8).Sine(190, 0.35).Sweep(120, 0.02)
	hatRecipe = recipe.New(400).NoiseLevel(0.65)

	// progression is i - VII - VI - V in A minor, ending on the major dominant E
	progression = []string{"Am", "G", "F", "E"}

	// bridgeChords lifts into C major and leans on the dominant E again
	bridgeChords = []string{"C", "G", "Am", "E"}

	// endChords resolves the last chorus back to the tonic
	endChords = []string{"Am", "G", "F", "Am"}

	// verse is the question. One singable motif on the quarter-note pulse: climb the tonic
	// triad, fall by step through the G bar, peak on F, then end open on the dominant fifth
	verse = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}, {12, "D-5"}},
		{{0, "C-5"}, {4, "B-4"}, {8, "G-4"}, {12, "A-4"}},
		{{0, "C-5"}, {4, "F-5"}, {8, "E-5"}, {12, "D-5"}},
		{{0, "E-5"}, {4, "B-4"}, {8, "G#-4"}, {12, "B-4"}},
	}

	// verse2 answers the verse: the same climb with eighth-note passing tones, landing on the
	// root of the dominant chord instead of hanging open
	verse2 = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {6, "D-5"}, {8, "E-5"}, {12, "C-5"}},
		{{0, "D-5"}, {4, "B-4"}, {8, "G-4"}, {12, "B-4"}},
		{{0, "C-5"}, {4, "A-4"}, {6, "B-4"}, {8, "C-5"}, {12, "F-5"}},
		{{0, "E-5"}, {4, "D-5"}, {8, "B-4"}, {12, "E-5"}},
	}

	// chorus is the hook, repeated note for note when it returns: climb to A two times, then
	// fall by step and settle on E
	chorus = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}, {12, "A-5"}},
		{{0, "G-5"}, {4, "F-5"}, {8, "E-5"}, {12, "D-5"}},
		{{0, "C-5"}, {4, "F-5"}, {8, "A-5"}, {12, "G-5"}},
		{{0, "E-5"}, {4, "D-5"}, {8, "B-4"}, {12, "E-5"}},
	}

	// bridge lifts into C major by reusing the verse shape, peaks on A over Am, and ends on the
	// leading tone so it steps straight into the final chorus downbeat
	bridge = [][]hit{
		{{0, "E-5"}, {4, "G-5"}, {8, "E-5"}, {12, "C-5"}},
		{{0, "D-5"}, {4, "B-4"}, {8, "G-4"}, {12, "B-4"}},
		{{0, "C-5"}, {4, "E-5"}, {8, "A-5"}, {12, "G-5"}},
		{{0, "E-5"}, {4, "D-5"}, {8, "B-4"}, {12, "G#-4"}},
	}

	// outro walks the melody home over endChords and falls by step to the tonic, the resolution
	// the looping progression never gets on its own
	outroPhrase = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}},
		{{0, "D-5"}, {4, "B-4"}, {8, "G-4"}, {12, "B-4"}},
		{{0, "C-5"}, {4, "F-5"}, {8, "E-5"}, {12, "C-5"}},
		{{0, "D-5"}, {4, "C-5"}, {8, "B-4"}, {12, "A-4"}},
	}
)

// bass walks root and fifth in the low octave, and on alternate bars climbs to the octave as a pickup into the next chord
func (w pattern) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	tones := song.Triad(chord, 2)
	last := tones[2]

	if b%2 == 1 {
		last = song.Triad(chord, 3)[0]
	}

	notes := []string{tones[0], tones[2], tones[0], last}

	for i, r := range []int{0, 6, 8, 14} {
		w.p.Hit(song.At(b, r), chBass, notes[i], w.k.bass, song.VolOpts(vol)...)
	}
}

// bell sparkles the chord on the off-beats in the lead-free sections, so it never fights the melody for the same octave
func (w pattern) bell(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	tones := song.Triad(chord, 5)

	w.p.Hit(song.At(b, 2), chBell, tones[2], w.k.bell, song.VolOpts(vol, song.Pan(0xA0))...)
	w.p.Hit(song.At(b, 10), chBell, tones[1], w.k.bell, song.VolOpts(vol, song.Pan(0x60))...)
}

// drums plays a kick, closed hats, and in the full style a snare backbeat on two and four. Style 0 is silent, 1 is a sparse groove and 2 is a full one
func (w pattern) drums(b, style int) {
	if style == 0 {
		return
	}

	kicks := []int{0, 10}

	if style == 2 {
		kicks = []int{0, 6, 10, 14}

		for _, r := range []int{4, 12} {
			w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x38, song.Pan(0x70))...)
		}
	}

	for _, r := range kicks {
		w.p.Hit(song.At(b, r), chKick, "C-4", w.k.kick, song.VolOpts(0x50)...)
	}

	for _, r := range song.Steps(0, song.RowsPerBar, 2) {
		vol := 0x18

		if r%4 == 2 {
			vol = 0x26
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol, song.Pan(0x40+r*6))...)
	}
}

// line plays a phrase on channel ch with instrument ins in bar b, each note held until the next, with any extra options.
// Notes ring into each other legato style: only the last note of the bar is cut, at its final row
func (w pattern) line(b, ch int, ins *song.Instrument, phrase []hit, vol int, extra ...song.Opt) {
	if vol == 0 {
		return
	}

	for _, h := range phrase {
		w.p.Hit(song.At(b, h.row), ch, h.note, ins, song.VolOpts(vol, extra...)...)
	}

	w.p.Hit(song.At(b, song.RowsPerBar-1), ch, "###", nil)
}

// pads holds the chord of bar b on the three pad voices, spread across the stereo field
func (w pattern) pads(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	pans := [3]int{0x30, 0x80, 0xD0}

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
		w.bell(b, chord, sec.bellVol)

		if sec.phrase != nil {
			// a cell holds one effect, so the pan lives on the instrument and the vibrato here survives
			w.line(b, chLead, w.k.lead, sec.phrase[b], sec.leadVol, song.Vibrato(4, 2))
		}
	}

	if sec.release {
		for i := range 3 {
			w.p.Hit(song.At(3, 8), chPad+i, "###", nil)
		}
	}
}

// newSection starts a pattern of four bars and lays out the section in it
func newSection(s *song.Song, k *kit, sec section) *song.Pattern {
	w := pattern{s.Pattern(rows), k}

	w.arrange(sec)

	return w.p
}

func main() {
	s := song.New("last crossing", "Claude Haiku 5.5", numChannels)

	s.Timing(speed, tempo)
	s.Gain(4)

	k := &kit{
		pad: s.Instrument(song.Instrument{
			Name: "pad",
			Builder: padRecipe,
			Loop: true,
			Volume: 28,
			Pan: 128,
			Envelope: song.Points(0, 0, 24, 64),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 48,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		lead: s.Instrument(song.Instrument{
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 34,
			Pan: 96,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 512,
		}),
		bell: s.Instrument(song.Instrument{
			Name: "bell",
			Builder: bellRecipe,
			Volume: 40,
			Pan: 128,
			Envelope: song.Points(0, 64, 48, 0),
		}),
		kick: s.Instrument(song.Instrument{
			Name: "kick",
			Builder: kickRecipe,
			Volume: 58,
			Pan: 128,
			Envelope: song.Points(0, 64, 14, 0),
		}),
		snare: s.Instrument(song.Instrument{
			Name: "snare",
			Builder: snareRecipe,
			Volume: 44,
			Pan: 112,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "hat",
			Builder: hatRecipe,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 64, 6, 0),
		}),
	}
	add := func(sec section) *song.Pattern {
		return newSection(s, k, sec)
	}
	intro := add(section{
		padVol: 0x34,
		bellVol: 0x30,
	})
	verseP := add(section{
		padVol: 0x24,
		bassVol: 0x30,
		drumStyle: 1,
		leadVol: 0x30,
		phrase: verse,
	})
	chorusP := add(section{
		padVol: 0x2A,
		bassVol: 0x40,
		drumStyle: 2,
		leadVol: 0x40,
		phrase: chorus,
	})
	verse2P := add(section{
		padVol: 0x28,
		bassVol: 0x3A,
		drumStyle: 1,
		leadVol: 0x38,
		phrase: verse2,
	})
	bridgeP := add(section{
		padVol: 0x28,
		bassVol: 0x3A,
		drumStyle: 1,
		leadVol: 0x38,
		chords: bridgeChords,
		phrase: bridge,
	})
	// the question again, softer, so the hook can land a third time at full strength
	repriseP := add(section{
		padVol: 0x26,
		bassVol: 0x32,
		drumStyle: 1,
		leadVol: 0x30,
		phrase: verse,
	})
	// the hook note for note, played louder and fuller than any chorus before it
	finalChorusP := add(section{
		padVol: 0x30,
		bassVol: 0x44,
		drumStyle: 2,
		leadVol: 0x46,
		phrase: chorus,
	})
	outro := add(section{
		padVol: 0x22,
		bassVol: 0x26,
		leadVol: 0x30,
		chords: endChords,
		phrase: outroPhrase,
		release: true,
	})

	s.Play(intro, verseP, chorusP, verse2P, bridgeP, chorusP, repriseP, finalChorusP, outro)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
