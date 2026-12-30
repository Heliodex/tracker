// Command open-window writes "open window", a 120 BPM four-bar groove in C major, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/open-window, or with tracker build.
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
		lead, bass, pad, stab, kick, clap, hat *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers of a four-bar pattern. A zero volume leaves that layer out
	section struct {
		padVol, stabVol, bassVol, kickVol, clapVol, leadVol int
		phrase [][]hit
	}
)

// channels, in the order they appear in the tracker
const (
	chLead = iota
	chBass
	chPad1
	chPad2
	chPad3
	chStab1
	chStab2
	chKick
	chClap
	chHat
	numChannels
)

const (
	rows = 64
	// Six ticks per row at 120 BPM gives a sixteenth-note row and a 2-second bar
	speed = 6
	tempo = 120
)

var (
	padCh = [3]int{chPad1, chPad2, chPad3}
	stabCh = [2]int{chStab1, chStab2}
	// A soft, warm lead of a triangle with a little sine on top
	leadRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.9).Sine(recipe.Note(256, "C-5"), 0.2).Square(recipe.Note(256, "C-4"), 0.07)
	// A round sine and saw bass, pitched to C-4 and played two octaves down
	bassRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.45).Sine(recipe.Note(256, "C-4"), 0.9)
	// A soft, wide pad of a triangle over a sine an octave below
	padRecipe = recipe.New(1_024).Triangle(recipe.Note(1_024, "C-4"), 0.45).Sine(recipe.Note(1_024, "C-3"), 0.3).Triangle(recipe.Note(1_024, "C-5"), 0.1)
	// A bright, plucky stab of a square with a sine an octave up
	stabRecipe = recipe.New(1_024).Square(recipe.Note(1_024, "C-4"), 0.24).Sine(recipe.Note(1_024, "C-5"), 0.37).Triangle(recipe.Note(1_024, "C-4"), 0.3)
	// A punchy sub kick, one-shot, played at C-4 so its 60 Hz sine sounds at its own pitch
	kickRecipe = recipe.New(3_000).Sine(60, 0.95).Sine(120, 0.12).NoiseLevel(0.06)
	// A dry clap made of two noise bursts
	clapRecipe = recipe.New(2_400).NoiseLevel(0.9).Triangle(190, 0.22)
	// A short bright closed hat
	hatRecipe = recipe.New(500).NoiseLevel(0.9)
	// progression is the four-bar loop F - G - Am - G in C major
	progression = []string{"F", "G", "Am", "G"}
	// verseA is the question, and verseB its answer, both over the progression
	verseA = [][]hit{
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
				row: 8,
				note: "C-5",
			},
			{
				row: 10,
				note: "G-5",
			},
			{
				row: 12,
				note: "C-5",
			},
			{
				row: 14,
				note: "B-4",
			},
		},
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 4,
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
				note: "C-5",
			},
			{
				row: 8,
				note: "A-4",
			},
			{
				row: 12,
				note: "C-5",
			},
			{
				row: 14,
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
				note: "G-4",
			},
			{
				row: 6,
				note: "B-4",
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
	}
	verseB = [][]hit{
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
				note: "E-5",
			},
			{
				row: 8,
				note: "F-5",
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
				note: "B-4",
			},
			{
				row: 8,
				note: "G-4",
			},
			{
				row: 12,
				note: "B-4",
			},
			{
				row: 14,
				note: "D-5",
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
				row: 8,
				note: "C-5",
			},
			{
				row: 12,
				note: "E-5",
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
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "G-4",
			},
			{
				row: 14,
				note: "B-4",
			},
		},
	}
	// chorusA is the hook, climbing above the chords; chorusB is its higher answer
	chorusA = [][]hit{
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
				row: 12,
				note: "A-4",
			},
			{
				row: 14,
				note: "C-5",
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
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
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
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 8,
				note: "G-5",
			},
			{
				row: 12,
				note: "F-5",
			},
			{
				row: 14,
				note: "D-5",
			},
		},
	}
	chorusB = [][]hit{
		{
			{
				row: 0,
				note: "C-6",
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
				note: "D-5",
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
		{
			{
				row: 0,
				note: "E-5",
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
				note: "D-5",
			},
			{
				row: 4,
				note: "G-5",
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
	}
)

// bass plays each chord's root low and its octave high, with a second root on the and of two
func (w pattern) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	low := song.Triad(chord, 2)[0]
	high := song.Triad(chord, 3)[0]

	for _, r := range []int{0, 8} {
		w.p.Hit(song.At(b, r), chBass, low, w.k.bass, song.VolOpts(vol)...)
	}

	w.p.Hit(song.At(b, 12), chBass, high, w.k.bass, song.VolOpts(vol)...)
}

// drums plays a four-on-the-floor kick, a clap on two and four, and closed hats on the quarter notes
func (w pattern) drums(b, kickVol, clapVol int) {
	if kickVol == 0 {
		return
	}

	for _, r := range []int{0, 4, 8, 12} {
		w.p.Hit(song.At(b, r), chKick, "C-4", w.k.kick, song.VolOpts(kickVol)...)
		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(kickVol/2+0x04, song.Pan(0x80))...)
	}

	if clapVol == 0 {
		return
	}

	for _, r := range []int{4, 12} {
		w.p.Hit(song.At(b, r), chClap, "C-4", w.k.clap, song.VolOpts(clapVol)...)
	}
}

// melody plays a phrase of lead notes, each held until the next, and cuts the last at the end of the bar
func (w pattern) melody(b int, phrase []hit, vol int) {
	if vol == 0 {
		return
	}

	for _, h := range phrase {
		w.p.Hit(song.At(b, h.row), chLead, h.note, w.k.lead, song.VolOpts(vol, song.Vibrato(4, 2))...)
	}

	w.p.Hit(song.At(b, 15), chLead, "###", nil)
}

// pads holds the chord across three voices at the start of the bar, spread across the stereo field
func (w pattern) pads(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	pans := [3]int{0x40, 0x80, 0xc0}

	for i, note := range song.Triad(chord, 3) {
		w.p.Hit(song.At(b, 0), padCh[i], note, w.k.pad, song.VolOpts(vol, song.Pan(pans[i]))...)
	}
}

// stabs plays the top two chord tones as short plucks at the given rows
func (w pattern) stabs(b int, chord string, at []int, vol int) {
	if vol == 0 {
		return
	}

	notes := song.Triad(chord, 4)[1:]

	for _, r := range at {
		for i, note := range notes {
			w.p.Hit(song.At(b, r), stabCh[i], note, w.k.stab, song.VolOpts(vol, song.Pan(0x60+i*0x40))...)
		}
	}
}

// arrange lays down the layers of a section over the progression
func (p pattern) arrange(sec section) {
	for b, chord := range progression {
		p.pads(b, chord, sec.padVol)
		p.stabs(b, chord, {6, 14}, sec.stabVol)
		p.bass(b, chord, sec.bassVol)
		p.drums(b, sec.kickVol, sec.clapVol)

		if sec.phrase != nil {
			p.melody(b, sec.phrase[b], sec.leadVol)
		}
	}
}

// newSection builds a pattern of the given section
func newSection(s *song.Song, k *kit, sec section) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(sec)

	return w.p
}

func main() {
	s := song.New("open window", "Claude Haiku 5.5", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument({
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 36,
			Pan: 112,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		bass: s.Instrument({
			Name: "bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 48,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		pad: s.Instrument({
			Name: "pad",
			Builder: padRecipe,
			Loop: true,
			Volume: 24,
			Pan: 128,
			Envelope: song.Points(0, 0, 8, 64),
			Fadeout: 1_024,
		}),
		stab: s.Instrument({
			Name: "stab",
			Builder: stabRecipe,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 64, 8, 20, 16, 0),
			Fadeout: 512,
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 56,
			Pan: 128,
			Envelope: song.Points(0, 64, 30, 0),
		}),
		clap: s.Instrument({
			Name: "clap",
			Builder: clapRecipe,
			Volume: 40,
			Pan: 136,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument({
			Name: "hat",
			Builder: hatRecipe,
			Volume: 28,
			Pan: 120,
			Envelope: song.Points(0, 64, 4, 0),
		}),
	}
	introP := newSection(s, k, {
		padVol: 0x2a,
		bassVol: 0x30,
	})
	verseAP := newSection(s, k, {
		padVol: 0x2e,
		stabVol: 0x28,
		bassVol: 0x36,
		kickVol: 0x3a,
		leadVol: 0x3c,
		phrase: verseA,
	})
	verseBP := newSection(s, k, {
		padVol: 0x2e,
		stabVol: 0x28,
		bassVol: 0x36,
		kickVol: 0x3a,
		leadVol: 0x3c,
		phrase: verseB,
	})
	chorusAP := newSection(s, k, {
		padVol: 0x34,
		stabVol: 0x2e,
		bassVol: 0x3a,
		kickVol: 0x40,
		clapVol: 0x3c,
		leadVol: 0x40,
		phrase: chorusA,
	})
	chorusBP := newSection(s, k, {
		padVol: 0x34,
		stabVol: 0x2e,
		bassVol: 0x3a,
		kickVol: 0x40,
		clapVol: 0x3c,
		leadVol: 0x40,
		phrase: chorusB,
	})
	breakdownP := newSection(s, k, {
		padVol: 0x34,
		leadVol: 0x3c,
		phrase: verseA,
	})
	outroP := newSection(s, k, {
		padVol: 0x2a,
		bassVol: 0x2c,
		leadVol: 0x30,
		phrase: verseB,
	})

	s.Play(introP, verseAP, verseBP, chorusAP, chorusBP, breakdownP, verseAP, verseBP, chorusAP, chorusBP, breakdownP, chorusAP, chorusBP, chorusAP, chorusBP, verseAP, verseBP, chorusAP, chorusBP, chorusAP, chorusBP, outroP)
	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
