// Command afterglow writes "afterglow", an uplifting trance track, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/afterglow, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// chordBar is one bar of F#m9 - Dmaj9 - Aadd9 - Eadd9
	chordBar struct {
		name, root, fifth, octave string
		pad [4]string
		arp [16]string
		pluck [8]string
	}

	// hit is one melody note at a row within the bar
	hit struct {
		row int
		note string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		lead, arp, pluck, bass, pad, kick, snare, hat, openHat, crash, riser *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers and intensity of a four-bar pattern
	section struct {
		padVol, arpStep, arpVol, pluckStep, pluckVol, bassStep, bassVol, drumStyle, leadVol int
		phrase [][]hit
		echo, fill bool
	}
)

// channels, in the order they appear in the tracker
const (
	chLead = iota
	chEcho
	chArp
	chPluck
	chBass
	chPadRoot
	chPadThird
	chPadFifth
	chPadNinth
	chKick
	chSnare
	chHat
	chOpenHat
	chFx
)

const (
	rows = 64
	// Six ticks per row at 138 BPM gives a sixteenth-note row and a 1.74-second bar
	speed = 6
	tempo = 138
)

var (
	// A wide saw lead, tuned to C-4
	leadRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.23).Saw(262.4, 0.23).Phase(0.5).Square(recipe.Note(256, "C-3"), 0.07).Duty(0.25).Sine(recipe.Note(256, "C-5"), 0.04)
	// A bright, short pulse for the sixteenth-note arpeggio
	arpRecipe = recipe.New(512).Square(recipe.Note(512, "C-4"), 0.19).Duty(0.25).Sine(recipe.Note(512, "C-5"), 0.06).Sine(1_046.875, 0.025)
	// A soft mallet for the offbeat chord answer
	pluckRecipe = recipe.New(2_048).Triangle(recipe.Note(2_048, "C-4"), 0.20).Saw(recipe.Note(2_048, "C-4"), 0.09).Sine(recipe.Note(2_048, "C-5"), 0.05)
	// A detuned saw bass with a sine fundamental
	bassRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.20).Saw(262.2, 0.13).Phase(0.5).Sine(recipe.Note(256, "C-3"), 0.20)
	// A wide, restrained pad; its four notes are spread across four channels
	padRecipe = recipe.New(512).Saw(recipe.Note(512, "C-4"), 0.11).Saw(262.4, 0.11).Phase(0.5).Triangle(recipe.Note(512, "C-3"), 0.09).Sine(recipe.Note(512, "C-2"), 0.05)
	// A deep kick with a short click, played at C-2
	kickRecipe = recipe.New(2_000).Sine(220, 0.72).Sine(440, 0.18).Noise(4_000, 0.035)
	// A broad noise clap with a little tonal body
	snareRecipe = recipe.New(2_400).Noise(1_200, 0.50).Noise(3_600, 0.18).Triangle(185, 0.12)
	// A short closed hat
	hatRecipe = recipe.New(500).Noise(1, 0.36).Square(4_100, 0.035)
	// A longer open hat for the offbeats
	openHatRecipe = recipe.New(1_800).Noise(1, 0.34).Square(3_800, 0.03)
	// A long bright crash
	crashRecipe = recipe.New(8_000).Noise(1_000, 0.40).Noise(3_000, 0.22)
	// A filtered-noise swell, long enough to run across a whole build without looping
	riserRecipe = recipe.New(60_000).Noise(1_500, 0.32).Noise(3_500, 0.10)
	progression = []chordBar{
		{
			name: "F#m9",
			root: "F#2",
			fifth: "C#3",
			octave: "F#3",
			pad: {"F#3", "A-3", "C#4", "G#4"},
			arp: {
				"F#3",
				"A-3",
				"C#4",
				"G#4",
				"C#4",
				"A-3",
				"F#3",
				"C#4",
				"F#3",
				"A-3",
				"C#4",
				"G#4",
				"A-4",
				"G#4",
				"C#4",
				"A-3",
			},
			pluck: {"F#4", "C#5", "A-4", "G#4", "F#4", "C#5", "A-4", "C#5"},
		},
		{
			name: "Dmaj9",
			root: "D-2",
			fifth: "A-2",
			octave: "D-3",
			pad: {"D-3", "F#3", "A-3", "E-4"},
			arp: {
				"D-3",
				"F#3",
				"A-3",
				"E-4",
				"A-3",
				"F#3",
				"D-3",
				"A-3",
				"D-3",
				"F#3",
				"A-3",
				"E-4",
				"F#4",
				"E-4",
				"A-3",
				"F#3",
			},
			pluck: {"D-4", "A-4", "F#4", "E-4", "D-4", "A-4", "F#4", "A-4"},
		},
		{
			name: "Aadd9",
			root: "A-2",
			fifth: "E-3",
			octave: "A-3",
			pad: {"A-3", "C#4", "E-4", "B-4"},
			arp: {
				"A-3",
				"C#4",
				"E-4",
				"B-4",
				"E-4",
				"C#4",
				"A-3",
				"E-4",
				"A-3",
				"C#4",
				"E-4",
				"B-4",
				"C#5",
				"B-4",
				"E-4",
				"C#4",
			},
			pluck: {"A-4", "E-5", "C#5", "B-4", "A-4", "E-5", "C#5", "E-5"},
		},
		{
			name: "Eadd9",
			root: "E-2",
			fifth: "B-2",
			octave: "E-3",
			pad: {"E-3", "G#3", "B-3", "F#4"},
			arp: {
				"E-3",
				"G#3",
				"B-3",
				"F#4",
				"B-3",
				"G#3",
				"E-3",
				"B-3",
				"E-3",
				"G#3",
				"B-3",
				"F#4",
				"G#4",
				"F#4",
				"B-3",
				"G#3",
			},
			pluck: {"E-4", "B-4", "G#4", "F#4", "E-4", "B-4", "G#4", "B-4"},
		},
	}
	// The bridge turns the loop around: D - A - E - F#m
	bridgeProgression = []chordBar{progression[1], progression[2], progression[3], progression[0]}
	// hookA is the main melody; hookB is its higher, more open answer
	hookA = [][]hit{
		{
			{
				row: 0,
				note: "F#5",
			},
			{
				row: 2,
				note: "A-5",
			},
			{
				row: 3,
				note: "G#5",
			},
			{
				row: 4,
				note: "F#5",
			},
			{
				row: 6,
				note: "E-5",
			},
			{
				row: 8,
				note: "C#5",
			},
			{
				row: 10,
				note: "E-5",
			},
			{
				row: 12,
				note: "F#5",
			},
			{
				row: 14,
				note: "G#5",
			},
		},
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 2,
				note: "F#5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 6,
				note: "F#5",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 10,
				note: "B-5",
			},
			{
				row: 12,
				note: "A-5",
			},
			{
				row: 14,
				note: "F#5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 2,
				note: "G#5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 6,
				note: "B-5",
			},
			{
				row: 8,
				note: "C#6",
			},
			{
				row: 10,
				note: "B-5",
			},
			{
				row: 12,
				note: "A-5",
			},
			{
				row: 14,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "G#5",
			},
			{
				row: 2,
				note: "B-5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 6,
				note: "G#5",
			},
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 10,
				note: "E-5",
			},
			{
				row: 12,
				note: "B-4",
			},
			{
				row: 14,
				note: "G#4",
			},
		},
	}
	hookB = [][]hit{
		{
			{
				row: 0,
				note: "C#6",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 6,
				note: "G#5",
			},
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "D-6",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 10,
				note: "E-5",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 8,
				note: "C#6",
			},
			{
				row: 12,
				note: "B-5",
			},
			{
				row: 14,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "B-5",
			},
			{
				row: 4,
				note: "G#5",
			},
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 12,
				note: "E-5",
			},
			{
				row: 14,
				note: "B-4",
			},
		},
	}
	verseLead = [][]hit{
		{
			{
				row: 0,
				note: "C#5",
			},
			{
				row: 4,
				note: "A-4",
			},
			{
				row: 8,
				note: "C#5",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 6,
				note: "F#5",
			},
			{
				row: 10,
				note: "E-5",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "C#5",
			},
			{
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "G#4",
			},
			{
				row: 4,
				note: "B-4",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
	}
	introLead = [][]hit{
		{},
		{
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 12,
				note: "G#5",
			},
		},
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 8,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "F#5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "C#5",
			},
		},
	}
	bridgeLead = [][]hit{
		{
			{
				row: 0,
				note: "F#5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 8,
				note: "B-5",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "G#5",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 12,
				note: "B-5",
			},
		},
		{
			{
				row: 0,
				note: "B-5",
			},
			{
				row: 6,
				note: "G#5",
			},
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "C#5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 8,
				note: "F#5",
			},
			{
				row: 14,
				note: "C#5",
			},
		},
	}
)

// at returns the row at offset r within bar b
// withVol returns a volume-column option, omitted when zero, followed by extra
// arp plays the bar's arpeggio at the requested step
func (w pattern) arp(b int, cb chordBar, step, vol int) {
	if vol == 0 {
		return
	}

	for i, r := 0, 0; i < len(cb.arp); i, r = i+1, r+step {
		if r >= song.RowsPerBar {
			break
		}

		pan := 0x50

		if i%2 == 1 {
			pan = 0xb0
		}

		w.p.Hit(song.At(b, r), chArp, cb.arp[i], w.k.arp, song.VolOpts(vol, song.Pan(pan))...)
	}
}

// bass plays rolling sixteenths, offbeat eighths or quarter-note roots
func (w pattern) bass(b int, cb chordBar, step, vol int) {
	if vol == 0 {
		return
	}

	for r := 0; r < song.RowsPerBar; r += step {
		note := cb.root

		switch r % 16 {
		case 3, 15:
			note = cb.octave
		case 6, 14:
			note = cb.fifth
		}

		cellVol := vol

		// Make room for each kick without needing a sidechain effect
		if r%4 == 0 {
			cellVol -= 0x0c
		}

		w.p.Hit(song.At(b, r), chBass, note, w.k.bass, song.VolOpts(cellVol)...)
	}
}

// crash puts a crash at the top of a bar
func (w pattern) crash(b, vol int) {
	if vol != 0 {
		w.p.Hit(song.At(b, 0), chFx, "C-4", w.k.crash, song.VolOpts(vol)...)
	}
}

// drums plays the four-on-the-floor groove; style 1 is soft, 2 is full and 3 builds
func (w pattern) drums(b, style int) {
	if style == 0 {
		return
	}

	for _, r := range []int{0, 4, 8, 12} {
		vol := 0x38

		if style == 2 {
			vol = 0x44
		}

		if r == 0 {
			vol += 0x08
		}

		w.p.Hit(song.At(b, r), chKick, "C-2", w.k.kick, song.VolOpts(vol)...)
	}

	if style >= 2 {
		w.p.Hit(song.At(b, 4), chSnare, "C-4", w.k.snare, song.VolOpts(0x48)...)
		w.p.Hit(song.At(b, 12), chSnare, "C-4", w.k.snare, song.VolOpts(0x48)...)
	}

	if openRows := []int{}; style == 2 {
		openRows = []int{2, 6, 10, 14}

		for _, r := range openRows {
			w.p.Hit(song.At(b, r), chOpenHat, "C-5", w.k.openHat, song.VolOpts(0x28, song.Pan(0xd0))...)
		}
	}

	step := 4

	if style >= 2 {
		step = 2
	}

	if style == 2 && b%2 == 1 {
		step = 1
	}

	for i, r := 0, 0; r < song.RowsPerBar; i, r = i+1, r+step {
		if r == 2 || r == 6 || r == 10 || r == 14 {
			if style == 2 {
				continue
			}
		}

		vol := 0x20

		if r%4 == 0 {
			vol = 0x2c
		}

		pan := 0x50

		if i%2 == 1 {
			pan = 0xb0
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol, song.Pan(pan))...)
	}

	if style == 3 {
		for i, r := range []int{8, 10, 12, 13, 14, 15} {
			w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x24+i*5)...)
		}
	}
}

// fill plays a snare run at the end of the last bar, keeping the backbeat on row 12
func (w pattern) fill(b int) {
	for i, r := range []int{12, 13, 14, 15} {
		vol := 0x48

		if i > 0 {
			vol = 0x30 + i*8
		}

		w.p.Hit(song.At(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(vol)...)
	}
}

// melody plays a phrase with a quiet dotted-eighth echo on the opposite side
func (w pattern) melody(b int, phrase []hit, vol int, echo bool) {
	if vol == 0 {
		return
	}

	for i, h := range phrase {
		w.p.Hit(song.At(b, h.row), chLead, h.note, w.k.lead, song.VolOpts(vol, song.Vibrato(5, 2))...)

		off := song.RowsPerBar - 1

		if i+1 < len(phrase) {
			off = phrase[i+1].row - 1
		}

		if off > h.row {
			w.p.Hit(song.At(b, off), chLead, "###", nil)
		}

		if !echo {
			continue
		}

		if echoRow := h.row + 3; echoRow < song.RowsPerBar {
			w.p.Hit(song.At(b, echoRow), chEcho, h.note, w.k.lead, song.VolOpts(vol-0x14, song.Pan(0xd0))...)
		}

		if off+3 > h.row+3 && off+3 < song.RowsPerBar {
			w.p.Hit(song.At(b, off+3), chEcho, "###", nil)
		}
	}

	if echo {
		w.p.Hit(song.At(b, song.RowsPerBar-1), chEcho, "###", nil)
	}
}

// pads holds the four-note voicing across the pad channels
func (w pattern) pads(b int, cb chordBar, vol int) {
	if vol == 0 {
		return
	}

	pans := [4]int{0x30, 0x58, 0xa8, 0xd8}

	for i, note := range cb.pad {
		w.p.Hit(song.At(b, 0), chPadRoot+i, note, w.k.pad, song.VolOpts(vol, song.Pan(pans[i]))...)
	}
}

// pluck plays the chord answer in eighths or quarters
func (w pattern) pluck(b int, cb chordBar, step, vol int) {
	if vol == 0 {
		return
	}

	for i, r := 0, 0; i < len(cb.pluck); i, r = i+1, r+step {
		if r >= song.RowsPerBar {
			break
		}

		pan := 0x70

		if i%2 == 1 {
			pan = 0xc0
		}

		w.p.Hit(song.At(b, r), chPluck, cb.pluck[i], w.k.pluck, song.VolOpts(vol, song.Pan(pan))...)
	}
}

func breakdown(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x2c)
		w.arp(b, cb, 2, 0x24)
		w.pluck(b, cb, 4, 0x20)
		w.bass(b, cb, 4, 0x2c)
		w.melody(b, verseLead[b], 0x3c, b >= 2)

		if b >= 2 {
			w.drums(b, 1)
		}
	}

	w.crash(0, 0x28)

	for i, vol := range []int{0x20, 0x28, 0x30, 0x38} {
		w.p.Hit(song.At(3, 12+i), chSnare, "C-4", k.snare, song.VolOpts(vol)...)
	}

	return w.p
}

func intro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x20)
		w.pluck(b, cb, 4, 0x1c)
		w.melody(b, introLead[b], 0x34, false)
		// Leave the first bar to the pad and mallet, then add the arpeggio
		if b > 0 {
			w.arp(b, cb, 2, 0x20)
		}
	}

	w.crash(0, 0x20)
	// The bass and beat arrive one layer at a time
	w.bass(2, progression[2], 4, 0x24)
	w.bass(3, progression[3], 4, 0x28)
	w.drums(2, 1)
	w.drums(3, 1)

	return w.p
}

func outro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x28)
		w.arp(b, cb, 2, 0x24)
		w.pluck(b, cb, 4, 0x24)
		w.melody(b, verseLead[b], 0x3c, b == 0)

		if b < 2 {
			w.bass(b, cb, 4, 0x30)
			w.drums(b, 1)
		}
	}

	// End on the home chord and let the pads ring out
	cb := progression[0]

	w.pads(3, cb, 0x30)
	w.bass(3, cb, 4, 0x34)
	w.arp(3, cb, 2, 0x20)
	w.pluck(3, cb, 4, 0x24)
	w.melody(3, []hit{
		{
			row: 0,
			note: "F#5",
		},
		{
			row: 8,
			note: "C#6",
		},
		{
			row: 12,
			note: "F#5",
		},
	}, 0x40, false)
	w.crash(3, 0x38)

	for _, ch := range []int{chLead, chEcho, chArp, chPluck, chBass, chPadRoot, chPadThird, chPadFifth, chPadNinth} {
		w.p.Hit(rows-2, ch, "###", nil)
	}

	return w.p
}

// arrange lays down the shared layers of a section over its progression
func (p pattern) arrange(sec section, chords []chordBar) {
	for b, cb := range chords {
		p.pads(b, cb, sec.padVol)
		p.arp(b, cb, sec.arpStep, sec.arpVol)
		p.pluck(b, cb, sec.pluckStep, sec.pluckVol)
		p.bass(b, cb, sec.bassStep, sec.bassVol)
		p.drums(b, sec.drumStyle)

		if sec.phrase != nil {
			p.melody(b, sec.phrase[b], sec.leadVol, sec.echo)
		}
	}

	if sec.fill {
		p.fill(3)
	}
}

func bridge(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x2c,
		arpStep: 1,
		arpVol: 0x30,
		pluckStep: 4,
		pluckVol: 0x2c,
		bassStep: 2,
		bassVol: 0x34,
		drumStyle: 2,
		leadVol: 0x44,
		phrase: bridgeLead,
		echo: true,
		fill: true,
	}, bridgeProgression)
	w.crash(0, 0x38)
	w.crash(2, 0x2c)

	return w.p
}

func drop(s *song.Song, k *kit, answer, final bool) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}
	phrase := hookA

	if answer {
		phrase = hookB
	}

	sec := section{
		padVol: 0x2c,
		arpStep: 1,
		arpVol: 0x30,
		pluckStep: 2,
		pluckVol: 0x30,
		bassStep: 1,
		bassVol: 0x3c,
		drumStyle: 2,
		leadVol: 0x48,
		phrase: phrase,
		echo: true,
		fill: true,
	}

	if answer {
		sec.pluckStep = 4
		sec.pluckVol = 0x2c
	}

	if final {
		sec.padVol = 0x30
		sec.arpVol = 0x34
		sec.bassVol = 0x40
		sec.leadVol = 0x4c
	}

	w.arrange(sec, progression)
	w.crash(0, 0x38)
	// Syncopated kicks give each drop a different answer before the fill
	for b, r := range []int{14, 10, 14} {
		w.p.Hit(song.At(b+1, r), chKick, "C-2", k.kick, song.VolOpts(0x30)...)
	}

	if !answer {
		w.crash(2, 0x28)
	}

	return w.p
}

func groove(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x24,
		arpStep: 2,
		arpVol: 0x28,
		pluckStep: 2,
		pluckVol: 0x28,
		bassStep: 2,
		bassVol: 0x34,
		drumStyle: 2,
		leadVol: 0x3c,
		phrase: verseLead,
	}, progression)
	w.crash(0, 0x2c)

	return w.p
}

func introTwo(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x24,
		arpStep: 1,
		arpVol: 0x24,
		pluckStep: 2,
		pluckVol: 0x24,
		bassStep: 2,
		bassVol: 0x30,
		drumStyle: 1,
		leadVol: 0x38,
		phrase: verseLead,
	}, progression)
	w.crash(0, 0x2c)

	return w.p
}

// riser swells across the pattern, then stops before the drop
func (w pattern) riser() {
	w.p.Hit(0, chFx, "C-4", w.k.riser, song.VolOpts(0x18)...)
	w.p.Hit(rows-1, chFx, "###", nil)
}

func build(s *song.Song, k *kit, final bool) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x28)
		w.bass(b, cb, []int{4, 4, 2, 1}[b], 0x30+b*2)

		arpStep := 2

		if b >= 2 {
			arpStep = 1
		}

		w.arp(b, cb, arpStep, 0x24+b*2)
		w.pluck(b, cb, 2, 0x20+b*2)

		if b == 3 {
			w.drums(b, 3)
		} else {
			w.drums(b, 2)
		}
	}

	w.riser()
	w.crash(0, 0x28)

	if final {
		w.melody(2, hookA[2][:5], 0x3c, false)
		w.melody(3, hookA[3][:4], 0x44, false)
	} else {
		w.melody(3, hookA[0][:4], 0x38, false)
	}

	return w.p
}

func main() {
	s := song.New("afterglow", "Step 5", 14)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument({
			Name: "saw lead",
			Builder: leadRecipe,
			OffCycle: true,
			Loop: true,
			Volume: 34,
			Pan: 96,
			Envelope: song.Points(0, 0, 1, 64),
			Fadeout: 512,
		}),
		arp: s.Instrument({
			Name: "arp",
			Builder: arpRecipe,
			Volume: 34,
			Pan: 128,
			Envelope: song.Points(0, 64, 5, 0),
		}),
		pluck: s.Instrument({
			Name: "pluck",
			Builder: pluckRecipe,
			Volume: 32,
			Pan: 176,
			Envelope: song.Points(0, 64, 10, 0),
			Fadeout: 512,
		}),
		bass: s.Instrument({
			Name: "rolling bass",
			Builder: bassRecipe,
			OffCycle: true,
			Loop: true,
			Volume: 44,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		pad: s.Instrument({
			Name: "wide pad",
			Builder: padRecipe,
			OffCycle: true,
			Loop: true,
			Volume: 26,
			Pan: 128,
			Envelope: song.Points(0, 0, 20, 64),
			Fadeout: 1_024,
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 58,
			Pan: 128,
			Envelope: song.Points(0, 64, 14, 0),
		}),
		snare: s.Instrument({
			Name: "clap",
			Builder: snareRecipe,
			Volume: 42,
			Pan: 136,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument({
			Name: "closed hat",
			Builder: hatRecipe,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 64, 3, 0),
		}),
		openHat: s.Instrument({
			Name: "open hat",
			Builder: openHatRecipe,
			Volume: 26,
			Pan: 208,
			Envelope: song.Points(0, 64, 14, 0),
		}),
		crash: s.Instrument({
			Name: "crash",
			Builder: crashRecipe,
			Volume: 26,
			Pan: 128,
			Envelope: song.Points(0, 64, 64, 0),
		}),
		riser: s.Instrument({
			Name: "riser",
			Builder: riserRecipe,
			Volume: 22,
			Pan: 128,
			Envelope: song.Points(0, 0, 384, 64),
			Fadeout: 256,
		}),
	}
	introP := intro(s, k)
	introTwoP := introTwo(s, k)
	grooveP := groove(s, k)
	buildP := build(s, k, false)
	dropP := drop(s, k, false, false)
	answerP := drop(s, k, true, false)
	breakP := breakdown(s, k)
	bridgeP := bridge(s, k)
	finalBuildP := build(s, k, true)
	finalDropP := drop(s, k, false, true)
	outroP := outro(s, k)

	s.Play(introP, introTwoP, grooveP, buildP, dropP, answerP, breakP, buildP, dropP, answerP, bridgeP, finalBuildP, finalDropP, finalDropP, answerP, finalDropP, outroP)
	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
