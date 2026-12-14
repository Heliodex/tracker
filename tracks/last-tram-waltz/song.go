// Command last-tram-waltz writes a brisk 3/4 café-cabaret waltz as an XM module.
// A reedy lead circles a clipped bass and an oom-pah-pah pulse, with no pad bed or breakbeat.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		root, fifth string
		triad [3]string
		lead [6]string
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
	tempo = 132
)

var progression = []chord{
	{
		root: "A-2",
		fifth: "E-3",
		triad: [3]string{"A-4", "C-5", "E-5"},
		lead: [6]string{"E-5", "G-5", "A-5", "G-5", "E-5", "C-5"},
	},
	{
		root: "C-3",
		fifth: "G-3",
		triad: [3]string{"C-4", "E-4", "G-4"},
		lead: [6]string{"G-4", "C-5", "E-5", "G-5", "E-5", "D-5"},
	},
	{
		root: "D-2",
		fifth: "A-2",
		triad: [3]string{"D-4", "F-4", "A-4"},
		lead: [6]string{"A-4", "D-5", "F-5", "E-5", "D-5", "A-4"},
	},
	{
		root: "E-2",
		fifth: "B-2",
		triad: [3]string{"E-4", "G#4", "B-4"},
		lead: [6]string{"G#4", "B-4", "D-5", "B-4", "G#4", "E-5"},
	},
	{
		root: "F-2",
		fifth: "C-3",
		triad: [3]string{"F-4", "A-4", "C-5"},
		lead: [6]string{"C-5", "A-5", "G-5", "F-5", "E-5", "C-5"},
	},
	{
		root: "G-2",
		fifth: "D-3",
		triad: [3]string{"G-4", "B-4", "D-5"},
		lead: [6]string{"D-5", "B-4", "A-4", "G-4", "F#4", "D-5"},
	},
	{
		root: "D-2",
		fifth: "A-2",
		triad: [3]string{"D-4", "F-4", "A-4"},
		lead: [6]string{"F-4", "A-4", "D-5", "C-5", "A-4", "F-4"},
	},
	{
		root: "E-2",
		fifth: "B-2",
		triad: [3]string{"E-4", "G#4", "B-4"},
		lead: [6]string{"B-4", "D-5", "E-5", "D-5", "B-4", "G#4"},
	},
}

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

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(2 * rowsPerBar)
	c := progression[0]

	p.Hit(0, chBass, c.root, k.bass, song.Vol(0x2A))
	p.Hit(0, chChordLow, c.triad[0], k.chord, song.Vol(0x24))
	p.Hit(0, chChordMid, c.triad[1], k.chord, song.Vol(0x24))
	p.Hit(0, chChordHigh, c.triad[2], k.chord, song.Vol(0x24))
	p.Hit(0, chLead, "A-5", k.reed, song.Vol(0x30))
	p.Hit(rowsPerBar, chLead, "E-5", k.reed, song.Vol(0x26))
	p.Hit(2*rowsPerBar-1, chBass, "###", nil)
	p.Hit(2*rowsPerBar-1, chLead, "###", nil)

	return p
}

func melody(p *song.Pattern, k *kit, bar int, c chord, energy, variation int) {
	positions := [6]int{0, 2, 4, 7, 9, 11}

	for i, note := range c.lead {
		if variation == 0 && (i == 1 || i == 4) {
			continue
		}

		if variation == 1 && i == 5 && bar%2 == 0 {
			continue
		}

		volume := 0x34 + energy*3

		if i == 2 || i == 5 {
			volume += 4
		}

		p.Hit(at(bar, positions[i]), chLead, note, k.reed, song.Vol(volume))
	}

	if variation == 1 && bar%2 == 1 {
		p.Hit(at(bar, 10), chBell, c.triad[2], k.bell, song.Vol(0x28+energy*2))
	}
}

func progressionAt(bar, offset int) chord {
	return progression[(bar+offset)%len(progression)]
}

func bridge(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(rows)

	for bar := range bars {
		c := progressionAt(bar, 4)

		bassAndPulse(p, k, bar, c, 0)

		if bar == 1 || bar == 3 {
			melody(p, k, bar, c, 0, 0)
		}
	}

	return p
}

func section(s *song.Song, k *kit, offset, energy, variation int) *song.Pattern {
	p := s.Pattern(rows)

	for bar := range bars {
		c := progressionAt(bar, offset)

		bassAndPulse(p, k, bar, c, energy)

		if energy > 0 || bar >= 2 {
			melody(p, k, bar, c, energy, variation)
		}
	}

	return p
}

func main() {
	s := song.New("last tram waltz", "GPT-6 Luna", channels)

	s.Timing(speed, tempo)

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
	intro := section(s, k, 0, 0, 0)
	theme := section(s, k, 0, 2, 1)
	refrain := section(s, k, 4, 3, 1)
	returnP := section(s, k, 0, 3, 0)

	s.Play(intro, theme, refrain, bridge(s, k), theme, returnP, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
