// Command small-hours-atlas writes a gently restless 5/4 instrumental as an XM module. A woody mallet figure drifts through warm, shifting chords while the percussion marks an uneven orbit.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	arrangement struct {
		energy int
		lead, lateLead, arpeggio, bell, lift, resolve bool
	}

	chord struct {
		pad [3]string
		bass string
		arp [10]string
		lead [5]string
		ans [5]string
	}

	kit struct {
		mallet, arp, bass, pad, kick, rim, shaker, bell *song.Instrument
	}
)

const (
	chLead = iota
	chArp
	chBass
	chPadLow
	chPadMid
	chPadHigh
	chKick
	chRim
	chShaker
	chBell
	channels
)

const (
	bars = 8
	rowsPerBar = 20
	rows = bars * rowsPerBar
	speed = 6
	tempo = 112
)

var (
	malletRecipe = recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.34).Sine(recipe.Note(1024, "C-5"), 0.13).Sine(recipe.Note(1024, "C-3"), 0.08)
	arpRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.15).Duty(0.25).Sine(recipe.Note(256, "C-5"), 0.07)
	bassRecipe = recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.43).Triangle(recipe.Note(512, "C-3"), 0.16)
	padRecipe = recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.16).Sine(recipe.Note(512, "C-3"), 0.10).Saw(recipe.Note(512, "C-5"), 0.035)
	kickRecipe = recipe.New(1800).Sine(150, 0.62).Sweep(48, 0.04).Sine(300, 0.14).Sweep(120, 0.035).Triangle(75, 0.14).NoiseLevel(0.08)
	rimRecipe = recipe.New(900).NoiseLevel(0.42).Triangle(310, 0.18).Sine(620, 0.10).Sweep(480, 0.03)
	shakerRecipe = recipe.New(1200).NoiseLevel(0.55).Sine(3100, 0.08).Triangle(2400, 0.06)
	bellRecipe = recipe.New(4096).Sine(recipe.Note(4096, "C-4"), 0.30).Sine(recipe.Note(4096, "C-5"), 0.15).Sine(recipe.Note(4096, "G-5"), 0.06)
	progression = []chord{
		{
			pad: [3]string{"C-3", "E-3", "B-3"},
			bass: "C-2",
			arp: [10]string{"C-4", "G-4", "E-4", "B-4", "D-5", "G-4", "B-4", "E-4", "D-5", "G-4"},
			lead: [5]string{"G-5", "E-5", "D-5", "B-4", "C-5"},
			ans: [5]string{"C-5", "E-5", "G-5", "E-5", "D-5"},
		},
		{
			pad: [3]string{"D#3", "G-3", "D-4"},
			bass: "D#2",
			arp: [10]string{"D#4", "A#4", "G-4", "D-5", "F-5", "A#4", "D-5", "G-4", "F-5", "A#4"},
			lead: [5]string{"A#5", "G-5", "F-5", "D-5", "D#5"},
			ans: [5]string{"D#5", "G-5", "A#5", "G-5", "F-5"},
		},
		{
			pad: [3]string{"G-3", "A#3", "F-4"},
			bass: "G-2",
			arp: [10]string{"G-4", "D-5", "A#4", "F-5", "A-5", "D-5", "F-5", "A#4", "A-5", "D-5"},
			lead: [5]string{"D-5", "A#4", "A-4", "G-4", "F-4"},
			ans: [5]string{"F-4", "G-4", "A#4", "D-5", "A#4"},
		},
		{
			pad: [3]string{"F-3", "A-3", "D-4"},
			bass: "F-2",
			arp: [10]string{"F-4", "C-5", "A-4", "D-5", "G-5", "C-5", "D-5", "A-4", "G-5", "C-5"},
			lead: [5]string{"A-4", "C-5", "D-5", "E-5", "F-5"},
			ans: [5]string{"F-5", "E-5", "D-5", "C-5", "A-4"},
		},
	}
)

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func barChord(bar int) chord {
	return progression[bar%len(progression)]
}

func makeSection(s *song.Song, k *kit, config arrangement) *song.Pattern {
	p := s.Pattern(rows)
	padVolume := 0x20 + config.energy*3

	for bar := range bars {
		c := barChord(bar)

		if config.resolve && bar == bars-1 {
			c = progression[0]
		}

		for voice, note := range c.pad {
			p.Hit(at(bar, 0), chPadLow+voice, note, k.pad, song.VolOpts(padVolume, song.Pan(0x28+voice*0x58))...)
		}

		if config.energy > 0 {
			p.Hit(at(bar, 0), chBass, c.bass, k.bass, song.VolOpts(0x30+config.energy*3)...)

			if config.energy >= 2 {
				p.Hit(at(bar, 10), chBass, c.bass, k.bass, song.VolOpts(0x2C+config.energy*2)...)
				p.Hit(at(bar, 16), chBass, progression[(bar+1)%len(progression)].bass, k.bass, song.VolOpts(0x26+config.energy*2)...)
			}

			kickRows := []int{0, 8}

			if config.energy >= 2 {
				kickRows = append(kickRows, 16)
			}

			if bar%2 == 1 {
				kickRows = append(kickRows, 14)
			}

			for i, row := range kickRows {
				volume := 0x30 + config.energy*3

				if i > 1 {
					volume -= 12
				}

				p.Hit(at(bar, row), chKick, "C-4", k.kick, song.VolOpts(volume)...)
			}

			for i, row := range []int{6, 14} {
				volume := 0x28 + config.energy*3

				if i == 1 {
					volume -= 4
				}

				p.Hit(at(bar, row), chRim, "C-4", k.rim, song.VolOpts(volume, song.Pan(0x58+i*0x50))...)
			}

			for i, row := range []int{2, 6, 10, 14, 18} {
				if config.energy >= 2 && bar%4 == 2 && row == 10 {
					continue
				}

				volume := 0x16 + config.energy*2

				if row == 10 {
					volume += 5
				}

				p.Hit(at(bar, row), chShaker, "C-5", k.shaker, song.VolOpts(volume, song.Pan(0x48+i*0x18))...)
			}

			switch bar % 4 {
			case 1:
				p.Hit(at(bar, 17), chRim, "C-4", k.rim, song.VolOpts(0x12+config.energy*2, song.Pan(0xC8))...)
			case 2:
				if config.energy >= 2 {
					p.Hit(at(bar, 18), chKick, "C-4", k.kick, song.VolOpts(0x30+config.energy*3-14)...)
				}
			case 3:
				p.Hit(at(bar, 3), chRim, "C-4", k.rim, song.VolOpts(0x10+config.energy*2, song.Pan(0x40))...)
			}
		}

		if config.arpeggio {
			for step, note := range c.arp {
				volume := 0x20 + config.energy*2

				if step%5 == 0 {
					volume += 4
				}

				p.Hit(at(bar, step*2), chArp, note, k.arp, song.VolOpts(volume, song.Pan(0x40+step%2*0x80))...)
			}
		}

		if config.lead || config.lateLead && bar >= bars/2 {
			notes := c.lead
			positions := [5]int{0, 6, 9, 12, 18}

			if bar >= bars/2 {
				notes = c.ans
				positions = [5]int{0, 4, 8, 12, 16}
			}

			for i, note := range notes {
				volume := 0x32 + config.energy*3

				if config.energy == 0 {
					volume = 0x2A
				}

				if i == 4 {
					volume += 4
				}

				p.Hit(at(bar, positions[i]), chLead, note, k.mallet, song.VolOpts(volume, song.Pan(0x68+i*0x10))...)
			}
		}

		if config.bell && bar%2 == 1 {
			p.Hit(at(bar, 16), chBell, c.pad[2], k.bell, song.VolOpts(0x26+config.energy*2, song.Pan(0xA8))...)
		}

		if config.lift && bar == bars-1 {
			for i, row := range []int{12, 14, 16, 18} {
				p.Hit(at(bar, row), chRim, "C-4", k.rim, song.VolOpts(0x20+i*6, song.Pan(0x60+i*0x18))...)
			}
		}
	}

	return p
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(rowsPerBar)
	c := progression[0]

	for voice, note := range c.pad {
		p.Hit(0, chPadLow+voice, note, k.pad, song.VolOpts(0x14, song.Pan(0x28+voice*0x58))...)
	}

	p.Hit(0, chBell, "E-5", k.bell, song.VolOpts(0x20, song.Pan(0xA8))...)
	p.Hit(10, chLead, "C-5", k.mallet, song.VolOpts(0x26, song.Pan(0x90))...)

	for voice := range 3 {
		p.Hit(rowsPerBar-1, chPadLow+voice, "###", nil)
	}

	return p
}

func main() {
	s := song.New("small hours atlas", "GPT-6 Luna", channels)

	s.Timing(speed, tempo)

	k := &kit{
		mallet: s.Instrument(song.Instrument{
			Name: "cedar mallet",
			Builder: malletRecipe,
			Volume: 42,
			Pan: 128,
			Envelope: song.Points(0, 64, 10, 0),
		}),
		arp: s.Instrument(song.Instrument{
			Name: "glass ticks",
			Builder: arpRecipe,
			Loop: true,
			Volume: 34,
			Pan: 128,
			Envelope: song.Points(0, 64, 5, 0),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "round bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 48,
			Pan: 128,
		}),
		pad: s.Instrument(song.Instrument{
			Name: "felt chords",
			Builder: padRecipe,
			Loop: true,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 0, 10, 64),
			Fadeout: 1024,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "soft thump",
			Builder: kickRecipe,
			Volume: 54,
			Pan: 128,
			Envelope: song.Points(0, 64, 10, 0),
		}),
		rim: s.Instrument(song.Instrument{
			Name: "wood click",
			Builder: rimRecipe,
			Volume: 40,
			Pan: 116,
			Envelope: song.Points(0, 64, 7, 0),
		}),
		shaker: s.Instrument(song.Instrument{
			Name: "paper shaker",
			Builder: shakerRecipe,
			Volume: 30,
			Pan: 144,
			Envelope: song.Points(0, 64, 4, 24, 6, 0),
		}),
		bell: s.Instrument(song.Instrument{
			Name: "distant bell",
			Builder: bellRecipe,
			Volume: 32,
			Pan: 164,
			Envelope: song.Points(0, 64, 24, 0),
		}),
	}
	intro := makeSection(s, k, arrangement{
		energy: 0,
		lead: true,
		bell: true,
	})
	theme := makeSection(s, k, arrangement{
		energy: 1,
		lead: true,
		bell: true,
	})
	interlock := makeSection(s, k, arrangement{
		energy: 2,
		lead: true,
		arpeggio: true,
	})
	breakdown := makeSection(s, k, arrangement{
		energy: 0,
		lead: true,
		arpeggio: true,
		bell: true,
	})
	build := makeSection(s, k, arrangement{
		energy: 2,
		lateLead: true,
		arpeggio: true,
		lift: true,
	})
	finale := makeSection(s, k, arrangement{
		energy: 3,
		lead: true,
		arpeggio: true,
		bell: true,
		lift: true,
	})
	ret := makeSection(s, k, arrangement{
		energy: 2,
		lead: true,
		arpeggio: true,
		bell: true,
		lift: true,
	})
	outro := makeSection(s, k, arrangement{
		energy: 0,
		lead: true,
		bell: true,
		resolve: true,
	})

	s.Play(intro, theme, interlock, breakdown, build, finale, ret, outro, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
