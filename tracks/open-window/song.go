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
	leadRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.9).Sine(recipe.Note(256, "C-5"), 0.2).Square(recipe.Note(256, "C-4"), 0.07).String()

	// A round sine and saw bass, pitched to C-4 and played two octaves down
	bassRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.45).Sine(recipe.Note(256, "C-4"), 0.9).String()

	// A soft, wide pad of a triangle over a sine an octave below
	padRecipe = recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.45).Sine(recipe.Note(1024, "C-3"), 0.3).Triangle(recipe.Note(1024, "C-5"), 0.1).String()

	// A bright, plucky stab of a square with a sine an octave up
	stabRecipe = recipe.New(1024).Square(recipe.Note(1024, "C-4"), 0.24).Sine(recipe.Note(1024, "C-5"), 0.37).Triangle(recipe.Note(1024, "C-4"), 0.3).String()

	// A punchy sub kick, one-shot, played at C-4 so its 60 Hz sine sounds at its own pitch
	kickRecipe = recipe.New(3000).Sine(60, 0.95).Sine(120, 0.12).NoiseLevel(0.06).String()

	// A dry clap made of two noise bursts
	clapRecipe = recipe.New(2400).NoiseLevel(0.9).Triangle(190, 0.22).String()

	// A short bright closed hat
	hatRecipe = recipe.New(500).NoiseLevel(0.9).String()

	// progression is the four-bar loop F - G - Am - G in C major
	progression = []string{"F", "G", "Am", "G"}

	// verseA is the question, and verseB its answer, both over the progression
	verseA = [][]hit{
		{{0, "C-5"}, {4, "A-4"}, {8, "C-5"}, {10, "G-5"}, {12, "C-5"}, {14, "B-4"}},
		{{0, "G-4"}, {4, "B-4"}, {8, "D-5"}, {12, "G-5"}},
		{{0, "E-5"}, {4, "C-5"}, {8, "A-4"}, {12, "C-5"}, {14, "E-5"}},
		{{0, "D-5"}, {4, "G-4"}, {6, "B-4"}, {8, "G-5"}, {12, "D-5"}},
	}
	verseB = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {6, "E-5"}, {8, "F-5"}, {12, "E-5"}},
		{{0, "D-5"}, {4, "B-4"}, {8, "G-4"}, {12, "B-4"}, {14, "D-5"}},
		{{0, "C-5"}, {4, "A-4"}, {8, "C-5"}, {12, "E-5"}},
		{{0, "G-5"}, {4, "D-5"}, {8, "B-4"}, {12, "G-4"}, {14, "B-4"}},
	}

	// chorusA is the hook, climbing above the chords; chorusB is its higher answer
	chorusA = [][]hit{
		{{0, "A-5"}, {4, "F-5"}, {8, "C-5"}, {12, "A-4"}, {14, "C-5"}},
		{{0, "D-5"}, {4, "G-5"}, {8, "B-4"}, {12, "D-5"}},
		{{0, "C-5"}, {4, "E-5"}, {8, "A-5"}, {12, "E-5"}},
		{{0, "B-4"}, {4, "D-5"}, {8, "G-5"}, {12, "F-5"}, {14, "D-5"}},
	}
	chorusB = [][]hit{
		{{0, "C-6"}, {4, "A-5"}, {8, "F-5"}, {12, "C-5"}},
		{{0, "G-5"}, {4, "D-5"}, {8, "B-5"}, {12, "G-5"}, {14, "D-5"}},
		{{0, "E-5"}, {4, "A-5"}, {8, "C-6"}, {12, "A-5"}},
		{{0, "D-5"}, {4, "G-5"}, {8, "F-5"}, {12, "D-5"}},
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

	pans := [3]int{0x40, 0x80, 0xC0}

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
func (w pattern) arrange(sec section) {
	for b, chord := range progression {
		w.pads(b, chord, sec.padVol)
		w.stabs(b, chord, []int{6, 14}, sec.stabVol)
		w.bass(b, chord, sec.bassVol)
		w.drums(b, sec.kickVol, sec.clapVol)

		if sec.phrase != nil {
			w.melody(b, sec.phrase[b], sec.leadVol)
		}
	}
}

// newSection builds a pattern of the given section
func newSection(s *song.Song, k *kit, sec section) *song.Pattern {
	w := pattern{s.Pattern(rows), k}

	w.arrange(sec)

	return w.p
}

func main() {
	s := song.New("open window", "Claude Haiku 5.5", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument(song.Instrument{
			Name: "lead",
			Recipe: leadRecipe,
			Loop: true,
			Volume: 36,
			Pan: 112,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "bass",
			Recipe: bassRecipe,
			Loop: true,
			Volume: 48,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		pad: s.Instrument(song.Instrument{
			Name: "pad",
			Recipe: padRecipe,
			Loop: true,
			Volume: 24,
			Pan: 128,
			Envelope: song.Points(0, 0, 8, 64),
			Fadeout: 1024,
		}),
		stab: s.Instrument(song.Instrument{
			Name: "stab",
			Recipe: stabRecipe,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 64, 8, 20, 16, 0),
			Fadeout: 512,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "kick",
			Recipe: kickRecipe,
			Volume: 56,
			Pan: 128,
			Envelope: song.Points(0, 64, 30, 0),
		}),
		clap: s.Instrument(song.Instrument{
			Name: "clap",
			Recipe: clapRecipe,
			Volume: 40,
			Pan: 136,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "hat",
			Recipe: hatRecipe,
			Volume: 28,
			Pan: 120,
			Envelope: song.Points(0, 64, 4, 0),
		}),
	}
	introP := newSection(s, k, section{
		padVol: 0x2A,
		bassVol: 0x30,
	})
	verseAP := newSection(s, k, section{
		padVol: 0x2E,
		stabVol: 0x28,
		bassVol: 0x36,
		kickVol: 0x3A,
		leadVol: 0x3C,
		phrase: verseA,
	})
	verseBP := newSection(s, k, section{
		padVol: 0x2E,
		stabVol: 0x28,
		bassVol: 0x36,
		kickVol: 0x3A,
		leadVol: 0x3C,
		phrase: verseB,
	})
	chorusAP := newSection(s, k, section{
		padVol: 0x34,
		stabVol: 0x2E,
		bassVol: 0x3A,
		kickVol: 0x40,
		clapVol: 0x3C,
		leadVol: 0x40,
		phrase: chorusA,
	})
	chorusBP := newSection(s, k, section{
		padVol: 0x34,
		stabVol: 0x2E,
		bassVol: 0x3A,
		kickVol: 0x40,
		clapVol: 0x3C,
		leadVol: 0x40,
		phrase: chorusB,
	})
	breakdownP := newSection(s, k, section{
		padVol: 0x34,
		leadVol: 0x3C,
		phrase: verseA,
	})
	outroP := newSection(s, k, section{
		padVol: 0x2A,
		bassVol: 0x2C,
		leadVol: 0x30,
		phrase: verseB,
	})

	s.Play(introP, verseAP, verseBP, chorusAP, chorusBP, breakdownP, verseAP, verseBP, chorusAP, chorusBP, breakdownP, chorusAP, chorusBP, chorusAP, chorusBP, verseAP, verseBP, chorusAP, chorusBP, chorusAP, chorusBP, outroP)

	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
