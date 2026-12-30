// Command mosslight writes a slow, lilting instrumental in E minor as an XM module. A suspended verse opens into a warmer refrain, carried by felt piano, wood bell and brushed drums. Build from the repository root with go run ./tracks/mosslight, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		pad [3]string
		root, fifth string
		arp [8]string
	}

	kit struct {
		pad, keys, bass, bell, pluck, kick, brush, shaker *song.Instrument
	}

	note struct {
		row int
		pitch string
	}
)

const (
	chPadL = iota
	chPadC
	chPadR
	chBass
	chKick
	chBrush
	chShaker
	chKeys
	chKeysC
	chKeysR
	chLead
	chBell
	chArpL
	chArpR
	chFX
	numChannels
)

const (
	rows = 8 * song.RowsPerBar
	speed = 6
	tempo = 86
)

var (
	bridge = []chord{
		{
			pad: {"C-3", "E-3", "G-3"},
			root: "C-2",
			fifth: "G-2",
			arp: {"C-4", "E-4", "G-4", "B-4", "G-4", "E-4", "C-4", "E-4"},
		},
		{
			pad: {"B-2", "D-3", "G-3"},
			root: "G-2",
			fifth: "D-3",
			arp: {"B-3", "D-4", "G-4", "A-4", "G-4", "D-4", "B-3", "D-4"},
		},
		{
			pad: {"A-2", "C-3", "E-3"},
			root: "A-2",
			fifth: "E-3",
			arp: {"A-3", "C-4", "E-4", "G-4", "E-4", "C-4", "A-3", "C-4"},
		},
		{
			pad: {"B-2", "D#3", "F#3"},
			root: "B-2",
			fifth: "F#3",
			arp: {"B-3", "D#4", "F#4", "A-4", "F#4", "D#4", "B-3", "D#4"},
		},
	}
	lift = []chord{
		{
			pad: {"A-3", "C-4", "E-4"},
			root: "A-2",
			fifth: "E-3",
			arp: {"A-4", "C-5", "E-5", "G-5", "E-5", "C-5", "A-4", "C-5"},
		},
		{
			pad: {"B-3", "D-4", "F#4"},
			root: "B-2",
			fifth: "F#3",
			arp: {"B-4", "D-5", "F#5", "A-5", "F#5", "D-5", "B-4", "D-5"},
		},
		{
			pad: {"E-3", "G-3", "B-3"},
			root: "E-2",
			fifth: "B-2",
			arp: {"E-4", "G-4", "B-4", "E-5", "B-4", "G-4", "E-4", "G-4"},
		},
		{
			pad: {"D-3", "G-3", "B-3"},
			root: "G-2",
			fifth: "D-3",
			arp: {"D-4", "G-4", "B-4", "D-5", "B-4", "G-4", "D-4", "G-4"},
		},
	}
	melodyA = [8][]note{
		{
			{
				row: 0,
				pitch: "B-4",
			},
			{
				row: 6,
				pitch: "G-4",
			},
			{
				row: 11,
				pitch: "E-4",
			},
		},
		{
			{
				row: 0,
				pitch: "G-4",
			},
			{
				row: 8,
				pitch: "E-4",
			},
			{
				row: 12,
				pitch: "D-4",
			},
		},
		{
			{
				row: 0,
				pitch: "G-4",
			},
			{
				row: 6,
				pitch: "B-4",
			},
			{
				row: 11,
				pitch: "D-5",
			},
		},
		{
			{
				row: 0,
				pitch: "A-4",
			},
			{
				row: 8,
				pitch: "F#4",
			},
			{
				row: 12,
				pitch: "E-4",
			},
		},
		{
			{
				row: 0,
				pitch: "B-4",
			},
			{
				row: 6,
				pitch: "D-5",
			},
			{
				row: 11,
				pitch: "E-5",
			},
		},
		{
			{
				row: 0,
				pitch: "D-5",
			},
			{
				row: 8,
				pitch: "B-4",
			},
			{
				row: 12,
				pitch: "G-4",
			},
		},
		{
			{
				row: 0,
				pitch: "B-4",
			},
			{
				row: 6,
				pitch: "A-4",
			},
			{
				row: 11,
				pitch: "G-4",
			},
		},
		{
			{
				row: 0,
				pitch: "F#4",
			},
			{
				row: 8,
				pitch: "A-4",
			},
			{
				row: 12,
				pitch: "D-5",
			},
		},
	}
	melodyB = [8][]note{
		{
			{
				row: 0,
				pitch: "E-5",
			},
			{
				row: 5,
				pitch: "D-5",
			},
			{
				row: 10,
				pitch: "B-4",
			},
		},
		{
			{
				row: 0,
				pitch: "D-5",
			},
			{
				row: 7,
				pitch: "B-4",
			},
			{
				row: 12,
				pitch: "G-4",
			},
		},
		{
			{
				row: 0,
				pitch: "B-4",
			},
			{
				row: 5,
				pitch: "D-5",
			},
			{
				row: 10,
				pitch: "G-5",
			},
		},
		{
			{
				row: 0,
				pitch: "A-4",
			},
			{
				row: 7,
				pitch: "F#4",
			},
			{
				row: 12,
				pitch: "E-4",
			},
		},
		{
			{
				row: 0,
				pitch: "E-5",
			},
			{
				row: 5,
				pitch: "G-5",
			},
			{
				row: 10,
				pitch: "F#5",
			},
		},
		{
			{
				row: 0,
				pitch: "D-5",
			},
			{
				row: 6,
				pitch: "B-4",
			},
			{
				row: 11,
				pitch: "A-4",
			},
		},
		{
			{
				row: 0,
				pitch: "B-4",
			},
			{
				row: 6,
				pitch: "D-5",
			},
			{
				row: 11,
				pitch: "E-5",
			},
		},
		{
			{
				row: 0,
				pitch: "G-5",
			},
			{
				row: 8,
				pitch: "F#5",
			},
			{
				row: 12,
				pitch: "E-5",
			},
		},
	}
	verse = []chord{
		{
			pad: {"E-3", "G-3", "D-4"},
			root: "E-2",
			fifth: "B-2",
			arp: {"E-4", "G-4", "B-4", "D-5", "B-4", "G-4", "E-4", "G-4"},
		},
		{
			pad: {"E-3", "G-3", "C-4"},
			root: "C-2",
			fifth: "G-2",
			arp: {"E-4", "G-4", "C-5", "D-5", "C-5", "G-4", "E-4", "G-4"},
		},
		{
			pad: {"D-3", "G-3", "B-3"},
			root: "G-2",
			fifth: "D-3",
			arp: {"D-4", "G-4", "B-4", "E-5", "B-4", "G-4", "D-4", "G-4"},
		},
		{
			pad: {"D-3", "F#3", "A-3"},
			root: "D-2",
			fifth: "A-2",
			arp: {"D-4", "F#4", "A-4", "E-5", "A-4", "F#4", "D-4", "F#4"},
		},
	}
)

func at(bar, row int) int {
	return bar*song.RowsPerBar + row
}

// louder keeps volume-column values in the volume range and suits the softly voiced samples.
func louder(volume int) int {
	return min(volume+0x10, 0x50)
}

func arpeggio(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	for i, pitch := range c.arp {
		channel, pan := chArpL, 0x38

		if i%2 == 1 {
			channel, pan = chArpR, 0xc8
		}

		p.Hit(at(bar, i*2), channel, pitch, k.pluck, song.VolOpts(louder(volume), song.Pan(pan))...)
	}
}

func bassBar(p *song.Pattern, k *kit, bar int, c chord, volume int, move bool) {
	p.Hit(at(bar, 0), chBass, c.root, k.bass, song.VolOpts(louder(volume))...)

	if move {
		p.Hit(at(bar, 8), chBass, c.fifth, k.bass, song.VolOpts(louder(volume-7))...)
	}

	p.Hit(at(bar, 15), chBass, "###", nil)
}

// drums lays a half-time pulse: the kick anchors beats 1 and 3, brushed taps answer on beats 2 and 4, and the shaker keeps to the offbeats after them, filling out to every offbeat with ghost kick and brush hits at level 2.
func drums(p *song.Pattern, k *kit, bar, level int) {
	if level == 0 {
		return
	}

	kickVolume := 0x2e

	if level >= 2 {
		kickVolume = 0x32

		p.Hit(at(bar, 11), chKick, "C-4", k.kick, song.VolOpts(louder(0x14))...)
	}

	p.Hit(at(bar, 0), chKick, "C-4", k.kick, song.VolOpts(louder(kickVolume))...)
	p.Hit(at(bar, 8), chKick, "C-4", k.kick, song.VolOpts(louder(kickVolume-0x0e))...)

	for i, row := range []int{4, 12} {
		p.Hit(at(bar, row), chBrush, "C-4", k.brush, song.VolOpts(louder(0x20+i*3), song.Pan([]int{0x58, 0xa8}[i]))...)
	}

	if level >= 2 {
		p.Hit(at(bar, 14), chBrush, "C-4", k.brush, song.VolOpts(louder(0x16), song.Pan(0xc0))...)
	}

	shakerRows := []int{2, 6, 10, 14}

	if level == 1 {
		shakerRows = []int{6, 14}
	}

	for i, row := range shakerRows {
		vol := 0x0d

		if level >= 2 && i%2 == 0 {
			vol = 0x11
		}

		pan := 0x40

		if i%2 == 1 {
			pan = 0xc0
		}

		p.Hit(at(bar, row), chShaker, "C-4", k.shaker, song.VolOpts(louder(vol), song.Pan(pan))...)
	}
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(2 * song.RowsPerBar)
	c := verse[0]

	p.Hit(0, chPadL, c.pad[0], k.pad, song.VolOpts(louder(0x10), song.Pan(0x30))...)
	p.Hit(0, chPadC, c.pad[1], k.pad, song.VolOpts(louder(0x10), song.Pan(0x80))...)
	p.Hit(0, chPadR, c.pad[2], k.pad, song.VolOpts(louder(0x10), song.Pan(0xd0))...)
	p.Hit(0, chBell, "E-5", k.bell, song.VolOpts(louder(0x18))...)
	p.Hit(12, chBell, "B-4", k.bell, song.VolOpts(louder(0x12))...)
	p.Hit(24, chLead, "E-4", k.keys, song.VolOpts(louder(0x0c))...)

	for ch := range numChannels {
		p.Hit(28, ch, "###", nil)
	}

	return p
}

func keysBar(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	pans := [3]int{0x40, 0x80, 0xc0}

	for i, pitch := range c.pad {
		ch := chKeys + i

		p.Hit(at(bar, 0), ch, pitch, k.keys, song.VolOpts(louder(volume), song.Pan(pans[i]))...)
		p.Hit(at(bar, 12), ch, "###", nil)
	}
}

func makeKit(s *song.Song) *kit {
	return {
		pad: s.Instrument({
			Name: "moss pad",
			Builder: recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.32).Triangle(recipe.Note(512, "C-4"), 0.20).Sine(recipe.Note(512, "G-4"), 0.08),
			Loop: true,
			Volume: 30,
			Envelope: song.Points(0, 0, 24, 64, 150, 52),
			Fadeout: 3_600,
		}),
		keys: s.Instrument({
			Name: "felt piano",
			Builder: recipe.New(1_024).Sine(recipe.Note(1_024, "C-4"), 0.38).Sine(recipe.Note(1_024, "C-5"), 0.12).Triangle(recipe.Note(1_024, "C-4"), 0.10),
			Volume: 45,
			Fadeout: 9_000,
		}),
		bass: s.Instrument({
			Name: "round bass",
			Builder: recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.58).Triangle(recipe.Note(512, "C-3"), 0.16),
			Loop: true,
			Volume: 55,
			Envelope: song.Points(0, 0, 3, 64, 120, 48),
			Fadeout: 6_500,
		}),
		bell: s.Instrument({
			Name: "wood bell",
			Builder: recipe.New(recipe.Frames(1.6)).Sine(261.625, 0.52).Sine(698.3, 0.16).Sine(1_046.5, 0.07),
			Volume: 37,
			Envelope: song.Points(0, 64, 2, 48, 7, 0),
			Fadeout: 11_000,
		}),
		pluck: s.Instrument({
			Name: "soft pluck",
			Builder: recipe.New(recipe.Frames(0.55)).Sine(261.625, 0.56).Sine(523.25, 0.16).Sine(784.875, 0.07),
			Volume: 34,
			Envelope: song.Points(0, 64, 2, 36, 5, 0),
			Fadeout: 8_000,
		}),
		kick: s.Instrument({
			Name: "soft kick",
			Builder: recipe.New(recipe.Frames(0.45)).Sine(80, 0.78).Sweep(38, 0.06),
			Volume: 52,
			Envelope: song.Points(0, 64, 8, 0),
		}),
		brush: s.Instrument({
			Name: "brush tap",
			Builder: recipe.New(recipe.Frames(0.20)).NoiseLevel(0.35).Sine(190, 0.10),
			Volume: 38,
			Envelope: song.Points(0, 64, 5, 0),
		}),
		shaker: s.Instrument({
			Name: "quiet shaker",
			Builder: recipe.New(recipe.Frames(0.10)).NoiseLevel(0.48),
			Volume: 24,
		}),
	}
}

func melody(p *song.Pattern, k *kit, bar int, phrase []note, volume, channel int) {
	ins := k.keys

	if channel == chBell {
		ins = k.bell
	}

	for _, n := range phrase {
		p.Hit(at(bar, n.row), channel, n.pitch, ins, song.VolOpts(louder(volume))...)
	}

	p.Hit(at(bar, 15), channel, "###", nil)
}

func padBar(p *song.Pattern, k *kit, bar int, c chord, volume int) {
	pans := [3]int{0x30, 0x80, 0xd0}

	for i, pitch := range c.pad {
		ch := chPadL + i

		p.Hit(at(bar, 0), ch, pitch, k.pad, song.VolOpts(louder(volume), song.Pan(pans[i]))...)
		p.Hit(at(bar, 15), ch, "###", nil)
	}
}

func pattern(s *song.Song, k *kit, section int) *song.Pattern {
	p := s.Pattern(rows)
	prog, tune := verse, melodyA

	if section == 3 {
		prog, tune = lift, melodyB
	}

	if section == 4 {
		prog, tune = bridge, melodyA
	}

	if section == 7 {
		tune = melodyB
	}

	for bar := range 8 {
		c := prog[bar%len(prog)]

		var (
			arpVolume int
			bassVolume int
			drumLevel int
			leadVolume int
		)

		padVolume, keysVolume := 0x12, 0x10

		switch section {
		case 0:
			padVolume, keysVolume = 0x13, 0x0d
		case 1:
			padVolume, keysVolume, bassVolume, drumLevel, leadVolume = 0x18, 0x13, 0x2a, 1, 0x25
		case 2:
			padVolume, keysVolume, bassVolume, drumLevel, leadVolume, arpVolume = 0x1b, 0x15, 0x30, 1, 0x27, 0x12
		case 3:
			padVolume, keysVolume, bassVolume, drumLevel, leadVolume, arpVolume = 0x20, 0x18, 0x34, 2, 0x2a, 0x14
		case 4:
			padVolume, keysVolume, arpVolume = 0x18, 0x10, 0x12
		case 5:
			padVolume, keysVolume, bassVolume, drumLevel, leadVolume, arpVolume = 0x1d, 0x16, 0x32, 2, 0x28, 0x12
		case 6:
			padVolume = max(0x06, 0x16-bar*2)
			keysVolume = max(0x05, 0x0e-bar)
			bassVolume = max(0x08, 0x20-bar*2)
			leadVolume = max(0x08, 0x1a-bar*2)
		case 7:
			padVolume, keysVolume, bassVolume, drumLevel, leadVolume, arpVolume = 0x1c, 0x15, 0x32, 2, 0x29, 0x13
		}

		padBar(p, k, bar, c, padVolume)
		keysBar(p, k, bar, c, keysVolume)

		if bassVolume > 0 {
			bassBar(p, k, bar, c, bassVolume, section >= 2 && bar%2 == 1)
		}

		drums(p, k, bar, drumLevel)

		if section == 0 && bar >= 4 {
			melody(p, k, bar, melodyA[bar], 0x18, chBell)
		}

		if section == 4 && bar >= 4 {
			melody(p, k, bar, melodyB[bar], 0x18, chBell)
		}

		if section == 7 && bar >= 4 {
			melody(p, k, bar, melodyA[bar], 0x14, chBell)
		}

		if section == 1 || section == 2 || section == 3 || section == 5 || section == 6 || section == 7 {
			melody(p, k, bar, tune[bar], leadVolume, chLead)
		}

		if arpVolume > 0 && (section != 2 && section != 4 || bar >= 4) {
			arpeggio(p, k, bar, c, arpVolume)
		}

		if section == 3 && bar == 7 {
			p.Hit(at(bar, 12), chFX, "C-4", k.brush, song.VolOpts(louder(0x20))...)
		}
	}

	return p
}

func main() {
	s := song.New("mosslight", "GPT-6 Luna", numChannels)

	s.Timing(speed, tempo)

	k := makeKit(s)
	p0 := pattern(s, k, 0)
	p1 := pattern(s, k, 1)
	p2 := pattern(s, k, 2)
	p3 := pattern(s, k, 3)
	p4 := pattern(s, k, 4)
	p5 := pattern(s, k, 5)
	p6 := pattern(s, k, 6)
	p7 := pattern(s, k, 7)

	s.Play(p0, p1, p2, p3, p4, p7, p5, p6, ending(s, k))

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
