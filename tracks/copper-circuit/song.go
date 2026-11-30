// Command copper-circuit writes "copper circuit", an electronic reimagining of bronze garden's interlocking
// pentatonic figures, as an XM module and rendered audio in this folder.
//
// The struck metal becomes digital bells and pulse waves; the hand drums become a sub kick, noise snare and hats.
// The arrangement keeps the slow entrance, expanding eight-bar cycles, central hush and bright final drop.
// Every sample is synthesised here.
//
// Build it from anywhere inside the repository with go run ./tracks/copper-circuit, or with tracker build.
package main

import (
	"log"
	"strings"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
)

type (
	kit struct {
		bell, pluck, lead, bass, pad, kick, snare, hat, openHat *song.Instrument
	}

	section struct {
		name string
		tempo, tier int
		theme, roots []string
	}
)

const (
	chBell = iota
	chPluck
	chLead
	chBass
	chPad
	chKick
	chSnare
	chHat
	chFX
	channels
)

const (
	bars = 8
	rows = bars * song.RowsPerBar
	speed = 6
)

var (
	motifA = []string{
		"C-5 . . . D-5 . C-5 . A#4 . C-5 . D-5 . F-5 .",
		"G-5 . F-5 . D-5 . C-5 . D-5 . . . C-5 . . .",
		"F-5 . . . G-5 . F-5 . D-5 . C-5 . A#4 . C-5 .",
		"D-5 . F-5 . G-5 . . . F-5 . D-5 . C-5 . . .",
		"C-5 . . . D-5 . F-5 . G-5 . A#5 . G-5 . F-5 .",
		"D-5 . C-5 . D-5 . F-5 . G-5 . . . F-5 . D-5 .",
		"C-5 . D-5 . F-5 . . . D-5 . C-5 . A#4 . . .",
		"C-5 . . . . . . . . . . . . . . .",
	}
	motifB = []string{
		"F-4 . F-4 . G-4 . A#4 . C-5 . A#4 . G-4 . F-4 .",
		"D-4 . D-4 . F-4 . G-4 . A#4 . G-4 . F-4 . D-4 .",
		"F-4 . G-4 . A#4 . C-5 . D-5 . C-5 . A#4 . G-4 .",
		"A#4 . . . C-5 . D-5 . F-5 . D-5 . C-5 . A#4 .",
		"C-5 . D-5 . F-5 . G-5 . A#5 . G-5 . F-5 . D-5 .",
		"C-5 . A#4 . G-4 . F-4 . G-4 . A#4 . C-5 . D-5 .",
		"F-5 . D-5 . C-5 . A#4 . G-4 . F-4 . D-4 . F-4 .",
		"G-4 . F-4 . D-4 . F-4 . G-4 . A#4 . . . . .",
	}
	motifC = []string{
		"C-6 . A#5 . G-5 . F-5 . G-5 . A#5 . C-6 . D-6 .",
		"C-6 . A#5 . G-5 . F-5 . D-5 . F-5 . G-5 . A#5 .",
		"C-6 . D-6 . F-6 . D-6 . C-6 . A#5 . G-5 . F-5 .",
		"G-5 . A#5 . C-6 . A#5 . G-5 . F-5 . D-5 . C-5 .",
		"F-5 . G-5 . A#5 . C-6 . D-6 . C-6 . A#5 . G-5 .",
		"A#5 . G-5 . F-5 . D-5 . F-5 . G-5 . A#5 . C-6 .",
		"D-6 . C-6 . A#5 . G-5 . F-5 . D-5 . C-5 . . .",
		"C-5 . . . . . . . . . . . . . . .",
	}
	motifHush = []string{
		"G-5 . . . A#5 . . . G-5 . . . F-5 . . .",
		"D-5 . . . F-5 . . . G-5 . . . A#5 . . .",
		"C-6 . . . A#5 . . . G-5 . . . F-5 . . .",
		"D-5 . . . C-5 . . . . . . . . . . .",
		"F-5 . . . G-5 . . . A#5 . . . C-6 . . .",
		"D-6 . . . C-6 . . . A#5 . . . G-5 . . .",
		"F-5 . . . D-5 . . . C-5 . . . A#4 . . .",
		"G-4 . . . F-4 . . . . . . . . . . .",
	}
	rootsC = []string{"C-2", "C-2", "G-2", "C-2", "F-2", "F-2", "G-2", "C-2"}
	rootsF = []string{"F-2", "F-2", "C-2", "C-2", "G-2", "G-2", "C-2", "C-2"}
)

func addBass(p *song.Pattern, k *kit, b int, root string, tier int) {
	if tier < 2 {
		return
	}

	p.HitBar(b, 0, chBass, root, k.bass, song.Vol(0x34))

	if tier >= 3 {
		p.HitBar(b, 8, chBass, root, k.bass, song.Vol(0x2C))
	}
}

func addBell(p *song.Pattern, k *kit, b int, note string, volume int) {
	p.HitBar(b, 0, chBell, note, k.bell, song.Vol(volume))
}

func addDrums(p *song.Pattern, k *kit, b, tier int) {
	if tier < 2 {
		return
	}

	p.HitBar(b, 0, chKick, "C-4", k.kick, song.Vol(0x34))
	p.HitBar(b, 8, chKick, "C-4", k.kick, song.Vol(0x30))
	p.HitBar(b, 4, chSnare, "C-4", k.snare, song.Vol(0x2C))
	p.HitBar(b, 12, chSnare, "C-4", k.snare, song.Vol(0x30))

	step := 4

	if tier >= 3 {
		step = 2
	}

	for i, r := range song.Steps(0, song.RowsPerBar, step) {
		inst, volume := k.hat, 0x22

		if tier >= 3 && r == 14 && b%2 == 1 {
			inst, volume = k.openHat, 0x28
		}

		pan := 0x70

		if i%2 == 1 {
			pan = 0x90
		}

		p.HitBar(b, r, chHat, "C-4", inst, song.VolOpts(volume, song.Pan(pan))...)
	}

	if tier >= 4 {
		for _, r := range []int{6, 14} {
			p.HitBar(b, r, chKick, "C-4", k.kick, song.Vol(0x22))
		}
	}
}

func lineAt(theme []string, bar int) []string {
	return strings.Fields(theme[bar%len(theme)])
}

func octaveDown(note string) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	return types.Note(max(1, int(n)-12)).String()
}

func addMelody(p *song.Pattern, k *kit, b int, line []string, tier int) {
	for r, note := range line {
		if note == "." {
			continue
		}

		if tier >= 1 {
			p.HitBar(b, r, chLead, note, k.lead, song.Vol(0x30))
		}

		if tier >= 2 && r%2 == 0 {
			counter := note

			if r+1 < len(line) && line[r+1] != "." {
				counter = line[r+1]
			}

			pan := 0x60

			if r%4 == 0 {
				pan = 0xA0
			}

			p.HitBar(b, min(r+1, 15), chPluck, octaveDown(counter), k.pluck, song.VolOpts(0x29, song.Pan(pan))...)
		}
	}
}

func octaveUp(note string) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	return types.Note(min(96, int(n)+24)).String()
}

func addPad(p *song.Pattern, k *kit, b int, root string, tier int) {
	if tier == 0 || b != 0 {
		return
	}

	p.HitBar(0, 0, chPad, octaveUp(root), k.pad, song.Vol(0x26))
	p.Hit(rows-1, chPad, "###", nil)
}

func tempoEffect(bpm int) song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect, c.EffectParameter = 0x0F, uint8(bpm)

		return nil
	}
}

func sectionPattern(s *song.Song, k *kit, sec section) *song.Pattern {
	p := s.Pattern(rows)

	p.Hit(0, chFX, "...", nil, tempoEffect(sec.tempo))

	for b := range bars {
		line := lineAt(sec.theme, b)
		root := sec.roots[b%len(sec.roots)]

		if b%4 == 0 {
			volume := 0x38

			if sec.tier <= 1 {
				volume = 0x30
			}

			addBell(p, k, b, "C-4", volume)
		}

		if b%4 == 2 && sec.tier >= 2 {
			addBell(p, k, b, "G-4", 0x2E)
		}

		addPad(p, k, b, root, sec.tier)
		addBass(p, k, b, root, sec.tier)
		addMelody(p, k, b, line, sec.tier)
		addDrums(p, k, b, sec.tier)
	}

	return p
}

func main() {
	const bellFrames int = 256

	s := song.New("copper circuit", "OpenCode", channels)

	s.Timing(speed, 120)

	k := &kit{
		bell: s.Instrument(song.Instrument{
			Name: "digital gong",
			Recipe: recipe.New(bellFrames).Sine(recipe.Note(bellFrames, "C-4"), 0.48).Sine(recipe.Note(bellFrames, "G-5"), 0.20).Square(recipe.Note(bellFrames, "C-6"), 0.08).Duty(0.125).String(),
			Loop: true,
			Volume: 42,
			Envelope: song.Points(0, 0, 2, 64, 8, 36, 24, 0),
		}),
		pluck: s.Instrument(song.Instrument{
			Name: "glass pluck",
			Recipe: recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.30).Square(recipe.Note(256, "C-5"), 0.12).Duty(0.25).Sine(recipe.Note(256, "G-5"), 0.08).String(),
			Loop: true,
			Volume: 36,
			Envelope: song.Points(0, 0, 1, 64, 5, 42, 16, 0),
		}),
		lead: s.Instrument(song.Instrument{
			Name: "pulse lead",
			Recipe: recipe.New(256).Square(recipe.Note(256, "C-4"), 0.20).Duty(0.25).Saw(recipe.Note(256, "C-5"), 0.07).String(),
			Loop: true,
			Volume: 34,
			Pan: 116,
			Envelope: song.Points(0, 0, 1, 64, 5, 42, 14, 0),
		}),
		bass: s.Instrument(song.Instrument{
			Name: "sub oscillator",
			Recipe: recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.28).Sine(recipe.Note(256, "C-3"), 0.18).String(),
			Loop: true,
			Volume: 46,
			Envelope: song.Points(0, 0, 1, 64, 7, 42, 20, 0),
		}),
		pad: s.Instrument(song.Instrument{
			Name: "slow voltage",
			Recipe: recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.10).Triangle(recipe.Note(256, "C-3"), 0.10).String(),
			Loop: true,
			Volume: 30,
			Pan: 140,
			Envelope: song.Points(0, 0, 8, 28, 24, 28, 48, 22, 72, 0),
			Fadeout: 1800,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "sub kick",
			Recipe: recipe.New(2200).Sine(55, 0.48).Sine(110, 0.14).NoiseLevel(0.035).String(),
			Volume: 48,
		}),
		snare: s.Instrument(song.Instrument{
			Name: "noise snare",
			Recipe: recipe.New(2400).NoiseLevel(0.27).Triangle(185, 0.11).String(),
			Volume: 38,
		}),
		hat: s.Instrument(song.Instrument{
			Name: "bitcrush hat",
			Recipe: recipe.New(900).NoiseLevel(0.30).Square(3100, 0.035).String(),
			Volume: 30,
		}),
		openHat: s.Instrument(song.Instrument{
			Name: "open circuit",
			Recipe: recipe.New(2200).NoiseLevel(0.25).Saw(2700, 0.045).String(),
			Volume: 28,
		}),
	}
	sections := []section{
		{
			name: "first light",
			tempo: 100,
			tier: 0,
			theme: motifHush,
			roots: rootsF,
		},
		{
			name: "signal",
			tempo: 112,
			tier: 1,
			theme: motifA,
			roots: rootsC,
		},
		{
			name: "interlock",
			tempo: 126,
			tier: 2,
			theme: motifA,
			roots: rootsC,
		},
		{
			name: "current",
			tempo: 134,
			tier: 3,
			theme: motifB,
			roots: rootsF,
		},
		{
			name: "hush",
			tempo: 104,
			tier: 1,
			theme: motifHush,
			roots: rootsF,
		},
		{
			name: "afterglow",
			tempo: 138,
			tier: 3,
			theme: motifA,
			roots: rootsC,
		},
		{
			name: "overdrive",
			tempo: 148,
			tier: 4,
			theme: motifC,
			roots: rootsC,
		},
		{
			name: "last orbit",
			tempo: 142,
			tier: 3,
			theme: motifB,
			roots: rootsF,
		},
		{
			name: "power down",
			tempo: 112,
			tier: 1,
			theme: motifHush,
			roots: rootsC,
		},
	}
	patterns := make([]*song.Pattern, 0, len(sections)+1)

	for _, sec := range sections {
		patterns = append(patterns, sectionPattern(s, k, sec))
	}

	ending := s.Pattern(64)

	ending.Hit(0, chFX, "...", nil, tempoEffect(96))
	ending.Hit(0, chBell, "C-4", k.bell, song.Vol(0x34))
	ending.Hit(0, chPad, "C-3", k.pad, song.Vol(0x24))
	ending.Hit(32, chBell, "G-4", k.bell, song.Vol(0x28))
	ending.Hit(63, chPad, "###", nil)

	patterns = append(patterns, ending)

	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
