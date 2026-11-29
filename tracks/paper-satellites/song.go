// Command paper-satellites writes "paper satellites", an original C-major breakbeat shaped by the pulse and tonal centre of
// the supplied reference. The reference suggests a 120 BPM 4/4 groove, kick on beats one and three, a firm two/four
// backbeat with occasional sixteenth pickups, and a C / Am / F / G harmonic vocabulary. All samples and phrases
// below are newly synthesised and written as an XM module beside this file.
package main

import (
	"encoding/binary"
	"log"
	"math"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/wav"
)

type (
	chord struct {
		pad [3]string
		bass, fifth string
		arp [8]string
		lead [4]string
	}

	kit struct {
		pad, bass, kick, snare, hat, open, rim, lead, pluck, crash, rise *song.Instrument
	}

	arrangement struct {
		p *song.Pattern
		k *kit
		section int
		progression []chord
	}

	rng struct {
		state uint64
	}
)

const (
	chPadL = iota
	chPadC
	chPadR
	chBass
	chKick
	chSnare
	chHat
	chPerc
	chLead
	chArpL
	chArpR
	chFX
	numChannels
)

const (
	base = 261.6255653005986
	rate = 8363.0
	rows = 128
	bars = rows / song.RowsPerBar
	speed = 6
	tempo = 120
)

var (
	aMin = chord{
		pad: [3]string{"A-3", "C-4", "E-4"},
		bass: "A-1",
		fifth: "E-2",
		arp: [8]string{"A-3", "C-4", "E-4", "A-4", "E-4", "C-4", "A-4", "E-4"},
		lead: [4]string{"A-4", "C-5", "E-5", "G-5"},
	}
	cMaj = chord{
		pad: [3]string{"C-4", "E-4", "G-4"},
		bass: "C-2",
		fifth: "G-2",
		arp: [8]string{"C-4", "E-4", "G-4", "C-5", "G-4", "E-4", "C-5", "G-4"},
		lead: [4]string{"C-5", "E-5", "G-5", "E-5"},
	}
	fMaj = chord{
		pad: [3]string{"A-3", "C-4", "F-4"},
		bass: "F-2",
		fifth: "C-3",
		arp: [8]string{"F-3", "A-3", "C-4", "F-4", "C-4", "A-3", "F-4", "C-4"},
		lead: [4]string{"A-4", "C-5", "F-5", "E-5"},
	}
	gMaj = chord{
		pad: [3]string{"G-3", "B-3", "D-4"},
		bass: "G-1",
		fifth: "D-2",
		arp: [8]string{"G-3", "B-3", "D-4", "G-4", "D-4", "B-3", "G-4", "D-4"},
		lead: [4]string{"G-4", "B-4", "D-5", "B-4"},
	}
	liftLoop = []chord{fMaj, gMaj, aMin, gMaj}
	mainLoop = []chord{cMaj, aMin, fMaj, gMaj}
	turnLoop = []chord{aMin, fMaj, cMaj, gMaj}
)

func addWave(out []float64, cycles, amp, phase float64) {
	for i := range out {
		out[i] += amp * math.Sin(2*math.Pi*(cycles*float64(i)/float64(len(out))+phase))
	}
}

func (w arrangement) pick(bar int) chord {
	return w.progression[(bar+w.section/4)%len(w.progression)]
}

func at(bar, row int) int {
	return bar*song.RowsPerBar + row
}

func (w arrangement) arpeggio(bar int, c chord, volume int, dense bool) {
	for i, note := range c.arp {
		ch, pan := chArpL, 0x58
		row := i * 2

		if i%2 == 1 {
			ch, pan = chArpR, 0xA8
		}

		vol := volume

		if i%4 == 0 {
			vol += 4
		}

		w.p.Hit(at(bar, row), ch, note, w.k.pluck, song.VolOpts(vol, song.Pan(pan))...)

		if dense {
			nextCh, nextPan := chArpR, 0xA8

			if ch == chArpR {
				nextCh, nextPan = chArpL, 0x58
			}

			w.p.Hit(at(bar, row+1), nextCh, c.arp[(i+1)%len(c.arp)], w.k.pluck, song.VolOpts(volume-4, song.Pan(nextPan))...)
		}
	}
}

func (w arrangement) bassline(bar int, c chord, volume int, moving bool) {
	w.p.Hit(at(bar, 0), chBass, c.bass, w.k.bass, song.VolOpts(volume)...)

	if moving {
		w.p.Hit(at(bar, 7), chBass, "###", nil)
		w.p.Hit(at(bar, 8), chBass, c.fifth, w.k.bass, song.VolOpts(volume-5)...)
	}

	w.p.Hit(at(bar, 15), chBass, "###", nil)
}

// drums keeps the source's sturdy quarter-note pulse while adding a few soft anticipations and fills.
func (w arrangement) drums(bar, level int) {
	if level == 0 {
		return
	}

	kickRows := []int{0, 8}

	if level >= 2 && bar%4 == 1 {
		kickRows = append(kickRows, 14)
	}

	if level >= 3 && bar%4 == 3 {
		kickRows = append(kickRows, 6)
	}

	for i, row := range kickRows {
		vol := 0x38

		if i > 1 {
			vol = 0x20
		}

		w.p.Hit(at(bar, row), chKick, "C-4", w.k.kick, song.VolOpts(vol)...)
	}

	if level >= 2 || bar%2 == 0 {
		w.p.Hit(at(bar, 4), chSnare, "C-4", w.k.snare, song.VolOpts(0x2E, song.Pan(0x88))...)
		w.p.Hit(at(bar, 12), chSnare, "C-4", w.k.snare, song.VolOpts(0x40, song.Pan(0x78))...)

		if level >= 2 {
			w.p.Hit(at(bar, 12), chPerc, "C-4", w.k.rim, song.VolOpts(0x24, song.Pan(0x90))...)
		}
	}

	if level >= 3 && bar%2 == 1 {
		w.p.Hit(at(bar, 14), chSnare, "C-4", w.k.snare, song.VolOpts(0x1B, song.Pan(0x90))...)
	}

	for i, row := range []int{0, 2, 4, 6, 8, 10, 12, 14} {
		vol := 0x1B

		if row == 2 || row == 6 || row == 10 || row == 14 {
			vol = 0x16
		}

		if row == 0 || row == 8 {
			vol = 0x20
		}

		pan := 0x68

		if i%2 == 1 {
			pan = 0xA0
		}

		w.p.Hit(at(bar, row), chHat, "C-4", w.k.hat, song.VolOpts(vol, song.Pan(pan))...)
	}

	if level >= 3 {
		w.p.Hit(at(bar, 6), chPerc, "C-4", w.k.rim, song.VolOpts(0x18, song.Pan(0x60))...)
		w.p.Hit(at(bar, 14), chPerc, "C-4", w.k.rim, song.VolOpts(0x1C, song.Pan(0xA0))...)

		if bar%4 == 0 {
			w.p.Hit(at(bar, 8), chHat, "C-4", w.k.open, song.VolOpts(0x21, song.Pan(0xB0))...)
		}
	}
}

func (w arrangement) melody(bar int, c chord, volume int, variation bool) {
	rows := [4]int{0, 4, 8, 12}

	if variation {
		rows = [4]int{0, 6, 10, 14}
	}

	for i, note := range c.lead {
		if variation && i == 2 && bar%2 == 1 {
			continue
		}

		w.p.Hit(at(bar, rows[i]), chLead, note, w.k.lead, song.VolOpts(volume+i%2*2, song.Pan(0x68+i*0x18))...)
	}

	w.p.Hit(at(bar, 15), chLead, "###", nil)
}

func (w arrangement) pads(bar int, c chord, volume int) {
	pans := [3]int{0x38, 0x80, 0xC8}

	for i, note := range c.pad {
		ch := chPadL + i

		w.p.Hit(at(bar, 0), ch, note, w.k.pad, song.VolOpts(volume, song.Pan(pans[i]))...)
		w.p.Hit(at(bar, 15), ch, "###", nil)
	}
}

func (w arrangement) transition(bar, volume int, reverse bool) {
	ins := w.k.crash

	if reverse {
		ins = w.k.rise
	}

	w.p.Hit(at(bar, 0), chFX, "C-4", ins, song.VolOpts(volume, song.Pan(0x80))...)
}

func effect(code, param int) song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect, c.EffectParameter = uint8(code), uint8(param)

		return nil
	}
}

func (w arrangement) fade(row, volume int) {
	w.p.Hit(row, chFX, "...", nil, effect(0x10, volume))
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(song.RowsPerBar)

	for i, note := range cMaj.pad {
		p.Hit(0, chPadL+i, note, k.pad, song.VolOpts(0x1C, song.Pan(0x38+i*0x45))...)
		p.Hit(14, chPadL+i, "###", nil)
	}

	p.Hit(0, chBass, cMaj.bass, k.bass, song.VolOpts(0x22)...)
	p.Hit(0, chLead, "G-5", k.lead, song.VolOpts(0x18, song.Pan(0xA0))...)
	p.Hit(14, chBass, "###", nil)
	p.Hit(14, chLead, "###", nil)

	for _, fade := range []struct {
		row, volume int
	}{
		{0, 0x24},
		{4, 0x18},
		{8, 0x0C},
		{12, 0x00},
	} {
		p.Hit(fade.row, chFX, "...", nil, effect(0x10, fade.volume))
	}

	return p
}

func fadeOut(samples []float64, frames int) []float64 {
	frames = min(frames, len(samples))

	for i := range frames {
		samples[len(samples)-frames+i] *= float64(frames-i) / float64(frames)
	}

	return samples
}

func highpass(in []float64) []float64 {
	out := make([]float64, len(in))

	var prev float64

	for i, v := range in {
		out[i] = v - prev
		prev = v
	}

	return out
}

func lowpass(in []float64, amount float64) []float64 {
	out := make([]float64, len(in))

	var prev float64

	for i, v := range in {
		prev += amount * (v - prev)
		out[i] = prev
	}

	return out
}

func normalise(samples []float64) []float64 {
	var peak float64

	for _, v := range samples {
		peak = math.Max(peak, math.Abs(v))
	}

	if peak == 0 {
		return samples
	}

	for i := range samples {
		samples[i] *= 0.94 / peak
	}

	return samples
}

func bassSample(frames int) []float64 {
	out := make([]float64, frames)
	cycles := math.Round(base * float64(frames) / rate)

	for h := 1; h <= 8; h++ {
		addWave(out, cycles*float64(h), 1/math.Pow(float64(h), 2.1), 0)
	}

	addWave(out, math.Round(cycles/2), 0.32, 0)

	return normalise(out)
}

func tapeKeysSample(frames int) []float64 {
	out := make([]float64, frames)
	cycles := math.Round(base * float64(frames) / rate)
	partials := []struct {
		harmonic, amp float64
	}{
		{1, 0.60},
		{2, 0.30},
		{3, 0.16},
		{4, 0.075},
		{6, 0.04},
	}

	for _, p := range partials {
		addWave(out, cycles*p.harmonic, p.amp, 0.12*p.harmonic)
	}

	return normalise(out)
}

func pluckSample(seconds, brightness float64) []float64 {
	out := make([]float64, int(seconds*rate))
	partials := []struct {
		ratio, amp, decay float64
	}{
		{1, 0.60, 2.3},
		{2.01, 0.30, 3.2},
		{3.02, 0.16, 4.2},
		{4.03, brightness, 5.4},
		{6.1, 0.04, 7.0},
	}

	for i := range out {
		t := float64(i) / rate
		attack := math.Min(t/0.004, 1)

		for _, p := range partials {
			out[i] += p.amp * math.Exp(-p.decay*t) * math.Sin(2*math.Pi*base*p.ratio*t+0.12*p.ratio) * attack
		}
	}

	return normalise(fadeOut(out, 500))
}

func rimSample() []float64 {
	out := make([]float64, int(math.Round(0.12*rate)))

	for i := range out {
		t := float64(i) / rate
		out[i] = (math.Sin(2*math.Pi*370*t) + 0.42*math.Sin(2*math.Pi*930*t)) * math.Exp(-t*34)
	}

	return normalise(fadeOut(out, 80))
}

func (r *rng) next() float64 {
	r.state += 0x9E3779B97F4A7C15
	z := r.state
	z = (z ^ z>>30) * 0xBF58476D1CE4E5B9
	z = (z ^ z>>27) * 0x94D049BB133111EB
	z ^= z >> 31

	return float64(z)/float64(math.MaxUint64)*2 - 1
}

func crashSample(seconds float64, seed uint64, reverse bool) []float64 {
	out := make([]float64, int(seconds*rate))
	r := &rng{
		state: seed,
	}
	raw := make([]float64, len(out))

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(raw)

	for i := range out {
		t := float64(i) / rate
		env := math.Exp(-t * 2.7)

		if reverse {
			env = math.Pow(t/seconds, 2.4)
		}

		var metal float64

		for _, hz := range []float64{2670, 3180, 3610, 4070} {
			metal += 0.07 * math.Sin(2*math.Pi*hz*t)
		}

		out[i] = (hp[i]*0.55 + metal) * env
	}

	return normalise(fadeOut(out, 500))
}

func hatSample(seed uint64, seconds, decay float64) []float64 {
	out := make([]float64, int(seconds*rate))
	r := &rng{
		state: seed,
	}
	raw := make([]float64, len(out))

	for i := range raw {
		raw[i] = r.next()
	}

	hp := highpass(highpass(raw))

	for i := range out {
		t := float64(i) / rate
		var metal float64

		for _, hz := range []float64{2670, 3180, 3610} {
			metal += 0.045 * math.Sin(2*math.Pi*hz*t)
		}

		out[i] = (hp[i] + metal) * math.Exp(-t*decay)
	}

	return normalise(fadeOut(out, 100))
}

func kickSample(seed uint64) []float64 {
	out := make([]float64, int(math.Round(0.52*rate)))
	r := &rng{
		state: seed,
	}

	var phase float64

	for i := range out {
		t := float64(i) / rate
		phase += (48 + 115*math.Exp(-t*27)) / rate
		click := r.next() * math.Exp(-t*90) * 0.24
		out[i] = math.Sin(2*math.Pi*phase)*math.Exp(-t*8) + click
	}

	return normalise(fadeOut(out, 240))
}

func padSample(frames int, seed uint64) []float64 {
	out := make([]float64, frames)
	r := &rng{
		state: seed,
	}
	cycles := math.Round(base * float64(frames) / rate)

	for h := 1; h <= 12; h++ {
		amp := 1 / math.Pow(float64(h), 1.35)

		if h > 6 {
			amp *= 0.4
		}

		addWave(out, cycles*float64(h), amp, r.next()*0.02)

		if h <= 4 {
			addWave(out, cycles*float64(h)+1, amp*0.16, r.next())
		}
	}

	addWave(out, math.Round(cycles/2), 0.12, 0)

	return normalise(out)
}

func sectionEnergy(section, bar int) int {
	switch section {
	case 0:
		if bar < 4 {
			return 0
		}

		return 1
	case 1:
		return 1 + bar/4
	case 2, 3, 8, 9:
		return 2 + bar/6
	case 4, 5, 10:
		return 3
	case 6:
		if bar >= 6 {
			return 1
		}

		return 0
	case 7:
		return 1 + bar/3
	case 11:
		return 1
	}

	return 0
}

func pattern(s *song.Song, k *kit, section int, progression []chord) *song.Pattern {
	w := arrangement{
		p: s.Pattern(rows),
		k: k,
		section: section,
		progression: progression,
	}

	for bar := range bars {
		c := w.pick(bar)
		energy := sectionEnergy(section, bar)
		padVol, bassVol := 0x19, 0x2C

		if energy >= 2 {
			padVol, bassVol = 0x20, 0x34
		}

		if energy >= 3 {
			padVol, bassVol = 0x24, 0x38
		}

		w.pads(bar, c, padVol)

		if energy > 0 {
			w.bassline(bar, c, bassVol, energy >= 2 && bar%2 == 1)
		}

		w.drums(bar, energy)

		if section >= 1 && section <= 5 || section >= 7 && section <= 10 {
			if section != 1 || bar >= 4 {
				w.arpeggio(bar, c, 0x1A+energy, energy >= 3)
			}
		}

		if section >= 2 && section <= 5 || section >= 6 && section <= 10 {
			if section != 6 || bar >= 2 {
				w.melody(bar, c, 0x27+energy, (section+bar)%3 == 2)
			}
		}

		if bar == 0 && section > 0 && section < 11 || bar == 4 && section == 5 {
			w.transition(bar, 0x25+energy*2, false)
		}

		if bar == 7 && (section == 0 || section == 6 || section == 7) {
			w.transition(bar, 0x25, true)
		}

		if section == 7 && bar >= 4 {
			w.p.Hit(at(bar, 12), chSnare, "C-4", k.snare, song.VolOpts(0x18+(bar-4)*5)...)
		}

		if section >= 11 {
			w.p.Hit(at(bar, 14), chLead, "###", nil)
		}
	}

	if section == 0 {
		w.fade(0, 0x36)
	}

	if section == 12 {
		w.fade(0, 0x38)
		w.fade(64, 0x28)
		w.fade(96, 0x18)
		w.fade(112, 0x0C)
		w.fade(120, 0x00)

		for ch := range numChannels {
			w.p.Hit(rows-3, ch, "###", nil)
		}
	}

	return w.p
}

func snareSample(seed uint64) []float64 {
	out := make([]float64, int(math.Round(0.36*rate)))
	r := &rng{
		state: seed,
	}
	raw := make([]float64, len(out))

	for i := range raw {
		raw[i] = r.next()
	}

	hp, body := highpass(raw), lowpass(raw, 0.18)

	for i := range out {
		t := float64(i) / rate
		out[i] = hp[i]*(math.Exp(-t*17)*0.68+math.Exp(-t*85)*0.45) + body[i]*math.Exp(-t*12)*0.22 + math.Sin(2*math.Pi*185*t)*math.Exp(-t*19)*0.16
	}

	return normalise(fadeOut(out, 150))
}

func toWAV(samples []float64) []byte {
	pcm := make([]byte, len(samples)*2)

	for i, v := range samples {
		n := int16(math.Round(math.Max(-1, math.Min(1, v)) * 32767))

		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(n))
	}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

func main() {
	s := song.New("paper satellites", "GPT-6 Luna", numChannels)

	s.Timing(speed, tempo)

	pad := s.Instrument(song.Instrument{
		Name: "dusk pad",
		WAV: toWAV(padSample(8192, 0x1801)),
		Loop: true,
		Volume: 26,
		Pan: 128,
		Envelope: song.Points(0, 0, 20, 64, 160, 54),
		Fadeout: 4500,
	})
	bass := s.Instrument(song.Instrument{
		Name: "round bass",
		WAV: toWAV(bassSample(4096)),
		Loop: true,
		Volume: 48,
		Pan: 128,
		Envelope: song.Points(0, 0, 4, 64, 180, 58),
		Fadeout: 6000,
	})
	kick := s.Instrument(song.Instrument{
		Name: "soft kick",
		WAV: toWAV(kickSample(0x1802)),
		Volume: 56,
		Pan: 128,
	})
	snare := s.Instrument(song.Instrument{
		Name: "dust snare",
		WAV: toWAV(snareSample(0x1803)),
		Volume: 48,
		Pan: 128,
	})
	hat := s.Instrument(song.Instrument{
		Name: "closed hat",
		WAV: toWAV(hatSample(0x1804, 0.10, 58)),
		Volume: 40,
		Pan: 128,
	})
	open := s.Instrument(song.Instrument{
		Name: "open hat",
		WAV: toWAV(hatSample(0x1805, 0.34, 15)),
		Volume: 38,
		Pan: 128,
	})
	rim := s.Instrument(song.Instrument{
		Name: "wood click",
		WAV: toWAV(rimSample()),
		Volume: 32,
		Pan: 128,
	})
	lead := s.Instrument(song.Instrument{
		Name: "tape keys",
		WAV: toWAV(tapeKeysSample(256)),
		Loop: true,
		Volume: 40,
		Pan: 128,
		Envelope: song.Points(0, 0, 1, 64, 8, 45, 16, 28, 24, 17, 32, 10, 40, 4, 48, 0),
		Fadeout: 12000,
	})
	pluck := s.Instrument(song.Instrument{
		Name: "glass pluck",
		WAV: toWAV(pluckSample(0.55, 0.16)),
		Volume: 32,
		Pan: 128,
		Fadeout: 10000,
	})
	crash := s.Instrument(song.Instrument{
		Name: "soft crash",
		WAV: toWAV(crashSample(2.4, 0x1806, false)),
		Volume: 34,
		Pan: 128,
	})
	rise := s.Instrument(song.Instrument{
		Name: "reverse wash",
		WAV: toWAV(crashSample(2.4, 0x1807, true)),
		Volume: 30,
		Pan: 128,
	})
	k := &kit{
		pad: pad,
		bass: bass,
		kick: kick,
		snare: snare,
		hat: hat,
		open: open,
		rim: rim,
		lead: lead,
		pluck: pluck,
		crash: crash,
		rise: rise,
	}
	progressions := [][]chord{
		mainLoop,
		mainLoop,
		turnLoop,
		liftLoop,
		mainLoop,
		turnLoop,
		mainLoop,
		liftLoop,
		mainLoop,
		turnLoop,
		mainLoop,
		mainLoop,
		mainLoop,
	}
	patterns := make([]*song.Pattern, 0, len(progressions))

	for section, progression := range progressions {
		patterns = append(patterns, pattern(s, k, section, progression))
	}

	patterns = append(patterns, ending(s, k))

	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
