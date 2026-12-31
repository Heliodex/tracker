package main

import (
	"encoding/binary"
	"log"
	"math"
	"math/bits"
	"math/cmplx"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/wav"
)

type (
	// rng is a small deterministic random generator, so every build renders the same samples
	rng struct {
		state uint64
	}

	// partial is one decaying sine of a struck or plucked sound: its ratio to the fundamental, its level, and its decay per second
	partial struct {
		ratio, amp, decay float64
	}

	// comb is a feedback delay with a lowpass in its loop, one of the echoes that make up a reverb
	comb struct {
		buf []float64
		pos int
		low, feedback, damp float64
	}
)

const (
	// Samples are rendered at two or four times the rate C-4 plays at, and played one or two octaves up to compensate. That keeps the top end that a sample at the plain rate loses.
	rateMid = 2 * recipe.Rate
	rateHigh = 4 * recipe.Rate
	// loopFrames is the length of the looping samples, a power of two for the Fourier transform, and close to four seconds
	loopFrames = 1 << 16
)

// next returns a value from -1 to 1
func (r *rng) next() float64 {
	r.state += 0x9e37_79b9_7f4a_7c15
	z := r.state
	z = (z ^ z>>30) * 0xbf58_476d_1ce4_e5b9
	z = (z ^ z>>27) * 0x94d0_49bb_1331_11eb
	z ^= z >> 31

	return float64(z)/float64(math.MaxUint64)*2 - 1
}

// noise returns white noise
func noise(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{
		state: seed,
	}

	for i := range out {
		out[i] = r.next()
	}

	return out
}

// lowpass is a one-pole filter with its corner at hz
func lowpass(in []float64, hz, rate float64) []float64 {
	out := make([]float64, len(in))
	a := 1 - math.Exp(-2*math.Pi*hz/rate)

	var y float64

	for i, v := range in {
		y += a * (v - y)
		out[i] = y
	}

	return out
}

// highpass is what lowpass takes away
func highpass(in []float64, hz, rate float64) []float64 {
	out := lowpass(in, hz, rate)

	for i, v := range in {
		out[i] = v - out[i]
	}

	return out
}

// resonate is a two-pole bandpass around hz, narrower as q rises
func resonate(in []float64, hz, q, rate float64) []float64 {
	out := make([]float64, len(in))
	w := 2 * math.Pi * hz / rate
	alpha := math.Sin(w) / (2 * q)

	var x1, x2, y1, y2 float64

	for i, x := range in {
		y := (alpha*(x-x2) + 2*math.Cos(w)*y1 - (1-alpha)*y2) / (1 + alpha)
		x1, x2, y1, y2 = x, x1, y, y1
		out[i] = y
	}

	return out
}

// normalise scales a sample so its peak is at the given level
func normalise(in []float64, level float64) []float64 {
	var peak float64

	for _, v := range in {
		peak = math.Max(peak, math.Abs(v))
	}

	if peak == 0 {
		return in
	}

	for i := range in {
		in[i] *= level / peak
	}

	return in
}

// fadeOut brings the last part of a one-shot down to silence, so it never ends on a click
func fadeOut(in []float64, frames int) []float64 {
	frames = min(frames, len(in))

	for i := range frames {
		in[len(in)-1-i] *= float64(i) / float64(frames)
	}

	return in
}

// saturate rounds off the peaks of a sample, which makes the rest of it louder and warmer
func saturate(in []float64, drive float64) []float64 {
	normalise(in, drive)

	for i, v := range in {
		in[i] = math.Tanh(v)
	}

	return in
}

// toWAV turns samples into a 16-bit mono WAV file
func toWAV(in []float64) []byte {
	pcm := make([]byte, len(in)*2)

	for i, v := range in {
		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(int16(math.Round(max(-1, min(1, v))*32_767))))
	}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

// strike sums decaying partials of hz, with a short rounded attack
func strike(hz, rate, seconds, attack float64, partials []partial) []float64 {
	out := make([]float64, int(seconds*rate))

	for n, p := range partials {
		if hz*p.ratio > rate*0.45 {
			continue
		}

		// the phases are spread out, so the partials do not all peak together
		phase := float64(n*n) * 0.9

		for i := range out {
			t := float64(i) / rate
			out[i] += p.amp * math.Exp(-p.decay*t) * math.Sin(2*math.Pi*hz*p.ratio*t+phase)
		}
	}

	for i := range min(len(out), int(attack*rate)) {
		out[i] *= 0.5 - 0.5*math.Cos(math.Pi*float64(i)/(attack*rate))
	}

	return fadeOut(out, int(0.15*rate))
}

// mix adds b, scaled by level, onto a
func mix(a, b []float64, level float64) []float64 {
	for i := range min(len(a), len(b)) {
		a[i] += b[i] * level
	}

	return a
}

// decay fades a sample exponentially, at a rate per second
func decay(in []float64, perSecond, rate float64) []float64 {
	for i := range in {
		in[i] *= math.Exp(-perSecond * float64(i) / rate)
	}

	return in
}

// step runs one sample through the comb
func (c *comb) step(in float64) float64 {
	out := c.buf[c.pos]
	c.low += c.damp * (out - c.low)
	c.buf[c.pos] = in + c.low*c.feedback
	c.pos = (c.pos + 1) % len(c.buf)

	return out
}

// reverb returns only the reflections of a sample in a small bright room, padded to the given length. Two seeds give two different rooms, which played left and right make one wide one.
func reverb(in []float64, seconds, tail, rate float64, seed uint64) []float64 {
	r := &rng{
		state: seed,
	}
	out := make([]float64, int(seconds*rate))
	predelay := int(0.012 * rate)

	for _, ms := range []float64{29.7, 34.1, 37.3, 41.1, 43.7, 47.9, 53.3, 59.1} {
		length := (ms + 1.6*r.next()) / 1_000
		c := &comb{
			buf: make([]float64, int(length*rate)),
			feedback: math.Pow(0.001, length/tail),
			damp: 1 - math.Exp(-2*math.Pi*4_200/rate),
		}

		for i := range out {
			var x float64

			if j := i - predelay; j >= 0 && j < len(in) {
				x = in[j]
			}

			out[i] += c.step(x)
		}
	}

	// allpass filters smear the echoes into a wash
	for _, ms := range []float64{12.6, 7.9, 4.3, 1.7} {
		buf := make([]float64, int((ms+0.5*r.next())/1_000*rate))

		for i, x := range out {
			j := i % len(buf)
			y := buf[j] - 0.6*x
			buf[j] = x + 0.6*y
			out[i] = y
		}
	}

	return fadeOut(highpass(out, 220, rate), int(0.5*rate))
}

// inverse is an unscaled inverse Fourier transform, in place, for a power of two bins
func inverse(x []complex128) {
	n := len(x)
	shift := 64 - bits.Len(uint(n-1))

	for i := range x {
		if j := int(bits.Reverse64(uint64(i)) >> shift); j > i {
			x[i], x[j] = x[j], x[i]
		}
	}

	for size := 2; size <= n; size *= 2 {
		turn := cmplx.Rect(1, 2*math.Pi/float64(size))

		for start := 0; start < n; start += size {
			w := complex(1, 0)

			for k := range size / 2 {
				a, b := x[start+k], x[start+k+size/2]*w
				x[start+k], x[start+k+size/2] = a+b, a-b
				w *= turn
			}
		}
	}
}

// ensemble is a looping sound of many players: each harmonic is a narrow cloud of partials with random phases, spread by a number of cents, around one steady player at the level of solo. The steady one keeps the sound from fading in and out as the others drift. It is built from whole cycles, so the loop has no seam.
func ensemble(hz, rate, cents, solo float64, harmonics []float64, seed uint64) []float64 {
	r := &rng{
		state: seed,
	}
	x := make([]complex128, loopFrames)
	bin := rate / loopFrames

	for h, amp := range harmonics {
		centre := hz * float64(h+1) / bin
		width := max(centre*(math.Exp2(cents/1_200)-1), 0.6)

		if (centre+3*width)*bin > rate*0.45 {
			break
		}

		for k := int(centre - 3*width); k <= int(centre+3*width)+1; k++ {
			if k < 1 {
				continue
			}

			d := (float64(k) - centre) / width
			x[k] += cmplx.Rect(amp*math.Exp(-d*d)/math.Sqrt(width), math.Pi*r.next())
		}

		x[int(math.Round(centre))] += cmplx.Rect(amp*solo, math.Pi*r.next())
	}

	inverse(x)

	out := make([]float64, loopFrames)

	for i, v := range x {
		out[i] = real(v)
	}

	return out
}

// rolloff lists harmonic levels falling as a power of the harmonic number
func rolloff(count int, power float64) []float64 {
	out := make([]float64, count)

	for i := range out {
		out[i] = math.Pow(float64(i+1), -power)
	}

	return out
}

// thumbPiano is the main voice, a kalimba: a nearly pure tine, a glassy overtone that dies at once, and the knock of a thumb on the box
func thumbPiano(hz float64) []float64 {
	out := strike(hz, rateHigh, 2.2, 0.002, {
		{1, 1, 2.1},
		{1.003, 0.22, 1.5},
		{2.0, 0.16, 4},
		{3.01, 0.07, 7},
		{5.42, 0.13, 13},
		{8.9, 0.035, 26},
	})
	knock := decay(resonate(noise(len(out), 0x51), 640, 3, rateHigh), 70, rateHigh)

	return normalise(mix(out, knock, 0.35), 0.95)
}

// nylon is a soft guitar string. A string plucked a fifth of the way along misses every fifth harmonic, and its high harmonics die first.
func nylon(hz float64) []float64 {
	partials := make([]partial, 0, 36)

	for h := 1; h <= 18; h++ {
		n := float64(h)
		amp := math.Abs(math.Sin(math.Pi*n*0.21)) / math.Pow(n, 1.35)
		ratio := n * math.Sqrt(1+0.00006*n*n)
		// a string swings in two directions, slightly out of tune, and one of them rings longer
		partials = append(partials, {ratio, amp, 1.9 + 0.55*n + 0.05*n*n}, {ratio * 1.0009, amp * 0.35, 1 + 0.4*n})
	}

	out := strike(hz, rateMid, 2.4, 0.003, partials)
	raw := noise(len(out), 0x52)
	body := decay(mix(resonate(raw, 105, 4, rateMid), resonate(raw, 215, 5, rateMid), 0.8), 24, rateMid)
	nail := decay(resonate(raw, 2_400, 1.2, rateMid), 160, rateMid)

	mix(out, body, 0.45)
	mix(out, nail, 0.35)

	return normalise(out, 0.95)
}

// felt is an upright piano with the practice pedal down: two strings a hair apart, few high harmonics, and a dull hammer
func felt(hz float64) []float64 {
	partials := make([]partial, 0, 20)

	for h := 1; h <= 10; h++ {
		n := float64(h)
		amp := math.Exp(-0.62 * (n - 1))
		ratio := n * math.Sqrt(1+0.0003*n*n)
		partials = append(partials, {ratio, amp, 0.8 + 0.55*n}, {ratio * 1.0011, amp * 0.6, 0.5 + 0.4*n})
	}

	out := strike(hz, rateMid, 3.2, 0.008, partials)
	hammer := decay(lowpass(noise(len(out), 0x53), 420, rateMid), 45, rateMid)

	return normalise(mix(out, hammer, 0.9), 0.95)
}

// upright is a round plucked bass whose growl fades quickly to leave the fundamental
func upright(hz float64) []float64 {
	partials := make([]partial, 0, 12)

	for h := 1; h <= 12; h++ {
		n := float64(h)
		partials = append(partials, {n, math.Pow(n, -1.25), 0.55 + 0.95*(n-1)})
	}

	out := strike(hz, rateMid, 3, 0.005, partials)

	for i, v := range out {
		out[i] = math.Tanh(1.3 * v)
	}

	thumb := decay(lowpass(noise(len(out), 0x54), 700, rateMid), 60, rateMid)

	return normalise(mix(out, thumb, 0.35), 0.95)
}

// breeze is the pad, wide and dark
func breeze(seed uint64) func(hz float64) []float64 {
	return func(hz float64) []float64 {
		return normalise(ensemble(hz, rateMid, 14, 1, rolloff(14, 1.7), seed), 0.9)
	}
}

// sail is the sustained lead of the chorus, close to a small string section
func sail(seed uint64) func(hz float64) []float64 {
	return func(hz float64) []float64 {
		return normalise(saturate(ensemble(hz, rateMid, 7, 2.2, rolloff(16, 1.25), seed), 1.6), 0.9)
	}
}

// reed is a mellow squeezebox, strongest on its odd harmonics
func reed(hz float64) []float64 {
	return normalise(ensemble(hz, rateMid, 3.5, 2.5, {1, 0.22, 0.42, 0.1, 0.16, 0.05, 0.07, 0.02, 0.02}, 0x57), 0.9)
}

// kick is a soft drum whose pitch drops from a knock to a thump
func kick(float64) []float64 {
	out := make([]float64, 2*recipe.Frames(0.45))

	var phase float64

	for i := range out {
		t := float64(i) / rateMid
		phase += (50 + 95*math.Exp(-t*34)) / rateMid
		out[i] = math.Tanh(2.2 * math.Sin(2*math.Pi*phase) * math.Exp(-t*7))
	}

	click := decay(lowpass(noise(len(out), 0x61), 1_800, rateMid), 160, rateMid)

	return normalise(fadeOut(mix(out, click, 0.5), 800), 0.97)
}

// snap is the backbeat: a soft snare and a finger snap together, in a small room
func snap(float64) []float64 {
	raw := noise(int(0.5*rateHigh), 0x62)
	wires := decay(highpass(lowpass(raw, 6_500, rateHigh), 900, rateHigh), 21, rateHigh)
	fingers := decay(resonate(raw, 1_750, 4, rateHigh), 38, rateHigh)
	out := strike(1, rateHigh, 0.5, 0.001, {{186, 0.55, 24}, {292, 0.22, 32}})

	mix(out, wires, 0.62)
	mix(out, fingers, 1.5)

	mix(out, reverb(out, 0.5, 0.45, rateHigh, 0x63), 0.1)

	return normalise(fadeOut(saturate(out, 2.5), 4_000), 0.95)
}

// shaker is a handful of rice, thrown forward and then landing
func shaker(float64) []float64 {
	out := highpass(highpass(noise(4*recipe.Frames(0.12), 0x64), 4_800, rateHigh), 3_000, rateHigh)

	for i := range out {
		t := float64(i) / rateHigh
		out[i] *= 0.35*math.Exp(-math.Pow((t-0.012)/0.008, 2)) + math.Exp(-math.Pow((t-0.034)/0.012, 2)) + 0.25*math.Exp(-t*50)
	}

	return normalise(fadeOut(out, 400), 0.9)
}

// peg is a wooden clothes peg closing on the line
func peg(float64) []float64 {
	out := strike(1, rateHigh, 0.3, 0.0006, {{1_130, 1, 75}, {1_720, 0.5, 95}, {2_890, 0.35, 140}, {540, 0.3, 60}})

	return normalise(fadeOut(mix(out, reverb(out, 0.3, 0.3, rateHigh, 0x65), 0.12), 3_000), 0.9)
}

// jingles is a small tambourine
func jingles(float64) []float64 {
	raw := noise(4*recipe.Frames(0.4), 0x66)
	out := decay(highpass(raw, 6_000, rateHigh), 42, rateHigh)

	for i, hz := range []float64{5_230, 6_710, 7_940, 9_380, 11_200} {
		mix(out, decay(resonate(raw, hz, 40, rateHigh), 13+3*float64(i), rateHigh), 1.6)
	}

	return normalise(fadeOut(out, 3_000), 0.9)
}

// gust is a soft cymbal that falls away, or, backwards, one that rises into the next section
func gust(backwards bool) func(float64) []float64 {
	return func(float64) []float64 {
		const seconds = 2.4

		raw := noise(4*recipe.Frames(seconds), 0x67)
		out := highpass(lowpass(raw, 7_000, rateHigh), 2_500, rateHigh)

		for i, hz := range []float64{3_170, 4_390, 5_610, 7_150, 8_830} {
			mix(out, resonate(raw, hz, 30, rateHigh), 0.7-0.08*float64(i))
		}

		for i := range out {
			t := float64(i) / rateHigh

			if backwards {
				out[i] *= math.Pow(t/seconds, 3)
			} else {
				out[i] *= math.Exp(-t*2.6) * min(t/0.004, 1)
			}
		}

		return normalise(fadeOut(out, 900), 0.9)
	}
}

// room makes a sound's reflections, for playing beside the dry sound
func room(sound func(hz float64) []float64, rate float64, seed uint64) func(hz float64) []float64 {
	return func(hz float64) []float64 {
		return normalise(reverb(sound(hz), 3.2, 2.1, rate, seed), 0.9)
	}
}
