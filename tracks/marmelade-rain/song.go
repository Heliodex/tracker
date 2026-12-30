// Command marmelade-rain writes "marmelade rain", an atmospheric jungle track, as an XM module, song.xm, in this folder.
//
// The track takes its cue from marmelade_dream.xm: a hazy, vocal-heavy breakbeat at a slow jungle tempo, stitched together from chopped breaks and long detuned pads. Every sample here is synthesised in this file rather than taken from that module, so the folder holds only this program.
//
// Build it from anywhere inside the repository with go run ./tracks/marmelade-rain, or with tracker build.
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
	// Sample synthesis
	rng struct {
		state uint64
	}

	// event is one note or note-off in a melodic phrase, on a row of its bar
	event struct {
		row int
		note string
		slide bool
		vol int
	}

	// chord is one bar of harmony: pads, a bass root and fifth, an arpeggio and two vocal phrases. The answer phrase keeps the same first and last notes, so it slots into the line where the plain phrase would, but takes a different path through the bar
	chord struct {
		pad [3]string
		bass, fifth string
		arp [8]string
		phrase, phraseAlt []event
		bell string
		minor bool
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		pad, choir, air, lead, bell, vox, bass, kick, snare, hat, open, chop, breakLoop, crash, riser, boom *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}
)

// channels, in the order they appear in the tracker
const (
	chPadLo = iota
	chPadMid
	chPadHi
	chBreath
	chAir
	chLead
	chBell
	chVox
	chBass
	chKick
	chSnare
	chHat
	chOpen
	chChopL
	chChopR
	chBreak
	chFX
	numChannels
)

const (
	// rows is a full section: eight bars of sixteen rows
	rows = 128
	// the rows are sixteenth notes at 150 BPM, which gives a slow jungle roll
	speed = 6
	tempo = 150
	// base is C-4
	base = 261.6255653005986
)

var (
	// rate is the rate at which C-4 plays
	rate = 8_363.0
	cm = chord{
		pad: {"C-4", "D#4", "G-4"},
		bass: "C-2",
		fifth: "G-2",
		arp: {"C-5", "D#5", "G-5", "C-6", "G-5", "D#5", "C-5", "G-4"},
		phrase: {
			{
				row: 0,
				note: "G-4",
				slide: false,
				vol: 0,
			},
			{
				row: 4,
				note: "C-5",
				slide: false,
				vol: 0,
			},
			{
				row: 8,
				note: "D#5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "D-5",
				slide: true,
				vol: -2,
			},
		},
		phraseAlt: {
			{
				row: 4,
				note: "C-5",
				slide: false,
				vol: 0,
			},
			{
				row: 6,
				note: "D#5",
				slide: true,
				vol: -2,
			},
			{
				row: 11,
				note: "D-5",
				slide: true,
				vol: -2,
			},
		},
		bell: "G-6",
		minor: true,
	}
	ab = chord{
		pad: {"G#3", "C-4", "D#4"},
		bass: "G#2",
		fifth: "D#3",
		arp: {"G#4", "C-5", "D#5", "G#5", "D#5", "C-5", "G#4", "D#4"},
		phrase: {
			{
				row: 0,
				note: "C-5",
				slide: true,
				vol: -2,
			},
			{
				row: 6,
				note: "D#5",
				slide: false,
				vol: 0,
			},
			{
				row: 10,
				note: "F-5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "D#5",
				slide: true,
				vol: -2,
			},
		},
		phraseAlt: {
			{
				row: 0,
				note: "C-5",
				slide: true,
				vol: -2,
			},
			{
				row: 4,
				note: "G#4",
				slide: false,
				vol: 0,
			},
			{
				row: 8,
				note: "C-5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "D#5",
				slide: false,
				vol: 0,
			},
		},
		bell: "D#6",
	}
	eb = chord{
		pad: {"D#4", "G-4", "A#4"},
		bass: "D#2",
		fifth: "A#2",
		arp: {"D#5", "G-5", "A#5", "D#6", "A#5", "G-5", "D#5", "A#4"},
		phrase: {
			{
				row: 0,
				note: "D#5",
				slide: false,
				vol: 0,
			},
			{
				row: 8,
				note: "D-5",
				slide: true,
				vol: -2,
			},
			{
				row: 10,
				note: "C-5",
				slide: true,
				vol: -2,
			},
			{
				row: 12,
				note: "A#4",
				slide: true,
				vol: -2,
			},
		},
		phraseAlt: {
			{
				row: 0,
				note: "D#5",
				slide: false,
				vol: 0,
			},
			{
				row: 6,
				note: "G-5",
				slide: false,
				vol: 0,
			},
			{
				row: 10,
				note: "F-5",
				slide: true,
				vol: -2,
			},
		},
		bell: "F#6",
	}
	bb = chord{
		pad: {"A#3", "D-4", "F-4"},
		bass: "A#2",
		fifth: "F-2",
		arp: {"A#4", "D-5", "F-5", "A#5", "F-5", "D-5", "A#4", "F-4"},
		phrase: {
			{
				row: 0,
				note: "D-5",
				slide: false,
				vol: 0,
			},
			{
				row: 4,
				note: "F-5",
				slide: false,
				vol: 0,
			},
			{
				row: 6,
				note: "D#5",
				slide: true,
				vol: -2,
			},
			{
				row: 8,
				note: "D-5",
				slide: true,
				vol: -2,
			},
		},
		phraseAlt: {
			{
				row: 0,
				note: "D-5",
				slide: false,
				vol: 0,
			},
			{
				row: 8,
				note: "F-5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "D#5",
				slide: true,
				vol: -2,
			},
			{
				row: 14,
				note: "D-5",
				slide: true,
				vol: -2,
			},
		},
		bell: "G#6",
	}
	fm = chord{
		pad: {"F-3", "G#3", "C-4"},
		bass: "F-2",
		fifth: "C-3",
		arp: {"F-4", "G#4", "C-5", "F-5", "C-5", "G#4", "F-4", "C-4"},
		phrase: {
			{
				row: 0,
				note: "C-5",
				slide: false,
				vol: 0,
			},
			{
				row: 4,
				note: "F-5",
				slide: false,
				vol: 0,
			},
			{
				row: 8,
				note: "D#5",
				slide: true,
				vol: -2,
			},
			{
				row: 12,
				note: "D-5",
				slide: true,
				vol: -2,
			},
		},
		phraseAlt: {
			{
				row: 0,
				note: "C-5",
				slide: false,
				vol: 0,
			},
			{
				row: 6,
				note: "F-5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "D#5",
				slide: true,
				vol: -2,
			},
		},
		bell: "C-6",
		minor: true,
	}
	gMaj = chord{
		pad: {"G-3", "B-3", "D-4"},
		bass: "G-2",
		fifth: "D-3",
		arp: {"G-4", "B-4", "D-5", "G-5", "D-5", "B-4", "G-4", "D-4"},
		phrase: {
			{
				row: 0,
				note: "B-4",
				slide: false,
				vol: 0,
			},
			{
				row: 4,
				note: "D-5",
				slide: false,
				vol: 0,
			},
			{
				row: 8,
				note: "G-5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "F#5",
				slide: true,
				vol: -2,
			},
			{
				row: 14,
				note: "G-5",
				slide: true,
				vol: -2,
			},
		},
		phraseAlt: {
			{
				row: 0,
				note: "B-4",
				slide: false,
				vol: 0,
			},
			{
				row: 6,
				note: "G-5",
				slide: false,
				vol: 0,
			},
			{
				row: 12,
				note: "F#5",
				slide: true,
				vol: -2,
			},
			{
				row: 14,
				note: "G-5",
				slide: true,
				vol: -2,
			},
		},
		bell: "D-6",
	}
	// i - VI - III - VII, the dark four-bar loop the track keeps returning to. The phrases are one connected line across the loop, diatonic to C minor: climb the Cm triad, resolve D to C over the Ab barline, fall by step over the Eb bar, settle on the Bb third
	verse = []chord{cm, ab, eb, bb}
	// the same shape pushed towards the dominant, for breaks and builds. The Fm phrase falls the same way, so the D to C resolution works here too, and the line peaks on the G major root before the loop
	turn = []chord{fm, ab, bb, gMaj}
)

// addWave adds a sine at a whole number of cycles over the buffer, so a loop joins without a click
func addWave(out []float64, cycles, amp, phase float64) {
	for i := range out {
		out[i] += amp * math.Sin(2*math.Pi*(cycles*float64(i)/float64(len(out))+phase))
	}
}

// arpType gives the arpeggio that turns a mono vocal stab into the chord: minor or major
func arpType(c chord) int {
	if c.minor {
		return 0x037
	}

	return 0x047
}

// at returns the row of row r in bar b
func at(bar, row int) int {
	return bar*song.RowsPerBar + row
}

// barChord returns the chord of bar b from a four-bar progression
func barChord(cs []chord, b int) chord {
	return cs[b%len(cs)]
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

// formantGain shapes a harmonic series like a voice
func formantGain(hz float64) float64 {
	g := 0.10

	for _, f := range []struct {
		centre, width, gain float64
	}{
		{
			centre: 700,
			width: 380,
			gain: 0.80,
		},
		{
			centre: 1_220,
			width: 520,
			gain: 0.55,
		},
		{
			centre: 2_600,
			width: 950,
			gain: 0.45,
		},
	} {
		g += f.gain * math.Exp(-math.Pow((hz-f.centre)/f.width, 2))
	}

	return g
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

// normalise scales a buffer to full scale, so every sample starts at a predictable level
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

// bassSample is two detuned saws with a sub, tuned to C-4
func bassSample(frames int) []float64 {
	out := make([]float64, frames)
	c := math.Round(base * float64(frames) / rate)

	for h := 1; h <= 10; h++ {
		amp := 1 / math.Pow(float64(h), 2.2)

		addWave(out, c*float64(h), amp, 0)

		if h <= 4 {
			addWave(out, c*float64(h)+1, amp*0.55, 0.25)
		}
	}

	addWave(out, math.Round(c/2), 0.70, 0)
	addWave(out, math.Round(c/4), 0.18, 0)

	return normalise(out)
}

// bellSample is a struck bell with inharmonic partials, tuned to C-4
func bellSample(sec float64) []float64 {
	n := int(sec * rate)
	out := make([]float64, n)

	for _, p := range []struct {
		ratio, amp, decay float64
	}{
		{
			ratio: 1,
			amp: 0.55,
			decay: 2.2,
		},
		{
			ratio: 2.01,
			amp: 0.20,
			decay: 3.0,
		},
		{
			ratio: 2.76,
			amp: 0.16,
			decay: 3.6,
		},
		{
			ratio: 5.40,
			amp: 0.08,
			decay: 5.0,
		},
		{
			ratio: 8.93,
			amp: 0.04,
			decay: 7.0,
		},
	} {
		for i := range out {
			t := float64(i) / rate
			env := math.Min(t/0.004, 1) * math.Exp(-p.decay*t)
			out[i] += p.amp * env * math.Sin(2*math.Pi*base*p.ratio*t)
		}
	}

	return normalise(out)
}

// boomSample is a low sine drop for the last transition
func boomSample() []float64 {
	n := int(1.2 * rate)
	out := make([]float64, n)

	var phase float64

	for i := range out {
		t := float64(i) / rate
		f := 34 + 70*math.Exp(-t*2.2)
		phase += f / rate
		out[i] = math.Sin(2*math.Pi*phase) * math.Exp(-t*3)
	}

	return normalise(fadeOut(out, 300))
}

// breakSample stitches the drum one-shots into one bar at the song tempo
func breakSample(kick, snare, hat, open []float64) []float64 {
	n := int(math.Round(60.0 / float64(tempo) * 4 * rate))
	out := make([]float64, n)
	step := float64(n) / 16
	pos := func(s int) int {
		return int(math.Round(float64(s) * step))
	}
	mix := func(at int, src []float64, gain float64) {
		for i, v := range src {
			j := at + i
			if j >= len(out) {
				break
			}

			out[j] += v * gain
		}
	}

	for s := range 16 {
		gain := 0.33

		if s%4 == 0 {
			gain = 0.55
		}

		mix(pos(s), hat, gain)
	}

	for _, h := range []struct {
		step int
		gain float64
	}{
		{
			step: 0,
			gain: 0.95,
		},
		{
			step: 3,
			gain: 0.52,
		},
		{
			step: 7,
			gain: 0.70,
		},
		{
			step: 10,
			gain: 0.86,
		},
		{
			step: 14,
			gain: 0.48,
		},
	} {
		mix(pos(h.step), kick, h.gain)
	}

	for _, h := range []struct {
		step int
		gain float64
	}{
		{
			step: 4,
			gain: 0.88,
		},
		{
			step: 12,
			gain: 1.0,
		},
		{
			step: 15,
			gain: 0.32,
		},
	} {
		mix(pos(h.step), snare, h.gain)
	}

	mix(pos(6), open, 0.46)
	mix(pos(14), open, 0.42)

	return normalise(fadeOut(out, 160))
}

// brighten mixes a looping air sample into a pad, adding top end without adding mud
func brighten(base, air []float64, amount float64) []float64 {
	out := append([]float64(nil), base...)

	for i := range out {
		out[i] += air[i%len(air)] * amount
	}

	return normalise(out)
}

// chopSample lifts a short snare slice out of the break, for the pitched chop line
func chopSample(breakBuf []float64) []float64 {
	step := float64(len(breakBuf)) / 16
	length := int(0.24 * rate)
	start := int(4 * step)

	if start+length > len(breakBuf) {
		length = len(breakBuf) - start
	}

	out := append([]float64(nil), breakBuf[start:start+length]...)
	fadeIn := min(48, len(out))
	fadeOutLen := min(300, len(out))

	for i := range fadeIn {
		out[i] *= float64(i) / float64(fadeIn)
	}

	for i := range fadeOutLen {
		out[len(out)-1-i] *= float64(i) / float64(fadeOutLen)
	}

	return normalise(out)
}

// air adds the breathy high texture, alternating sides each bar
func (w pattern) air(b int, note string, vol int) {
	pan := 0x50

	if b%2 == 1 {
		pan = 0xb0
	}

	w.p.Hit(at(b, 0), chAir, note, w.k.air, song.VolOpts(vol, song.Pan(pan))...)
}

// bass plays a reese bass: a long root, or a root that slides to the fifth in the second half of the bar
func (w pattern) bass(b int, c chord, style, vol int) {
	w.p.Hit(at(b, 0), chBass, c.bass, w.k.bass, song.VolOpts(vol)...)

	if style == 0 {
		return
	}

	if style == 1 {
		w.p.Hit(at(b, 10), chBass, c.fifth, w.k.bass, song.VolOpts(vol-0x06, effect(0x03, 0x06))...)
		return
	}

	for _, h := range []struct {
		row int
		note string
		vol int
	}{
		{
			row: 6,
			note: c.bass,
			vol: vol - 0x04,
		},
		{
			row: 10,
			note: c.fifth,
			vol: vol - 0x02,
		},
		{
			row: 14,
			note: c.bass,
			vol: vol - 0x08,
		},
	} {
		w.p.Hit(at(b, h.row), chBass, h.note, w.k.bass, song.VolOpts(h.vol, effect(0x03, 0x08))...)
	}
}

// bellAccent drops one high bell note, panned away from the voice
func (w pattern) bellAccent(b int, c chord, vol, row int) {
	if c.bell == "" {
		return
	}

	pan := 0x60

	if b%2 == 0 {
		pan = 0xa0
	}

	w.p.Hit(at(b, row), chBell, c.bell, w.k.bell, song.VolOpts(vol, song.Pan(pan))...)
}

// breakBeat starts the sampled break at the top of a bar
func (w pattern) breakBeat(b, vol int) {
	w.p.Hit(at(b, 0), chBreak, "C-4", w.k.breakLoop, song.VolOpts(vol)...)
}

// choir adds a long formant voice above the pads
func (w pattern) choir(b int, c chord, vol int) {
	w.p.Hit(at(b, 0), chBreath, c.pad[1], w.k.choir, song.VolOpts(vol, song.Pan(0x70))...)
	w.p.Hit(at(b, 8), chBreath, "###", nil)
}

// chops plays a pitched slice of the break. The first note sets the pan, the rest slide into place.
func (w pattern) chops(b int, notes [8]string, vol, pan, slide, ch int) {
	for i, note := range notes {
		opts := []song.Opt{song.Vol(vol)}

		if i == 0 {
			opts = append(opts, song.Pan(pan))
		} else {
			opts = append(opts, effect(0x03, slide))
		}

		if i%2 == 0 {
			opts[0] = song.Vol(vol + 0x06)
		}

		w.p.Hit(at(b, i*2), ch, note, w.k.chop, opts...)
	}
}

// fill rolls the snare over the last beat of a bar
func (w pattern) fill(b int) {
	for i, r := range []int{12, 13, 14, 15} {
		w.p.Hit(at(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(0x24+i*0x08, song.Pan(0x78+i*0x08))...)
	}
}

// fx plays a one-shot on the effects channel
func (w pattern) fx(b, row int, note string, ins *song.Instrument, vol int) {
	w.p.Hit(at(b, row), chFX, note, ins, song.VolOpts(vol)...)
}

// hats plays closed hats every step rows, with accents on the beats
func (w pattern) hats(b, step, baseVol, accentVol int) {
	for i, r := range song.Steps(0, song.RowsPerBar, step) {
		vol, pan := baseVol, 0x70

		if r%4 == 0 {
			vol = accentVol
		}

		if i%2 == 1 {
			pan = 0xa0
		}

		w.p.Hit(at(b, r), chHat, "C-4", w.k.hat, song.VolOpts(vol, song.Pan(pan))...)
	}
}

// drums plays a programmed jungle break. Style 1 is sparse, 2 is a full break and 3 is busy.
func (w pattern) drums(b, style int) {
	if style == 0 {
		return
	}

	step := 4

	if style >= 2 {
		step = 2
	}

	w.hats(b, step, 0x34, 0x48)

	if style >= 2 {
		for i, r := range []int{1, 3, 5, 7, 9, 11, 13, 15} {
			pan := 0x58

			if i%2 == 0 {
				pan = 0xa8
			}

			w.p.Hit(at(b, r), chHat, "C-4", w.k.hat, song.VolOpts(0x28, song.Pan(pan))...)
		}

		w.p.Hit(at(b, 6), chOpen, "C-4", w.k.open, song.VolOpts(0x40, song.Pan(0x60))...)
		w.p.Hit(at(b, 14), chOpen, "C-4", w.k.open, song.VolOpts(0x48, song.Pan(0xa0))...)
	}

	kicks := []int{0}

	if style >= 2 {
		kicks = []int{0, 3, 10}
	}

	if style >= 3 {
		kicks = []int{0, 3, 7, 10, 14}
	}

	for _, r := range kicks {
		vol := 0x34

		if r == 0 {
			vol = 0x50
		}

		w.p.Hit(at(b, r), chKick, "C-4", w.k.kick, song.VolOpts(vol)...)
	}

	w.p.Hit(at(b, 4), chSnare, "C-4", w.k.snare, song.VolOpts(0x48, song.Pan(0x88))...)
	w.p.Hit(at(b, 12), chSnare, "C-4", w.k.snare, song.VolOpts(0x50, song.Pan(0x78))...)

	if style >= 2 {
		w.p.Hit(at(b, 15), chSnare, "C-4", w.k.snare, song.VolOpts(0x22, song.Pan(0x90))...)
	}

	if style >= 3 {
		w.p.Hit(at(b, 7), chSnare, "C-4", w.k.snare, song.VolOpts(0x14, song.Pan(0x98))...)
		w.p.Hit(at(b, 14), chSnare, "C-4", w.k.snare, song.VolOpts(0x1a, song.Pan(0x68))...)
	}
}

// pads holds a chord on the three pad voices, spread across the stereo field
func (w pattern) pads(b int, c chord, vol int) {
	pans := [3]int{0x48, 0x80, 0xb8}

	for i, note := range c.pad {
		w.p.Hit(at(b, 0), chPadLo+i, note, w.k.pad, song.VolOpts(vol, song.Pan(pans[i]))...)
		w.p.Hit(at(b, 8), chPadLo+i, "###", nil)
	}
}

// roll is a snare crescendo from row start up to, but not including, row end
func (w pattern) roll(b, start, end, fromVol, toVol int) {
	for r := start; r < end; r++ {
		t := float64(r-start) / float64(max(1, end-start-1))
		vol := fromVol + int(t*float64(toVol-fromVol))

		w.p.Hit(at(b, r), chSnare, "C-4", w.k.snare, song.VolOpts(vol, song.Pan(0x70+int(t*0x20)))...)
	}
}

// stutter speeds the rows up over the last beat, then restores the song speed
func (w pattern) stutter(b int) {
	w.p.Hit(at(b, 8), chFX, "...", nil, effect(0x0f, 4))
	w.p.Hit(at(b, 12), chFX, "...", nil, effect(0x0f, 3))
	w.p.Hit(at(b, 14), chFX, "...", nil, effect(0x0f, 6))
}

// voxPhrase plays the vocal phrase of a chord, or its answer variant; slide notes glide into place
func (w pattern) voxPhrase(b int, c chord, vol int, alt bool) {
	phrase := c.phrase

	if alt {
		phrase = c.phraseAlt
	}

	for _, e := range phrase {
		if e.note == "###" {
			w.p.Hit(at(b, e.row), chLead, "###", nil)
			continue
		}

		opts := []song.Opt{song.Vol(vol + e.vol)}

		if e.slide {
			opts = append(opts, effect(0x03, 0x08))
		}

		w.p.Hit(at(b, e.row), chLead, e.note, w.k.lead, opts...)
	}
}

// build brings the drums and a snare roll back
func build(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b := range rows / song.RowsPerBar {
		c := barChord(turn, b)

		w.pads(b, c, 0x24)
		w.choir(b, c, 0x1e)
		w.bass(b, c, 1, 0x32)

		style := 1

		if b >= 2 {
			style = 2
		}

		if b >= 4 {
			style = 3
		}

		w.drums(b, style)

		if b >= 4 {
			w.chops(b, c.arp, 0x40, 0x60, 0x18, chChopL)
		}

		if b >= 6 {
			w.voxPhrase(b, c, 0x28, true)
			w.roll(b, 0, 16, 0x16, 0x38)
		}
	}

	w.fx(7, 0, "C-5", k.riser, 0x44)
	w.stutter(7)

	return w.p
}

// intro opens with pads and breath, then lets the break surface
func intro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b := range rows / song.RowsPerBar {
		c := barChord(verse, b)

		w.pads(b, c, 0x1a)

		if b%2 == 0 {
			w.choir(b, c, 0x16)
		}

		if b >= 2 {
			w.air(b, c.pad[2], 0x1a)
		}

		if b == 4 || b == 6 {
			w.voxPhrase(b, c, 0x20, b == 6)
		}

		if b >= 4 && b%2 == 1 {
			w.bellAccent(b, c, 0x26, 14)
		}
	}

	w.breakBeat(6, 0x18)
	w.fx(7, 0, "C-4", k.riser, 0x30)
	w.roll(7, 8, 16, 0x14, 0x30)

	return w.p
}

// outro lets the last chord ring out over the rain
func outro(s *song.Song, k *kit) *song.Pattern {
	// the final C minor, held while the rain runs out
	const last int = 3

	w := pattern{
		p: s.Pattern(rows / 2),
		k: k,
	}

	for b := range 3 {
		c := barChord(verse, b)

		w.pads(b, c, 0x1e)
		w.choir(b, c, 0x1a)

		if b == 0 {
			w.fx(b, 0, "C-4", k.crash, 0x40)
			w.bass(b, c, 0, 0x2a)
		}

		if b == 2 {
			w.voxPhrase(b, c, 0x24, false)
			w.bellAccent(b, c, 0x26, 14)
		}
	}

	w.pads(last, cm, 0x1a)
	w.choir(last, cm, 0x16)
	w.bass(last, cm, 0, 0x22)
	w.bellAccent(last, cm, 0x28, 14)
	// ease the sustained bass away while the last chord releases
	for r := 8; r < 15; r++ {
		for _, ch := range []int{chBass} {
			w.p.Hit(at(last, r), ch, "...", nil, effect(0x0a, 0x02))
		}
	}

	for _, ch := range []int{
		chLead,
		chBell,
		chVox,
		chBass,
		chKick,
		chSnare,
		chHat,
		chOpen,
		chChopL,
		chChopR,
		chBreak,
		chBreath,
		chFX,
	} {
		w.p.Hit(rows/2-1, ch, "###", nil)
	}

	return w.p
}

// voxStab drops a short vocal chord on an offbeat
func (w pattern) voxStab(b, row int, note string, vol, arp int) {
	w.p.Hit(at(b, row), chVox, note, w.k.vox, song.VolOpts(vol, effect(0x00, arp))...)
}

// reverseSamples returns the buffer reversed
func reverseSamples(in []float64) []float64 {
	out := make([]float64, len(in))

	for i := range in {
		out[i] = in[len(in)-1-i]
	}

	return out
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

// crashSample is a bright metallic wash
func crashSample(sec float64, seed uint64) []float64 {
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
		out[i] = hp[i] * math.Exp(-t*2.6) * 0.85

		for _, hz := range []float64{3_150, 3_480, 3_760, 4_050} {
			out[i] += 0.05 * math.Sin(2*math.Pi*hz*t) * math.Exp(-t*3.2)
		}
	}

	return normalise(fadeOut(out, 300))
}

// hatSample is a short closed hat
func hatSample(seed uint64) []float64 {
	n := int(0.11 * rate)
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
		out[i] = hp[i] * math.Exp(-t*58)
	}

	return normalise(fadeOut(out, 60))
}

// kickSample is a deep pitch-swept kick with a click
func kickSample(seed uint64) []float64 {
	n := int(0.55 * rate)
	out := make([]float64, n)
	r := &rng{
		state: seed,
	}

	var phase float64

	for i := range out {
		t := float64(i) / rate
		f := 46 + 170*math.Exp(-t*34)
		phase += f / rate
		body := math.Sin(2*math.Pi*phase) * math.Exp(-t*8)
		click := r.next() * math.Exp(-t*70) * 0.45
		out[i] = body + click
	}

	return normalise(fadeOut(out, 120))
}

// openHatSample is a longer, softer hat
func openHatSample(seed uint64) []float64 {
	n := int(0.48 * rate)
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
		out[i] = hp[i] * math.Exp(-t*12)
	}

	return normalise(fadeOut(out, 250))
}

// next01 returns a deterministic value from 0 to 1
func (r *rng) next01() float64 {
	return r.next()*0.5 + 0.5
}

// airSample is a soft loop of mid-high partials: a breath of air that still loops without a click. Few partials and a strong roll-off, so it reads as haze rather than hiss
func airSample(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{
		state: seed,
	}

	for range 140 {
		hz := 700 + r.next01()*2_500
		cycles := math.Max(1, math.Round(hz*float64(frames)/rate))
		amp := (0.02 + 0.07*r.next01()) * (0.15 + 0.85*math.Exp(-math.Pow((hz-1_600)/1_100, 2)))

		addWave(out, cycles, amp, r.next01())
	}

	return normalise(out)
}

// padSample is a lush detuned pad, tuned to C-4
func padSample(frames int, formant bool, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{
		state: seed,
	}
	c := math.Round(base * float64(frames) / rate)

	for h := 1; h <= 15; h++ {
		hz := base * float64(h)
		amp := 1 / math.Pow(float64(h), 1.05)

		if formant {
			amp *= formantGain(hz)
		} else if hz > 300 && hz < 1_600 {
			// scoop the muddy lower mids, leaving the fundamental and the air above
			amp *= 0.30
		} else if hz > 2_200 {
			amp *= 2.2
		}

		addWave(out, c*float64(h), amp, r.next01())

		if h <= 4 {
			addWave(out, c*float64(h)+1, amp*0.34, r.next01())
		}
	}

	addWave(out, math.Round(c/2), 0.18, 0)

	return normalise(out)
}

// choirSample is a formant pad with a slow swell. Every layer is whole cycles, so it loops cleanly.
func choirSample(frames int) []float64 {
	out := padSample(frames, true, 0xc401)

	for i := range out {
		out[i] *= 1 + 0.08*math.Sin(2*math.Pi*float64(i)/float64(frames))
	}

	return normalise(out)
}

// snareSample is a noisy snare with a tuned body
func snareSample(seed uint64) []float64 {
	n := int(0.42 * rate)
	r := &rng{
		state: seed,
	}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(raw)
	lp := lowpass(raw, 0.18)
	out := make([]float64, n)

	for i := range out {
		t := float64(i) / rate
		noise := hp[i]*math.Exp(-t*15)*0.70 + lp[i]*math.Exp(-t*9)*0.35
		body := math.Sin(2*math.Pi*185*t) * math.Exp(-t*20) * 0.38
		top := math.Sin(2*math.Pi*330*t) * math.Exp(-t*28) * 0.14
		out[i] = noise + body + top
	}

	return normalise(fadeOut(out, 150))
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

// upOctave returns note raised an octave, for the right-hand chop line
func upOctave(note string) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	return types.Note(int(n) + 12).String()
}

// breakdown strips the drums away and lets the voices carry the turn
func breakdown(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b := range rows / song.RowsPerBar {
		c := barChord(turn, b)

		w.pads(b, c, 0x1a)
		w.choir(b, c, 0x22)
		w.air(b, c.pad[2], 0x20)

		if b < 2 {
			w.bass(b, c, 0, 0x26)
		}

		if b >= 2 {
			w.voxPhrase(b, c, 0x30, false)

			if b%2 == 0 {
				w.bellAccent(b, c, 0x2e, 14)
			}
		}

		if b >= 4 {
			w.voxStab(b, 8, upOctave(c.pad[0]), 0x30, arpType(c))
		}
	}

	w.fx(7, 0, "C-5", k.riser, 0x40)
	w.roll(7, 12, 16, 0x16, 0x30)

	return w.p
}

// reprise is the breather before the final drop: sparse drums under the answer phrases, so the last full arrangement lands as a climax instead of a third drop in a row
func reprise(s *song.Song, k *kit) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	for b := range rows / song.RowsPerBar {
		c := barChord(verse, b)

		w.pads(b, c, 0x20)
		w.bass(b, c, 1, 0x2e)
		w.drums(b, 1)

		if b%2 == 0 {
			w.choir(b, c, 0x1e)
		} else {
			w.air(b, c.pad[1], 0x18)
		}

		if b >= 2 {
			w.voxPhrase(b, c, 0x2c, true)
		}

		if b%2 == 1 {
			w.voxStab(b, 14, upOctave(c.pad[0]), 0x34, arpType(c))
		}

		if b >= 4 {
			w.bellAccent(b, c, 0x28, 6)
		}
	}

	w.fx(7, 0, "C-5", k.riser, 0x3c)
	w.roll(7, 12, 16, 0x16, 0x30)

	return w.p
}

// reverseUp reverses a phrase and lifts it an octave, so the two chop channels answer each other
func reverseUp(notes [8]string) (out [8]string) {
	for i := range notes {
		out[i] = upOctave(notes[len(notes)-1-i])
	}

	return
}

// dropA is the sampled-break section
func (w pattern) dropA(lead, alt, fillBar bool) {
	for b := range rows / song.RowsPerBar {
		c := barChord(verse, b)

		w.pads(b, c, 0x24)
		w.choir(b, c, 0x1e)

		if b%2 == 1 {
			w.air(b, c.pad[1], 0x1e)
		}

		w.bass(b, c, 1, 0x34)
		w.breakBeat(b, 0x40)
		w.hats(b, 4, 0x22, 0x2e)
		w.p.Hit(at(b, 6), chOpen, "C-4", w.k.open, song.VolOpts(0x30, song.Pan(0x60))...)
		w.p.Hit(at(b, 14), chOpen, "C-4", w.k.open, song.VolOpts(0x38, song.Pan(0xa0))...)

		if b >= 4 {
			w.chops(b, c.arp, 0x40, 0x60, 0x10, chChopL)
			w.chops(b, reverseUp(c.arp), 0x3c, 0xa0, 0x14, chChopR)

			row := 14

			if b%2 == 1 {
				row = 6
			}

			w.bellAccent(b, c, 0x2a, row)
		}

		if lead && b >= 4 {
			w.voxPhrase(b, c, 0x36, alt)
		}

		if b%2 == 0 {
			w.voxStab(b, 14, upOctave(c.pad[0]), 0x2c, arpType(c))
		}

		if b%4 == 0 {
			w.fx(b, 0, "C-4", w.k.crash, 0x38)
		}
	}

	if fillBar {
		w.fill(7)
	}
}

// dropB is the programmed-break section, drier and more forward
func (p pattern) dropB(lead, alt, fillBar bool) {
	for b := range rows / song.RowsPerBar {
		c := barChord(verse, b)

		p.pads(b, c, 0x26)
		p.choir(b, c, 0x20)
		p.bass(b, c, 2, 0x38)
		p.drums(b, 2)
		p.chops(b, c.arp, 0x44, 0x60, 0x18, chChopL)
		p.chops(b, reverseUp(c.arp), 0x3e, 0xa0, 0x1c, chChopR)

		row := 14

		if b%2 == 1 {
			row = 6
		}

		p.bellAccent(b, c, 0x2c, row)

		if lead {
			p.voxPhrase(b, c, 0x36, alt)
		} else if b >= 4 {
			p.voxPhrase(b, c, 0x30, alt)
		}

		if b%2 == 1 {
			p.voxStab(b, 14, upOctave(c.pad[0]), 0x30, arpType(c))
		}

		if b%4 == 0 {
			p.fx(b, 0, "C-4", p.k.crash, 0x38)
		}
	}

	if fillBar {
		p.fill(7)
	}
}

// dropC is the final, full arrangement
func (p pattern) dropC(final bool) {
	for b := range rows / song.RowsPerBar {
		c := barChord(verse, b)

		p.pads(b, c, 0x28)
		p.choir(b, c, 0x22)
		p.air(b, c.pad[1], 0x20)
		p.bass(b, c, 2, 0x3c)
		p.breakBeat(b, 0x2a)
		p.drums(b, 3)
		p.chops(b, c.arp, 0x48, 0x60, 0x20, chChopL)
		p.chops(b, reverseUp(c.arp), 0x42, 0xa0, 0x24, chChopR)

		row := 14

		if b%2 == 1 {
			row = 6
		}

		p.bellAccent(b, c, 0x32, row)
		p.voxPhrase(b, c, 0x3a, final)

		if b%2 == 1 {
			p.voxStab(b, 6, upOctave(c.pad[0]), 0x32, arpType(c))
			p.voxStab(b, 14, upOctave(c.pad[0]), 0x2e, arpType(c))
		}

		p.fx(b, 0, "C-4", p.k.crash, 0x40)
	}

	p.fill(7)

	if final {
		p.fx(7, 8, "C-4", p.k.boom, 0x44)
	}
}

// voxLeadSample is a ghostly vowel that morphs from "oh" to "ah", tuned to C-4
func voxLeadSample(sec float64, seed uint64) []float64 {
	const harmonics = 15

	// the note opens on "oh" and drifts towards "ah"
	formantsA := [][3]float64{{400, 280, 1.0}, {800, 380, 0.65}, {2_600, 900, 0.25}}
	formantsB := [][3]float64{{700, 380, 1.0}, {1_220, 520, 0.70}, {2_600, 950, 0.35}}
	n := int(sec * rate)
	out := make([]float64, n)
	phases := make([]float64, harmonics+1)
	r := &rng{
		state: seed,
	}
	weightsA := make([]float64, harmonics+1)
	weightsB := make([]float64, harmonics+1)

	for h := 1; h <= harmonics; h++ {
		ga, gb := 0.06, 0.06
		hz := base * float64(h)

		for _, f := range formantsA {
			ga += f[2] * math.Exp(-math.Pow((hz-f[0])/f[1], 2))
		}

		for _, f := range formantsB {
			gb += f[2] * math.Exp(-math.Pow((hz-f[0])/f[1], 2))
		}

		weightsA[h] = ga / float64(h)
		weightsB[h] = gb / float64(h)
		phases[h] = r.next01()
	}

	var phase float64

	for i := range out {
		t := float64(i) / rate
		mix := math.Min(t/(sec*0.7), 1)
		vib := 1 + 0.007*math.Sin(2*math.Pi*4.8*t) + 0.003*math.Sin(2*math.Pi*0.9*t)
		phase += base * vib / rate

		var s float64

		for h := 1; h <= harmonics; h++ {
			w := weightsA[h]*(1-mix) + weightsB[h]*mix
			s += w * math.Sin(2*math.Pi*float64(h)*phase+phases[h])
		}

		env := math.Min(t/0.06, 1) * math.Exp(-t*0.38)
		out[i] = (s + r.next()*0.006) * env
	}

	return normalise(fadeOut(out, 500))
}

// voxSample is a breathy formant voice, tuned to C-4
func voxSample(sec float64, formants [][3]float64, seed uint64) []float64 {
	const harmonics = 15

	n := int(sec * rate)
	out := make([]float64, n)
	phases := make([]float64, harmonics+1)
	r := &rng{
		state: seed,
	}
	weights := make([]float64, harmonics+1)

	for h := 1; h <= harmonics; h++ {
		g := 0.06
		hz := base * float64(h)

		for _, f := range formants {
			g += f[2] * math.Exp(-math.Pow((hz-f[0])/f[1], 2))
		}

		weights[h] = g / float64(h)
		phases[h] = r.next01()
	}

	var phase float64

	for i := range out {
		t := float64(i) / rate
		vib := 1 + 0.006*math.Sin(2*math.Pi*5.4*t) + 0.003*math.Sin(2*math.Pi*1.1*t)
		phase += base * vib / rate

		var s float64

		for h := 1; h <= harmonics; h++ {
			s += weights[h] * math.Sin(2*math.Pi*float64(h)*phase+phases[h])
		}

		env := math.Min(t/0.03, 1) * math.Exp(-t*1.7)
		out[i] = (s + r.next()*0.010) * env
	}

	return normalise(out)
}

func main() {
	s := song.New("marmelade rain", "DeepSeek V4.1 Flash", numChannels)

	s.Timing(speed, tempo)

	air := airSample(4_096, 0xbeef)
	pad := brighten(padSample(4_096, false, 0xa_11ce), air, 0.18)
	choir := brighten(choirSample(8_192), air, 0.15)
	voxLead := voxLeadSample(1.6, 0xcafe)
	bell := bellSample(1.4)
	vox := voxSample(1.0, {{700, 380, 1.25}, {1_220, 520, 0.85}, {2_600, 950, 0.45}}, 0xf00d)
	bass := bassSample(4_096)
	kick := kickSample(0x1001)
	snare := snareSample(0x2002)
	hat := hatSample(0x3003)
	open := openHatSample(0x4004)
	crash := crashSample(2.2, 0x5005)
	riser := reverseSamples(crashSample(60.0/float64(tempo)*4, 0x6006))
	boom := boomSample()
	breakBuf := breakSample(kick, snare, hat, open)
	chop := chopSample(breakBuf)
	k := &kit{
		pad: s.Instrument({
			Name: "detuned pad",
			WAV: toWAV(pad),
			Loop: true,
			Volume: 11,
			Pan: 128,
			Envelope: song.Points(0, 0, 6, 64),
			Fadeout: 2_048,
		}),
		choir: s.Instrument({
			Name: "formant choir",
			WAV: toWAV(choir),
			Loop: true,
			Volume: 8,
			Pan: 128,
			Envelope: song.Points(0, 0, 10, 64),
			Fadeout: 2_048,
		}),
		air: s.Instrument({
			Name: "breath air",
			WAV: toWAV(air),
			Loop: true,
			Volume: 34,
			Pan: 128,
			Envelope: song.Points(0, 0, 16, 56),
			Fadeout: 1_024,
		}),
		lead: s.Instrument({
			Name: "ghost voice",
			WAV: toWAV(voxLead),
			Volume: 18,
			Pan: 112,
			Fadeout: 512,
		}),
		bell: s.Instrument({
			Name: "glass bell",
			WAV: toWAV(bell),
			Volume: 30,
			Pan: 160,
		}),
		vox: s.Instrument({
			Name: "marmelade voice",
			WAV: toWAV(vox),
			Volume: 40,
			Pan: 148,
		}),
		bass: s.Instrument({
			Name: "reese bass",
			WAV: toWAV(bass),
			Loop: true,
			Volume: 36,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 512,
		}),
		kick: s.Instrument({
			Name: "deep kick",
			WAV: toWAV(kick),
			Volume: 54,
			Pan: 128,
		}),
		snare: s.Instrument({
			Name: "break snare",
			WAV: toWAV(snare),
			Volume: 48,
			Pan: 136,
		}),
		hat: s.Instrument({
			Name: "tight hat",
			WAV: toWAV(hat),
			Volume: 50,
			Pan: 168,
		}),
		open: s.Instrument({
			Name: "open hat",
			WAV: toWAV(open),
			Volume: 48,
			Pan: 96,
		}),
		chop: s.Instrument({
			Name: "break chop",
			WAV: toWAV(chop),
			Volume: 46,
			Pan: 128,
		}),
		breakLoop: s.Instrument({
			Name: "sampled break",
			WAV: toWAV(breakBuf),
			Volume: 36,
			Pan: 128,
		}),
		crash: s.Instrument({
			Name: "metal crash",
			WAV: toWAV(crash),
			Volume: 46,
			Pan: 128,
		}),
		riser: s.Instrument({
			Name: "reverse crash",
			WAV: toWAV(riser),
			Volume: 46,
			Pan: 128,
		}),
		boom: s.Instrument({
			Name: "sub boom",
			WAV: toWAV(boom),
			Volume: 34,
			Pan: 128,
		}),
	}
	introP := intro(s, k)
	dropA1 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropA1.dropA(false, false, false)

	dropA2 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropA2.dropA(true, false, true)

	// the second pass answers the first: same arrangement, answer phrases
	dropA3 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropA3.dropA(true, true, true)

	dropB1 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropB1.dropB(false, false, false)

	dropB2 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropB2.dropB(true, true, true)

	dropC1 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropC1.dropC(false)

	dropC2 := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	dropC2.dropC(true)

	patterns := []*song.Pattern{
		introP,
		dropA1.p,
		dropA2.p,
		dropB1.p,
		dropA3.p,
		breakdown(s, k),
		build(s, k),
		dropC1.p,
		dropB2.p,
		reprise(s, k),
		dropC2.p,
		outro(s, k),
	}

	s.Play(patterns...)
	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
