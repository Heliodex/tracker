// Command midnight-coffee writes "midnight coffee", a lo-fi hip-hop track, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/midnight-coffee, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// chordBar is one bar of the loop: a jazzy voicing over a bass root
	chordBar struct {
		name string
		// lo and hi are the two low and two high notes of the Rhodes voicing
		lo, hi [2]string
		// bass is the root, plus the fifth and octave the bassline moves to
		bass, fifth, octave string
	}

	// hit is one note: a row within the bar, and the note name
	hit struct {
		row int
		note string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		lead, keys, bass, kick, snare, hat, openHat *song.Instrument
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
	chKeysLo
	chKeysHi
	chBass
	chKick
	chSnare
	chHat
)

const (
	rows = 64
	// swung 8ths behind a laid-back groove
	speed = 6
	tempo = 84
)

var (
	// soft sine lead for sleepy melodies, tuned to C-4
	leadRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.155).Sine(recipe.Note(256, "C-5"), 0.05)
	// dusty rhodes-ish keys, tuned to C-4
	keysRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.14).Sine(recipe.Note(256, "C-4"), 0.10).Sine(recipe.Note(256, "C-5"), 0.03)
	// round sub bass, tuned to C-4
	bassRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.22).Triangle(recipe.Note(256, "C-4"), 0.12)
	// soft lo-fi thump
	kickRecipe = recipe.New(2_000).Sine(55, 0.32).Sine(110, 0.07).Noise(3_000, 0.02)
	// dusty noise snare with a little body
	snareRecipe = recipe.New(3_000).Noise(1_500, 0.22).Triangle(185, 0.09)
	// short closed hat
	hatRecipe = recipe.New(800).Noise(1, 0.28).Square(4_100, 0.03)
	// open hat, longer tail
	openHatRecipe = recipe.New(2_000).Noise(1, 0.28).Square(4_100, 0.03)
	// the loop: Dm9 G13 Cmaj9 A7, a ii-V-I-VI in C with smooth voice leading
	loop = []chordBar{
		{
			name: "Dm9",
			lo: {"D-3", "F-3"},
			hi: {"C-4", "E-4"},
			bass: "D-2",
			fifth: "A-2",
			octave: "D-3",
		},
		{
			name: "G13",
			lo: {"D-3", "F-3"},
			hi: {"B-3", "E-4"},
			bass: "G-1",
			fifth: "D-2",
			octave: "G-2",
		},
		{
			name: "Cmaj9",
			lo: {"E-3", "G-3"},
			hi: {"B-3", "D-4"},
			bass: "C-2",
			fifth: "G-2",
			octave: "C-3",
		},
		{
			name: "A7",
			lo: {"C#3", "G-3"},
			hi: {"B-3", "E-4"},
			bass: "A-1",
			fifth: "E-2",
			octave: "A-2",
		},
	}
	verseLead = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 6,
				note: "C-5",
			},
			{
				row: 10,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 8,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 6,
				note: "D-5",
			},
			{
				row: 10,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "C#5",
			},
			{
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "A-4",
			},
		},
	}
	hookLead = [][]hit{
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 6,
				note: "C-5",
			},
			{
				row: 10,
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
				note: "B-4",
			},
			{
				row: 8,
				note: "D-5",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "G-5",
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
		{
			{
				row: 0,
				note: "C#5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 8,
				note: "E-5",
			},
			{
				row: 12,
				note: "B-4",
			},
		},
	}
	breakLead = [][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 8,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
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
				note: "B-4",
			},
		},
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 4,
				note: "B-4",
			},
			{
				row: 8,
				note: "C-5",
			},
			{
				row: 12,
				note: "B-4",
			},
		},
	}
	outroLead = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 6,
				note: "C-5",
			},
			{
				row: 10,
				note: "D-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
		},
		{},
		{},
	}
	verseBassMoves = map[int]string{0: "root", 7: "root", 10: "fifth"}
	hookBassMoves = map[int]string{0: "root", 3: "octave", 7: "root", 10: "fifth", 12: "octave"}
	breakBassMoves = map[int]string{0: "root", 10: "fifth"}
	verseKicks = []int{0, 7, 10}
	hookKicks = []int{0, 7, 10, 14}
)

// at returns the row at offset r within bar b
// rangeStep returns from, from+step, ... below to
// withVol returns the options for a volume column value, which is left out when zero, followed by extra
// bassline plays the bass movement for a bar: rows mapped to root, fifth or octave
func (w pattern) bassline(b int, cb chordBar, moves map[int]string, vol int) {
	for r, which := range moves {
		var note string

		switch which {
		case "root":
			note = cb.bass
		case "fifth":
			note = cb.fifth
		case "octave":
			note = cb.octave
		}

		w.p.Hit(song.At(b, r), chBass, note, w.k.bass, song.VolOpts(vol)...)
	}
}

// drums plays the boom-bap for a bar: laid-back kick, backbeat snare, swung hats
func (w pattern) drums(b int, kicks []int, ghost, hats bool) {
	for _, r := range kicks {
		w.p.Hit(song.At(b, r), chKick, "C-2", w.k.kick)
	}

	w.p.Hit(song.At(b, 4), chSnare, "C-4", w.k.snare, song.VolOpts(0x40)...)
	w.p.Hit(song.At(b, 12), chSnare, "C-4", w.k.snare, song.VolOpts(0x40)...)

	if ghost {
		w.p.Hit(song.At(b, 15), chSnare, "C-4", w.k.snare, song.VolOpts(0x18)...)
	}

	if !hats {
		return
	}

	// swung 8ths: offbeats pushed a row late, accents on the beats
	for i, r := range []int{0, 3, 4, 7, 8, 11, 12, 15} {
		vol := 0x20

		if r%4 == 0 {
			vol = 0x2c
		}

		pan := 0xd0

		if i%2 == 0 {
			pan = 0x30
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol, song.Pan(pan))...)
	}
}

// keys plays the Rhodes voicing for a bar, with a soft anticipation stab on the swung "and" of four
func (w pattern) keys(b int, cb chordBar, vol, stabVol int) {
	for _, note := range cb.lo {
		w.p.Hit(song.At(b, 0), chKeysLo, note, w.k.keys, song.VolOpts(vol, song.Pan(0x60))...)
	}

	for _, note := range cb.hi {
		w.p.Hit(song.At(b, 0), chKeysHi, note, w.k.keys, song.VolOpts(vol, song.Pan(0xa0))...)
	}

	if stabVol == 0 {
		return
	}

	for _, note := range cb.lo {
		w.p.Hit(song.At(b, 14), chKeysLo, note, w.k.keys, song.VolOpts(stabVol, song.Pan(0x60))...)
	}

	for _, note := range cb.hi {
		w.p.Hit(song.At(b, 14), chKeysHi, note, w.k.keys, song.VolOpts(stabVol, song.Pan(0xa0))...)
	}
}

// intro opens with keys alone, drums joining in the last bar
func intro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range loop {
		w.keys(b, cb, 0x34, 0)

		if b == 3 {
			w.drums(b, verseKicks, false, true)
		}
	}

	return w.p
}

// openHats breathes on the swung offbeats of the hook
func (w pattern) openHats(b int) {
	for i, r := range []int{7, 15} {
		pan := 0xd0

		if i%2 == 0 {
			pan = 0x30
		}

		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.openHat, song.VolOpts(0x28, song.Pan(pan))...)
	}
}

// play puts a list of hits on a channel, one per row within the bar they name
func (w pattern) play(ch, b int, hits []hit, ins *song.Instrument, vol int, extra ...song.Opt) {
	for _, h := range hits {
		w.p.Hit(song.At(b, h.row), ch, h.note, ins, song.VolOpts(vol, extra...)...)
	}
}

// breakdown strips back to keys and a soft lead, half-time drums joining halfway
func breakdown(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	// the hook's lead rings no further
	w.p.Hit(0, chLead, "###", nil)

	for b, cb := range loop {
		w.keys(b, cb, 0x34, 0)
		w.bassline(b, cb, breakBassMoves, 0x3c)
		w.play(chLead, b, breakLead[b], k.lead, 0x40)

		if b >= 2 {
			w.drums(b, verseKicks, false, b == 3)
		}
	}

	// a snare pickup back into the groove
	for i, vol := range []int{0x28, 0x34} {
		w.p.Hit(song.At(3, 14+i), chSnare, "C-4", k.snare, song.VolOpts(vol)...)
	}

	return w.p
}

// hook is the fullest section: busier bass and kick, open hats, singing lead
func hook(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range loop {
		w.keys(b, cb, 0x3c, 0x28)
		w.bassline(b, cb, hookBassMoves, 0x48)
		w.drums(b, hookKicks, true, true)
		w.openHats(b)
		w.play(chLead, b, hookLead[b], k.lead, 0x4c)
	}

	return w.p
}

// outro thins out to keys and a final held E, then stops
func outro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range loop[:2] {
		w.keys(b, cb, 0x34, 0)
		w.bassline(b, cb, breakBassMoves, 0x3c)
		w.play(chLead, b, outroLead[b], k.lead, 0x40)
		w.drums(b, verseKicks, false, b == 1)
	}

	// the last keys hit, held while everything else stops
	cb := loop[2]

	w.keys(2, cb, 0x30, 0)

	for _, ch := range []int{chLead, chBass, chKick, chSnare, chHat} {
		w.p.Hit(song.At(2, 0), ch, "###", nil)
	}

	for _, ch := range []int{chKeysLo, chKeysHi} {
		w.p.Hit(rows-2, ch, "###", nil)
	}

	return w.p
}

// verseA is the groove settling in: keys, bass and drums, no lead yet
func verseA(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range loop {
		w.keys(b, cb, 0x38, 0x24)
		w.bassline(b, cb, verseBassMoves, 0x44)
		w.drums(b, verseKicks, false, true)
	}

	return w.p
}

// verseB adds the sleepy lead line over the groove
func verseB(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range loop {
		w.keys(b, cb, 0x38, 0x24)
		w.bassline(b, cb, verseBassMoves, 0x44)
		w.drums(b, verseKicks, true, true)
		w.play(chLead, b, verseLead[b], k.lead, 0x48)
	}

	return w.p
}

// verseC keeps the hook's melody over the sparser verse groove
func verseC(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b, cb := range loop {
		w.keys(b, cb, 0x38, 0x24)
		w.bassline(b, cb, verseBassMoves, 0x44)
		w.drums(b, verseKicks, true, true)
		w.play(chLead, b, hookLead[b], k.lead, 0x40)
	}

	return w.p
}

func main() {
	s := song.New("midnight coffee", "Muse Spark 1.3", 7)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument({
			Name: "soft lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 48,
			Pan: 120,
			Envelope: song.Points(0, 0, 6, 64),
		}),
		keys: s.Instrument({
			Name: "rhodes",
			Builder: keysRecipe,
			Loop: true,
			Volume: 56,
			Pan: 128,
			Fadeout: 1_024,
		}),
		bass: s.Instrument({
			Name: "sub bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 60,
			Pan: 128,
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 60,
			Pan: 128,
			Envelope: song.Points(0, 64, 10, 0),
		}),
		snare: s.Instrument({
			Name: "snare",
			Builder: snareRecipe,
			Volume: 56,
			Pan: 136,
			Envelope: song.Points(0, 64, 14, 0),
		}),
		hat: s.Instrument({
			Name: "hat",
			Builder: hatRecipe,
			Volume: 32,
			Pan: 128,
			Envelope: song.Points(0, 64, 3, 0),
		}),
		openHat: s.Instrument({
			Name: "open hat",
			Builder: openHatRecipe,
			Volume: 30,
			Pan: 128,
			Envelope: song.Points(0, 64, 14, 0),
		}),
	}
	introP := intro(s, k)
	verseAP := verseA(s, k)
	verseBP := verseB(s, k)
	hookP := hook(s, k)
	breakP := breakdown(s, k)
	verseCP := verseC(s, k)
	outroP := outro(s, k)

	s.Play(introP, verseAP, verseBP, hookP, breakP, verseCP, hookP, outroP)
	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
