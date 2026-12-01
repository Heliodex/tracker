// Command tideglass writes a slow, swaying instrumental in 6/8 as an XM module.
// A soft kalimba circles warm chords, with bell answers and a brushed, tide-like pulse.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		root, fifth string
		pad [3]string
		lead [6]string
	}

	kit struct {
		pad, bass, kalimba, bell, pluck, kick, brush, shaker *song.Instrument
	}
)

const (
	chPadLow = iota
	chPadMid
	chPadHigh
	chBass
	chKick
	chBrush
	chShaker
	chLead
	chBell
	chArp
	channels
)

const (
	bars = 4
	rowsPerBar = 12
	rows = bars * rowsPerBar
	speed = 6
	tempo = 104
)

var progression = []chord{
	{
		root: "B-2",
		fifth: "F#3",
		pad: [3]string{"B-3", "D-4", "F#4"},
		lead: [6]string{"F#4", "A-4", "B-4", "D-5", "B-4", "A-4"},
	},
	{
		root: "G-2",
		fifth: "D-3",
		pad: [3]string{"G-3", "B-3", "D-4"},
		lead: [6]string{"G-4", "B-4", "D-5", "B-4", "A-4", "G-4"},
	},
	{
		root: "D-2",
		fifth: "A-2",
		pad: [3]string{"D-3", "F#3", "A-3"},
		lead: [6]string{"F#4", "A-4", "D-5", "E-5", "D-5", "A-4"},
	},
	{
		root: "A-2",
		fifth: "E-3",
		pad: [3]string{"A-3", "C#4", "E-4"},
		lead: [6]string{"E-4", "A-4", "C#5", "B-4", "A-4", "E-4"},
	},
}

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func arpeggio(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	notes := [6]string{c.pad[0], c.pad[1], c.pad[2], c.pad[1], c.pad[0], c.pad[1]}

	for i, pitch := range notes {
		pan := 0x50
		row := i * 2

		if i%2 == 1 {
			pan = 0xB0
		}

		p.Hit(at(bar, row), chArp, pitch, k.pluck, song.VolOpts(volume, song.Pan(pan))...)
	}
}

func bassBar(p *song.Pattern, k *kit, bar int, c chord, volume int, move bool) {
	p.Hit(at(bar, 0), chBass, c.root, k.bass, song.Vol(volume))

	if move {
		p.Hit(at(bar, 6), chBass, c.fifth, k.bass, song.Vol(volume-5))
	}
}

func chordAt(bar int) chord {
	return progression[bar%len(progression)]
}

func melody(p *song.Pattern, k *kit, bar, section int) {
	c := chordAt(bar)
	positions := [6]int{0, 2, 4, 6, 8, 10}

	for i, pitch := range c.lead {
		if section == 0 && (bar < 2 || i%2 == 1) || section == 4 && (bar > 1 || i > 2) || section == 6 && (bar > 1 || i > 1) {
			continue
		}

		if section == 5 && i == len(c.lead)-1 {
			pitch = pitch[:2] + string(pitch[2]+1)
		}

		volume := 0x32

		if section == 3 || section == 5 {
			volume = 0x3A
		}

		if i == 2 || i == 5 {
			volume += 3
		}

		p.Hit(at(bar, positions[i]), chLead, pitch, k.kalimba, song.Vol(volume))
	}

	if section == 2 || section == 3 || section == 5 {
		for i, row := range []int{3, 9} {
			if section == 2 && bar < 2 && i == 1 {
				continue
			}

			p.Hit(at(bar, row), chBell, []string{c.pad[2], c.pad[1]}[i], k.bell, song.Vol(0x24+i*4))
		}
	}
}

func padBar(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	pans := [3]int{0x48, 0x80, 0xB8}

	for i, pitch := range c.pad {
		p.Hit(at(bar, 0), chPadLow+i, pitch, k.pad, song.VolOpts(volume, song.Pan(pans[i]))...)
	}
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(rowsPerBar)
	c := progression[0]

	padBar(p, k, 0, c, 0x12)
	p.Hit(0, chBass, c.root, k.bass, song.Vol(0x26))
	p.Hit(0, chLead, "D-5", k.bell, song.Vol(0x2C))
	p.Hit(6, chLead, "B-4", k.kalimba, song.Vol(0x28))
	p.Hit(rowsPerBar-1, chBass, "###", nil)
	p.Hit(rowsPerBar-1, chPadLow, "###", nil)
	p.Hit(rowsPerBar-1, chPadMid, "###", nil)
	p.Hit(rowsPerBar-1, chPadHigh, "###", nil)

	return p
}

func pulse(p *song.Pattern, k *kit, bar, section int) {
	if section == 0 || section == 4 || section == 6 {
		return
	}

	kickVolume, brushVolume := 0x30, 0x26

	if section >= 2 && section <= 3 || section == 5 {
		kickVolume, brushVolume = 0x38, 0x32
	}

	p.Hit(at(bar, 0), chKick, "C-4", k.kick, song.Vol(kickVolume))

	if section >= 2 || bar%2 == 1 {
		p.Hit(at(bar, 6), chKick, "C-4", k.kick, song.Vol(kickVolume-8))
	}

	if section != 1 {
		p.Hit(at(bar, 4), chBrush, "C-4", k.brush, song.Vol(brushVolume))
		p.Hit(at(bar, 10), chBrush, "C-4", k.brush, song.Vol(brushVolume-4))
	}

	for i, row := range []int{2, 6, 10} {
		volume := 0x14

		if i == 0 {
			volume = 0x1C
		}

		pan := 0x58

		if i%2 == 1 {
			pan = 0xA8
		}

		p.Hit(at(bar, row), chShaker, "C-4", k.shaker, song.VolOpts(volume, song.Pan(pan))...)
	}
}

func section(s *song.Song, k *kit, kind int) *song.Pattern {
	p := s.Pattern(rows)
	padVolume, bassVolume, arpVolume := 0x16, 0, 0

	switch kind {
	case 0:
		padVolume, arpVolume = 0x12, 0x18
	case 1:
		padVolume, bassVolume, arpVolume = 0x17, 0x30, 0x1C
	case 2:
		padVolume, bassVolume, arpVolume = 0x1B, 0x34, 0x20
	case 3:
		padVolume, bassVolume, arpVolume = 0x19, 0x34, 0x1E
	case 4:
		padVolume, arpVolume = 0x13, 0x18
	case 5:
		padVolume, bassVolume, arpVolume = 0x1C, 0x36, 0x20
	case 6:
		padVolume, bassVolume = 0x10, 0x24
	}

	for bar := range bars {
		c := chordAt(bar)

		padBar(p, k, bar, c, padVolume)

		if bassVolume > 0 {
			bassBar(p, k, bar, c, bassVolume, kind >= 2 && bar%2 == 1)
		}

		pulse(p, k, bar, kind)
		melody(p, k, bar, kind)

		if arpVolume > 0 && (kind != 2 || bar >= 2) {
			arpeggio(p, k, bar, c, arpVolume)
		}
	}

	return p
}

func main() {
	s := song.New("tideglass", "GPT-6 Luna", channels)

	s.Timing(speed, tempo)

	k := &kit{
		pad: s.Instrument(song.Instrument{
			Name: "satin pad",
			Builder: recipe.New(1024).Sine(recipe.Note(1024, "C-4"), 0.45).Triangle(recipe.Note(1024, "C-4"), 0.175).Sine(recipe.Note(1024, "G-4"), 0.10),
			Loop: true,
			Volume: 34,
			Envelope: song.Points(0, 0, 20, 64, 130, 48),
			Fadeout: 3600,
		}),
		bass: s.Instrument(song.Instrument{
			Name: "felt bass",
			Builder: recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.70).Triangle(recipe.Note(512, "C-3"), 0.20),
			Loop: true,
			Volume: 54,
			Envelope: song.Points(0, 0, 3, 64, 36, 42),
		}),
		kalimba: s.Instrument(song.Instrument{
			Name: "wood kalimba",
			Builder: recipe.New(recipe.Frames(1.1)).Sine(261.625, 0.65).Sine(523.25, 0.225).Sine(1046.5, 0.075),
			Volume: 42,
			Envelope: song.Points(0, 64, 3, 42, 18, 0),
			Fadeout: 9000,
		}),
		bell: s.Instrument(song.Instrument{
			Name: "distant bell",
			Builder: recipe.New(recipe.Frames(1.8)).Sine(261.625, 0.525).Sine(698.3, 0.175).Sine(1046.5, 0.075),
			Volume: 38,
			Envelope: song.Points(0, 64, 2, 48, 12, 0),
			Fadeout: 11000,
		}),
		pluck: s.Instrument(song.Instrument{
			Name: "glass pluck",
			Builder: recipe.New(recipe.Frames(0.65)).Sine(261.625, 0.475).Sine(523.25, 0.175).Sine(784.875, 0.075),
			Volume: 30,
			Envelope: song.Points(0, 64, 2, 32, 7, 0),
			Fadeout: 7000,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "low tide kick",
			Builder: recipe.New(recipe.Frames(0.35)).Sine(82, 0.90).Sweep(42, 0.08).NoiseLevel(0.05),
			Volume: 54,
			Envelope: song.Points(0, 64, 9, 0),
		}),
		brush: s.Instrument(song.Instrument{
			Name: "brush hush",
			Builder: recipe.New(recipe.Frames(0.20)).NoiseLevel(0.375).Sine(190, 0.175),
			Volume: 38,
			Envelope: song.Points(0, 64, 7, 0),
		}),
		shaker: s.Instrument(song.Instrument{
			Name: "salt shaker",
			Builder: recipe.New(recipe.Frames(0.09)).NoiseLevel(0.525),
			Volume: 28,
			Envelope: song.Points(0, 64, 3, 0),
		}),
	}
	intro := section(s, k, 0)
	verse := section(s, k, 1)
	refrain := section(s, k, 2)
	lift := section(s, k, 3)
	breakdown := section(s, k, 4)
	finale := section(s, k, 5)
	outro := section(s, k, 6)

	s.Play(intro, verse, verse, refrain, lift, breakdown, finale, finale, outro, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
