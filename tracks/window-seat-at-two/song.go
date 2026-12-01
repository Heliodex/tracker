// Command window-seat-at-two writes a gently loping, late-night instrumental as an XM module.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
)

type (
	chord struct {
		pad [3]string
		bass string
		arp [8]string
		melody [6]string
	}

	kit struct {
		lead, pluck, bass, pad, kick, snare, hat, bell *song.Instrument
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
	chSnare
	chHat
	chBell
	channels
)

const (
	bars = 4
	rowsPerBar = 16
	rows = bars * rowsPerBar
	speed = 6
	tempo = 96
)

var (
	leadRecipe = recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.34).Saw(recipe.Note(1024, "C-5"), 0.12).Sine(recipe.Note(1024, "C-3"), 0.10)
	pluckRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.20).Duty(0.25).Sine(recipe.Note(256, "C-5"), 0.10)
	bassRecipe = recipe.New(1024).Sine(recipe.Note(1024, "C-4"), 0.52).Triangle(recipe.Note(1024, "C-3"), 0.18)
	padRecipe = recipe.New(1024).Triangle(recipe.Note(1024, "C-4"), 0.18).Sine(recipe.Note(1024, "C-3"), 0.12).Saw(recipe.Note(1024, "C-5"), 0.045)
	kickRecipe = recipe.New(recipe.Frames(0.32)).Sine(135, 0.75).Sine(270, 0.16).NoiseLevel(0.08)
	snareRecipe = recipe.New(recipe.Frames(0.20)).NoiseLevel(0.46).Triangle(190, 0.18)
	hatRecipe = recipe.New(recipe.Frames(0.07)).NoiseLevel(0.62)
	bellRecipe = recipe.New(2048).Sine(recipe.Note(2048, "C-4"), 0.34).Sine(recipe.Note(2048, "C-5"), 0.15).Sine(recipe.Note(2048, "G-5"), 0.06)
	progression = []chord{
		{
			pad: [3]string{"E-3", "G-3", "D-4"},
			bass: "E-2",
			arp: [8]string{"E-4", "B-4", "D-5", "G-5", "D-5", "B-4", "G-4", "B-4"},
			melody: [6]string{"B-4", "D-5", "E-5", "G-5", "E-5", "D-5"},
		},
		{
			pad: [3]string{"C-3", "G-3", "B-3"},
			bass: "C-2",
			arp: [8]string{"C-4", "G-4", "B-4", "E-5", "B-4", "G-4", "E-4", "G-4"},
			melody: [6]string{"G-4", "B-4", "E-5", "D-5", "B-4", "G-4"},
		},
		{
			pad: [3]string{"G-3", "B-3", "E-4"},
			bass: "G-2",
			arp: [8]string{"G-4", "D-5", "E-5", "B-5", "E-5", "D-5", "B-4", "D-5"},
			melody: [6]string{"D-5", "B-4", "G-4", "A-4", "B-4", "D-5"},
		},
		{
			pad: [3]string{"D-3", "A-3", "E-4"},
			bass: "D-2",
			arp: [8]string{"D-4", "A-4", "E-5", "F#5", "E-5", "A-4", "F#4", "A-4"},
			melody: [6]string{"A-4", "F#4", "E-4", "D-5", "A-4", "F#4"},
		},
	}
)

func at(bar, row int) int {
	return bar*rowsPerBar + row
}

func arpeggio(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	for step, note := range c.arp {
		if step%2 == 1 {
			continue
		}

		pan := 0x58

		if step%4 == 2 {
			pan = 0xA8
		}

		p.Hit(at(bar, step*2), chPluck, note, k.pluck, song.VolOpts(volume, song.Pan(pan))...)
	}
}

func bass(p *song.Pattern, k *kit, bar int, c chord, energy int) {
	volume := 0x2C + energy*4

	p.Hit(at(bar, 0), chBass, c.bass, k.bass, song.VolOpts(volume)...)

	if energy >= 2 {
		fifth := progression[(bar+1)%len(progression)].bass

		p.Hit(at(bar, 10), chBass, fifth, k.bass, song.VolOpts(volume-8)...)
	}
}

func bellAccent(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	if bar%2 == 1 {
		p.Hit(at(bar, 14), chBell, c.pad[2], k.bell, song.VolOpts(volume, song.Pan(0xA8))...)
	}
}

func chordAt(bar, offset int) chord {
	return progression[(bar+offset)%len(progression)]
}

func drums(p *song.Pattern, k *kit, bar, energy int) {
	if energy == 0 {
		return
	}

	kickRows := []int{0, 10}

	if energy >= 2 && bar%2 == 1 {
		kickRows = append(kickRows, 14)
	}

	if energy >= 3 && bar%2 == 0 {
		kickRows = append(kickRows, 6)
	}

	for _, row := range kickRows {
		volume := 0x30 + energy*3

		if row == 14 {
			volume -= 8
		}

		p.Hit(at(bar, row), chKick, "C-3", k.kick, song.VolOpts(volume)...)
	}

	for i, row := range []int{4, 12} {
		volume := 0x28 + energy*3

		p.Hit(at(bar, row), chSnare, "C-4", k.snare, song.VolOpts(volume, song.Pan(0x70+i*0x20))...)
	}

	if energy >= 2 && bar == bars-1 {
		p.Hit(at(bar, 15), chSnare, "C-4", k.snare, song.VolOpts(0x18, song.Pan(0xA0))...)
	}

	for i, row := range []int{2, 6, 10, 14} {
		volume := 0x14 + energy*2

		if row == 6 || row == 14 {
			volume += 4
		}

		p.Hit(at(bar, row), chHat, "C-5", k.hat, song.VolOpts(volume, song.Pan(0x60+i%2*0x40))...)
	}
}

func octave(note string) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	return types.Note(int(n) + 12).String()
}

func motif(p *song.Pattern, k *kit, bar int, c chord, energy, variation int) {
	positions := [6]int{0, 3, 6, 9, 12, 14}

	for i, note := range c.melody {
		if variation == 2 && bar%2 == 0 {
			note = octave(note)
		}

		if variation == 0 && (i == 1 || i == 4) {
			continue
		}

		if variation == 2 && i == 5 && bar%2 == 0 {
			continue
		}

		vol := 0x2A + energy*3

		if i == 2 || i == 5 {
			vol += 4
		}

		p.Hit(at(bar, positions[i]), chLead, note, k.lead, song.VolOpts(vol)...)
	}
}

func pads(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	pans := [3]int{0x50, 0x80, 0xB0}

	for voice, note := range c.pad {
		p.Hit(at(bar, 0), chPadLow+voice, note, k.pad, song.VolOpts(volume, song.Pan(pans[voice]))...)
	}
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(2 * rowsPerBar)
	c := progression[0]

	pads(p, k, 0, c, 0x18)
	p.Hit(0, chBass, c.bass, k.bass, song.Vol(0x24))
	p.Hit(0, chLead, "E-5", k.lead, song.Vol(0x28))
	p.Hit(rowsPerBar, chLead, "B-4", k.bell, song.Vol(0x20))
	p.Hit(2*rowsPerBar-1, chBass, "###", nil)
	p.Hit(2*rowsPerBar-1, chLead, "###", nil)

	return p
}

func section(s *song.Song, k *kit, offset, energy, variation int, melodyOn, arpOn bool) *song.Pattern {
	p := s.Pattern(rows)

	for bar := range bars {
		c := chordAt(bar, offset)

		pads(p, k, bar, c, 0x1C+energy*2)

		if energy > 0 {
			bass(p, k, bar, c, energy)
			drums(p, k, bar, energy)
		}

		if melodyOn {
			motif(p, k, bar, c, energy, variation)
		}

		if arpOn {
			arpeggio(p, k, bar, c, 0x18+energy*2)
		}

		if energy >= 2 {
			bellAccent(p, k, bar, c, 0x20+energy)
		}
	}

	return p
}

func main() {
	s := song.New("window seat at two", "GPT-6 Luna", channels)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument(song.Instrument{
			Name: "soft reed",
			Builder: leadRecipe,
			Loop: true,
			Volume: 42,
			Envelope: song.Points(0, 0, 3, 64, 34, 48, 52, 0),
		}),
		pluck: s.Instrument(song.Instrument{
			Name: "glass pluck",
			Builder: pluckRecipe,
			Loop: true,
			Volume: 34,
			Envelope: song.Points(0, 64, 6, 0),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "round bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 50,
		}),
		pad: s.Instrument(song.Instrument{
			Name: "felt pad",
			Builder: padRecipe,
			Loop: true,
			Volume: 24,
			Envelope: song.Points(0, 0, 14, 64),
			Fadeout: 1024,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "low thump",
			Builder: kickRecipe,
			Volume: 54,
			Envelope: song.Points(0, 64, 10, 0),
		}),
		snare: s.Instrument(song.Instrument{
			Name: "brush snap",
			Builder: snareRecipe,
			Volume: 42,
			Envelope: song.Points(0, 64, 8, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "paper hat",
			Builder: hatRecipe,
			Volume: 28,
			Envelope: song.Points(0, 64, 4, 0),
		}),
		bell: s.Instrument(song.Instrument{
			Name: "distant bell",
			Builder: bellRecipe,
			Loop: true,
			Volume: 30,
			Envelope: song.Points(0, 64, 18, 0),
		}),
	}
	intro := section(s, k, 0, 0, 0, false, false)

	for bar := range bars {
		bellAccent(intro, k, bar, chordAt(bar, 0), 0x1C)
	}

	verse := section(s, k, 0, 1, 1, true, false)
	interlude := section(s, k, 2, 1, 0, false, true)
	lift := section(s, k, 0, 3, 2, true, true)
	breakdown := section(s, k, 1, 0, 1, true, false)
	returning := section(s, k, 0, 2, 2, true, true)

	s.Play(intro, verse, interlude, lift, breakdown, returning, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
