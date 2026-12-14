// Command last-tram-waltz writes a lilting 3/4 café-cabaret waltz as an XM module.
// A reedy lead circles a clipped bass and an oom-pah-pah pulse, with no pad bed or breakbeat.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		root string
		triad [3]string
	}

	// hit is one lead note at a row within the bar: beats fall on rows 0, 4 and 8
	hit struct {
		row int
		note string
	}

	kit struct {
		reed, bass, chord, kick, brush, hat, bell *song.Instrument
	}
)

const (
	chLead = iota
	chBass
	chKick
	chBrush
	chHat
	chChordLow
	chChordMid
	chChordHigh
	chBell
	channels
)

const (
	bars = 4
	rowsPerBar = 12
	rows = bars * rowsPerBar
	speed = 6
	tempo = 118
)

var progression = []chord{
	{
		root: "A-2",
		triad: [3]string{"A-4", "C-5", "E-5"},
	},
	{
		root: "C-3",
		triad: [3]string{"C-4", "E-4", "G-4"},
	},
	{
		root: "D-2",
		triad: [3]string{"D-4", "F-4", "A-4"},
	},
	{
		root: "E-2",
		triad: [3]string{"E-4", "G#4", "B-4"},
	},
	{
		root: "F-2",
		triad: [3]string{"F-4", "A-4", "C-5"},
	},
	{
		root: "G-2",
		triad: [3]string{"G-4", "B-4", "D-5"},
	},
	{
		root: "D-2",
		triad: [3]string{"D-4", "F-4", "A-4"},
	},
	{
		root: "E-2",
		triad: [3]string{"E-4", "G#4", "B-4"},
	},
}

var (
	// themeA is the question over Am - C - Dm - E: climb the tonic triad, peak on F over Dm,
	// and end on the leading tone so it pulls into themeB
	themeA = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}, {10, "D-5"}},
		{{0, "E-5"}, {4, "C-5"}, {8, "G-4"}, {10, "A-4"}},
		{{0, "B-4"}, {4, "D-5"}, {8, "F-5"}, {10, "E-5"}},
		{{0, "E-5"}, {4, "D-5"}, {8, "B-4"}, {10, "G#-4"}},
	}

	// themeB answers over F - G - Dm - E, settling on the dominant fifth for the refrain downbeat
	themeB = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "F-5"}, {10, "E-5"}},
		{{0, "F-5"}, {4, "D-5"}, {8, "B-4"}, {10, "A-4"}},
		{{0, "B-4"}, {4, "D-5"}, {8, "F-5"}, {10, "G-5"}},
		{{0, "E-5"}, {4, "D-5"}, {8, "B-4"}},
	}

	// refrainA replays themeA with an eighth-note turn in the third bar and ends open on B
	refrainA = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}, {10, "D-5"}},
		{{0, "E-5"}, {4, "C-5"}, {8, "G-4"}, {10, "A-4"}},
		{{0, "B-4"}, {2, "A-4"}, {4, "D-5"}, {8, "F-5"}, {10, "E-5"}},
		{{0, "D-5"}, {4, "B-4"}, {8, "G#-4"}, {10, "B-4"}},
	}

	// refrainB peaks higher than the theme: an eighth-note A5 over F, then a stepwise fall home
	// that ends on A, ready to sustain into the next downbeat
	refrainB = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "F-5"}, {10, "A-5"}},
		{{0, "G-5"}, {4, "F-5"}, {8, "D-5"}, {10, "B-4"}},
		{{0, "C-5"}, {4, "D-5"}, {8, "F-5"}, {10, "E-5"}},
		{{0, "E-5"}, {4, "B-4"}, {8, "G#-4"}, {10, "A-4"}},
	}

	// ending walks home over an Am pedal and falls by step to the tonic
	endingPhrase = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}},
		{{0, "B-4"}, {4, "C-5"}, {8, "E-5"}},
		{{0, "F-5"}, {4, "E-5"}, {8, "C-5"}},
		{{0, "D-5"}, {4, "C-5"}, {8, "B-4"}, {10, "A-4"}},
	}
)

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func bassAndPulse(p *song.Pattern, k *kit, bar int, c chord, energy int) {
	volume := 0x32 + energy*3

	p.Hit(at(bar, 0), chBass, c.root, k.bass, song.Vol(volume))
	p.Hit(at(bar, 0), chKick, "C-4", k.kick, song.Vol(0x30+energy*3))

	for beat, row := range []int{4, 8} {
		p.Hit(at(bar, row), chBrush, "C-4", k.brush, song.Vol(0x28+energy*2+beat*2))
		p.Hit(at(bar, row), chChordLow, c.triad[0], k.chord, song.Vol(0x30+energy*2))
		p.Hit(at(bar, row), chChordMid, c.triad[1], k.chord, song.Vol(0x30+energy*2))
		p.Hit(at(bar, row), chChordHigh, c.triad[2], k.chord, song.Vol(0x30+energy*2))
	}

	for i, row := range []int{2, 6, 10} {
		p.Hit(at(bar, row), chHat, "C-5", k.hat, song.Vol(0x16+energy+i%2*3))
	}
}

// melodyBar plays one bar of phrase legato on the reed, cut at the bar's last row,
// with a soft bell echo of the chord's top tone on row 10 of odd bars at full energy
func melodyBar(p *song.Pattern, k *kit, bar int, c chord, phrase []hit, energy int) {
	for _, h := range phrase {
		volume := 0x34 + energy*3

		if h.row == 8 {
			volume += 4
		}

		p.Hit(at(bar, h.row), chLead, h.note, k.reed, song.Vol(volume))
	}

	p.Hit(at(bar, rowsPerBar-1), chLead, "###", nil)

	if energy >= 2 && bar%2 == 1 {
		p.Hit(at(bar, 10), chBell, c.triad[2], k.bell, song.Vol(0x28+energy*2))
	}
}

func bridge(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(rows)

	for bar, c := range progression[4:] {
		bassAndPulse(p, k, bar, c, 0)

		if bar%2 == 1 {
			melodyBar(p, k, bar, c, themeB[bar], 0)
		}
	}

	return p
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(rows)
	c := progression[0]

	for bar := range bars {
		bassAndPulse(p, k, bar, c, 0)
		melodyBar(p, k, bar, c, endingPhrase[bar], 0)
	}

	// the platform bell tolls over the tonic pedal, root first, then its fifth
	p.Hit(0, chBell, c.triad[0], k.bell, song.Vol(0x2E))
	p.Hit(at(2, 0), chBell, c.triad[2], k.bell, song.Vol(0x26))
	p.Hit(at(bars-1, rowsPerBar-1), chBass, "###", nil)

	return p
}

// section lays one phrase over four chords, the lead entering at leadFrom
func section(s *song.Song, k *kit, chords []chord, phrase [][]hit, energy, leadFrom int) *song.Pattern {
	p := s.Pattern(rows)

	for bar, c := range chords {
		bassAndPulse(p, k, bar, c, energy)

		if bar >= leadFrom {
			melodyBar(p, k, bar, c, phrase[bar], energy)
		}
	}

	return p
}

func main() {
	s := song.New("last tram waltz", "GPT-6 Luna", channels)

	s.Timing(speed, tempo)
	s.Gain(7)

	k := &kit{
		reed: s.Instrument(song.Instrument{
			Name: "tram reed",
			Builder: recipe.New(1024).Saw(recipe.Note(1024, "C-4"), 0.54).Square(recipe.Note(1024, "C-5"), 0.165).Triangle(recipe.Note(1024, "G-4"), 0.165),
			Loop: true,
			Volume: 48,
			Envelope: song.Points(0, 0, 2, 64, 54, 64, 66, 0),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "upright thump",
			Builder: recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.30).Sine(recipe.Note(1024, "C-3"), 0.48).Triangle(recipe.Note(1024, "G-4"), 0.07),
			Loop: true,
			Volume: 56,
			Envelope: song.Points(0, 0, 2, 64, 15, 0),
		}),
		chord: s.Instrument(song.Instrument{
			Name: "accordion chop",
			Builder: recipe.New(1024).Square(recipe.Note(1024, "C-4"), 0.36).Saw(recipe.Note(1024, "C-5"), 0.135).Sine(recipe.Note(1024, "G-5"), 0.105),
			Loop: true,
			Volume: 42,
			Envelope: song.Points(0, 64, 4, 42, 14, 0),
		}),
		kick: s.Instrument(song.Instrument{
			Name: "shoe heel",
			Builder: recipe.New(recipe.Frames(0.20)).Sine(56, 0.65).Sine(112, 0.16).NoiseLevel(0.06),
			Volume: 50,
			Envelope: song.Points(0, 64, 8, 0),
		}),
		brush: s.Instrument(song.Instrument{
			Name: "wire brush",
			Builder: recipe.New(recipe.Frames(0.15)).NoiseLevel(0.28).Sine(190, 0.18),
			Volume: 42,
			Envelope: song.Points(0, 64, 6, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "coin shaker",
			Builder: recipe.New(recipe.Frames(0.055)).NoiseLevel(0.5),
			Volume: 32,
			Envelope: song.Points(0, 64, 3, 0),
		}),
		bell: s.Instrument(song.Instrument{
			Name: "platform bell",
			Builder: recipe.New(1024).Sine(recipe.Note(1024, "C-4"), 0.46).Sine(recipe.Note(1024, "G-5"), 0.14).Sine(recipe.Note(1024, "D-6"), 0.06),
			Loop: true,
			Volume: 34,
			Envelope: song.Points(0, 64, 3, 34, 20, 0),
		}),
	}
	intro := section(s, k, progression[:4], themeA, 0, 2)
	themeAP := section(s, k, progression[:4], themeA, 2, 0)
	themeBP := section(s, k, progression[4:], themeB, 2, 0)
	refrainAP := section(s, k, progression[:4], refrainA, 3, 0)
	refrainBP := section(s, k, progression[4:], refrainB, 3, 0)

	s.Play(intro, themeAP, themeBP, refrainAP, refrainBP, bridge(s, k), themeAP, themeBP, refrainAP, refrainBP, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
