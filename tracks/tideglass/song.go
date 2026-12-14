// Command tideglass writes a slow, swaying instrumental in 6/8 as an XM module. A soft kalimba circles warm chords, with bell answers and a brushed, tide-like pulse. Two 8-bar phrases per section, a second progression for the bridge, and a hollow flute that carries the bridge melody and shadows the kalimba later on.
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
		lead, ans [6]string
		flute, fluteVar [2]string
	}

	kit struct {
		pad, bass, kalimba, bell, pluck, kick, brush, shaker, flute, swell *song.Instrument
	}

	sectionCfg struct {
		bars int
		prog []chord
		padVol, bassVol, bassMode, arpVol, arpMode, kalimbaVol, density int
		build, bell bool
		fluteVol, pulseMode int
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
	chFlute
	chSwell
	channels
)

const (
	rowsPerBar = 12
	speed = 6
	tempo = 104
)

var (
	// progA is the main loop: Bm - G - D - A. lead is the first phrase played over it, ans the answering phrase (syncopated rhythm) used on the second cycle of a section.
	progA = []chord{
		{
			root: "B-2",
			fifth: "F#3",
			pad: [3]string{"B-3", "D-4", "F#4"},
			lead: [6]string{"F#4", "A-4", "B-4", "D-5", "B-4", "A-4"},
			ans: [6]string{"D-5", "B-4", "F#4", "A-4", "B-4", "D-5"},
			flute: [2]string{"A-4", "B-4"},
			fluteVar: [2]string{"D-5", "F#4"},
		},
		{
			root: "G-2",
			fifth: "D-3",
			pad: [3]string{"G-3", "B-3", "D-4"},
			lead: [6]string{"G-4", "B-4", "D-5", "B-4", "A-4", "G-4"},
			ans: [6]string{"D-5", "B-4", "G-4", "A-4", "B-4", "D-5"},
			flute: [2]string{"D-5", "B-4"},
			fluteVar: [2]string{"B-4", "G-4"},
		},
		{
			root: "D-2",
			fifth: "A-2",
			pad: [3]string{"D-3", "F#3", "A-3"},
			lead: [6]string{"F#4", "A-4", "D-5", "E-5", "D-5", "A-4"},
			ans: [6]string{"D-5", "A-4", "F#4", "G-4", "A-4", "F#4"},
			flute: [2]string{"A-4", "F#4"},
			fluteVar: [2]string{"A-4", "D-5"},
		},
		{
			root: "A-2",
			fifth: "E-3",
			pad: [3]string{"A-3", "C#4", "E-4"},
			lead: [6]string{"E-4", "A-4", "C#5", "B-4", "A-4", "E-4"},
			ans: [6]string{"E-5", "C#5", "A-4", "B-4", "C#5", "A-4"},
			flute: [2]string{"E-4", "A-4"},
			fluteVar: [2]string{"C#5", "E-5"},
		},
	}

	// progB is the bridge loop: Em - G - C - A. The flute carries the melody here while the kalimba drops to soft chord tones, and the outro returns to it quietly.
	progB = []chord{
		{
			root: "E-2",
			fifth: "B-2",
			pad: [3]string{"E-3", "G-3", "B-3"},
			lead: [6]string{"E-4", "G-4", "B-4", "A-4", "G-4", "E-4"},
			ans: [6]string{"B-4", "G-4", "E-4", "F#4", "G-4", "B-4"},
			flute: [2]string{"E-4", "G-4"},
			fluteVar: [2]string{"G-4", "B-4"},
		},
		{
			root: "G-2",
			fifth: "D-3",
			pad: [3]string{"G-3", "B-3", "D-4"},
			lead: [6]string{"G-4", "B-4", "D-5", "B-4", "A-4", "G-4"},
			ans: [6]string{"D-5", "B-4", "G-4", "A-4", "B-4", "D-5"},
			flute: [2]string{"B-4", "D-5"},
			fluteVar: [2]string{"D-5", "B-4"},
		},
		{
			root: "C-3",
			fifth: "G-3",
			pad: [3]string{"E-3", "G-3", "C-4"},
			lead: [6]string{"G-4", "C-5", "E-5", "D-5", "C-5", "G-4"},
			ans: [6]string{"E-5", "C-5", "G-4", "A-4", "B-4", "E-5"},
			flute: [2]string{"E-5", "C-5"},
			fluteVar: [2]string{"G-4", "E-5"},
		},
		{
			root: "A-2",
			fifth: "E-3",
			pad: [3]string{"A-3", "C#4", "E-4"},
			lead: [6]string{"E-4", "A-4", "C#5", "B-4", "A-4", "E-4"},
			ans: [6]string{"E-5", "C#5", "A-4", "B-4", "C#5", "A-4"},
			flute: [2]string{"C#5", "A-4"},
			fluteVar: [2]string{"E-5", "C#5"},
		},
	}
)

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func bellBar(p *song.Pattern, k *kit, bar int, c chord, cycle int) {
	if cycle == 0 {
		for i, row := range []int{3, 9} {
			p.Hit(at(bar, row), chBell, []string{c.pad[2], c.pad[1]}[i], k.bell, song.VolOpts(0x24+i*4, song.Pan([]int{0xB0, 0x50}[i]))...)
		}

		return
	}

	for i, row := range []int{3, 7, 11} {
		p.Hit(at(bar, row), chBell, []string{c.pad[2], c.pad[1], c.pad[2]}[i], k.bell, song.VolOpts(0x26+i*3, song.Pan(0xC0-i*0x40))...)
	}
}

func chordAt(prog []chord, bar int) chord {
	return prog[bar%len(prog)]
}

func fluteBar(p *song.Pattern, k *kit, bar int, c chord, cycle, volume int) {
	notes := c.flute

	if cycle == 1 {
		notes = c.fluteVar
	}

	for i, pitch := range notes {
		vol := volume

		if i == 1 {
			vol -= 3
		}

		p.Hit(at(bar, i*6), chFlute, pitch, k.flute, song.VolOpts(vol, song.Pan([]int{0x98, 0x68}[i]), song.Vibrato(4, 2))...)
	}
}

func kalimbaBar(p *song.Pattern, k *kit, bar int, c chord, cycle int, cfg sectionCfg) {
	density := cfg.density
	if cfg.build && cycle > 0 && density < 2 {
		density++
	}

	notes := c.lead
	positions := [6]int{0, 2, 4, 6, 8, 10}

	if cycle == 1 {
		notes = c.ans
		positions = [6]int{0, 3, 6, 8, 10, 11}
	}

	for i, pitch := range notes {
		if density == 0 && i != 0 && i != 3 {
			continue
		}

		if density == 1 && i%2 == 1 {
			continue
		}

		volume := cfg.kalimbaVol

		if i == 0 || i == 3 {
			volume += 2
		}

		if cycle == 1 && i == 5 {
			volume -= 2
		}

		p.Hit(at(bar, positions[i]), chLead, pitch, k.kalimba, song.VolOpts(volume, song.Pan(0x68+i*0x10))...)
	}
}

func octaveUp(note string) string {
	if len(note) != 3 {
		return note
	}

	return note[:2] + string(note[2]+1)
}

func arpeggio(p *song.Pattern, k *kit, bar int, c chord, volume, mode, cycle int) {
	if mode == 3 {
		if cycle == 0 {
			for i, pitch := range [2]string{c.pad[0], c.pad[2]} {
				p.Hit(at(bar, i*6), chArp, pitch, k.pluck, song.VolOpts(volume, song.Pan(0x48+i*0x70))...)
			}
		} else {
			for i, pitch := range c.pad {
				p.Hit(at(bar, i*4), chArp, pitch, k.pluck, song.VolOpts(volume, song.Pan(0x40+i*0x40))...)
			}
		}

		return
	}

	if mode == 4 && cycle == 1 {
		seq := [12]string{
			c.pad[0],
			c.pad[1],
			c.pad[2],
			c.pad[1],
			c.pad[0],
			c.pad[1],
			octaveUp(c.pad[2]),
			c.pad[1],
			c.pad[0],
			c.pad[1],
			c.pad[2],
			c.pad[1],
		}

		for row := range 12 {
			pan := 0x38

			if row%2 == 1 {
				pan = 0xC8
			}

			p.Hit(at(bar, row), chArp, seq[row], k.pluck, song.VolOpts(volume-6, song.Pan(pan))...)
		}

		return
	}

	notes := [6]string{c.pad[0], c.pad[1], c.pad[2], c.pad[1], c.pad[0], c.pad[1]}

	if mode == 2 && cycle == 1 {
		notes = [6]string{c.pad[0], c.pad[1], c.pad[2], octaveUp(c.pad[0]), c.pad[2], c.pad[1]}
	}

	for i, pitch := range notes {
		pan := 0x38
		row := i * 2

		if i%2 == 1 {
			pan = 0xC8
		}

		p.Hit(at(bar, row), chArp, pitch, k.pluck, song.VolOpts(volume, song.Pan(pan))...)
	}
}

func bassBar(p *song.Pattern, k *kit, bar int, c chord, volume, mode, cycle int) {
	p.Hit(at(bar, 0), chBass, c.root, k.bass, song.Vol(volume))

	if mode < 2 || cycle == 0 {
		return
	}

	if mode == 3 {
		p.Hit(at(bar, 4), chBass, c.fifth, k.bass, song.Vol(volume-4))
		p.Hit(at(bar, 6), chBass, octaveUp(c.root), k.bass, song.Vol(volume-2))
		p.Hit(at(bar, 10), chBass, c.fifth, k.bass, song.Vol(volume-6))

		return
	}

	p.Hit(at(bar, 6), chBass, c.fifth, k.bass, song.Vol(volume-5))
}

func padBar(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	pans := [3]int{0x30, 0x80, 0xD0}

	for i, pitch := range c.pad {
		p.Hit(at(bar, 0), chPadLow+i, pitch, k.pad, song.VolOpts(volume, song.Pan(pans[i]))...)
	}
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(2 * rowsPerBar)
	c := progA[0]

	padBar(p, k, 0, c, 0x12)
	p.Hit(0, chBass, c.root, k.bass, song.Vol(0x26))
	p.Hit(0, chLead, "D-5", k.bell, song.VolOpts(0x2C, song.Pan(0xA8))...)
	p.Hit(2, chArp, c.pad[1], k.pluck, song.VolOpts(0x18, song.Pan(0x40))...)
	p.Hit(6, chLead, "B-4", k.kalimba, song.VolOpts(0x28, song.Pan(0x50))...)
	padBar(p, k, 1, c, 0x10)
	p.Hit(at(1, 0), chLead, "B-4", k.bell, song.VolOpts(0x24, song.Pan(0x90))...)
	p.Hit(at(1, 0), chFlute, "B-4", k.flute, song.VolOpts(0x1E, song.Pan(0x70), song.Vibrato(4, 2))...)
	p.Hit(at(1, rowsPerBar-1), chBass, "###", nil)
	p.Hit(at(1, rowsPerBar-1), chFlute, "###", nil)
	p.Hit(at(1, rowsPerBar-1), chPadLow, "###", nil)
	p.Hit(at(1, rowsPerBar-1), chPadMid, "###", nil)
	p.Hit(at(1, rowsPerBar-1), chPadHigh, "###", nil)

	return p
}

func pulse(p *song.Pattern, k *kit, bar, cycle, barInCycle, mode int) {
	if mode == 0 {
		return
	}

	kickVolume, brushVolume := 0x30, 0x26

	switch mode {
	case 2, 4:
		kickVolume, brushVolume = 0x38, 0x32
	case 3:
		kickVolume = 0
	case 5:
		kickVolume, brushVolume = 0x28, 0x20
	}

	if kickVolume > 0 {
		p.Hit(at(bar, 0), chKick, "C-4", k.kick, song.Vol(kickVolume))

		if mode == 1 {
			if barInCycle%2 == 1 {
				p.Hit(at(bar, 6), chKick, "C-4", k.kick, song.Vol(kickVolume-8))
			}
		} else {
			p.Hit(at(bar, 6), chKick, "C-4", k.kick, song.Vol(kickVolume-8))
		}

		if mode == 4 && cycle == 1 {
			p.Hit(at(bar, 3), chKick, "C-4", k.kick, song.Vol(kickVolume-14))
		}
	}

	if mode != 1 {
		p.Hit(at(bar, 4), chBrush, "C-4", k.brush, song.VolOpts(brushVolume, song.Pan(0x58))...)
		p.Hit(at(bar, 10), chBrush, "C-4", k.brush, song.VolOpts(brushVolume-4, song.Pan(0xA8))...)

		if mode == 4 && cycle == 1 {
			p.Hit(at(bar, 7), chBrush, "C-4", k.brush, song.VolOpts(brushVolume-10, song.Pan(0xC0))...)
		}
	}

	if mode == 3 {
		pan := 0x50

		if bar%2 == 1 {
			pan = 0xB0
		}

		p.Hit(at(bar, 6), chShaker, "C-4", k.shaker, song.VolOpts(0x16, song.Pan(pan))...)

		return
	}

	if mode == 4 && cycle == 1 {
		for i, row := range []int{0, 2, 4, 6, 8, 10} {
			volume := 0x12

			if i%2 == 0 {
				volume = 0x1C
			}

			pan := 0x40

			if i%2 == 1 {
				pan = 0xC0
			}

			p.Hit(at(bar, row), chShaker, "C-4", k.shaker, song.VolOpts(volume, song.Pan(pan))...)
		}

		return
	}

	for i, row := range []int{2, 6, 10} {
		volume := 0x14

		if mode == 5 {
			volume = 0x0C
		}

		if i == 0 {
			volume += 8
		}

		pan := 0x40

		if i%2 == 1 {
			pan = 0xC0
		}

		p.Hit(at(bar, row), chShaker, "C-4", k.shaker, song.VolOpts(volume, song.Pan(pan))...)
	}
}

func section(s *song.Song, k *kit, cfg sectionCfg) *song.Pattern {
	p := s.Pattern(cfg.bars * rowsPerBar)

	for bar := range cfg.bars {
		c := chordAt(cfg.prog, bar)
		cycle := bar / len(cfg.prog)
		barInCycle := bar % len(cfg.prog)

		padBar(p, k, bar, c, cfg.padVol)

		if cfg.bassVol > 0 {
			bassBar(p, k, bar, c, cfg.bassVol, cfg.bassMode, cycle)
			p.Hit(at(bar, rowsPerBar-1), chBass, "###", nil)
		}

		if cfg.arpVol > 0 {
			arpeggio(p, k, bar, c, cfg.arpVol, cfg.arpMode, cycle)
		}

		pulse(p, k, bar, cycle, barInCycle, cfg.pulseMode)
		kalimbaBar(p, k, bar, c, cycle, cfg)

		if cfg.bell {
			bellBar(p, k, bar, c, cycle)
		}

		if cfg.fluteVol > 0 {
			fluteBar(p, k, bar, c, cycle, cfg.fluteVol)
			p.Hit(at(bar, rowsPerBar-1), chFlute, "###", nil)
		}
	}

	return p
}

// swellInto starts the tide swell at the last bar of p, so its fade-in crests exactly as the next pattern begins and it fades back to silence one bar into that pattern.
func swellInto(p *song.Pattern, k *kit, volume int) {
	p.Hit(p.Rows()-rowsPerBar, chSwell, "C-4", k.swell, song.Vol(volume))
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
		flute: s.Instrument(song.Instrument{
			Name: "hollow flute",
			Builder: recipe.New(1024).Sine(recipe.Note(1024, "C-4"), 0.58).Sine(recipe.Note(1024, "C-5"), 0.14).Triangle(recipe.Note(1024, "G-4"), 0.10),
			Loop: true,
			Volume: 40,
			Envelope: song.Points(0, 0, 10, 64, 28, 52),
			Fadeout: 1200,
		}),
		swell: s.Instrument(song.Instrument{
			Name: "tide swell",
			Builder: recipe.New(recipe.Frames(4.0)).NoiseLevel(0.38),
			Volume: 38,
			Envelope: song.Points(0, 0, 72, 52, 144, 0),
		}),
	}
	intro := section(s, k, sectionCfg{
		bars: 8,
		prog: progA,
		padVol: 0x12,
		arpVol: 0x18,
		arpMode: 1,
		kalimbaVol: 0x2E,
		density: 0,
		build: true,
	})
	verse := section(s, k, sectionCfg{
		bars: 8,
		prog: progA,
		padVol: 0x17,
		bassVol: 0x30,
		bassMode: 2,
		arpVol: 0x1C,
		arpMode: 1,
		kalimbaVol: 0x32,
		density: 1,
		build: true,
		bell: true,
		pulseMode: 1,
	})
	refrain := section(s, k, sectionCfg{
		bars: 8,
		prog: progA,
		padVol: 0x1B,
		bassVol: 0x34,
		bassMode: 2,
		arpVol: 0x20,
		arpMode: 2,
		kalimbaVol: 0x36,
		density: 2,
		bell: true,
		pulseMode: 2,
	})
	lift := section(s, k, sectionCfg{
		bars: 8,
		prog: progA,
		padVol: 0x19,
		bassVol: 0x34,
		bassMode: 3,
		arpVol: 0x1E,
		arpMode: 2,
		kalimbaVol: 0x38,
		density: 2,
		bell: true,
		pulseMode: 2,
	})
	bridge := section(s, k, sectionCfg{
		bars: 8,
		prog: progB,
		padVol: 0x17,
		bassVol: 0x2A,
		bassMode: 1,
		arpVol: 0x16,
		arpMode: 3,
		kalimbaVol: 0x26,
		density: 0,
		fluteVol: 0x2E,
		pulseMode: 3,
	})
	breakdown := section(s, k, sectionCfg{
		bars: 4,
		prog: progA,
		padVol: 0x13,
		arpVol: 0x18,
		arpMode: 1,
		kalimbaVol: 0x2C,
		density: 0,
	})
	reprise := section(s, k, sectionCfg{
		bars: 8,
		prog: progA,
		padVol: 0x1C,
		bassVol: 0x34,
		bassMode: 2,
		arpVol: 0x20,
		arpMode: 2,
		kalimbaVol: 0x36,
		density: 2,
		bell: true,
		fluteVol: 0x24,
		pulseMode: 2,
	})
	finale := section(s, k, sectionCfg{
		bars: 8,
		prog: progA,
		padVol: 0x1D,
		bassVol: 0x36,
		bassMode: 3,
		arpVol: 0x20,
		arpMode: 4,
		kalimbaVol: 0x3A,
		density: 2,
		bell: true,
		fluteVol: 0x26,
		pulseMode: 4,
	})
	outro := section(s, k, sectionCfg{
		bars: 8,
		prog: progB,
		padVol: 0x12,
		bassVol: 0x26,
		bassMode: 1,
		arpVol: 0x14,
		arpMode: 3,
		kalimbaVol: 0x28,
		density: 0,
		build: true,
		fluteVol: 0x22,
		pulseMode: 5,
	})

	swellInto(lift, k, 0x26)
	swellInto(breakdown, k, 0x1A)
	swellInto(reprise, k, 0x22)
	s.Play(intro, verse, refrain, lift, bridge, breakdown, reprise, finale, outro, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
