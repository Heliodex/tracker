// Command track21 writes "rain on wires", a downtempo ambient-electronic track, as an XM module,
// song.xm, in this folder.
//
// The track is built from soft, looping synth voices: a detuned pad, a round saw bass, a pure
// lead and a quiet noise bed, over a half-time beat. There are no samples and no breakbeats -
// just slow chords, a simple melody and plenty of space. Every sample is synthesised here.
//
// Build it from anywhere inside the repository with go run ./tracks/track21, or with tracker build.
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
	// rng is a small deterministic random generator, so every build makes the same samples
	rng struct {
		state uint64
	}

	// event is one note in a melodic phrase, on a row of its bar
	event struct {
		row   int
		note  string
		slide bool
		vol   int
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		pad, bass, lead, kick, snare, hat, air *song.Instrument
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
	chPadHi
	chBass
	chLead
	chKick
	chSnare
	chHat
	chAir
	numChannels
)

const (
	// rows is a full section: eight bars of sixteen rows
	rows = 128
	bars = 8
	// sixteenth-note rows at a slow, half-time tempo
	speed = 6
	tempo = 90
	// base is C-4
	base = 261.6255653005986
)

// rate is the rate at which C-4 plays
var rate = 8363.0

var (
	// chords of the progression: Am, F, C, G, each held for two bars
	chords = [4][3]string{
		{"A-3", "C-4", "E-4"},
		{"F-3", "A-3", "C-4"},
		{"C-3", "E-3", "G-3"},
		{"G-2", "B-2", "D-3"},
	}
	basses = [4]string{"A-2", "F-2", "C-2", "G-2"}
	// the progression played across the eight bars of a section
	progression = [8]int{0, 0, 1, 1, 2, 2, 3, 3}

	// lead phrases, one per chord: two bars of (row, note, slide, volume)
	phrases = [4][2][]event{
		{ // A minor
			{{0, "A-4", false, 0x30}, {6, "C-5", true, 0x30}, {10, "E-5", false, 0x2c}},
			{{0, "A-4", false, 0x30}, {6, "G-4", true, 0x30}, {10, "E-4", false, 0x2a}, {14, "D-4", false, 0x26}},
		},
		{ // F
			{{0, "F-4", false, 0x30}, {6, "A-4", true, 0x30}, {10, "C-5", false, 0x2c}},
			{{0, "F-4", false, 0x30}, {6, "E-4", true, 0x30}, {10, "D-4", false, 0x2a}, {14, "C-4", false, 0x26}},
		},
		{ // C
			{{0, "C-4", false, 0x30}, {6, "E-4", true, 0x30}, {10, "G-4", false, 0x2c}},
			{{0, "C-4", false, 0x30}, {6, "B-3", true, 0x30}, {10, "A-3", false, 0x2a}, {14, "G-3", false, 0x26}},
		},
		{ // G
			{{0, "G-3", false, 0x30}, {6, "B-3", true, 0x30}, {10, "D-4", false, 0x2c}},
			{{0, "G-3", false, 0x30}, {6, "A-3", true, 0x30}, {10, "G-3", false, 0x2a}, {14, "A-4", false, 0x30}},
		},
	}
)

// addWave adds a sine at a whole number of cycles over the buffer, so a loop joins without a click
func addWave(out []float64, cycles, amp, phase float64) {
	for i := range out {
		out[i] += amp * math.Sin(2*math.Pi*(cycles*float64(i)/float64(len(out))+phase))
	}
}

// next returns a deterministic value from -1 to 1
func (r *rng) next() float64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ z>>30) * 0xBF58476D1CE4E5B9
	z = (z ^ z>>27) * 0x94D049BB133111EB
	z ^= z >> 31

	return float64(z)/float64(math.MaxUint64)*2 - 1
}

// next01 returns a deterministic value from 0 to 1
func (r *rng) next01() float64 {
	return r.next()*0.5 + 0.5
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

	scale := 0.92 / peak

	for i := range samples {
		samples[i] *= scale
	}

	return samples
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

// toWAV turns floating-point samples into a 16-bit mono WAV file
func toWAV(samples []float64) []byte {
	pcm := make([]byte, len(samples)*2)

	for i, s := range samples {
		v := int16(math.Round(math.Max(-1, math.Min(1, s)) * 32767))

		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(v))
	}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

// kickSample is a soft pitch-swept kick with a gentle click
func kickSample() []float64 {
	n := int(0.5 * rate)
	out := make([]float64, n)
	r := &rng{state: 0x1001}

	var phase float64

	for i := range out {
		t := float64(i) / rate
		f := 140 + (42-140)*(1-math.Exp(-t*22))
		phase += f / rate
		body := math.Sin(2*math.Pi*phase) * math.Exp(-t*14)
		click := r.next() * math.Exp(-t*90) * 0.3
		out[i] = body + click
	}

	return normalise(fadeOut(out, int(0.04*rate)))
}

// snareSample is a noisy snare with a tuned body
func snareSample() []float64 {
	n := int(0.4 * rate)
	out := make([]float64, n)
	r := &rng{state: 0x2002}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(raw)
	lp := lowpass(raw, 0.15)

	var phase float64

	for i := range out {
		t := float64(i) / rate
		phase += 170 / rate
		noise := hp[i]*math.Exp(-t*14)*0.6 + lp[i]*math.Exp(-t*10)*0.25
		body := math.Sin(2*math.Pi*phase) * math.Exp(-t*22) * 0.3
		snap := r.next() * math.Exp(-t*60) * 0.45
		out[i] = noise + body + snap
	}

	return normalise(fadeOut(out, int(0.05*rate)))
}

// hatSample is a short closed hat
func hatSample() []float64 {
	n := int(0.09 * rate)
	out := make([]float64, n)
	r := &rng{state: 0x3003}
	raw := make([]float64, n)

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(highpass(raw))

	for i := range out {
		t := float64(i) / rate
		out[i] = hp[i] * math.Exp(-t*40) * 0.5
	}

	return normalise(fadeOut(out, int(0.03*rate)))
}

// bassSample is a round looping saw bass, tuned to C-2
func bassSample(frames int) []float64 {
	out := make([]float64, frames)
	c := math.Round(base/4 * float64(frames) / rate)

	for h := 1; h <= 8; h++ {
		amp := 1 / math.Pow(float64(h), 1.4)
		addWave(out, c*float64(h), amp, 0)
		addWave(out, c*float64(h)+2, amp*0.4, 0.5)
	}

	addWave(out, math.Round(c/2), 0.45, 0)

	return normalise(out)
}

// padSample is a soft detuned pad, tuned to C-4
func padSample(frames int) []float64 {
	out := make([]float64, frames)
	c := math.Round(base * float64(frames) / rate)

	for h := 1; h <= 10; h++ {
		amp := 1 / math.Pow(float64(h), 1.3)

		if h > 2 && h < 6 {
			// scoop the muddy lower mids
			amp *= 0.35
		}

		if h > 8 {
			amp *= 1.6
		}

		addWave(out, c*float64(h), amp, 0)
		addWave(out, c*float64(h)+1, amp*0.5, 0.5)
	}

	addWave(out, math.Round(c/2), 0.12, 0)

	return normalise(out)
}

// leadSample is a pure, slightly reedy lead, tuned to C-4
func leadSample(frames int) []float64 {
	out := make([]float64, frames)
	c := math.Round(base * float64(frames) / rate)

	addWave(out, c, 0.7, 0)
	addWave(out, c*2, 0.18, 0)
	addWave(out, c*3, 0.09, 0.5)

	return normalise(out)
}

// airSample is a quiet loop of high partials: a breath of noise behind the track
func airSample(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{state: seed}

	for range 160 {
		hz := 1400 + r.next01()*3600
		cycles := math.Max(1, math.Round(hz*float64(frames)/rate))
		addWave(out, cycles, 0.012+0.025*r.next01(), r.next01())
	}

	return normalise(out)
}

// transpose moves a note by semitones
func transpose(note string, semis int) string {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	v := int(n) + semis

	if v < 1 || v > 96 {
		panic("track21: " + note + " transposed out of range")
	}

	return types.Note(v).String()
}

// at returns the row of row r in bar b
func at(b, r int) int {
	return b*song.RowsPerBar + r
}

// slide is a portamento effect, for lead notes that glide into place
func slide() song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect = 0x03
		c.EffectParameter = 0x08

		return nil
	}
}

// pad plays the two outer voices of a chord, held across the bar
func (w pattern) pad(b int, chord [3]string, vol int) {
	w.p.Hit(at(b, 0), chPadLo, chord[0], w.k.pad, song.Vol(vol))
	w.p.Hit(at(b, 0), chPadHi, chord[2], w.k.pad, song.Vol(vol))
}

// bass plays the root of a chord on beat one, optionally with a fifth on beat three
func (w pattern) bass(b int, root string, vol int, fifth bool) {
	w.p.Hit(at(b, 0), chBass, root, w.k.bass, song.Vol(vol))

	if fifth {
		w.p.Hit(at(b, 8), chBass, transpose(root, 7), w.k.bass, song.Vol(vol-0x08))
	}
}

// beat plays the half-time groove on one bar: kick on beat one, snare backbeat, hats
func (w pattern) beat(b int, accent bool) {
	w.p.Hit(at(b, 0), chKick, "C-4", w.k.kick, song.Vol(0x44))

	if accent {
		w.p.Hit(at(b, 4), chKick, "C-4", w.k.kick, song.Vol(0x38))
	}

	w.p.Hit(at(b, 8), chSnare, "C-4", w.k.snare, song.Vol(0x40))

	for _, r := range song.Steps(0, song.RowsPerBar, 2) {
		vol := 0x28

		if r == 0 {
			vol = 0x34
		}

		if accent && r%4 == 0 {
			vol = 0x3c
		}

		w.p.Hit(at(b, r), chHat, "C-4", w.k.hat, song.Vol(vol))
	}
}

// lead plays the melodic phrase of a chord across two bars
func (w pattern) lead(b int, phrase [2][]event, louder bool) {
	boost := 0

	if louder {
		boost = 0x06
	}

	for bar, events := range phrase {
		for _, e := range events {
			opts := []song.Opt{song.Vol(e.vol + boost)}

			if e.slide {
				opts = append(opts, slide())
			}

			w.p.Hit(at(b+bar, e.row), chLead, e.note, w.k.lead, opts...)
		}
	}
}

// air starts the noise bed at the top of a pattern
func (w pattern) air(b, vol int) {
	w.p.Hit(at(b, 0), chAir, "C-4", w.k.air, song.Vol(vol))
}

// silence cuts every channel at the end of a pattern
func (w pattern) silence(lastRow int) {
	for _, ch := range []int{chPadLo, chPadHi, chBass, chLead, chKick, chSnare, chHat, chAir} {
		w.p.Hit(lastRow, ch, "###", nil)
	}
}

func main() {
	s := song.New("rain on wires", "Nemotron 3.5 Super", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		pad: s.Instrument(song.Instrument{
			Name:     "soft pad",
			WAV:      toWAV(padSample(8192)),
			Loop:     true,
			Volume:   16,
			Pan:      128,
			Envelope: song.Points(0, 0, 32, 60),
			Fadeout:  6000,
		}),
		bass: s.Instrument(song.Instrument{
			Name:     "round bass",
			WAV:      toWAV(bassSample(4096)),
			Loop:     true,
			Volume:   30,
			Pan:      128,
			Envelope: song.Points(0, 0, 16, 52),
			Fadeout:  1800,
		}),
		lead: s.Instrument(song.Instrument{
			Name:     "pure lead",
			WAV:      toWAV(leadSample(4096)),
			Loop:     true,
			Volume:   24,
			Pan:      112,
			Envelope: song.Points(0, 0, 6, 64),
			Fadeout:  1000,
		}),
		kick: s.Instrument(song.Instrument{
			Name:   "soft kick",
			WAV:    toWAV(kickSample()),
			Volume: 50,
			Pan:    128,
		}),
		snare: s.Instrument(song.Instrument{
			Name:   "dusty snare",
			WAV:    toWAV(snareSample()),
			Volume: 42,
			Pan:    132,
		}),
		hat: s.Instrument(song.Instrument{
			Name:   "closed hat",
			WAV:    toWAV(hatSample()),
			Volume: 30,
			Pan:    160,
		}),
		air: s.Instrument(song.Instrument{
			Name:     "noise bed",
			WAV:      toWAV(airSample(8192, 0x7000)),
			Loop:     true,
			Volume:   12,
			Pan:      128,
			Envelope: song.Points(0, 20, 64, 16),
			Fadeout:  8192,
		}),
	}

	intro := s.Pattern(64)
	w := pattern{intro, k}

	w.air(0, 0x10)

	for b := range 4 {
		ch := progression[b]

		if b%2 == 0 {
			w.pad(b, chords[ch], 0x28)
		}

		if b == 0 {
			w.bass(b, basses[ch], 0x30, false)
		}
	}

	w.silence(63)

	// the main groove, played for verse and chorus
	mainSection := func(louder bool) *song.Pattern {
		p := s.Pattern(rows)
		m := pattern{p, k}

		m.air(0, 0x0e)

		for b := range bars {
			ch := progression[b]

			if b%2 == 0 {
				m.pad(b, chords[ch], 0x2c)
			}

			m.bass(b, basses[ch], 0x34, b%4 != 3)
			m.beat(b, louder && b%2 == 1)

			if b%2 == 0 {
				m.lead(b, phrases[ch], louder)
			}
		}

		m.silence(rows - 1)
		return p
	}

	verse := mainSection(false)
	chorus := mainSection(true)

	// breakdown: no drums, just the voices and the bed
	breakdown := s.Pattern(rows)
	d := pattern{breakdown, k}

	d.air(0, 0x12)

	for b := range bars {
		ch := progression[b]

		if b%2 == 0 {
			d.pad(b, chords[ch], 0x26)
		}

		if b%4 == 0 {
			d.bass(b, basses[ch], 0x2a, false)
		}

		if b%2 == 0 {
			d.lead(b, phrases[ch], false)
		}
	}

	d.silence(rows - 1)

	// outro: the last chord holds while everything else drifts away
	outro := s.Pattern(64)
	o := pattern{outro, k}

	o.air(0, 0x0c)

	for b := range 4 {
		ch := progression[b]

		if b%2 == 0 {
			o.pad(b, chords[ch], 0x24)
		}

		if b < 2 {
			o.bass(b, basses[ch], 0x28, false)
			o.lead(b, phrases[ch], false)
		}
	}

	o.silence(63)

	patterns := []*song.Pattern{
		intro,
		verse,
		chorus,
		breakdown,
		chorus,
		verse,
		outro,
	}

	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
