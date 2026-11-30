// Command borrowed-weather writes "borrowed weather", a five-beat instrumental as an XM module and rendered
// audio. Its crooked 5/4 pulse, dry mallet melody, and clipped bass set it apart from the pad-led tracks around it.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		root string
		fifth string
		notes [3]string
		lead [6]string
		answer [4]string
	}

	kit struct {
		mallet, answer, bass, kick, rim, shaker, metal, chord, tom *song.Instrument
	}
)

const (
	chLead = iota
	chAnswer
	chBass
	chKick
	chRim
	chShaker
	chMetal
	chChordLow
	chChordHigh
	chTom
	channels
)

const (
	beatsPerBar = 5
	rowsPerBar = beatsPerBar * 4
	bars = 4
	rows = bars * rowsPerBar
	speed = 6
	tempo = 108
)

var progression = []chord{
	{
		root: "C#2",
		fifth: "G#2",
		notes: [3]string{"C#4", "E-4", "G#4"},
		lead: [6]string{"C#5", "E-5", "G#5", "B-4", "E-5", "G#4"},
		answer: [4]string{"G#4", "C#5", "E-5", "B-4"},
	},
	{
		root: "D-2",
		fifth: "A-2",
		notes: [3]string{"D-4", "F#4", "A-4"},
		lead: [6]string{"A-4", "D-5", "F#5", "E-5", "A-4", "F#4"},
		answer: [4]string{"A-4", "D-5", "F#5", "E-5"},
	},
	{
		root: "A-1",
		fifth: "E-2",
		notes: [3]string{"A-3", "C#4", "E-4"},
		lead: [6]string{"E-5", "C#5", "A-4", "B-4", "C#5", "E-5"},
		answer: [4]string{"E-4", "A-4", "C#5", "B-4"},
	},
	{
		root: "B-1",
		fifth: "F#2",
		notes: [3]string{"B-3", "D#4", "F#4"},
		lead: [6]string{"F#4", "B-4", "D#5", "C#5", "F#4", "A#4"},
		answer: [4]string{"F#4", "B-4", "D#5", "C#5"},
	},
}

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func chordAt(bar int) chord {
	return progression[bar%len(progression)]
}

func drums(p *song.Pattern, k *kit, bar, section int) {
	if section == 0 && bar < 2 || section == 4 || section == 7 && bar > 1 {
		return
	}

	kickVol, rimVol := 0x34, 0x2E

	if section >= 2 && section <= 3 || section == 6 {
		kickVol, rimVol = 0x3C, 0x3A
	}

	p.Hit(at(bar, 0), chKick, "C-4", k.kick, song.Vol(kickVol))

	if section >= 1 && (bar%2 == 0 || section >= 2 && section <= 3 || section == 6) {
		p.Hit(at(bar, 12), chKick, "C-4", k.kick, song.Vol(kickVol-5))
	}

	if section != 0 && section != 7 {
		p.Hit(at(bar, 8), chRim, "C-4", k.rim, song.Vol(rimVol))
		p.Hit(at(bar, 18), chRim, "C-4", k.rim, song.Vol(rimVol-5))
	}

	for _, row := range []int{2, 6, 10, 14, 18} {
		volume := 0x1C

		if row == 2 || row == 10 {
			volume = 0x26
		}

		if section == 4 {
			volume -= 8
		}

		p.Hit(at(bar, row), chShaker, "C-4", k.shaker, song.VolOpts(volume, song.Pan(0x58+row*3))...)
	}

	if section >= 3 && section <= 4 || section == 6 {
		p.Hit(at(bar, 16), chTom, "D-4", k.tom, song.Vol(0x2C))
	}

	if section == 3 || section == 6 {
		p.Hit(at(bar, 0), chMetal, "C-5", k.metal, song.Vol(0x28))
	}
}

func bassline(p *song.Pattern, k *kit, bar, section int) {
	c := chordAt(bar)
	volume := 0x3A

	if section == 0 || section == 4 || section == 7 {
		volume = 0x2E
	}

	p.Hit(at(bar, 0), chBass, c.root, k.bass, song.Vol(volume))

	if section != 0 && section != 4 && section != 7 {
		p.Hit(at(bar, 7), chBass, c.fifth, k.bass, song.Vol(volume-7))
		p.Hit(at(bar, 12), chBass, c.root, k.bass, song.Vol(volume-3))

		if section >= 2 && bar%2 == 1 {
			p.Hit(at(bar, 17), chBass, c.fifth, k.bass, song.Vol(volume-9))
		}
	}

	p.Hit(at(bar, rowsPerBar-1), chBass, "###", nil)
}

func melody(p *song.Pattern, k *kit, bar, section int) {
	c := chordAt(bar)
	positions := [6]int{0, 3, 7, 10, 14, 18}

	for i, note := range c.lead {
		if section == 0 && (i%2 == 1 || bar < 2) || section == 4 && (i > 1 || bar > 1) || section == 7 && (i > 2 || bar > 1) {
			continue
		}

		volume := 0x36

		if section >= 2 && section <= 3 || section == 6 {
			volume = 0x3E
		}

		p.Hit(at(bar, positions[i]), chLead, note, k.mallet, song.Vol(volume))
	}

	if section == 2 || section == 3 || section == 6 {
		for i, row := range []int{5, 11, 16, 19} {
			if section == 2 && i > 1 || section == 6 && bar%2 == 0 && i > 1 {
				continue
			}

			p.Hit(at(bar, row), chAnswer, c.answer[i], k.answer, song.Vol(0x28+i*3))
		}
	}

	if section == 1 || section == 2 || section == 3 || section == 5 || section == 6 {
		for i, note := range c.notes {
			row := []int{4, 12, 18}[i]
			channel := chChordLow

			if i == 2 {
				channel = chChordHigh
			}

			volume := 0x22

			if section == 3 || section == 6 {
				volume = 0x2A
			}

			p.Hit(at(bar, row), channel, note, k.chord, song.Vol(volume))
		}
	}
}

func sectionPattern(s *song.Song, k *kit, section int) *song.Pattern {
	p := s.Pattern(rows)

	for bar := range bars {
		bassline(p, k, bar, section)
		drums(p, k, bar, section)
		melody(p, k, bar, section)

		if (section == 2 || section == 3 || section == 6) && bar == bars-1 {
			for i, row := range []int{12, 14, 16, 17, 18, 19} {
				p.Hit(at(bar, row), chRim, "C-4", k.rim, song.Vol(0x20+i*3))
			}
		}
	}

	return p
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(rowsPerBar)
	c := progression[0]

	p.Hit(0, chBass, c.root, k.bass, song.Vol(0x34))
	p.Hit(0, chChordLow, c.notes[0], k.chord, song.Vol(0x2C))
	p.Hit(0, chChordHigh, c.notes[1], k.chord, song.Vol(0x2C))
	p.Hit(0, chLead, c.notes[2], k.mallet, song.Vol(0x36))
	p.Hit(0, chMetal, "C#5", k.metal, song.Vol(0x24))
	p.Hit(rowsPerBar-1, chBass, "###", nil)

	return p
}

func main() {
	const loopFrames = 512

	s := song.New("borrowed weather", "OpenCode", channels)
	s.Timing(speed, tempo)

	k := &kit{
		mallet: s.Instrument(song.Instrument{
			Name: "cedar mallet",
			Builder: recipe.New(4096).
				Sine(recipe.Note(4096, "C-4"), 0.62).
				Triangle(recipe.Note(4096, "C-5"), 0.18).
				Sine(recipe.Note(4096, "G-5"), 0.08),
			Volume: 42,
			Envelope: song.Points(0, 64, 3, 48, 18, 0),
		}),
		answer: s.Instrument(song.Instrument{
			Name: "tin reply",
			Builder: recipe.New(3072).
				Sine(recipe.Note(3072, "C-4"), 0.44).
				Sine(recipe.Note(3072, "G-6"), 0.13).
				Triangle(recipe.Note(3072, "C-5"), 0.11),
			Volume: 34,
			Envelope: song.Points(0, 64, 2, 42, 14, 0),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "rubber bass",
			Builder: recipe.New(loopFrames).
				Sine(recipe.Note(loopFrames, "C-4"), 0.60).
				Triangle(recipe.Note(loopFrames, "C-3"), 0.20),
			Loop: true,
			Volume: 54,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 1800,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "soft thump",
			Builder: recipe.New(recipe.Frames(0.38)).
				Sine(52, 0.88).
				Sine(104, 0.16).
				Sweep(38, 0.04),
			Volume: 52,
		}),
		rim: s.Instrument(song.Instrument{
			Name: "frame rim",
			Builder: recipe.New(recipe.Frames(0.20)).
				NoiseLevel(0.22).
				Sine(210, 0.34).
				Sweep(145, 0.055),
			Volume: 46,
			Envelope: song.Points(0, 64, 12, 0),
		}),
		shaker: s.Instrument(song.Instrument{
			Name: "seed shaker",
			Builder: recipe.New(recipe.Frames(0.08)).NoiseLevel(0.7),
			Volume: 36,
			Envelope: song.Points(0, 64, 4, 0),
		}),
		metal: s.Instrument(song.Instrument{
			Name: "bottle glass",
			Builder: recipe.New(2048).
				Sine(recipe.Note(2048, "C-4"), 0.46).
				Sine(recipe.Note(2048, "G#5"), 0.17).
				Triangle(recipe.Note(2048, "D#6"), 0.09),
			Loop: true,
			Volume: 38,
			Envelope: song.Points(0, 0, 2, 64, 10, 0),
		}),
		chord: s.Instrument(song.Instrument{
			Name: "muted chord",
			Builder: recipe.New(1024).
				Triangle(recipe.Note(1024, "C-4"), 0.40).
				Sine(recipe.Note(1024, "C-5"), 0.18),
			Loop: true,
			Volume: 36,
			Envelope: song.Points(0, 0, 2, 64, 8, 0),
		}),
		tom: s.Instrument(song.Instrument{
			Name: "clay tom",
			Builder: recipe.New(recipe.Frames(0.28)).
				Sine(120, 0.48).
				Sweep(72, 0.09).
				NoiseLevel(0.08),
			Volume: 44,
		}),
	}

	patterns := make([]*song.Pattern, 0, 9)

	for _, section := range []int{0, 1, 2, 3, 4, 5, 6, 7} {
		patterns = append(patterns, sectionPattern(s, k, section))
	}

	patterns = append(patterns, ending(s, k))
	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
