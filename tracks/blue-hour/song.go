// Command blue-hour writes "blue hour", a drum-and-bass track, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/blue-hour, or with tracker build.
package main

import (
	"log"
	"slices"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
)

type (
	// section builds a four-bar pattern: the parts list says which arrangement to use
	section struct {
		padVol, arpStep, arpVol, reeseVol, subVol, drumStyle, leadVol int
		phrase [][]hit
		harmonise, roll, crashes, fill bool
	}

	// chordBar is one bar of Dm - A# - F - C: the arp runs in sixteenths, and bass gives the eighth-note reese pattern for the bar
	chordBar struct {
		chord, root string
		padOct int
		bass [8]string
		arp [16]string
	}

	// hit is a melody note at a row within the bar
	hit struct {
		row int
		note string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		lead, harm, arp, reese, sub, pad, kick, snare, hat, openHat, crash, tom, riser *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}
)

// channels, in the order they appear in the tracker
const (
	chLead = iota
	chHarm
	chArp
	chReese
	chSub
	chPadLo
	chPadMid
	chPadHi
	chKick
	chSnare
	chHat
	chFx
)

const (
	rows = 64
	// speed 6 at 172 BPM gives a row of about 0.087 s and a bar of 1.4 s
	speed = 6
	tempo = 172
)

var (
	// bright sixteenth-note pluck, tuned to C-4
	arpRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.3).Duty(0.25).Sine(1_046.875, 0.06)
	// long bright crash
	crashRecipe = recipe.New(8_000).Noise(1_000, 1).Noise(3_000, 0.5)
	// soft harmony pad, tuned to C-4
	harmRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.22).Sine(recipe.Note(256, "C-3"), 0.1)
	// short tight hat
	hatRecipe = recipe.New(400).Noise(3_500, 1)
	// punchy low kick, tuned to C-4 so C-2 lands around 55 Hz
	kickRecipe = recipe.New(1_600).Sine(220, 1).Sine(440, 0.25)
	// singing saw lead, tuned to C-4
	leadRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.35).Square(recipe.Note(256, "C-4"), 0.2).Duty(0.25).Sine(recipe.Note(256, "C-5"), 0.08)
	// open hat for the offbeats
	openHatRecipe = recipe.New(1_600).Noise(3_000, 1)
	// warm sustained pad, tuned to C-4
	padRecipe = recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.3).Saw(recipe.Note(512, "C-3"), 0.1)
	// detuned reese bass with a sine sub, tuned to C-4
	reeseRecipe = recipe.New(512).Saw(recipe.Note(512, "C-4"), 0.35).Saw(262.9, 0.35).Phase(0.5).Sine(recipe.Note(512, "C-3"), 0.25)
	// filtered-noise swell for the build
	riserRecipe = recipe.New(6_000).Noise(1_500, 1).Sine(recipe.Note(6_000, "G-4"), 0.12)
	// snappy snare with a little body
	snareRecipe = recipe.New(2_000).Noise(1_000, 1).Triangle(185, 0.35)
	// round sub bass, tuned to C-4
	subRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.45).Triangle(recipe.Note(256, "C-3"), 0.1)
	// low tom for fills
	tomRecipe = recipe.New(1_200).Sine(110, 1).Sine(165, 0.3)
	progression = []chordBar{
		{
			chord: "Dm",
			root: "D-2",
			padOct: 3,
			bass: {"D-2", "D-2", "D-3", "D-2", "A-2", "D-2", "D-2", "A-2"},
			arp: {
				"D-4",
				"F-4",
				"A-4",
				"D-5",
				"A-4",
				"F-4",
				"D-4",
				"F-4",
				"A-4",
				"D-5",
				"F-5",
				"D-5",
				"A-4",
				"F-4",
				"D-4",
				"A-3",
			},
		},
		{
			chord: "A#",
			root: "A#1",
			padOct: 2,
			bass: {"A#1", "A#1", "A#2", "A#1", "F-2", "A#1", "A#1", "F-2"},
			arp: {
				"A#3",
				"D-4",
				"F-4",
				"A#4",
				"F-4",
				"D-4",
				"A#3",
				"D-4",
				"F-4",
				"A#4",
				"D-5",
				"A#4",
				"F-4",
				"D-4",
				"A#3",
				"F-3",
			},
		},
		{
			chord: "F",
			root: "F-2",
			padOct: 3,
			bass: {"F-2", "F-2", "F-3", "F-2", "C-3", "F-2", "F-2", "C-3"},
			arp: {
				"F-3",
				"A-3",
				"C-4",
				"F-4",
				"C-4",
				"A-3",
				"F-3",
				"A-3",
				"C-4",
				"F-4",
				"A-4",
				"F-4",
				"C-4",
				"A-3",
				"F-3",
				"C-3",
			},
		},
		{
			chord: "C",
			root: "C-2",
			padOct: 3,
			bass: {"C-2", "C-2", "C-3", "C-2", "G-2", "C-2", "C-2", "G-2"},
			arp: {
				"C-4",
				"E-4",
				"G-4",
				"C-5",
				"G-4",
				"E-4",
				"C-4",
				"E-4",
				"G-4",
				"C-5",
				"E-5",
				"C-5",
				"G-4",
				"E-4",
				"C-4",
				"G-3",
			},
		},
	}
	// hookA is the main hook, hookB its higher answer, verse and bridge are quieter
	hookA = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 2,
				note: "A-4",
			},
			{
				row: 4,
				note: "C-5",
			},
			{
				row: 6,
				note: "D-5",
			},
			{
				row: 8,
				note: "F-5",
			},
			{
				row: 10,
				note: "E-5",
			},
			{
				row: 12,
				note: "D-5",
			},
			{
				row: 14,
				note: "A-4",
			},
		},
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 2,
				note: "D-5",
			},
			{
				row: 4,
				note: "F-5",
			},
			{
				row: 6,
				note: "D-5",
			},
			{
				row: 8,
				note: "A#4",
			},
			{
				row: 10,
				note: "C-5",
			},
			{
				row: 12,
				note: "D-5",
			},
			{
				row: 14,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 2,
				note: "C-5",
			},
			{
				row: 4,
				note: "F-5",
			},
			{
				row: 6,
				note: "E-5",
			},
			{
				row: 8,
				note: "C-5",
			},
			{
				row: 10,
				note: "A-4",
			},
			{
				row: 12,
				note: "G-4",
			},
			{
				row: 14,
				note: "A-4",
			},
		},
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 4,
				note: "C-5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "D-5",
			},
			{
				row: 14,
				note: "###",
			},
		},
	}
	hookB = [][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 3,
				note: "F-5",
			},
			{
				row: 6,
				note: "A-5",
			},
			{
				row: 9,
				note: "F-5",
			},
			{
				row: 12,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 3,
				note: "A#5",
			},
			{
				row: 6,
				note: "D-5",
			},
			{
				row: 9,
				note: "A#4",
			},
			{
				row: 12,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
			},
			{
				row: 3,
				note: "F-5",
			},
			{
				row: 6,
				note: "A-5",
			},
			{
				row: 9,
				note: "G-5",
			},
			{
				row: 12,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 3,
				note: "G-5",
			},
			{
				row: 6,
				note: "C-6",
			},
			{
				row: 9,
				note: "G-4",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
	}
	verse = [][]hit{
		{
			{
				row: 0,
				note: "D-4",
			},
			{
				row: 4,
				note: "F-4",
			},
			{
				row: 8,
				note: "A-4",
			},
			{
				row: 12,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "A#3",
			},
			{
				row: 4,
				note: "D-4",
			},
			{
				row: 8,
				note: "F-4",
			},
			{
				row: 12,
				note: "D-4",
			},
		},
		{
			{
				row: 0,
				note: "C-4",
			},
			{
				row: 4,
				note: "F-4",
			},
			{
				row: 8,
				note: "A-4",
			},
			{
				row: 12,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "G-3",
			},
			{
				row: 4,
				note: "C-4",
			},
			{
				row: 8,
				note: "E-4",
			},
			{
				row: 12,
				note: "G-4",
			},
		},
	}
	bridge = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 8,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 8,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
			},
			{
				row: 8,
				note: "A-4",
			},
		},
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 8,
				note: "E-4",
			},
		},
	}
)

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// at returns the row at offset r within bar b
// harmony returns the chord tone a fourth below note, so the harmony always fits the chord
func harmony(note string, cb chordBar) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	best, dist := "", 99

	for _, tone := range song.Triad(cb.chord, cb.padOct+2) {
		t, err := types.ParseNote(tone)
		if err != nil {
			panic(err)
		}

		for _, shift := range []int{-12, 0, 12, 24} {
			v := int(t) + shift
			if v < 1 || v > 96 {
				continue
			}

			if d := abs(int(n) - v - 5); d < dist {
				best, dist = types.Note(v).String(), d
			}
		}
	}

	return best
}

// withVol returns the options for a volume column value, left out when zero, followed by extra
// arp plays the bar's arpeggio, in eighths when step is 2 and sixteenths when it is 1
func (w pattern) arp(b int, cb chordBar, step, vol int) {
	for i, r := 0, 0; i < len(cb.arp); i, r = i+1, r+step {
		if r >= song.RowsPerBar {
			break
		}

		w.p.Hit(song.At(b, r), chArp, cb.arp[i], w.k.arp, song.VolOpts(vol)...)
	}
}

// bass plays the reese and sub for a bar: short in the verse, rolling in the drops
func (w pattern) bass(b int, cb chordBar, roll bool, vol int) {
	if roll {
		for i, note := range cb.bass {
			w.p.Hit(song.At(b, i*2), chReese, note, w.k.reese, song.VolOpts(vol)...)
		}

		w.p.Hit(song.At(b, 14), chReese, cb.bass[2], w.k.reese, song.VolOpts(vol)...)

		return
	}

	w.p.Hit(song.At(b, 0), chReese, cb.root, w.k.reese, song.VolOpts(vol)...)
	w.p.Hit(song.At(b, 8), chReese, cb.root, w.k.reese, song.VolOpts(vol)...)
}

// crash puts a crash at the top of a bar
func (w pattern) crash(b, vol int) {
	w.p.Hit(song.At(b, 0), chFx, "C-4", w.k.crash, song.VolOpts(vol)...)
}

// drums plays the break for a bar: 0 is sparse, 1 a full break, 2 a drop and 3 half time
func (w pattern) drums(b, style int) {
	kicks := []int{0, 10}

	switch style {
	case 0:
		kicks = []int{0, 8}
	case 1:
		kicks = []int{0, 6, 10}
	case 2:
		kicks = []int{0, 6, 10, 14}
	}

	for _, r := range kicks {
		var vol int

		if r == 0 {
			vol = 0x50
		}

		w.p.Hit(song.At(b, r), chKick, "C-2", w.k.kick, song.VolOpts(vol)...)
	}
	// the backbeat sits on 4 and 12, with ghost snares in the drops
	w.p.Hit(song.At(b, 4), chSnare, "C-4", w.k.snare, song.VolOpts(0x50)...)
	w.p.Hit(song.At(b, 12), chSnare, "C-4", w.k.snare, song.VolOpts(0x50)...)

	if style == 2 || style == 3 {
		w.p.Hit(song.At(b, 7), chSnare, "C-4", w.k.snare, song.VolOpts(0x24)...)
		w.p.Hit(song.At(b, 15), chSnare, "C-4", w.k.snare, song.VolOpts(0x2c)...)
	}

	if style == 2 {
		w.p.Hit(song.At(b, 11), chSnare, "C-4", w.k.snare, song.VolOpts(0x28)...)
	}

	openRows := []int{}

	if style == 1 || style == 2 {
		openRows = []int{2, 6, 10, 14}

		for i, r := range openRows {
			pan := 0x30

			if i%2 == 1 {
				pan = 0xd0
			}

			w.p.Hit(song.At(b, r), chHat, "C-5", w.k.openHat, song.VolOpts(0x28, song.Pan(pan))...)
		}
	}

	step := 2

	if style == 2 {
		step = 1
	}

	for i, r := 0, 0; r < song.RowsPerBar; i, r = i+1, r+step {
		if slices.Contains(openRows, r) {
			continue
		}

		vol := 0x24

		if r%4 == 0 {
			vol = 0x34
		}

		pan := 0x40

		if i%2 == 1 {
			pan = 0xc0
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol, song.Pan(pan))...)
	}
}

// fill plays a tom run at the end of the last bar
func (w pattern) fill(b int) {
	for i, note := range []string{"C-3", "G-3", "C-4", "F-4"} {
		w.p.Hit(song.At(b, 12+i), chFx, note, w.k.tom, song.VolOpts(0x30+i*4)...)
	}
}

// melody plays a phrase with optional vibrato, doubling it a fourth below on the harmony channel
func (w pattern) melody(b int, phrase []hit, cb chordBar, ins *song.Instrument, vol int, harmonise bool, extra ...song.Opt) {
	for _, h := range phrase {
		if h.note == "###" {
			// note offs cut the phrase, and there is no harmony to double
			w.p.Hit(song.At(b, h.row), chLead, "###", nil)
			w.p.Hit(song.At(b, h.row), chHarm, "###", nil)

			continue
		}

		w.p.Hit(song.At(b, h.row), chLead, h.note, ins, song.VolOpts(vol, extra...)...)

		if harmonise {
			w.p.Hit(song.At(b, h.row), chHarm, harmony(h.note, cb), w.k.harm, song.VolOpts(vol-0x14)...)
		}
	}
}

// pads holds the triad for a bar across three channels
func (w pattern) pads(b int, cb chordBar, vol int) {
	for i, note := range song.Triad(cb.chord, cb.padOct) {
		w.p.Hit(song.At(b, 0), chPadLo+i, note, w.k.pad, song.VolOpts(vol, song.Pan(0x50+i*0x30))...)
	}
}

// sub plays the root underneath, held for most of the bar
func (w pattern) sub(b int, cb chordBar, vol int) {
	w.p.Hit(song.At(b, 0), chSub, cb.root, w.k.sub, song.VolOpts(vol)...)
	w.p.Hit(song.At(b, 8), chSub, cb.root, w.k.sub, song.VolOpts(vol)...)
}

func breakdown(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x28)
		w.sub(b, cb, 0x28)
		w.arp(b, cb, 2, 0x20)
		w.melody(b, bridge[b], cb, k.lead, 0x38, true, song.Vibrato(4, 4))

		for _, r := range []int{2, 6, 10, 14} {
			w.p.Hit(song.At(b, r), chHat, "C-5", k.hat, song.VolOpts(0x1c, song.Pan(0x40))...)
		}
	}

	w.crash(0, 0x28)
	w.fill(3)

	return w.p
}

func bridgePattern(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x2c)
		w.sub(b, cb, 0x30)
		w.arp(b, cb, 2, 0x24)
		w.melody(b, bridge[b], cb, k.lead, 0x40, true, song.Vibrato(5, 5))
		w.drums(b, 3)
	}

	w.crash(0, 0x34)
	w.crash(2, 0x28)

	return w.p
}

func build(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression {
		w.pads(b, cb, 0x24)
		w.sub(b, cb, 0x30)
		w.arp(b, cb, b/2+1, 0x24)

		for i, note := range cb.bass {
			vol := 0x24 + i*2

			w.p.Hit(song.At(b, i*2), chReese, note, k.reese, song.VolOpts(vol)...)
		}

		for i, r := range []int{4, 8, 10, 12, 13, 14, 15} {
			w.p.Hit(song.At(b, r), chSnare, "C-4", k.snare, song.VolOpts(0x20+i*4)...)
		}

		for i, r := 0, 0; r < song.RowsPerBar; i, r = i+1, r+1 {
			w.p.Hit(song.At(b, r), chHat, "C-5", k.hat, song.VolOpts(0x20+i, song.Pan(0x40+i*8))...)
		}
	}
	// a noise swell across all four bars, cut at the end so it does not bleed into the drop
	w.p.Hit(0, chFx, "C-4", k.riser, song.VolOpts(0x24)...)
	w.p.Hit(rows-1, chFx, "###", nil)

	for _, h := range hookA[0][:4] {
		w.p.Hit(h.row, chLead, h.note, k.lead, song.VolOpts(0x38, song.Vibrato(4, 4))...)
	}

	w.fill(3)

	return w.p
}

func outro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range progression[:2] {
		w.pads(b, cb, 0x24)
		w.sub(b, cb, 0x28)
		w.arp(b, cb, 2, 0x20)
		w.melody(b, verse[b], cb, k.lead, 0x30, false, song.Vibrato(4, 3))
		w.drums(b, 0)
	}

	// a quiet bar of F to let the last chord ring out
	cb := progression[2]

	w.pads(2, cb, 0x28)
	w.sub(2, cb, 0x30)

	for i, note := range song.Triad("Dm", 4) {
		w.p.Hit(song.At(3, 0), chPadLo+i, note, k.pad, song.VolOpts(0x30)...)
	}

	w.p.Hit(song.At(3, 0), chLead, "D-5", k.lead, song.VolOpts(0x44, song.Vibrato(4, 4))...)
	w.p.Hit(song.At(3, 0), chSub, "D-2", k.sub, song.VolOpts(0x30)...)
	w.crash(3, 0x40)
	w.fill(3)

	for _, ch := range []int{chLead, chHarm, chArp, chReese, chSub, chPadLo, chPadMid, chPadHi} {
		w.p.Hit(rows-1, ch, "###", nil)
	}

	return w.p
}

func (p pattern) arrange(sec section) {
	for b, cb := range progression {
		p.pads(b, cb, sec.padVol)
		p.sub(b, cb, sec.subVol)
		p.bass(b, cb, sec.roll, sec.reeseVol)
		p.arp(b, cb, sec.arpStep, sec.arpVol)
		p.drums(b, sec.drumStyle)

		if sec.phrase != nil {
			p.melody(b, sec.phrase[b], cb, p.k.lead, sec.leadVol, sec.harmonise)
		}

		if sec.crashes && (b == 0 || b == 2) {
			p.crash(b, 0x30)
		}
	}

	if sec.fill {
		p.fill(3)
	}
}

func drop(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x24,
		arpStep: 1,
		arpVol: 0x28,
		reeseVol: 0x38,
		subVol: 0x30,
		drumStyle: 2,
		leadVol: 0x44,
		phrase: hookA,
		harmonise: true,
		roll: true,
		crashes: true,
		fill: true,
	})

	return w.p
}

func dropAnswer(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x24,
		arpStep: 1,
		arpVol: 0x2c,
		reeseVol: 0x38,
		subVol: 0x30,
		drumStyle: 2,
		leadVol: 0x40,
		phrase: hookB,
		harmonise: true,
		roll: true,
		crashes: true,
		fill: true,
	})

	return w.p
}

func finalDrop(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x28,
		arpStep: 1,
		arpVol: 0x30,
		reeseVol: 0x40,
		subVol: 0x30,
		drumStyle: 2,
		leadVol: 0x4c,
		phrase: hookA,
		harmonise: true,
		roll: true,
		crashes: true,
		fill: true,
	})

	return w.p
}

func intro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x24,
		arpStep: 2,
		arpVol: 0x20,
		reeseVol: 0x20,
		subVol: 0x28,
		drumStyle: 0,
		leadVol: 0x30,
	})
	w.crash(0, 0x28)

	for _, h := range verse[2] {
		w.p.Hit(song.At(2, h.row), chLead, h.note, k.lead, song.VolOpts(0x34, song.Vibrato(4, 3))...)
	}

	for _, h := range verse[3] {
		w.p.Hit(song.At(3, h.row), chLead, h.note, k.lead, song.VolOpts(0x38, song.Vibrato(4, 3))...)
	}

	return w.p
}

func versePattern(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x20,
		arpStep: 2,
		arpVol: 0x24,
		reeseVol: 0x30,
		subVol: 0x2c,
		drumStyle: 1,
		leadVol: 0x34,
		phrase: verse,
		crashes: true,
	})

	return w.p
}

func verseTwo(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(section{
		padVol: 0x20,
		arpStep: 1,
		arpVol: 0x20,
		reeseVol: 0x34,
		subVol: 0x2c,
		drumStyle: 2,
		leadVol: 0x30,
		phrase: verse,
		harmonise: true,
		crashes: true,
	})

	return w.p
}

func main() {
	s := song.New("blue hour", "Hy4 Flash", 12)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument({
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 40,
			Pan: 150,
		}),
		harm: s.Instrument({
			Name: "harmony",
			Builder: harmRecipe,
			Loop: true,
			Volume: 32,
			Pan: 106,
			Fadeout: 512,
		}),
		arp: s.Instrument({
			Name: "arp",
			Builder: arpRecipe,
			Volume: 36,
			Pan: 170,
			Envelope: song.Points(0, 64, 7, 0),
		}),
		reese: s.Instrument({
			Name: "reese",
			Builder: reeseRecipe,
			OffCycle: true,
			Loop: true,
			Volume: 44,
			Pan: 128,
			Envelope: song.Points(0, 0, 3, 64),
		}),
		sub: s.Instrument({
			Name: "sub",
			Builder: subRecipe,
			Loop: true,
			Volume: 40,
			Pan: 128,
		}),
		pad: s.Instrument({
			Name: "pad",
			Builder: padRecipe,
			Loop: true,
			Volume: 32,
			Pan: 128,
			Envelope: song.Points(0, 0, 14, 64),
			Fadeout: 1_024,
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 56,
			Pan: 128,
			Envelope: song.Points(0, 64, 8, 0),
		}),
		snare: s.Instrument({
			Name: "snare",
			Builder: snareRecipe,
			Volume: 48,
			Pan: 136,
			Envelope: song.Points(0, 64, 12, 0),
		}),
		hat: s.Instrument({
			Name: "hat",
			Builder: hatRecipe,
			Volume: 34,
			Pan: 120,
			Envelope: song.Points(0, 64, 2, 0),
		}),
		openHat: s.Instrument({
			Name: "open hat",
			Builder: openHatRecipe,
			Volume: 30,
			Pan: 100,
			Envelope: song.Points(0, 64, 11, 0),
		}),
		crash: s.Instrument({
			Name: "crash",
			Builder: crashRecipe,
			Volume: 34,
			Pan: 128,
			Envelope: song.Points(0, 64, 40, 0),
		}),
		tom: s.Instrument({
			Name: "tom",
			Builder: tomRecipe,
			Volume: 44,
			Pan: 150,
			Envelope: song.Points(0, 64, 8, 0),
		}),
		riser: s.Instrument({
			Name: "riser",
			Builder: riserRecipe,
			Loop: true,
			Volume: 28,
			Pan: 128,
			Envelope: song.Points(0, 0, 380, 64),
			Fadeout: 256,
		}),
	}
	patterns := []*song.Pattern{
		intro(s, k),
		versePattern(s, k),
		build(s, k),
		drop(s, k),
		dropAnswer(s, k),
		breakdown(s, k),
		verseTwo(s, k),
		bridgePattern(s, k),
		finalDrop(s, k),
		outro(s, k),
	}

	for _, i := range []int{0, 0, 1, 1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 7, 8, 3, 4, 6, 9} {
		s.Play(patterns[i])
	}

	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
