// Command glass-harbour writes "glass harbour", a slow track in D minor, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/glass-harbour, or with tracker build.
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
		pad, bass, lead, counter, pluck, kick, snare, hat *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers of a four-bar pattern. A nil phrase plays no lead, and nil chords play the progression.
	// counter answers the lead at counterVol. harmony sets the counter to the phrase a third below, instead of counter
	// arpVol plays an eighth-note pluck arpeggio over the chords
	// swapPan puts the lead on the right and the counter on the left
	// release fades the pads out late in the last bar
	section struct {
		padVol, bassVol, drumStyle, leadVol, counterVol, arpVol int
		chords []string
		phrase, counter [][]hit
		fill, release, harmony, swapPan bool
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
	chCounter = 8
	chPluck = 9
	numChannels = 10
)

const (
	rows = 64
	speed = 6
	tempo = 96
)

var (
	padRecipe = recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.16).Triangle(263.5, 0.12).Sine(recipe.Note(512, "C-3"), 0.08)
	// layers are at C-4, the sample's base note, so a bass note sounds at its own pitch
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.2).Sine(recipe.Note(256, "C-4"), 0.14)
	leadRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.2).Duty(0.3).Sine(recipe.Note(256, "C-5"), 0.06)
	counterRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.22).Sine(recipe.Note(256, "C-5"), 0.1).Sine(recipe.Note(256, "C-6"), 0.03)
	pluckRecipe = recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.2).Triangle(recipe.Note(512, "C-5"), 0.05)
	// the kick is played at C-3, one octave below the base note, so these layers sound at half their frequency: 120 Hz and 240 Hz
	kickRecipe = recipe.New(2_000).Sine(240, 0.9).Sine(480, 0.2).Noise(2_000, 0.03)
	snareRecipe = recipe.New(2_400).Noise(900, 0.5).Triangle(200, 0.2)
	hatRecipe = recipe.New(400).Noise(4_000, 0.35)
	// progression is i - VI - III - VII in D minor
	progression = []string{"Dm", "A#", "F", "C"}
	// verse is the question: it climbs to the top of the chord and falls back to the root
	verse = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 6,
				note: "F-5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 8,
				note: "A#4",
			},
			{
				row: 10,
				note: "C-5",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 4,
				note: "C-5",
			},
			{
				row: 6,
				note: "F-5",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 12,
				note: "G-5",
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
				note: "G-4",
			},
			{
				row: 12,
				note: "C-5",
			},
			{
				row: 14,
				note: "D-5",
			},
		},
	}
	// chorus is the answer: it starts high and settles on the chord tones
	chorus = [][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 2,
				note: "F-5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 8,
				note: "F-5",
			},
			{
				row: 12,
				note: "D-5",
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
				row: 8,
				note: "D-5",
			},
			{
				row: 12,
				note: "C-5",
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
				row: 8,
				note: "C-5",
			},
			{
				row: 10,
				note: "A-4",
			},
			{
				row: 12,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 4,
				note: "C-5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "G-5",
			},
			{
				row: 14,
				note: "A-5",
			},
		},
	}
	// verse2 answers the first verse with stepwise motion in the lower register
	verse2 = [][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 3,
				note: "C-5",
			},
			{
				row: 6,
				note: "A-4",
			},
			{
				row: 8,
				note: "D-5",
			},
			{
				row: 12,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "A#4",
			},
			{
				row: 2,
				note: "D-5",
			},
			{
				row: 4,
				note: "F-5",
			},
			{
				row: 8,
				note: "D-5",
			},
			{
				row: 10,
				note: "C-5",
			},
			{
				row: 12,
				note: "A#4",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
			},
			{
				row: 4,
				note: "A-4",
			},
			{
				row: 6,
				note: "C-5",
			},
			{
				row: 8,
				note: "F-5",
			},
			{
				row: 12,
				note: "E-5",
			},
			{
				row: 14,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 2,
				note: "E-5",
			},
			{
				row: 4,
				note: "C-5",
			},
			{
				row: 8,
				note: "D-5",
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
	}
	// bridge climbs over the chords of bridgeChords and leans on the dominant A at the end
	bridgeChords = []string{"Gm", "C", "A#", "A"}
	bridge = [][]hit{
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 4,
				note: "A#5",
			},
			{
				row: 8,
				note: "G-5",
			},
			{
				row: 12,
				note: "D-5",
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
				row: 6,
				note: "C-5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 6,
				note: "F-5",
			},
			{
				row: 8,
				note: "A#5",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "C#5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 10,
				note: "G-5",
			},
			{
				row: 12,
				note: "C#5",
			},
			{
				row: 14,
				note: "E-5",
			},
		},
	}
	// thirdBelow is the diatonic third under each lead note in D minor, so a harmony moves with the lead
	thirdBelow = map[string]string{
		"A#4": "G-4",
		"A-4": "F-4",
		"A-5": "F-5",
		"C-5": "A-4",
		"D-5": "A#4",
		"E-5": "C-5",
		"F-5": "D-5",
		"G-4": "E-4",
		"G-5": "E-5",
	}
)

// harmonize returns a phrase on the same rows as phrase, with each note moved to its third below
func harmonize(phrase [][]hit) [][]hit {
	out := make([][]hit, len(phrase))

	for b, bar := range phrase {
		for _, h := range bar {
			note, ok := thirdBelow[h.note]
			if !ok {
				log.Fatalf("no third below %s", h.note)
			}

			out[b] = append(out[b], {
				row: h.row,
				note: note,
			})
		}
	}

	return out
}

// arp plays the chord of bar b as eighth-note plucks, rising and falling through its three tones
func (w pattern) arp(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	tones := song.Triad(chord, 5)
	order := []int{0, 1, 2, 1}

	for i, r := range []int{0, 2, 4, 6, 8, 10, 12, 14} {
		w.p.Hit(song.At(b, r), chPluck, tones[order[i%len(order)]], w.k.pluck, song.VolOpts(vol, song.Pan(0x70+i*6))...)
	}
}

// bass plays the root of the chord on a syncopated figure, with the octave above on the off-beats
func (w pattern) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	low := song.Triad(chord, 2)[0]
	high := song.Triad(chord, 3)[0]

	for _, r := range []int{0, 3, 6, 8, 11, 14} {
		note := low

		if r == 11 || r == 14 {
			note = high
		}

		w.p.Hit(song.At(b, r), chBass, note, w.k.bass, song.VolOpts(vol)...)
	}
}

// drums plays a kick, snare and closed hats. Style 0 is silent, 1 is a sparse groove and 2 is a full one
func (w pattern) drums(b, style int) {
	if style == 0 {
		return
	}

	kicks := []int{0, 10}

	if style == 2 {
		kicks = []int{0, 7, 10}
	}

	for _, r := range kicks {
		w.p.Hit(song.At(b, r), chKick, "C-3", w.k.kick, song.VolOpts(0x50)...)
	}

	for _, r := range []int{4, 12} {
		w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x34)...)
	}

	for r := 0; r < song.RowsPerBar; r += 2 {
		vol := 0x1c

		if r%4 == 0 {
			vol = 0x28
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol, song.Pan(0x30+r*10))...)
	}
}

// fill rolls the snare into the next pattern over the last beat of bar b
func (w pattern) fill(b int) {
	for i, r := range []int{12, 13, 14, 15} {
		w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x30+i*6)...)
	}
}

// line plays a phrase on channel ch with instrument ins in bar b, each note held until the next, with any extra options
func (w pattern) line(b, ch int, ins *song.Instrument, phrase []hit, vol int, extra ...song.Opt) {
	if vol == 0 {
		return
	}

	for i, h := range phrase {
		w.p.Hit(song.At(b, h.row), ch, h.note, ins, song.VolOpts(vol, extra...)...)

		off := song.RowsPerBar - 1

		if i+1 < len(phrase) {
			off = phrase[i+1].row - 1
		}

		if off > h.row {
			w.p.Hit(song.At(b, off), ch, "###", nil)
		}
	}
}

// melody plays a phrase of lead notes in bar b, each held until the next note
func (p pattern) melody(b int, phrase []hit, vol, pan int) {
	p.line(b, chLead, p.k.lead, phrase, vol, song.Vibrato(4, 2), song.Pan(pan))
}

// pads holds the chord of bar b on the three pad voices, spread across the stereo field
func (w pattern) pads(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	pans := [3]int{0x20, 0x80, 0xe0}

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

	counter := sec.counter

	if sec.harmony {
		counter = harmonize(sec.phrase)
	}

	// the lead moves to the left when the counter answers it, and is centred otherwise
	leadPan, counterPan := 0x80, 0xc0

	if counter != nil {
		leadPan = 0x40
	}

	if sec.swapPan {
		leadPan, counterPan = 0xc0, 0x40
	}

	for b, chord := range chords {
		w.pads(b, chord, sec.padVol)
		w.bass(b, chord, sec.bassVol)
		w.drums(b, sec.drumStyle)
		w.arp(b, chord, sec.arpVol)

		if sec.phrase != nil {
			w.melody(b, sec.phrase[b], sec.leadVol, leadPan)
		}

		if counter != nil {
			w.line(b, chCounter, w.k.counter, counter[b], sec.counterVol, song.Pan(counterPan))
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
	s := song.New("glass harbour", "Claude Haiku 5.5", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		pad: s.Instrument({
			Name: "pad",
			Builder: padRecipe,
			OffCycle: true,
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
			Volume: 48,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		lead: s.Instrument({
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 34,
			Pan: 96,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 512,
		}),
		counter: s.Instrument({
			Name: "counter",
			Builder: counterRecipe,
			Loop: true,
			Volume: 40,
			Pan: 160,
			Envelope: song.Points(0, 0, 4, 64),
			Fadeout: 512,
		}),
		pluck: s.Instrument({
			Name: "pluck",
			Builder: pluckRecipe,
			Volume: 36,
			Pan: 128,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 58,
			Pan: 128,
			Envelope: song.Points(0, 64, 14, 0),
		}),
		snare: s.Instrument({
			Name: "snare",
			Builder: snareRecipe,
			Volume: 44,
			Pan: 96,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument({
			Name: "hat",
			Builder: hatRecipe,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 64, 3, 0),
		}),
	}
	add := func(sec section) *song.Pattern {
		return newSection(s, k, sec)
	}
	intro := add({
		padVol: 0x20,
	})
	verseP := add({
		padVol: 0x28,
		bassVol: 0x40,
		drumStyle: 1,
		leadVol: 0x34,
		counterVol: 0x3a,
		phrase: verse,
		harmony: true,
	})
	chorusP := add({
		padVol: 0x30,
		bassVol: 0x48,
		drumStyle: 2,
		leadVol: 0x40,
		counterVol: 0x3e,
		phrase: chorus,
		fill: true,
		harmony: true,
	})
	breakP := add({
		padVol: 0x24,
		leadVol: 0x30,
		phrase: verse,
	})
	intro2 := add({
		padVol: 0x24,
		bassVol: 0x38,
		drumStyle: 1,
		arpVol: 0x28,
	})
	verse2P := add({
		padVol: 0x28,
		bassVol: 0x40,
		drumStyle: 1,
		leadVol: 0x34,
		counterVol: 0x3a,
		phrase: verse2,
		harmony: true,
	})
	bridgeP := add({
		padVol: 0x28,
		bassVol: 0x40,
		drumStyle: 1,
		leadVol: 0x34,
		chords: bridgeChords,
		phrase: bridge,
	})
	bridge2P := add({
		padVol: 0x2c,
		bassVol: 0x48,
		drumStyle: 2,
		leadVol: 0x3c,
		chords: bridgeChords,
		phrase: bridge,
		fill: true,
	})
	liftP := add({
		padVol: 0x30,
		bassVol: 0x40,
		drumStyle: 2,
		arpVol: 0x2c,
		fill: true,
	})
	finalChorusP := add({
		padVol: 0x34,
		bassVol: 0x48,
		drumStyle: 2,
		leadVol: 0x44,
		counterVol: 0x40,
		arpVol: 0x2c,
		phrase: chorus,
		fill: true,
		harmony: true,
		swapPan: true,
	})
	break2P := add({
		padVol: 0x24,
		leadVol: 0x30,
		phrase: verse2,
	})
	outro := add({
		padVol: 0x24,
		bassVol: 0x38,
		drumStyle: 1,
		leadVol: 0x2c,
		phrase: chorus,
	})
	tail := add({
		padVol: 0x1c,
		chords: {"Dm", "Dm", "Dm", "Dm"},
		release: true,
	})

	s.Play(intro, intro2, verseP, verseP, chorusP, breakP, verse2P, verse2P, chorusP, bridgeP, bridge2P, liftP, finalChorusP, break2P, chorusP, outro, tail)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
