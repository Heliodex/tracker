// Command sunroom writes "sunroom", a calm, warm song in G major, as an XM module, song.xm, in this folder.
//
// The feel follows the reference track: 92 BPM, a I-V-vi-IV loop, felt keys, a round bass, brushed percussion, a felt-keys lead and a music-box melody, with a slow build and a long fade. Every sample is synthesised here.
//
// Build it from the repository root with go run ./tracks/sunroom, or with tracker build. Render the module with
//
//	ffmpeg -f libopenmpt -i tracks/sunroom/song.xm -ar 48000 -ac 2 sunroom.wav
package main

import (
	"encoding/binary"
	"log"
	"math"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
	"github.com/Heliodex/tracker/wav"
)

type (
	// rng is a small deterministic random generator, so noise is the same every time a sample is rendered
	rng struct {
		state uint64
	}

	// hit is one note at a row within its bar, with an optional volume offset
	hit struct {
		row int
		note string
		vol int
	}

	// chord is one bar of harmony: three keys notes, two pad notes, a bass root and fifth, and an arpeggio
	chord struct {
		keys [3]string
		pad [2]string
		bass, fifth, sub string
		arp [8]string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		keys, pad, air, bass, sub, lead, bell, pluck, kick, brush, shaker, ride, swell *song.Instrument
	}

	// arr wraps a song pattern with the instruments to play it with
	arr struct {
		p *song.Pattern
		k *kit
	}
)

// channels, in the order they appear in the tracker
const (
	chKeysL = iota
	chKeysC
	chKeysR
	chPadL
	chPadR
	chBass
	chLead
	chBell
	chArp
	chKick
	chBrush
	chShaker
	chRide
	chAir
	chFx
	chSparkle
	chSub
	numChannels
)

const (
	// a pattern is four bars of sixteen rows
	rows = 64
	// six ticks per row at 92 BPM gives a sixteenth-note row and a 2.61-second bar
	speed = 6
	tempo = 92
	// base is C-4, the note every sample is tuned to
	base = 261.6255653005986
	rate = 8_363.0
)

var (
	// the chords are voiced around G3 to E5, leaving room for the bass and the melody
	chG = chord{
		keys: {"G-4", "B-4", "D-5"},
		pad: {"G-3", "D-4"},
		bass: "G-2",
		fifth: "D-3",
		sub: "G-1",
		arp: {"G-4", "B-4", "D-5", "G-5", "D-5", "B-4", "G-4", "B-4"},
	}
	chD = chord{
		keys: {"F#4", "A-4", "D-5"},
		pad: {"A-3", "D-4"},
		bass: "D-2",
		fifth: "A-2",
		sub: "D-1",
		arp: {"F#4", "A-4", "D-5", "F#5", "D-5", "A-4", "F#4", "A-4"},
	}
	chEm = chord{
		keys: {"G-4", "B-4", "E-5"},
		pad: {"G-3", "E-4"},
		bass: "E-2",
		fifth: "B-2",
		sub: "E-1",
		arp: {"G-4", "B-4", "E-5", "G-5", "E-5", "B-4", "G-4", "B-4"},
	}
	chC = chord{
		keys: {"G-4", "C-5", "E-5"},
		pad: {"E-4", "G-4"},
		bass: "C-2",
		fifth: "G-2",
		sub: "C-1",
		arp: {"G-4", "C-5", "E-5", "G-5", "E-5", "C-5", "G-4", "C-5"},
	}
	chAm7 = chord{
		keys: {"G-4", "C-5", "E-5"},
		pad: {"A-3", "E-4"},
		bass: "A-2",
		fifth: "E-3",
		sub: "A-1",
		arp: {"A-4", "C-5", "E-5", "G-5", "E-5", "C-5", "A-4", "C-5"},
	}
	chBm7 = chord{
		keys: {"F#4", "A-4", "D-5"},
		pad: {"B-3", "F#4"},
		bass: "B-2",
		fifth: "F#3",
		sub: "B-1",
		arp: {"B-4", "D-5", "F#5", "A-5", "F#5", "D-5", "B-4", "D-5"},
	}
	// the progressions
	introA = []chord{chG, chD, chEm, chC}
	introB = []chord{chG, chD, chC, chD}
	verseA = []chord{chG, chD, chEm, chC}
	verseB = []chord{chG, chD, chC, chD}
	liftA = []chord{chC, chD, chG, chEm}
	liftB = []chord{chC, chD, chG, chD}
	bridge = []chord{chAm7, chEm, chC, chD}
	outroA = []chord{chG, chC, chG, chD}
	// the melodies, one list of hits for each bar
	introTune = [4][]hit{
		{
			{
				row: 0,
				note: "D-5",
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
				row: 8,
				note: "F#4",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 8,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
			},
			{
				row: 8,
				note: "G-4",
			},
		},
	}
	themeA = [4][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 6,
				note: "B-4",
			},
			{
				row: 12,
				note: "G-4",
			},
		},
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 8,
				note: "F#4",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 6,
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
				note: "C-5",
			},
			{
				row: 6,
				note: "E-5",
			},
			{
				row: 10,
				note: "D-5",
			},
			{
				row: 14,
				note: "C-5",
				vol: -3,
			},
		},
	}
	themeA2 = [4][]hit{
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 6,
				note: "D-5",
			},
			{
				row: 10,
				note: "B-4",
			},
		},
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 8,
				note: "F#4",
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
	}
	themeB = [4][]hit{
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 6,
				note: "G-5",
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
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 8,
				note: "D-5",
			},
			{
				row: 12,
				note: "B-4",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "G-4",
			},
		},
	}
	themeB2 = [4][]hit{
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 8,
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "F#5",
			},
			{
				row: 8,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 6,
				note: "D-5",
			},
			{
				row: 10,
				note: "B-4",
			},
		},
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
	}
	bridgeTune = [4][]hit{
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 12,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "B-4",
			},
			{
				row: 10,
				note: "G-4",
			},
		},
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 8,
				note: "C-5",
			},
		},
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
	}
	outroTune = [4][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 8,
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "E-5",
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
				note: "D-5",
			},
		},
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
	}
	outroTune2 = [4][]hit{
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 8,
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
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 8,
				note: "B-4",
			},
		},
		{
			{
				row: 0,
				note: "G-4",
			},
			{
				row: 8,
				note: "G-5",
			},
		},
	}
	// feltPartials are the partials of the felt keys: the ratio to the base note, the level, and how fast each one decays
	feltPartials = []struct {
		ratio, amp, decay float64
	}{
		{
			ratio: 1,
			amp: 1.00,
			decay: 0.50,
		},
		{
			ratio: 2.002,
			amp: 0.34,
			decay: 0.85,
		},
		{
			ratio: 3.006,
			amp: 0.16,
			decay: 1.30,
		},
		{
			ratio: 4.012,
			amp: 0.09,
			decay: 1.90,
		},
		{
			ratio: 5.020,
			amp: 0.05,
			decay: 2.60,
		},
		{
			ratio: 6.030,
			amp: 0.03,
			decay: 3.30,
		},
		{
			ratio: 8.060,
			amp: 0.015,
			decay: 4.60,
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

// arpBar plays a slow broken chord: one arpeggio note on each beat
func (a arr) arpBar(b int, c chord, vol int) {
	for i := 0; i < 8; i += 2 {
		pan := 0xa8

		if i%4 == 2 {
			pan = 0x58
		}

		if i > 0 {
			a.p.Hit(at(b, i*2-1), chArp, "###", nil)
		}

		a.p.Hit(at(b, i*2), chArp, c.arp[i], a.k.pluck, song.VolOpts(vol, song.Pan(pan))...)
	}

	a.p.Hit(at(b, 15), chArp, "###", nil)
}

// drums plays the soft kit. Level 1 is brushes and shaker, level 2 adds a second kick and a whisper of ride.
func (a arr) drums(b, level int) {
	if level == 0 {
		return
	}

	a.p.Hit(at(b, 0), chKick, "C-4", a.k.kick, song.VolOpts(0x40, song.Pan(0x80))...)
	a.p.Hit(at(b, 4), chBrush, "C-4", a.k.brush, song.VolOpts(0x26, song.Pan(0x90))...)
	a.p.Hit(at(b, 12), chBrush, "C-4", a.k.brush, song.VolOpts(0x2e, song.Pan(0x70))...)

	for i, r := range []int{2, 6, 10, 14} {
		vol, pan := 0x12, 0x58

		if i%2 == 1 {
			pan = 0xa8
		}

		if r == 6 || r == 14 {
			vol = 0x15
		}

		a.p.Hit(at(b, r), chShaker, "C-4", a.k.shaker, song.VolOpts(vol, song.Pan(pan))...)
	}

	if level >= 2 {
		a.p.Hit(at(b, 8), chKick, "C-4", a.k.kick, song.VolOpts(0x24, song.Pan(0x80))...)
		a.p.Hit(at(b, 6), chRide, "C-4", a.k.ride, song.VolOpts(0x14, song.Pan(0x9a))...)
		a.p.Hit(at(b, 14), chRide, "C-4", a.k.ride, song.VolOpts(0x12, song.Pan(0x9a))...)
	}
}

// line plays a phrase on one channel. It releases the previous note just before each new one, so a soft attack is never spoiled by cutting a ringing sample.
func (a arr) line(b int, notes []hit, ins *song.Instrument, ch, vol, pan int) {
	for _, n := range notes {
		if n.row > 0 {
			a.p.Hit(at(b, n.row-1), ch, "###", nil)
		}

		a.p.Hit(at(b, n.row), ch, n.note, ins, song.VolOpts(vol+n.vol, song.Pan(pan))...)
	}

	a.p.Hit(at(b, 15), ch, "###", nil)
}

// sparkle drops one high pluck near the end of a bar
func (a arr) sparkle(b, row, vol int) {
	notes := [3]string{"G-5", "D-6", "B-5"}

	a.p.Hit(at(b, row), chSparkle, notes[b%len(notes)], a.k.pluck, song.VolOpts(vol, song.Pan(0x60))...)
	a.p.Hit(at(b, 15), chSparkle, "###", nil)
}

// swellBar starts the reverse cymbal at the top of the last bar, so it lands on the next section
func (a arr) swellBar(b, vol int) {
	a.p.Hit(at(b, 0), chFx, "C-4", a.k.swell, song.VolOpts(vol, song.Pan(0x80))...)
}

// effect sets an effect column directly, for the effects the song package does not wrap
func effect(eff, param int) song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect, c.EffectParameter = uint8(eff), uint8(param)

		return nil
	}
}

// fadeBar slides a channel down over the end of a bar, so the next chord arrives without a click
func (a arr) fadeBar(b, ch, row, amount int) {
	a.p.Hit(at(b, row), ch, "...", nil, effect(0x0a, amount))
}

// bassBar plays a long root, or a root that steps to the fifth in the second half of the bar
func (a arr) bassBar(b int, c chord, fifth bool, vol int) {
	a.p.Hit(at(b, 0), chBass, c.bass, a.k.bass, song.VolOpts(vol, song.Pan(0x80))...)

	if fifth {
		a.fadeBar(b, chBass, 7, 0x08)
		a.p.Hit(at(b, 9), chBass, "###", nil)
		a.p.Hit(at(b, 10), chBass, c.fifth, a.k.bass, song.VolOpts(vol-0x06)...)
	}

	a.fadeBar(b, chBass, 12, 0x08)
	a.p.Hit(at(b, 15), chBass, "###", nil)
}

// global sets the global volume, for the long fade at the end
func (a arr) global(row, vol int) {
	a.p.Hit(row, chFx, "...", nil, effect(0x10, vol))
}

// keysBar drops a soft keys chord at the top of the bar
func (a arr) keysBar(b int, c chord, vol int) {
	pans := [3]int{0x28, 0x80, 0xd8}

	for i, n := range c.keys {
		a.p.Hit(at(b, 0), chKeysL+i, n, a.k.keys, song.VolOpts(vol, song.Pan(pans[i]))...)
		a.fadeBar(b, chKeysL+i, 13, 0x08)
		a.p.Hit(at(b, 15), chKeysL+i, "###", nil)
	}
}

// padBar holds the two pad voices for one bar, then releases them
func (a arr) padBar(b int, c chord, vol int) {
	a.p.Hit(at(b, 0), chPadL, c.pad[0], a.k.pad, song.VolOpts(vol, song.Pan(0x34))...)
	a.p.Hit(at(b, 0), chPadR, c.pad[1], a.k.pad, song.VolOpts(vol, song.Pan(0xcc))...)
	a.fadeBar(b, chPadL, 10, 0x05)
	a.fadeBar(b, chPadR, 10, 0x05)
	a.p.Hit(at(b, 15), chPadL, "###", nil)
	a.p.Hit(at(b, 15), chPadR, "###", nil)
}

// subBar holds one deep root under the bar, on its own channel so it never collides with a melody note
func (a arr) subBar(b int, c chord, vol int) {
	a.p.Hit(at(b, 0), chSub, c.sub, a.k.sub, song.VolOpts(vol, song.Pan(0x80))...)
	a.fadeBar(b, chSub, 13, 0x06)
	a.p.Hit(at(b, 15), chSub, "###", nil)
}

// breath is the bridge: the drums fall away and the pads and bell carry the turn
func breath(s *song.Song, k *kit) *song.Pattern {
	w := arr{
		p: s.Pattern(rows),
		k: k,
	}

	for b, c := range bridge {
		w.padBar(b, c, 0x24)
		w.keysBar(b, c, 0x11)
		w.bassBar(b, c, false, 0x26)
		w.subBar(b, c, 0x17)
		w.line(b, bridgeTune[b], k.lead, chLead, 0x2a, 0x74)
		w.arpBar(b, c, 0x12)

		if b%2 == 1 {
			w.sparkle(b, 14, 0x16)
		}
	}

	w.swellBar(3, 0x20)

	return w.p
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

// intro opens with pads and keys, then lets the bell and bass surface
func intro(s *song.Song, k *kit, second bool) *song.Pattern {
	w := arr{
		p: s.Pattern(rows),
		k: k,
	}
	prog := introA

	if second {
		prog = introB
	}

	for b, c := range prog {
		w.padBar(b, c, 0x14)
		w.keysBar(b, c, 0x13)

		if second {
			w.bassBar(b, c, false, 0x2c)
			w.subBar(b, c, 0x19)
		}

		if second || b >= 2 {
			w.line(b, introTune[b], k.bell, chBell, 0x1a, 0x94)
		}

		if second && b >= 2 {
			w.drums(b, 1)
		}
	}

	if !second {
		w.global(0, 0x40)
		w.p.Hit(0, chAir, "C-4", k.air, song.VolOpts(0x12, song.Pan(0x80))...)
	} else {
		w.swellBar(3, 0x1c)
	}

	return w.p
}

// lift is the brighter section, with a busier bass, a ride and a fuller arpeggio
func lift(s *song.Song, k *kit, second bool) *song.Pattern {
	w := arr{
		p: s.Pattern(rows),
		k: k,
	}
	prog, tune := liftA, themeB

	if second {
		prog, tune = liftB, themeB2
	}

	for b, c := range prog {
		w.padBar(b, c, 0x20)
		w.keysBar(b, c, 0x1e)
		w.bassBar(b, c, true, 0x3a)
		w.subBar(b, c, 0x1f)
		w.drums(b, 2)
		w.line(b, tune[b], k.lead, chLead, 0x2f, 0x74)
		w.arpBar(b, c, 0x15)

		if b%2 == 1 {
			w.sparkle(b, 14, 0x14)
		}
	}

	return w.p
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

// normalise scales a buffer to just below full scale
func normalise(samples []float64) []float64 {
	var peak float64

	for _, s := range samples {
		peak = math.Max(peak, math.Abs(s))
	}

	if peak == 0 {
		return samples
	}

	scale := 0.96 / peak

	for i := range samples {
		samples[i] *= scale
	}

	return samples
}

// bassSample is a round sine bass with a little second harmonic, tuned to C-4
func bassSample(frames int) []float64 {
	out := make([]float64, frames)
	c := math.Round(base * float64(frames) / rate)

	addWave(out, c, 1.00, 0)
	addWave(out, c*2, 0.28, 0.2)
	addWave(out, c*3, 0.10, 0.4)
	addWave(out, c*4, 0.04, 0.6)
	addWave(out, math.Round(c/2), 0.30, 0)

	return normalise(out)
}

// bellSample is a warm music-box bell with inharmonic partials, tuned to C-4
func bellSample(sec float64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)
	partials := []struct {
		ratio, amp, decay float64
	}{
		{
			ratio: 1,
			amp: 0.55,
			decay: 1.25,
		},
		{
			ratio: 2.01,
			amp: 0.10,
			decay: 2.00,
		},
		{
			ratio: 2.76,
			amp: 0.20,
			decay: 2.20,
		},
		{
			ratio: 4.07,
			amp: 0.08,
			decay: 3.00,
		},
		{
			ratio: 5.43,
			amp: 0.06,
			decay: 3.50,
		},
		{
			ratio: 8.90,
			amp: 0.03,
			decay: 5.00,
		},
	}

	for i := range out {
		t := float64(i) / rate
		attack := math.Min(t/0.004, 1)

		var s float64

		for _, p := range partials {
			s += p.amp * math.Exp(-p.decay*t) * math.Sin(2*math.Pi*base*p.ratio*t)
		}

		out[i] = s * attack
	}

	return normalise(fadeOut(out, 900))
}

// feltLeadSample is the felt keys timbre held as a lead, tuned to C-4. It uses the same partials, with their decays slowed so a note sustains. It has no attack, release or tremolo of its own: the instrument's envelope and fadeout shape each note whatever the pitch. The sample is long enough that the highest notes, which play more than three times faster, still have sound left at a long hold.
func feltLeadSample(sec float64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate

		var s float64

		for _, p := range feltPartials {
			s += p.amp * math.Exp(-p.decay*0.25*t) * math.Sin(2*math.Pi*base*p.ratio*t+p.ratio*0.7)
		}

		out[i] = s
	}

	return normalise(fadeOut(out, 600))
}

// keysSample is a soft felt electric piano, tuned to C-4. Slightly detuned partials give it a slow tremolo.
func keysSample(sec float64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate
		attack := math.Min(t/0.006, 1)
		trem := 1 + 0.06*math.Sin(2*math.Pi*3.7*t)

		var s float64

		for _, p := range feltPartials {
			s += p.amp * math.Exp(-p.decay*t) * math.Sin(2*math.Pi*base*p.ratio*t+p.ratio*0.7)
		}

		out[i] = s * attack * trem
	}

	return normalise(fadeOut(out, 1_200))
}

// kickSample is a soft, deep kick without a click
func kickSample() []float64 {
	n := int(math.Round(0.5 * rate))
	out := make([]float64, n)

	var phase float64

	for i := range out {
		t := float64(i) / rate
		f := 46 + 120*math.Exp(-t*28)
		phase += f / rate
		out[i] = math.Sin(2*math.Pi*phase) * math.Exp(-t*8.5)
	}

	return normalise(fadeOut(out, 240))
}

// outro fades the song away. The last pattern holds one final G while the global volume falls to silence.
func outro(s *song.Song, k *kit, last bool) *song.Pattern {
	w := arr{
		p: s.Pattern(rows),
		k: k,
	}

	if last {
		w.global(0, 0x2e)
		w.global(32, 0x1e)
		w.global(48, 0x10)
		w.global(60, 0x04)
		w.global(62, 0x00)
		w.p.Hit(0, chPadL, chG.pad[0], k.pad, song.VolOpts(0x18, song.Pan(0x34))...)
		w.p.Hit(0, chPadR, chG.pad[1], k.pad, song.VolOpts(0x18, song.Pan(0xcc))...)
		w.p.Hit(0, chBass, chG.bass, k.bass, song.VolOpts(0x24, song.Pan(0x80))...)
		w.p.Hit(0, chSub, chG.sub, k.sub, song.VolOpts(0x17, song.Pan(0x80))...)

		for b := range 4 {
			w.keysBar(b, chG, 0x10)
			w.line(b, outroTune2[b], k.bell, chBell, 0x18, 0x94)

			if b < 3 {
				w.sparkle(b, 14, 0x12)
			}
		}

		for ch := range numChannels {
			w.p.Hit(rows-4, ch, "###", nil)
		}

		return w.p
	}

	w.global(0, 0x40)
	w.global(32, 0x3c)
	w.global(48, 0x36)

	for b, c := range outroA {
		w.padBar(b, c, 0x1c)
		w.keysBar(b, c, 0x14)
		w.bassBar(b, c, false, 0x2c)
		w.subBar(b, c, 0x19)
		w.line(b, outroTune[b], k.bell, chBell, 0x1c, 0x94)

		if b%2 == 1 {
			w.sparkle(b, 14, 0x14)
		}
	}

	return w.p
}

// pluckSample is a short glassy pluck for the arpeggio and the high sparkles, tuned to C-4
func pluckSample(sec float64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)
	partials := []struct {
		ratio, amp, decay float64
	}{
		{
			ratio: 1,
			amp: 0.50,
			decay: 2.8,
		},
		{
			ratio: 2.01,
			amp: 0.22,
			decay: 3.6,
		},
		{
			ratio: 3.02,
			amp: 0.12,
			decay: 4.6,
		},
		{
			ratio: 5.40,
			amp: 0.05,
			decay: 6.5,
		},
	}

	for i := range out {
		t := float64(i) / rate
		attack := math.Min(t/0.003, 1)

		var s float64

		for _, p := range partials {
			s += p.amp * math.Exp(-p.decay*t) * math.Sin(2*math.Pi*base*p.ratio*t)
		}

		out[i] = s * attack
	}

	return normalise(fadeOut(out, 500))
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

// brushSample is a soft brushed tap
func brushSample(seed uint64) []float64 {
	n := int(math.Round(0.3 * rate))
	r := &rng{
		state: seed,
	}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(raw)
	lp := lowpass(raw, 0.28)
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate
		attack := math.Min(t/0.012, 1)
		noise := hp[i]*0.70 + lp[i]*0.45
		body := math.Sin(2*math.Pi*210*t) * 0.12
		out[i] = (noise + body) * attack * math.Exp(-t*13)
	}

	return normalise(fadeOut(out, 150))
}

// rideSample is a gentle metallic ride wash
func rideSample(seed uint64) []float64 {
	n := int(math.Round(1.6 * rate))
	r := &rng{
		state: seed,
	}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(raw)
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate
		attack := math.Min(t/0.01, 1)
		s := hp[i] * 0.35

		for _, hz := range []float64{2_600, 3_000, 3_400, 3_700} {
			s += 0.04 * math.Sin(2*math.Pi*hz*t)
		}

		out[i] = s * attack * math.Exp(-t*2.2)
	}

	return normalise(fadeOut(out, 500))
}

// next01 returns a deterministic value from 0 to 1
func (r *rng) next01() float64 {
	return r.next()*0.5 + 0.5
}

// airSample is a loop of many high partials: a soft breath that still loops without a click
func airSample(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{
		state: seed,
	}

	for range 240 {
		hz := 300 + r.next01()*2_100
		cycles := math.Max(1, math.Round(hz*float64(frames)/rate))
		amp := 0.03 + 0.07*r.next01()

		addWave(out, cycles, amp, r.next01())
	}

	return normalise(out)
}

// padSample is a warm detuned pad, tuned to C-4. Every layer is whole cycles, so it loops cleanly.
func padSample(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	c := math.Round(base * float64(frames) / rate)
	r := &rng{
		state: seed,
	}

	for h := 1; h <= 9; h++ {
		amp := 1 / math.Pow(float64(h), 1.25)

		if h >= 6 {
			amp *= 0.6
		}

		addWave(out, c*float64(h), amp, r.next01())

		if h <= 4 {
			addWave(out, c*float64(h)+1, amp*0.22, r.next01())
			addWave(out, c*float64(h)-1, amp*0.22, r.next01())
		}
	}

	addWave(out, math.Round(c/2), 0.10, 0)

	for i := range out {
		out[i] *= 1 + 0.05*math.Sin(2*math.Pi*2*float64(i)/float64(frames))
	}

	return normalise(out)
}

// shakerSample is a very short closed shaker
func shakerSample(seed uint64) []float64 {
	n := int(math.Round(0.09 * rate))
	r := &rng{
		state: seed,
	}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(highpass(raw))
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate
		out[i] = hp[i] * math.Exp(-t*60)
	}

	return normalise(fadeOut(out, 40))
}

// subSample is a pure deep sine, tuned to C-4
func subSample(frames int) []float64 {
	out := make([]float64, frames)
	c := math.Round(base * float64(frames) / rate)

	addWave(out, c, 1.00, 0)
	addWave(out, c*2, 0.06, 0)

	return normalise(out)
}

// swellSample is a reverse cymbal that rises into the next section
func swellSample(sec float64, seed uint64) []float64 {
	n := int(sec * rate)
	r := &rng{
		state: seed,
	}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(raw)
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate
		rise := math.Pow(t/sec, 2.6)
		s := hp[i] * 0.55

		for _, hz := range []float64{2_300, 2_700, 3_200, 3_700} {
			s += 0.05 * math.Sin(2*math.Pi*hz*t)
		}

		out[i] = s * rise
	}

	return normalise(out)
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

// up returns a phrase raised an octave, for doubling the melody with the bell
func up(notes []hit) []hit {
	out := make([]hit, len(notes))

	for i, n := range notes {
		id, err := types.ParseNote(n.note)
		if err != nil {
			panic(err)
		}

		out[i] = {
			row: n.row,
			note: types.Note(int(id) + 12).String(),
			vol: n.vol,
		}
	}

	return out
}

// verse is the main calm section, with the felt lead carrying the tune
func verse(s *song.Song, k *kit, second, final bool) *song.Pattern {
	w := arr{
		p: s.Pattern(rows),
		k: k,
	}
	prog, tune := verseA, themeA

	if second {
		prog, tune = verseB, themeA2
	}

	for b, c := range prog {
		w.padBar(b, c, 0x1c)
		w.keysBar(b, c, 0x1b)
		w.bassBar(b, c, second, 0x36)
		w.subBar(b, c, 0x1d)
		w.drums(b, 1)
		w.line(b, tune[b], k.lead, chLead, 0x2a, 0x74)

		switch {
		case final:
			w.line(b, up(tune[b]), k.bell, chBell, 0x1d, 0x94)
		case b%2 == 1:
			w.sparkle(b, 14, 0x12)
		}

		if second {
			w.arpBar(b, c, 0x12)
		}
	}

	return w.p
}

func main() {
	s := song.New("sunroom", "DeepSeek V4.1 Flash", numChannels)

	s.Timing(speed, tempo)

	air := airSample(8_192, 0xa17)
	pad := padSample(8_192, 0xb22)
	keys := keysSample(2.6)
	bass := bassSample(4_096)
	sub := subSample(4_096)
	lead := feltLeadSample(10)
	bell := bellSample(2.4)
	pluck := pluckSample(1.1)
	kick := kickSample()
	brush := brushSample(0xd44)
	shaker := shakerSample(0xe55)
	ride := rideSample(0xf66)
	swell := swellSample(2.6, 0x177)
	k := &kit{
		keys: s.Instrument({
			Name: "felt keys",
			WAV: toWAV(keys),
			Volume: 50,
			Pan: 128,
			Fadeout: 12_000,
		}),
		pad: s.Instrument({
			Name: "warm pad",
			WAV: toWAV(pad),
			Loop: true,
			Volume: 32,
			Pan: 128,
			Envelope: song.Points(0, 0, 28, 64, 150, 54),
			Fadeout: 3_500,
		}),
		air: s.Instrument({
			Name: "soft air",
			WAV: toWAV(air),
			Loop: true,
			Volume: 15,
			Pan: 128,
			Envelope: song.Points(0, 0, 80, 64),
			Fadeout: 8_000,
		}),
		bass: s.Instrument({
			Name: "round bass",
			WAV: toWAV(bass),
			Loop: true,
			Volume: 58,
			Pan: 128,
			Envelope: song.Points(0, 0, 8, 64, 200, 56),
			Fadeout: 8_000,
		}),
		sub: s.Instrument({
			Name: "deep sub",
			WAV: toWAV(sub),
			Loop: true,
			Volume: 44,
			Pan: 128,
			Envelope: song.Points(0, 0, 12, 64, 200, 58),
			Fadeout: 6_000,
		}),
		lead: s.Instrument({
			Name: "felt lead",
			WAV: toWAV(lead),
			Volume: 46,
			Pan: 128,
			Envelope: song.Points(0, 0, 1, 64),
			Fadeout: 12_000,
		}),
		bell: s.Instrument({
			Name: "music box",
			WAV: toWAV(bell),
			Volume: 36,
			Pan: 128,
			Fadeout: 16_000,
		}),
		pluck: s.Instrument({
			Name: "glass pluck",
			WAV: toWAV(pluck),
			Volume: 28,
			Pan: 128,
			Fadeout: 16_000,
		}),
		kick: s.Instrument({
			Name: "soft kick",
			WAV: toWAV(kick),
			Volume: 58,
			Pan: 128,
		}),
		brush: s.Instrument({
			Name: "brush",
			WAV: toWAV(brush),
			Volume: 38,
			Pan: 128,
		}),
		shaker: s.Instrument({
			Name: "shaker",
			WAV: toWAV(shaker),
			Volume: 22,
			Pan: 128,
		}),
		ride: s.Instrument({
			Name: "soft ride",
			WAV: toWAV(ride),
			Volume: 18,
			Pan: 128,
		}),
		swell: s.Instrument({
			Name: "reverse swell",
			WAV: toWAV(swell),
			Volume: 28,
			Pan: 128,
		}),
	}
	a1 := verse(s, k, false, false)
	a2 := verse(s, k, true, false)
	b1 := lift(s, k, false)
	b2 := lift(s, k, true)

	s.Play(intro(s, k, false), intro(s, k, true), a1, a2, b1, b2, breath(s, k), verse(s, k, false, true), b2, outro(s, k, false), outro(s, k, true))
	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
