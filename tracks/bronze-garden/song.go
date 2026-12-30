// Command bronze-garden writes "bronze garden", a gamelan-inspired piece in a five-note pelog scale, as an XM module, song.xm, in this folder.
//
// The track has no drum kit and no electronic bass: it is built from struck bronze, a bamboo flute and hand drums. Two gangsa metallophones are tuned a few cents apart, as a gamelan's paired instruments are, so every interlocking figure shimmers. The form follows a Balinese gong cycle: a still suling opening, a slow entrance, then alternating gilak sections that grow faster and denser before the gongs close the piece. Every sample is synthesised here.
//
// Build it from anywhere inside the repository with go run ./tracks/bronze-garden, or with tracker build.
package main

import (
	"encoding/binary"
	"log"
	"math"
	"slices"
	"strings"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
	"github.com/Heliodex/tracker/wav"
)

type (
	// rng is a small deterministic random generator, so every build makes the same samples
	rng struct {
		state uint64
	}

	// partial is one inharmonic mode of a struck bronze bar or gong
	partial struct {
		ratio, amp, decay float64
	}

	// theme is eight bars of a melody, each bar sixteen rows of notes or rests
	theme [][]string

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		gong, kempur, kempyang, kemong, gangsaPolos, gangsaSangsih, jublag, jegogan, reyong, suling, trompong, kendang, ceng, kajar, air *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers and intensity of one eight-bar pattern
	section struct {
		theme theme
		tempo int
		roots []string
		jublag, polos, sangsih, reyong, suling, trompong, kendang, ceng, kajar, jegogan, air int
		dense, slowGongs bool
		kendangFrom, sulingFrom int
		fill, roll bool
	}
)

// channels, in the order they appear in the tracker
const (
	chGong = iota
	chKempur
	chKempyang
	chKemong
	chPolos
	chSangsih
	chJublag
	chJegogan
	chReyong
	chSuling
	chTrompong
	chKendang
	chCeng
	chKajar
	chAir
	chFX
	numChannels
)

const (
	// rows is a full section: eight bars of sixteen rows
	rows = 128
	// bars is the length of a theme, and of a gong cycle
	bars = 8
	// sixteenth-note rows at six ticks, as in the rest of the repository
	speed = 6
	// base is C-4
	base = 261.6255653005986
)

var (
	// rate is the rate at which C-4 plays
	rate = 8_363.0
	// c, d, f, g, a# is a rough twelve-tone stand-in for pelog
	scale = [12]bool{true, false, true, false, false, true, false, true, false, false, true, false}
	// themeA is the first dance figure; themeB is its rhythmic, lower answer
	themeA = theme{
		bar("C-5 . . . D-5 . C-5 . A#4 . C-5 . D-5 . F-5 ."),
		bar("G-5 . F-5 . D-5 . C-5 . D-5 . . . C-5 . . ."),
		bar("F-5 . . . G-5 . F-5 . D-5 . C-5 . A#4 . C-5 ."),
		bar("D-5 . F-5 . G-5 . . . F-5 . D-5 . C-5 . . ."),
		bar("C-5 . . . D-5 . F-5 . G-5 . A#5 . G-5 . F-5 ."),
		bar("D-5 . C-5 . D-5 . F-5 . G-5 . . . F-5 . D-5 ."),
		bar("C-5 . D-5 . F-5 . . . D-5 . C-5 . A#4 . . ."),
		bar("C-5 . . . . . . . . . . . . . . ."),
	}
	themeB = theme{
		bar("F-4 . F-4 . G-4 . A#4 . C-5 . A#4 . G-4 . F-4 ."),
		bar("D-4 . D-4 . F-4 . G-4 . A#4 . G-4 . F-4 . D-4 ."),
		bar("F-4 . G-4 . A#4 . C-5 . D-5 . C-5 . A#4 . G-4 ."),
		bar("A#4 . . . C-5 . D-5 . F-5 . D-5 . C-5 . A#4 ."),
		bar("C-5 . D-5 . F-5 . G-5 . A#5 . G-5 . F-5 . D-5 ."),
		bar("C-5 . A#4 . G-4 . F-4 . G-4 . A#4 . C-5 . D-5 ."),
		bar("F-5 . D-5 . C-5 . A#4 . G-4 . F-4 . D-4 . F-4 ."),
		bar("G-4 . F-4 . D-4 . F-4 . G-4 . A#4 . . . . ."),
	}
	// themeC climbs into the highest register for the last drops
	themeC = theme{
		bar("C-6 . A#5 . G-5 . F-5 . G-5 . A#5 . C-6 . D-6 ."),
		bar("C-6 . A#5 . G-5 . F-5 . D-5 . F-5 . G-5 . A#5 ."),
		bar("C-6 . D-6 . F-6 . D-6 . C-6 . A#5 . G-5 . F-5 ."),
		bar("G-5 . A#5 . C-6 . A#5 . G-5 . F-5 . D-5 . C-5 ."),
		bar("F-5 . G-5 . A#5 . C-6 . D-6 . C-6 . A#5 . G-5 ."),
		bar("A#5 . G-5 . F-5 . D-5 . F-5 . G-5 . A#5 . C-6 ."),
		bar("D-6 . C-6 . A#5 . G-5 . F-5 . D-5 . C-5 . . ."),
		bar("C-6 . . . . . . . . . . . . . . ."),
	}
	// themeD is the quiet suling line for the opening and the middle hush
	themeD = theme{
		bar("G-5 . . . F-5 . . . D-5 . . . C-5 . . ."),
		bar("D-5 . . . F-5 . . . G-5 . . . . . . ."),
		bar("A#5 . . . G-5 . . . F-5 . . . D-5 . . ."),
		bar("C-5 . . . . . . . D-5 . . . C-5 . . ."),
		bar("F-5 . . . G-5 . . . A#5 . . . G-5 . . ."),
		bar("F-5 . . . D-5 . . . C-5 . . . . . . ."),
		bar("A#4 . . . C-5 . . . D-5 . . . F-5 . . ."),
		bar("C-5 . . . . . . . . . . . . . . ."),
	}
	// themeH is the searching solo that interrupts the dance
	themeH = theme{
		bar("G-5 . . . A#5 . . . G-5 . . . F-5 . . ."),
		bar("D-5 . . . F-5 . . . G-5 . . . A#5 . . ."),
		bar("C-6 . . . A#5 . . . G-5 . . . F-5 . . ."),
		bar("D-5 . . . C-5 . . . . . . . . . . ."),
		bar("F-5 . . . G-5 . . . A#5 . . . C-6 . . ."),
		bar("D-6 . . . C-6 . . . A#5 . . . G-5 . . ."),
		bar("F-5 . . . D-5 . . . C-5 . . . A#4 . . ."),
		bar("G-4 . . . F-4 . . . . . . . . . . ."),
	}
	// themeE is the closing descent, one note ringing into the next
	themeE = theme{
		bar("C-6 . . . . . . . A#5 . . . . . . ."),
		bar("G-5 . . . . . . . F-5 . . . . . . ."),
		bar("D-5 . . . . . . . C-5 . . . . . . ."),
		bar("A#4 . . . . . . . G-4 . . . . . . ."),
		bar("F-4 . . . . . . . G-4 . . . . . . ."),
		bar("A#4 . . . . . . . C-5 . . . . . . ."),
		bar("D-5 . . . . . . . C-5 . . . . . . ."),
		bar("C-5 . . . . . . . . . . . . . . ."),
	}
	rootsC = []string{"C-4", "C-4", "G-4", "C-4", "F-4", "F-4", "G-4", "C-4"}
	rootsF = []string{"F-4", "F-4", "C-4", "C-4", "G-4", "G-4", "C-4", "C-4"}
	gangsaPartials = []partial{
		{
			ratio: 1,
			amp: 0.58,
			decay: 1.55,
		},
		{
			ratio: 2.01,
			amp: 0.22,
			decay: 3.1,
		},
		{
			ratio: 2.76,
			amp: 0.16,
			decay: 4.2,
		},
		{
			ratio: 5.40,
			amp: 0.08,
			decay: 6.5,
		},
		{
			ratio: 8.93,
			amp: 0.03,
			decay: 9.0,
		},
	}
	jublagPartials = []partial{
		{
			ratio: 1,
			amp: 0.62,
			decay: 1.05,
		},
		{
			ratio: 2.01,
			amp: 0.20,
			decay: 2.1,
		},
		{
			ratio: 2.76,
			amp: 0.11,
			decay: 3.0,
		},
		{
			ratio: 5.40,
			amp: 0.04,
			decay: 4.6,
		},
	}
	reyongPartials = []partial{
		{
			ratio: 1,
			amp: 0.52,
			decay: 2.2,
		},
		{
			ratio: 2.01,
			amp: 0.26,
			decay: 3.4,
		},
		{
			ratio: 2.76,
			amp: 0.18,
			decay: 4.6,
		},
		{
			ratio: 5.40,
			amp: 0.10,
			decay: 6.4,
		},
	}
	trompongPartials = []partial{
		{
			ratio: 1,
			amp: 0.58,
			decay: 1.25,
		},
		{
			ratio: 2.01,
			amp: 0.22,
			decay: 1.9,
		},
		{
			ratio: 2.90,
			amp: 0.14,
			decay: 2.7,
		},
		{
			ratio: 4.20,
			amp: 0.08,
			decay: 3.6,
		},
	}
)

// addWave adds a sine at a whole number of cycles over the buffer, so a loop joins without a click
func addWave(out []float64, cycles, amp, phase float64) {
	for i := range out {
		out[i] += amp * math.Sin(2*math.Pi*(cycles*float64(i)/float64(len(out))+phase))
	}
}

// at returns the row of row r in bar b
func at(bar, row int) int {
	return bar*song.RowsPerBar + row
}

// bar parses one bar of sixteen space-separated notes, panicking on a miscount
func bar(s string) []string {
	notes := strings.Fields(s)
	if len(notes) != 16 {
		panic("bronze-garden: bar has " + strings.TrimSpace(s) + ", want 16 notes")
	}

	return notes
}

// effect sets an effect column directly, for the effects the song package does not wrap
func effect(eff, param int) song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect, c.EffectParameter = uint8(eff), uint8(param)

		return nil
	}
}

// fadeOut fades the last n samples to zero, so a one-shot ends without a click
func fadeOut(samples []float64, n int) []float64 {
	n = min(n, len(samples))

	for i := range n {
		samples[len(samples)-1-i] *= float64(i) / float64(n)
	}

	return samples
}

// highpass is a first difference, which tilts noise towards the top end
func highpass(in []float64) []float64 {
	out := make([]float64, len(in))

	var prev float64

	for i, v := range in {
		out[i] = v - prev
		prev = v
	}

	return out
}

// lastNote returns the final sounding note of a bar, or "" if the bar rests
func lastNote(line []string) string {
	for _, l := range slices.Backward(line) {
		if l != "." {
			return l
		}
	}

	return ""
}

// lowpass is a one-pole filter
func lowpass(in []float64, a float64) []float64 {
	out := make([]float64, len(in))

	var y float64

	for i, v := range in {
		y += a * (v - y)
		out[i] = y
	}

	return out
}

// neighbour returns the next note of the scale above or below a note
func neighbour(note string, dir int) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	v := int(n)

	for range 12 {
		v += dir

		if v < 1 || v > 96 {
			return note
		}

		if scale[(v-1)%12] {
			return types.Note(v).String()
		}
	}

	return note
}

// normalise scales a buffer to full scale, so every sample starts at a predictable level
func normalise(samples []float64) []float64 {
	var peak float64

	for _, s := range samples {
		peak = math.Max(peak, math.Abs(s))
	}

	if peak == 0 {
		return samples
	}

	scale := 0.90 / peak

	for i := range samples {
		samples[i] *= scale
	}

	return samples
}

// ceng strikes the small cymbals, on quarters or, when dense, on every eighth
func (w pattern) ceng(b, vol int, dense bool) {
	step := 4

	if dense {
		step = 2
	}

	for i, r := range song.Steps(0, song.RowsPerBar, step) {
		v, pan := vol, 0x68

		if r%4 == 0 {
			v = vol + 0x06
		}

		if i%2 == 1 {
			pan = 0xa0
		}

		w.p.Hit(at(b, r), chCeng, "C-4", w.k.ceng, song.VolOpts(v, song.Pan(pan))...)
	}
}

// drone starts the night air at the top of a pattern
func (w pattern) drone(b, vol, pan int) {
	if b != 0 {
		return
	}

	w.p.Hit(0, chAir, "C-4", w.k.air, song.VolOpts(vol, song.Pan(pan))...)
}

// gongs marks the colotomic cycle. The fast form sounds the great gong every four bars; the slow one, used for the still sections, lets a single gong span all eight.
func (w pattern) gongs(b int, slow bool) {
	if slow {
		if b == 0 {
			w.p.Hit(0, chGong, "C-4", w.k.gong, song.Vol(0x46))
		}

		if b == 4 {
			w.p.Hit(0, chKempur, "C-4", w.k.kempur, song.Vol(0x40))
		}

		if b%2 == 0 {
			for _, r := range []int{4, 12} {
				w.p.Hit(at(b, r), chKempyang, "C-4", w.k.kempyang, song.VolOpts(0x24, song.Pan(0x78))...)
			}
		}

		if b == 7 {
			w.p.Hit(at(b, 12), chKemong, "C-4", w.k.kemong, song.VolOpts(0x30, song.Pan(0x98))...)
		}

		return
	}

	if b%4 == 0 {
		w.p.Hit(at(b, 0), chGong, "C-4", w.k.gong, song.Vol(0x46))
	}

	if b%4 == 2 {
		w.p.Hit(at(b, 0), chKempur, "C-4", w.k.kempur, song.Vol(0x40))
	}

	for _, r := range []int{4, 12} {
		w.p.Hit(at(b, r), chKempyang, "C-4", w.k.kempyang, song.VolOpts(0x26, song.Pan(0x78))...)
	}

	if b%4 == 3 {
		w.p.Hit(at(b, 12), chKemong, "C-4", w.k.kemong, song.VolOpts(0x30, song.Pan(0x98))...)
	}
}

// jegogan sounds the low root of the gong cycle, every two bars
func (w pattern) jegogan(b int, roots []string, vol int) {
	if b%2 == 1 || len(roots) == 0 {
		return
	}

	w.p.Hit(at(b, 0), chJegogan, roots[b%len(roots)], w.k.jegogan, song.VolOpts(vol, song.Pan(0x80))...)
}

// kajar keeps the quarter-note pulse high and quiet
func (w pattern) kajar(b, vol int) {
	for _, r := range []int{0, 4, 8, 12} {
		w.p.Hit(at(b, r), chKajar, "C-4", w.k.kajar, song.VolOpts(vol, song.Pan(0x90))...)
	}
}

// kendang plays the hand-drum pattern: style 1 is sparse, 2 is a flowing two-beat and 3 is busy
func (w pattern) kendang(b, style int) {
	styles := [4][]struct {
		row int
		note string
		vol int
	}{
		{},
		{
			{
				row: 0,
				note: "C-4",
				vol: 0x44,
			},
			{
				row: 4,
				note: "C-6",
				vol: 0x30,
			},
			{
				row: 8,
				note: "C-4",
				vol: 0x3a,
			},
			{
				row: 12,
				note: "C-6",
				vol: 0x38,
			},
			{
				row: 14,
				note: "C-6",
				vol: 0x24,
			},
		},
		{
			{
				row: 0,
				note: "C-4",
				vol: 0x48,
			},
			{
				row: 3,
				note: "G-5",
				vol: 0x24,
			},
			{
				row: 4,
				note: "C-6",
				vol: 0x32,
			},
			{
				row: 6,
				note: "C-4",
				vol: 0x30,
			},
			{
				row: 8,
				note: "C-4",
				vol: 0x3c,
			},
			{
				row: 11,
				note: "C-6",
				vol: 0x26,
			},
			{
				row: 12,
				note: "C-6",
				vol: 0x38,
			},
			{
				row: 14,
				note: "C-6",
				vol: 0x30,
			},
			{
				row: 15,
				note: "C-6",
				vol: 0x22,
			},
		},
		{
			{
				row: 0,
				note: "C-4",
				vol: 0x48,
			},
			{
				row: 2,
				note: "G-5",
				vol: 0x1c,
			},
			{
				row: 3,
				note: "C-6",
				vol: 0x2a,
			},
			{
				row: 4,
				note: "C-6",
				vol: 0x38,
			},
			{
				row: 6,
				note: "G-5",
				vol: 0x20,
			},
			{
				row: 7,
				note: "C-4",
				vol: 0x2c,
			},
			{
				row: 8,
				note: "C-4",
				vol: 0x40,
			},
			{
				row: 10,
				note: "G-5",
				vol: 0x22,
			},
			{
				row: 11,
				note: "C-6",
				vol: 0x30,
			},
			{
				row: 12,
				note: "C-6",
				vol: 0x3a,
			},
			{
				row: 13,
				note: "C-6",
				vol: 0x26,
			},
			{
				row: 14,
				note: "G-5",
				vol: 0x2a,
			},
			{
				row: 15,
				note: "C-6",
				vol: 0x30,
			},
		},
	}

	for _, h := range styles[style] {
		w.p.Hit(at(b, h.row), chKendang, h.note, w.k.kendang, song.VolOpts(h.vol, song.Pan(0x80))...)
	}
}

// fill rolls the hand drum over the last three beats, rising into the next section
func (w pattern) fill(b int) {
	for i, r := range []int{8, 10, 11, 12, 13, 14, 15} {
		note := "C-4"

		if i%2 == 1 {
			note = "C-6"
		}

		w.p.Hit(at(b, r), chKendang, note, w.k.kendang, song.VolOpts(0x22+i*0x03, song.Pan(0x80))...)
	}
}

// tempo sets the song tempo at a row, through the effects channel
func (w pattern) tempo(row, tempo int) {
	w.p.Hit(row, chFX, "...", nil, effect(0x0f, tempo))
}

// trompong answers the melody at the end of every other bar, an octave above the gangsa
func (w pattern) trompong(b int, line []string, vol int) {
	if b%2 == 1 {
		return
	}

	note := lastNote(line)
	if note == "" {
		return
	}

	w.p.Hit(at(b, 14), chTrompong, note, w.k.trompong, song.VolOpts(vol, song.Pan(0x8c))...)
}

// next returns a deterministic value from -1 to 1
func (r *rng) next() float64 {
	r.state += 0x9e37_79b9_7f4a_7c15
	z := r.state
	z = (z ^ z>>30) * 0xbf58_476d_1ce4_e5b9
	z = (z ^ z>>27) * 0x94d0_49bb_1331_11eb
	z ^= z >> 31

	return float64(z)/float64(math.MaxUint64)*2 - 1
}

// cengSample is a pair of small cymbals struck together
func cengSample(seed uint64) []float64 {
	n := int(0.50 * rate)
	out := make([]float64, n)
	r := &rng{
		state: seed,
	}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(highpass(raw))

	for i := range out {
		t := float64(i) / rate
		out[i] = hp[i] * math.Exp(-t*16) * 0.55

		for _, hz := range []float64{1_990, 2_470, 3_010, 3_670} {
			out[i] += 0.06 * math.Sin(2*math.Pi*hz*t) * math.Exp(-t*11)
		}
	}

	return normalise(fadeOut(out, int(0.10*rate)))
}

// kendangSample is a hand drum: a falling body tone and a slap of skin
func kendangSample(seed uint64) []float64 {
	n := int(0.70 * rate)
	out := make([]float64, n)
	r := &rng{
		state: seed,
	}

	var phase float64

	for i := range out {
		t := float64(i) / rate
		f := 128 + 110*math.Exp(-t*38)
		phase += f / rate
		body := math.Sin(2*math.Pi*phase) * math.Exp(-t*8)
		overtone := math.Sin(2*math.Pi*phase*2.3) * math.Exp(-t*18) * 0.24
		slap := r.next() * math.Exp(-t*45) * 0.55
		out[i] = body + overtone + slap
	}

	return normalise(fadeOut(out, int(0.10*rate)))
}

// next01 returns a deterministic value from 0 to 1
func (r *rng) next01() float64 {
	return r.next()*0.5 + 0.5
}

// airSample is a loop of high, quiet partials: the garden at night, without a seam
func airSample(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{
		state: seed,
	}

	for range 110 {
		hz := 1_200 + r.next01()*2_700
		cycles := math.Max(1, math.Round(hz*float64(frames)/rate))

		addWave(out, cycles, 0.04+0.07*r.next01(), r.next01())
	}

	return normalise(out)
}

// gongSample is a large gong: a hum tone, inharmonic partials, a soft mallet and a long bloom
func gongSample(sec, f0 float64, seed uint64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)
	r := &rng{
		state: seed,
	}

	for _, pt := range []partial{
		{
			ratio: 0.50,
			amp: 0.20,
			decay: 0.30,
		},
		{
			ratio: 1.00,
			amp: 0.50,
			decay: 0.26,
		},
		{
			ratio: 1.004,
			amp: 0.18,
			decay: 0.28,
		},
		{
			ratio: 2.00,
			amp: 0.20,
			decay: 0.44,
		},
		{
			ratio: 2.72,
			amp: 0.13,
			decay: 0.66,
		},
		{
			ratio: 3.90,
			amp: 0.09,
			decay: 0.90,
		},
		{
			ratio: 5.40,
			amp: 0.06,
			decay: 1.20,
		},
		{
			ratio: 7.10,
			amp: 0.03,
			decay: 1.60,
		},
	} {
		phase := r.next01()

		for i := range out {
			t := float64(i) / rate
			drift := 1 + 0.008*math.Exp(-t*2.0)
			out[i] += pt.amp * math.Sin(2*math.Pi*f0*pt.ratio*drift*t+phase) * math.Exp(-pt.decay*t)
		}
	}

	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	mallet := lowpass(raw, 0.05)

	for i := range out {
		t := float64(i) / rate
		out[i] += mallet[i] * math.Exp(-t*9) * 0.55
		out[i] *= math.Min(t/0.020, 1)
	}

	return normalise(fadeOut(out, int(0.30*rate)))
}

// ringSample strikes a bronze bar: inharmonic modes, a fast wooden click and a quick bloom
func ringSample(sec, f0 float64, partials []partial, seed uint64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)
	r := &rng{
		state: seed,
	}

	for _, pt := range partials {
		phase := r.next01()
		hz := f0 * pt.ratio

		for i := range out {
			t := float64(i) / rate
			out[i] += pt.amp * math.Sin(2*math.Pi*(hz*t+phase)) * math.Exp(-pt.decay*t)
		}
	}

	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	click := highpass(raw)

	for i := range out {
		t := float64(i) / rate
		out[i] += click[i] * math.Exp(-t*70) * 0.16
		out[i] *= math.Min(t/0.0018, 1)
	}

	return normalise(fadeOut(out, int(0.10*rate)))
}

// sulingSample is a breathy bamboo flute, tuned to C-5 and looping with a baked vibrato
func sulingSample(frames int) []float64 {
	const harmonics = 7

	out := make([]float64, frames)
	c := recipe.Note(frames, "C-5")
	amps := make([]float64, harmonics+1)
	phases := make([]float64, harmonics+1)
	r := &rng{
		state: 0x5a1,
	}

	for h := 1; h <= harmonics; h++ {
		phases[h] = r.next01()
		amps[h] = 0.55 / math.Pow(float64(h), 1.3)
	}

	var phase float64

	for i := range out {
		vib := 1 + 0.007*math.Sin(2*math.Pi*3*float64(i)/float64(frames))
		phase += c * vib / rate

		for h := 1; h <= harmonics; h++ {
			out[i] += amps[h] * math.Sin(2*math.Pi*float64(h)*phase+phases[h])
		}
	}

	// breath: many high partials at whole cycles, so the loop stays seamless
	for range 140 {
		hz := 700 + r.next01()*3_300
		cycles := math.Max(1, math.Round(hz*float64(frames)/rate))

		addWave(out, cycles, 0.012+0.028*r.next01(), r.next01())
	}

	return normalise(out)
}

// tail lets the final gong ring out after the last theme
func tail(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(64),
		k: k,
	}

	w.tempo(0, 108)
	w.p.Hit(0, chGong, "C-4", k.gong, song.Vol(0x46))
	w.p.Hit(0, chJegogan, "C-4", k.jegogan, song.Vol(0x2e))
	w.p.Hit(at(2, 0), chKempur, "C-4", k.kempur, song.Vol(0x38))

	for _, ch := range []int{chSuling, chPolos, chSangsih, chReyong, chTrompong} {
		w.p.Hit(63, ch, "###", nil)
	}

	w.p.Hit(60, chAir, "###", nil)

	return w.p
}

// toWAV turns floating-point samples into a 16-bit mono WAV file
func toWAV(samples []float64) []byte {
	pcm := make([]byte, len(samples)*2)

	for i, s := range samples {
		v := int16(math.Round(math.Max(-1, math.Min(1, s)) * 32_767))

		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(v))
	}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

// transpose moves a note by semitones, panicking outside the tracker's range
func transpose(note string, semis int) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	v := int(n) + semis
	if v < 1 || v > 96 {
		panic("bronze-garden: " + note + " transposed out of range")
	}

	return types.Note(v).String()
}

// interlock splits the melody between the paired gangsa: polos on the beat, sangsih anticipating the next note
func (w pattern) interlock(b int, line []string, polosVol, sangsihVol int, dense bool) {
	next := func(r int) string {
		for i := r + 1; i < len(line); i++ {
			if line[i] != "." {
				return line[i]
			}
		}

		return ""
	}

	var current string

	for r, note := range line {
		if note != "." {
			current = note
		}

		if current == "" {
			continue
		}

		if r%2 == 0 {
			if dense || note != "." {
				w.p.Hit(at(b, r), chPolos, transpose(current, -12), w.k.gangsaPolos, song.VolOpts(polosVol, song.Pan(0x50))...)
			}

			continue
		}

		if !dense && sangsihVol == 0 {
			continue
		}

		n := next(r)
		if n == "" {
			n = neighbour(current, 1)
		}

		w.p.Hit(at(b, r), chSangsih, transpose(n, -12), w.k.gangsaSangsih, song.VolOpts(sangsihVol, song.Pan(0xb0))...)
	}
}

// jublag plays the pokok at the slow structural pulse, on every quarter of the bar
func (w pattern) jublag(b int, line []string, vol int) {
	var prev string

	for r, note := range line {
		if note == "." || note == prev || r%4 != 0 {
			continue
		}

		prev = note

		w.p.Hit(at(b, r), chJublag, transpose(note, -12), w.k.jublag, song.VolOpts(vol, song.Pan(0x78))...)
	}
}

// reyong carries the melody at its written octave, on each new note
func (w pattern) reyong(b int, line []string, vol int) {
	var prev string

	for r, note := range line {
		if note == "." || note == prev {
			continue
		}

		prev = note

		w.p.Hit(at(b, r), chReyong, transpose(note, -12), w.k.reyong, song.VolOpts(vol, song.Pan(0x84))...)
	}
}

// suling plays the melody with a slide into each new note, as a flute player would
func (w pattern) suling(b int, line []string, vol int) {
	last := -1

	for r, note := range line {
		if note == "." {
			continue
		}

		opts := []song.Opt{song.Vol(vol)}

		// long notes glide into place; quick ones are articulated
		if last >= 0 && r-last >= 3 {
			opts = append(opts, effect(0x03, 0x04))
		}

		last = r

		w.p.Hit(at(b, r), chSuling, transpose(note, -12), w.k.suling, opts...)
	}
}

// buildSection starts sparse and adds the ensemble layer by layer, speeding up as it goes
func buildSection(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.tempo(0, 112)

	for b := range bars {
		line := themeA[b]

		w.gongs(b, false)

		if b%2 == 0 {
			w.jegogan(b, rootsC, 0x34)
		}

		if b >= 2 {
			w.jublag(b, line, 0x2c+b)
		}

		if b >= 2 {
			var sangsih int

			if b >= 4 {
				sangsih = 0x28
			}

			w.interlock(b, line, 0x2c+b*0x02, sangsih, b >= 6)
		}

		if b >= 3 {
			w.reyong(b, line, 0x28+b*0x01)
		}

		if b >= 2 {
			w.suling(b, line, 0x36)
		}

		if b >= 5 {
			w.trompong(b, line, 0x28)
		}

		style := 1

		if b >= 4 {
			style = 2
		}

		if b >= 6 {
			style = 3
		}

		w.kendang(b, style)

		if b >= 3 {
			w.ceng(b, 0x1e+b, b >= 6)
		}

		if b >= 2 {
			w.kajar(b, 0x1e)
		}
	}
	// rise through the tempos, then hand over to the climax at full tilt
	w.tempo(at(2, 0), 124)
	w.tempo(at(4, 0), 134)
	w.tempo(at(6, 0), 146)
	w.fill(bars - 1)

	for _, b := range []int{5, 6, 7} {
		w.ceng(b, 0x22+b, true)
	}

	w.p.Hit(rows-1, chSuling, "###", nil)

	return w.p
}

// sectionPattern builds one eight-bar pattern from a section description
func sectionPattern(s *song.Song, k *kit, sec section) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.tempo(0, sec.tempo)

	for b := range bars {
		line := sec.theme[b%len(sec.theme)]

		w.gongs(b, sec.slowGongs)

		if sec.jegogan > 0 {
			w.jegogan(b, sec.roots, sec.jegogan)
		}

		if sec.jublag > 0 {
			w.jublag(b, line, sec.jublag)
		}

		if sec.polos > 0 {
			w.interlock(b, line, sec.polos, sec.sangsih, sec.dense)
		}

		if sec.reyong > 0 {
			w.reyong(b, line, sec.reyong)
		}

		if sec.suling > 0 && b >= sec.sulingFrom {
			w.suling(b, line, sec.suling)
		}

		if sec.trompong > 0 {
			w.trompong(b, line, sec.trompong)
		}

		if sec.kendang > 0 && b >= sec.kendangFrom {
			w.kendang(b, sec.kendang)
		}

		if sec.ceng > 0 {
			w.ceng(b, sec.ceng, sec.dense)
		}

		if sec.kajar > 0 {
			w.kajar(b, sec.kajar)
		}

		if sec.air > 0 {
			w.drone(b, sec.air, 0x80)
		}
	}

	if sec.fill {
		w.fill(bars - 1)
	}

	if sec.roll {
		for _, b := range []int{6, 7} {
			w.ceng(b, 0x26, true)
		}
	}

	// let a sustained flute release before the next pattern
	if sec.suling > 0 {
		w.p.Hit(rows-1, chSuling, "###", nil)
	}

	return w.p
}

func main() {
	s := song.New("bronze garden", "DeepSeek V4.1 Flash", numChannels)

	s.Timing(speed, 120)

	// the two gangsa are detuned six cents apart, giving the paired-instrument shimmer
	gangsa := func(name string, cents float64, seed uint64) *song.Instrument {
		f0 := base * math.Pow(2, cents/1_200)

		return s.Instrument({
			Name: name,
			WAV: toWAV(ringSample(2.0, f0, gangsaPartials, seed)),
			Volume: 34,
			Pan: 128,
		})
	}
	k := &kit{
		gong: s.Instrument({
			Name: "gong agung",
			WAV: toWAV(gongSample(5.0, 65.406, 0x601)),
			Volume: 48,
			Pan: 128,
		}),
		kempur: s.Instrument({
			Name: "kempur",
			WAV: toWAV(gongSample(3.4, 97.999, 0x602)),
			Volume: 42,
			Pan: 128,
		}),
		kempyang: s.Instrument({
			Name: "kempyang",
			WAV: toWAV(ringSample(1.0, 523.251, trompongPartials, 0x603)),
			Volume: 34,
			Pan: 128,
		}),
		kemong: s.Instrument({
			Name: "kemong",
			WAV: toWAV(ringSample(1.6, 391.995, trompongPartials, 0x604)),
			Volume: 34,
			Pan: 128,
		}),
		gangsaPolos: gangsa("gangsa polos", -5, 0x605),
		gangsaSangsih: gangsa("gangsa sangsih", 5, 0x606),
		jublag: s.Instrument({
			Name: "jublag",
			WAV: toWAV(ringSample(2.8, 130.813, jublagPartials, 0x607)),
			Volume: 38,
			Pan: 128,
		}),
		jegogan: s.Instrument({
			Name: "jegogan",
			WAV: toWAV(ringSample(2.8, 65.406, jublagPartials, 0x608)),
			Volume: 46,
			Pan: 128,
		}),
		reyong: s.Instrument({
			Name: "reyong",
			WAV: toWAV(ringSample(1.5, 523.251, reyongPartials, 0x609)),
			Volume: 32,
			Pan: 128,
		}),
		suling: s.Instrument({
			Name: "suling",
			WAV: toWAV(sulingSample(8_192)),
			Loop: true,
			Volume: 44,
			Pan: 124,
			Envelope: song.Points(0, 0, 6, 64, 48, 54),
			Fadeout: 2_048,
		}),
		trompong: s.Instrument({
			Name: "trompong",
			WAV: toWAV(ringSample(2.4, 261.626, trompongPartials, 0x60a)),
			Volume: 32,
			Pan: 128,
		}),
		kendang: s.Instrument({
			Name: "kendang",
			WAV: toWAV(kendangSample(0x60b)),
			Volume: 50,
			Pan: 128,
		}),
		ceng: s.Instrument({
			Name: "ceng-ceng",
			WAV: toWAV(cengSample(0x60c)),
			Volume: 28,
			Pan: 128,
		}),
		kajar: s.Instrument({
			Name: "kajar",
			WAV: toWAV(ringSample(0.6, 1_046.502, {
				{
					ratio: 1,
					amp: 0.52,
					decay: 6.0,
				},
				{
					ratio: 2.01,
					amp: 0.20,
					decay: 8.0,
				},
				{
					ratio: 2.90,
					amp: 0.10,
					decay: 10.0,
				},
			}, 0x60d)),
			Volume: 28,
			Pan: 128,
		}),
		air: s.Instrument({
			Name: "night air",
			WAV: toWAV(airSample(8_192, 0x60e)),
			Loop: true,
			Volume: 20,
			Pan: 128,
			Envelope: song.Points(0, 0, 40, 44),
			Fadeout: 4_096,
		}),
	}
	patterns := []*song.Pattern{
		sectionPattern(s, k, {
			theme: themeD,
			tempo: 100,
			roots: rootsF,
			suling: 0x3c,
			trompong: 0x28,
			jegogan: 0x2e,
			air: 0x1c,
			slowGongs: true,
			sulingFrom: 0,
		}),
		sectionPattern(s, k, {
			theme: themeA,
			tempo: 112,
			roots: rootsC,
			jublag: 0x34,
			polos: 0x30,
			reyong: 0x2c,
			suling: 0x3a,
			trompong: 0x28,
			kendang: 1,
			ceng: 0x20,
			kajar: 0x1c,
			jegogan: 0x32,
			air: 0,
			sulingFrom: 4,
		}),
		sectionPattern(s, k, {
			theme: themeA,
			tempo: 130,
			roots: rootsC,
			jublag: 0x36,
			polos: 0x38,
			sangsih: 0x30,
			reyong: 0x32,
			suling: 0x3c,
			trompong: 0x2a,
			kendang: 2,
			ceng: 0x22,
			kajar: 0x1e,
			jegogan: 0x36,
			air: 0,
			dense: true,
			fill: true,
		}),
		sectionPattern(s, k, {
			theme: themeA,
			tempo: 132,
			roots: rootsC,
			jublag: 0x36,
			polos: 0x3a,
			sangsih: 0x32,
			reyong: 0x34,
			suling: 0x3c,
			trompong: 0x2c,
			kendang: 3,
			ceng: 0x24,
			kajar: 0x20,
			jegogan: 0x36,
			air: 0,
			dense: true,
			sulingFrom: 4,
			fill: true,
			roll: true,
		}),
		sectionPattern(s, k, {
			theme: themeB,
			tempo: 136,
			roots: rootsF,
			jublag: 0x36,
			polos: 0x3a,
			sangsih: 0x32,
			reyong: 0x34,
			suling: 0x3c,
			trompong: 0x2c,
			kendang: 3,
			ceng: 0x24,
			kajar: 0x20,
			jegogan: 0x36,
			air: 0,
			dense: true,
			fill: true,
		}),
		sectionPattern(s, k, {
			theme: themeH,
			tempo: 104,
			roots: rootsF,
			jublag: 0x2a,
			suling: 0x40,
			trompong: 0x2a,
			kendang: 1,
			jegogan: 0x30,
			air: 0,
			slowGongs: true,
			kendangFrom: 6,
			sulingFrom: 0,
			fill: true,
		}),
		buildSection(s, k),
		sectionPattern(s, k, {
			theme: themeC,
			tempo: 148,
			roots: rootsC,
			jublag: 0x38,
			polos: 0x3c,
			sangsih: 0x34,
			reyong: 0x36,
			suling: 0x3e,
			trompong: 0x2e,
			kendang: 3,
			ceng: 0x26,
			kajar: 0x22,
			jegogan: 0x38,
			air: 0,
			dense: true,
			fill: true,
		}),
		sectionPattern(s, k, {
			theme: themeC,
			tempo: 150,
			roots: rootsC,
			jublag: 0x38,
			polos: 0x3c,
			sangsih: 0x34,
			reyong: 0x36,
			suling: 0x3e,
			trompong: 0x2e,
			kendang: 3,
			ceng: 0x26,
			kajar: 0x22,
			jegogan: 0x38,
			air: 0,
			dense: true,
			sulingFrom: 4,
			fill: true,
			roll: true,
		}),
		sectionPattern(s, k, {
			theme: themeB,
			tempo: 142,
			roots: rootsF,
			jublag: 0x38,
			polos: 0x3c,
			sangsih: 0x34,
			reyong: 0x34,
			suling: 0x3c,
			trompong: 0x2c,
			kendang: 3,
			ceng: 0x24,
			kajar: 0x20,
			jegogan: 0x36,
			air: 0,
			dense: true,
			fill: true,
		}),
		sectionPattern(s, k, {
			theme: themeE,
			tempo: 116,
			roots: rootsC,
			jublag: 0x2c,
			polos: 0x22,
			reyong: 0x2a,
			suling: 0x3e,
			trompong: 0x2a,
			jegogan: 0x32,
			air: 0,
			slowGongs: true,
		}),
		tail(s, k),
	}

	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
