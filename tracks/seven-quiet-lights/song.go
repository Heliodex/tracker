// Command seven-quiet-lights writes a late-night 7/8 instrumental with an uneven, gently pulsing groove.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		pad [3]string
		bass string
		arp [7]string
		lead [5]string
	}

	kit struct {
		lead, pluck, bass, pad, bell, kick, rim, hat *song.Instrument
	}
)

const (
	chLead = iota
	chPluck
	chBass
	chPadLow
	chPadMid
	chPadHigh
	chKick
	chRim
	chHat
	chBell
	channels
)

const (
	bars = 4
	rowsPerBar = 14
	rows = bars * rowsPerBar
	speed = 6
	tempo = 112
)

var progression = []chord{
	{
		pad: [3]string{"D-3", "A-3", "E-4"},
		bass: "D-2",
		arp: [7]string{"D-4", "A-4", "E-5", "F-5", "E-5", "A-4", "C-5"},
		lead: [5]string{"A-4", "C-5", "D-5", "F-5", "E-5"},
	},
	{
		pad: [3]string{"A#2", "F-3", "A-3"},
		bass: "A#1",
		arp: [7]string{"A#3", "F-4", "A-4", "D-5", "A-4", "F-4", "C-5"},
		lead: [5]string{"F-5", "D-5", "C-5", "A-4", "C-5"},
	},
	{
		pad: [3]string{"F-3", "C-4", "G-4"},
		bass: "F-2",
		arp: [7]string{"F-4", "C-5", "G-5", "A-5", "G-5", "C-5", "E-5"},
		lead: [5]string{"A-4", "C-5", "F-5", "G-5", "E-5"},
	},
	{
		pad: [3]string{"C-3", "G-3", "D-4"},
		bass: "C-2",
		arp: [7]string{"C-4", "G-4", "D-5", "E-5", "D-5", "G-4", "A-4"},
		lead: [5]string{"G-4", "A-4", "C-5", "D-5", "E-5"},
	},
	{
		pad: [3]string{"G-2", "D-3", "A-3"},
		bass: "G-1",
		arp: [7]string{"G-3", "D-4", "A-4", "A#4", "A-4", "D-4", "F-4"},
		lead: [5]string{"D-5", "F-5", "A-5", "G-5", "F-5"},
	},
	{
		pad: [3]string{"A#2", "F-3", "C-4"},
		bass: "A#1",
		arp: [7]string{"A#3", "F-4", "C-5", "D-5", "C-5", "F-4", "A-4"},
		lead: [5]string{"F-5", "D-5", "C-5", "D-5", "F-5"},
	},
	{
		pad: [3]string{"A-2", "E-3", "G#3"},
		bass: "A-1",
		arp: [7]string{"A-3", "E-4", "G#4", "C#5", "G#4", "E-4", "B-4"},
		lead: [5]string{"E-5", "G#5", "A-5", "C#6", "B-5"},
	},
	{
		pad: [3]string{"D-3", "A-3", "F-4"},
		bass: "D-2",
		arp: [7]string{"D-4", "A-4", "F-5", "E-5", "F-5", "A-4", "C-5"},
		lead: [5]string{"A-4", "C-5", "D-5", "F-5", "D-5"},
	},
}

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func chordAt(bar, offset int) chord {
	return progression[(bar+offset)%len(progression)]
}

// lifted raises programmed hits while keeping the volume column at full scale.
func lifted(volume int) int {
	return min(volume+0x0C, 0x50)
}

func arpeggio(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	for step, note := range c.arp {
		if step == 6 && bar%2 == 0 {
			continue
		}

		pan := 0x58

		if step%2 == 1 {
			pan = 0xA8
		}

		p.Hit(at(bar, step*2), chPluck, note, k.pluck, song.VolOpts(lifted(volume), song.Pan(pan))...)
	}
}

func melody(p *song.Pattern, k *kit, bar int, c chord, energy, variation int) {
	positions := [5]int{0, 3, 6, 9, 12}

	for i, note := range c.lead {
		if variation == 0 && (i == 1 || i == 3) {
			continue
		}

		if variation == 2 && bar%2 == 0 && i == 4 {
			continue
		}

		volume := 0x2A + energy*4

		if i == 4 {
			volume += 4
		}

		p.Hit(at(bar, positions[i]), chLead, note, k.lead, song.VolOpts(lifted(volume))...)
	}
}

func pads(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	pans := [3]int{0x48, 0x80, 0xB8}

	for voice, note := range c.pad {
		p.Hit(at(bar, 0), chPadLow+voice, note, k.pad, song.VolOpts(lifted(volume), song.Pan(pans[voice]))...)
	}
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(2 * rowsPerBar)
	c := progression[0]

	pads(p, k, 0, c, 0x18)
	p.Hit(0, chBass, c.bass, k.bass, song.Vol(lifted(0x24)))
	p.Hit(0, chLead, "D-5", k.lead, song.Vol(lifted(0x28)))
	p.Hit(rowsPerBar, chBell, "A-5", k.bell, song.Vol(lifted(0x20)))

	for ch := range channels {
		p.Hit(2*rowsPerBar-1, ch, "###", nil)
	}

	return p
}

func pulse(p *song.Pattern, k *kit, bar int, c chord, energy int) {
	if energy == 0 {
		return
	}

	bassVolume := 0x2C + energy*4

	p.Hit(at(bar, 0), chBass, c.bass, k.bass, song.VolOpts(lifted(bassVolume))...)

	if energy >= 2 {
		p.Hit(at(bar, 8), chBass, progression[(bar+1)%len(progression)].bass, k.bass, song.VolOpts(lifted(bassVolume-9))...)
	}

	kickRows := []int{0}

	if energy >= 2 {
		kickRows = append(kickRows, 8)
	}

	if energy >= 3 && bar%2 == 1 {
		kickRows = append(kickRows, 12)
	}

	for i, row := range kickRows {
		volume := 0x30 + energy*3

		if i > 0 {
			volume -= 8
		}

		p.Hit(at(bar, row), chKick, "C-4", k.kick, song.VolOpts(lifted(volume))...)
	}

	// Place the wood accents at the two internal 3+2+2 group boundaries.
	for i, row := range []int{6, 10} {
		volume := 0x26 + energy*3

		if i == 1 {
			volume -= 4
		}

		p.Hit(at(bar, row), chRim, "C-4", k.rim, song.VolOpts(lifted(volume), song.Pan(0x70+i*0x20))...)
	}

	for i, row := range []int{2, 4, 8, 12} {
		volume := 0x14 + energy*2

		if row == 4 || row == 12 {
			volume += 4
		}

		p.Hit(at(bar, row), chHat, "C-5", k.hat, song.VolOpts(lifted(volume), song.Pan(0x60+i%2*0x40))...)
	}
}

func section(s *song.Song, k *kit, offset, energy, variation int, melodyOn, arpOn bool) *song.Pattern {
	p := s.Pattern(rows)

	for bar := range bars {
		c := chordAt(bar, offset)

		pads(p, k, bar, c, 0x1C+energy*2)
		pulse(p, k, bar, c, energy)

		if melodyOn {
			melody(p, k, bar, c, energy, variation)
		}

		if arpOn {
			arpeggio(p, k, bar, c, 0x18+energy*2)
		}

		if energy >= 2 && bar%2 == 1 {
			p.Hit(at(bar, 12), chBell, c.pad[2], k.bell, song.VolOpts(lifted(0x20+energy), song.Pan(0xA8))...)
		}
	}

	return p
}

func main() {
	s := song.New("seven quiet lights", "GPT-6 Luna", channels)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument(song.Instrument{
			Name: "night signal",
			Builder: recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.34).Saw(recipe.Note(1024, "C-5"), 0.10).Sine(recipe.Note(1024, "C-3"), 0.08),
			Loop: true,
			Volume: 42,
			Envelope: song.Points(0, 0, 3, 64, 34, 48, 52, 0),
		}),
		pluck: s.Instrument(song.Instrument{
			Name: "glass pulse",
			Builder: recipe.New(256).Square(recipe.Note(256, "C-4"), 0.20).Duty(0.25).Sine(recipe.Note(256, "C-5"), 0.10),
			Loop: true,
			Volume: 34,
			Envelope: song.Points(0, 64, 6, 0),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "deep current",
			Builder: recipe.New(1024).Sine(recipe.Note(1024, "C-4"), 0.52).Triangle(recipe.Note(1024, "C-3"), 0.18),
			Loop: true,
			Volume: 50,
		}),
		pad: s.Instrument(song.Instrument{
			Name: "blue haze",
			Builder: recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.18).Sine(recipe.Note(1024, "C-3"), 0.12).Saw(recipe.Note(1024, "C-5"), 0.04),
			Loop: true,
			Volume: 24,
			Envelope: song.Points(0, 0, 14, 64),
			Fadeout: 1024,
		}),
		bell: s.Instrument(song.Instrument{
			Name: "far beacon",
			Builder: recipe.New(2048).Sine(recipe.Note(2048, "C-4"), 0.34).Sine(recipe.Note(2048, "C-5"), 0.15).Sine(recipe.Note(2048, "G-5"), 0.06),
			Loop: true,
			Volume: 30,
			Envelope: song.Points(0, 64, 18, 0),
		}),
		kick: s.Instrument(song.Instrument{
			Name: "soft thud",
			Builder: recipe.New(recipe.Frames(0.32)).Sine(135, 0.75).Sine(270, 0.16).NoiseLevel(0.08),
			Volume: 54,
			Envelope: song.Points(0, 64, 10, 0),
		}),
		rim: s.Instrument(song.Instrument{
			Name: "wood click",
			Builder: recipe.New(recipe.Frames(0.20)).NoiseLevel(0.46).Triangle(190, 0.18),
			Volume: 42,
			Envelope: song.Points(0, 64, 8, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "paper hiss",
			Builder: recipe.New(recipe.Frames(0.07)).NoiseLevel(0.62),
			Volume: 28,
			Envelope: song.Points(0, 64, 4, 0),
		}),
	}
	intro := section(s, k, 0, 0, 0, true, false)
	theme := section(s, k, 0, 1, 1, true, false)
	interlock := section(s, k, 2, 2, 0, false, true)
	lift := section(s, k, 4, 3, 2, true, true)
	breakdown := section(s, k, 1, 0, 1, true, false)
	returning := section(s, k, 0, 2, 2, true, true)

	s.Play(intro, theme, interlock, lift, breakdown, returning, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
