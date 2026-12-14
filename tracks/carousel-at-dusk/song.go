// Command carousel-at-dusk writes "carousel at dusk", a waltz in E minor, as an XM module, song.xm, in this folder.
//
// The song is in three-four time: a bar is three beats of four rows, so rowsPerBar is 12 rather than song.RowsPerBar. The melody is a music-box tune over a strings pad, a walking bass and brushed drums, with a calliope lead for the chorus.
//
// Build it from anywhere inside the repository with go run ./tracks/carousel-at-dusk, or with tracker build.
package main

import (
	"encoding/binary"
	"log"
	"math"
	"strconv"
	"strings"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
	"github.com/Heliodex/tracker/wav"
)

type (
	// hit is one note at a row within the bar
	hit struct {
		row int
		note string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		pad, bass, pah, lead, calliope, counter, bell, arp, kick, brush, hat *song.Instrument
	}

	// waltz wraps a song pattern with the instruments to play it with
	waltz struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers of an eight-bar pattern. A zero volume leaves that layer out, and an empty phrase is silent.
	// bassFrom is the first bar the bass plays in. leadIns overrides the lead instrument.
	section struct {
		chords []string
		padVol, bassVol, pahVol, leadVol, counterVol, bellVol, arpVol int
		drumStyle, bassFrom int
		lead, counter []string
		leadIns *song.Instrument
	}
)

// channels, in the order they appear in the tracker
const (
	chPad = iota // four pad voices, chPad to chPad+3, for the seventh of the dominant chords
	chBass = 4
	chPah = 5 // four chord voices, chPah to chPah+3
	chLead = 9
	chCounter = 10
	chBell = 11
	chArp = 12
	chKick = 13
	chBrush = 14
	chHat = 15
	numChannels = 16
)

const (
	// rowsPerBar is a waltz bar: three beats of four rows, rather than song.RowsPerBar for common time
	rowsPerBar = 12

	// barsPerPattern is the length of a section, so eight waltz bars
	barsPerPattern = 8

	speed = 6
	tempo = 138
)

var (
	// the samples, all tuned to C-4 (261.34375 Hz), so a 256 or 512 frame loop is clean

	// warm strings: two saws a phase apart for thickness, a triangle above and a sine body below
	padRecipe = recipe.New(512).Saw(recipe.Note(512, "C-4"), 0.16).Saw(recipe.Note(512, "C-4"), 0.1).Phase(0.1).Triangle(recipe.Note(512, "C-5"), 0.05).Sine(recipe.Note(512, "C-3"), 0.12)

	// round bass of a triangle with a sine under it
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.55).Sine(recipe.Note(256, "C-4"), 0.3).Sine(recipe.Note(256, "C-3"), 0.15)

	// soft pluck for the oom-pah-pah chords
	pahRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.3).Sine(recipe.Note(256, "C-5"), 0.1)

	// glass flute for the verse: a sine with a triangle edge
	leadRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.5).Triangle(recipe.Note(256, "C-5"), 0.12).Sine(recipe.Note(256, "C-5"), 0.08)

	// calliope for the chorus: a warm square with a triangle body and a bright sine on top
	calliopeRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.16).Duty(0.3).Triangle(recipe.Note(256, "C-4"), 0.24).Sine(recipe.Note(256, "C-5"), 0.16)

	// mellow horn that answers the lead
	counterRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.3).Sine(recipe.Note(256, "C-5"), 0.14).Square(recipe.Note(256, "C-4"), 0.04)

	// music box: a bright sine with two upper partials
	bellRecipe = recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.4).Sine(recipe.Note(512, "C-5"), 0.2).Sine(recipe.Note(512, "G-5"), 0.07)

	// short bright closed hat
	hatRecipe = recipe.New(300).NoiseLevel(0.5)

	// chordTones is the pitch class of each chord tone, from the root up
	chordTones = map[string][]string{
		"Em": {"E", "G", "B"},
		"C":  {"C", "E", "G"},
		"G":  {"G", "B", "D"},
		"B7": {"B", "D#", "F#", "A"},
		"Am": {"A", "C", "E"},
		"F":  {"F", "A", "C"},
		"D":  {"D", "F#", "A"},
		"Dm": {"D", "F", "A"},
		"E7": {"E", "G#", "B", "D"},
		"Bm": {"B", "D", "F#"},
	}

	// verseChords is i - VI - III - V7 in E minor, the waltz's main loop
	verseChords = []string{"Em", "C", "G", "B7", "Em", "C", "G", "B7"}

	// chorusChords is IV - V - I - vi in G major, twice, with V7 to turn back
	chorusChords = []string{"C", "D", "G", "Em", "C", "D", "G", "B7"}

	// breakChords moves to A minor for the music-box solo
	breakChords = []string{"Am", "Am", "F", "F", "C", "C", "E7", "E7"}

	// bridgeChords opens in A minor and turns home through B7
	bridgeChords = []string{"Am", "F", "C", "G", "Am", "F", "Dm", "B7"}

	// verseLead is the first verse: a question in the first four bars and its answer in the next four
	verseLead = phrases(`
		B4:6 E5:2 G5:4
		G5:4 E5:4 A5:4
		B5:6 A5:2 G5:4
		F#5:8 D#5:4
		E5:2 G5:2 B5:8
		A5:4 G5:4 E5:4
		D5:6 E5:2 F#5:4
		A5:6 F#5:2 D#5:4
	`)

	// verseLead2 is the second verse: the same shape, opening higher and settling lower
	verseLead2 = phrases(`
		G5:6 B5:2 E6:4
		D6:4 B5:4 G5:4
		A5:6 G5:2 E5:4
		F#5:8 D#5:4
		E5:4 G5:4 B5:4
		A5:6 G5:2 E5:4
		D5:2 F#5:2 A5:8
		B5:6 F#5:2 D#5:4
	`)

	// chorusLead is the hook: it climbs to E6 in the fourth bar and falls back
	chorusLead = phrases(`
		E5:2 G5:2 C6:8
		B5:6 A5:2 B5:4
		D6:4 B5:4 G5:4
		E6:6 D6:2 B5:4
		C6:4 B5:4 G5:4
		A5:6 F#5:2 A5:4
		B5:4 D6:4 G5:4
		D#6:6 B5:2 F#5:4
	`)

	// chorusLead2 answers the hook from above, then lands on the tonic
	chorusLead2 = phrases(`
		G5:4 C6:4 E6:4
		D6:6 B5:2 D6:4
		B5:4 D6:4 G6:4
		E6:8 D6:4
		C6:6 B5:2 G5:4
		A5:4 D6:4 F#6:4
		E6:4 D6:4 B5:4
		A5:6 F#5:2 D#5:4
	`)

	// breakLead is the music box alone over A minor
	breakLead = phrases(`
		A5:4 C6:4 E6:4
		D6:6 C6:2 A5:4
		C6:4 A5:4 F5:4
		E5:8 F5:4
		G5:4 C6:4 E6:4
		D6:6 C6:2 G5:4
		B5:4 G#5:4 E5:4
		D5:8 B4:4
	`)

	// bridgeLead starts low and climbs to the last chorus
	bridgeLead = phrases(`
		A4:6 C5:2 E5:4
		F5:6 E5:2 A4:4
		G4:6 C5:2 E5:4
		D5:6 B4:2 G4:4
		A4:2 C5:2 E5:8
		F5:6 A5:2 C6:4
		D6:8 A5:4
		F#5:6 D#5:6
	`)

	// counterVerse holds a chord tone under each bar of the verse
	counterVerse = phrases(`
		B4:12
		G4:12
		D5:12
		F#4:12
		B4:12
		G4:12
		D5:12
		A4:12
	`)

	// counterChorus moves in half notes under the chorus
	counterChorus = phrases(`
		G4:6 E4:6
		A4:12
		B4:6 G4:6
		E4:12
		G4:6 E4:6
		F#4:6 A4:6
		D5:6 B4:6
		D#5:12
	`)

	// outroLead is the music box winding down
	outroLead = phrases(`
		B4:6 E5:2 G5:4
		F#5:8 E5:4
		E5:4 G5:4 B5:4
		A5:8 F#5:4
		E5:2 G5:2 B5:8
		A5:6 F#5:2 D#5:4
		E5:12
		E5:12
	`)
)

// phrases splits a block of one-bar phrases into a line per bar
func phrases(block string) []string {
	var out []string

	for line := range strings.SplitSeq(block, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}

	return out
}

// noteAt parses a note name, failing on a bad one
func noteAt(name string) types.Note {
	n, err := types.ParseNote(name)
	if err != nil {
		log.Fatalf("bad note %q: %v", name, err)
	}

	return n
}

// voice returns the chord's tones from octave up, each above the one before
func voice(chord string, octave int) []string {
	tones, ok := chordTones[chord]
	if !ok {
		log.Fatalf("unknown chord %q", chord)
	}

	out := make([]string, 0, len(tones))
	prev := 0

	for i, tone := range tones {
		v := int(noteAt(tone + "-" + strconv.Itoa(octave)))

		for i > 0 && v <= prev {
			v += 12
		}

		if v > 96 {
			log.Fatalf("chord %q is out of range at octave %d", chord, octave)
		}

		out = append(out, types.Note(v).String())
		prev = v
	}

	return out
}

// root returns the chord's root in the given octave
func root(chord string, octave int) string {
	return voice(chord, octave)[0]
}

// phrase parses "E5:4 G5:4 B5:4" into hits at rows 0, 4 and 8. "r:4" is a rest, and the durations must fill the bar
func phrase(text string) []hit {
	var hits []hit

	row := 0

	for tok := range strings.FieldsSeq(text) {
		name, durText, ok := strings.Cut(tok, ":")
		if !ok {
			log.Fatalf("phrase token %q has no duration", tok)
		}

		d, err := strconv.Atoi(durText)
		if err != nil || d < 1 {
			log.Fatalf("phrase token %q has a bad duration", tok)
		}

		if name != "r" && name != "." {
			hits = append(hits, hit{row, name})
		}

		row += d
	}

	if row != rowsPerBar {
		log.Fatalf("phrase %q fills %d rows, want %d", text, row, rowsPerBar)
	}

	return hits
}

// at returns the row of row r in bar b
func at(bar, row int) int {
	return bar*rowsPerBar + row
}

// pads holds the chord of bar b on the three pad voices, spread across the stereo field. A chord that repeats holds on rather than being struck again
func (w waltz) pads(b int, chord string, vol int, prev string) {
	if vol == 0 || chord == prev {
		return
	}

	pans := [4]int{0x28, 0x70, 0xB0, 0xE8}

	for i, note := range voice(chord, 3) {
		w.p.Hit(at(b, 0), chPad+i, note, w.k.pad, song.VolOpts(vol, song.Pan(pans[i]))...)
	}
}

// bass walks through the bar: root on one, fifth on two and third on three
func (w waltz) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	tones := voice(chord, 2)

	for i, row := range []int{0, 4, 8} {
		note := tones[0]

		switch i {
		case 1:
			note = tones[2]
		case 2:
			note = tones[1]
		}

		w.p.Hit(at(b, row), chBass, note, w.k.bass, song.VolOpts(vol)...)
	}
}

// pah plays the chord on the second and third beats, the pah-pah of the waltz
func (w waltz) pah(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	tones := voice(chord, 4)

	for _, row := range []int{4, 8} {
		for i, note := range tones {
			w.p.Hit(at(b, row), chPah+i, note, w.k.pah, song.VolOpts(vol, song.Pan(0x40+i*0x28))...)
		}
	}
}

// line plays a bar phrase on channel ch with instrument ins, each note held until the next
func (w waltz) line(b, ch int, ins *song.Instrument, text string, vol int, extra ...song.Opt) {
	if vol == 0 || text == "" {
		return
	}

	for _, h := range phrase(text) {
		w.p.Hit(at(b, h.row), ch, h.note, ins, song.VolOpts(vol, extra...)...)
	}
}

// arp plays the chord of bar b as a music-box arpeggio on the bell, rising through root, fifth, third and octave
func (w waltz) arp(b int, chord string, octave, vol int) {
	if vol == 0 {
		return
	}

	tones := voice(chord, octave)
	top := int(noteAt(tones[0])) + 12

	if top > 96 {
		top -= 12
	}

	seq := []int{0, 2, 1, 3, 2, 1}
	notes := []string{tones[0], tones[1], tones[2], types.Note(top).String()}

	for i, row := range []int{0, 2, 4, 6, 8, 10} {
		w.p.Hit(at(b, row), chArp, notes[seq[i]], w.k.arp, song.VolOpts(vol, song.Pan(0x60+i*0x0C))...)
	}
}

// drums plays the waltz's percussion. Style 0 is silent, 1 is a soft kit, 2 adds the off-beat hats, 3 is the full chorus
func (w waltz) drums(b, style int) {
	if style == 0 {
		return
	}

	kicks := []int{0}
	if style >= 3 {
		kicks = append(kicks, 8)
	}

	for _, row := range kicks {
		w.p.Hit(at(b, row), chKick, "C-4", w.k.kick, song.VolOpts(0x40)...)
	}

	for _, row := range []int{4, 8} {
		vol := 0x24
		if style >= 2 {
			vol = 0x2C
		}

		w.p.Hit(at(b, row), chBrush, "C-4", w.k.brush, song.VolOpts(vol)...)
	}

	steps := []int{0, 4, 8}
	if style >= 2 {
		steps = []int{0, 2, 4, 6, 8, 10}
	}

	for _, row := range steps {
		vol := 0x14
		if row%4 == 0 {
			vol = 0x1C
		}

		if style >= 3 {
			vol += 4
		}

		w.p.Hit(at(b, row), chHat, "C-5", w.k.hat, song.VolOpts(vol, song.Pan(0xA0))...)
	}
}

// arrange lays out an eight-bar section
func (w waltz) arrange(sec section) {
	leadIns := w.k.lead
	if sec.leadIns != nil {
		leadIns = sec.leadIns
	}

	prev := ""

	for b, chord := range sec.chords {
		w.pads(b, chord, sec.padVol, prev)
		w.pah(b, chord, sec.pahVol)
		w.arp(b, chord, 5, sec.arpVol)
		w.drums(b, sec.drumStyle)

		if b >= sec.bassFrom {
			w.bass(b, chord, sec.bassVol)
		}

		if b < len(sec.lead) {
			w.line(b, chLead, leadIns, sec.lead[b], sec.leadVol)
		}

		if b < len(sec.counter) {
			w.line(b, chCounter, w.k.counter, sec.counter[b], sec.counterVol)
		}

		prev = chord
	}
}

// newSection starts a pattern of eight waltz bars and lays the section out in it
func newSection(s *song.Song, k *kit, sec section) *song.Pattern {
	w := waltz{s.Pattern(barsPerPattern * rowsPerBar), k}

	w.arrange(sec)

	return w.p
}

// toWAV encodes samples from -1 to 1 as a mono 16-bit WAV file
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

// normalize scales samples so the loudest is at peak
func normalize(samples []float64, peak float64) []float64 {
	var loudest float64

	for _, v := range samples {
		loudest = max(loudest, math.Abs(v))
	}

	if loudest == 0 {
		return samples
	}

	for i := range samples {
		samples[i] *= peak / loudest
	}

	return samples
}

// kickSample synthesises a soft waltz kick: a sine falling from 140 Hz to 45 Hz with a short click, at the tracker's base rate
func kickSample() []float64 {
	const (
		rate = 8363
		frames = 2509 // 0.3 seconds
		fStart, fEnd = 140.0, 45.0
		pitchTime = 0.045
		ampTime = 0.22
	)

	samples := make([]float64, frames)

	var phase float64

	seed := uint32(0x9e3779b9)

	for i := range samples {
		t := float64(i) / rate
		freq := fEnd + (fStart-fEnd)*math.Exp(-t/pitchTime)
		phase += 2 * math.Pi * freq / rate

		seed = seed*1664525 + 1013904223
		noise := float64(int32(seed)) / (1 << 31)

		samples[i] = math.Sin(phase)*math.Exp(-t/ampTime) + noise*0.12*math.Exp(-t/0.004)
	}

	return normalize(samples, 0.9)
}

// brushSample synthesises a brushed snare: band-limited noise with a soft attack and a short tail, at the tracker's base rate
func brushSample() []float64 {
	const (
		rate = 8363
		frames = 2091 // 0.25 seconds
	)

	samples := make([]float64, frames)

	var lp float64

	seed := uint32(0x2545f491)

	for i := range samples {
		t := float64(i) / rate

		seed = seed*1664525 + 1013904223
		noise := float64(int32(seed)) / (1 << 31)

		lp += 0.2 * (noise - lp)
		hp := noise - lp

		env := (1 - math.Exp(-t/0.004)) * math.Exp(-t/0.055)

		samples[i] = (0.7*hp + 0.3*lp) * env
	}

	return normalize(samples, 0.55)
}

func main() {
	s := song.New("carousel at dusk", "SubQ Savant 1.4", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		pad: s.Instrument(song.Instrument{
			Name: "strings",
			Builder: padRecipe,
			Loop: true,
			Volume: 26,
			Pan: 128,
			Envelope: song.Points(0, 0, 8, 64),
			Fadeout: 1024,
		}),
		bass: s.Instrument(song.Instrument{
			Name: "bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 46,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		pah: s.Instrument(song.Instrument{
			Name: "pah",
			Builder: pahRecipe,
			Loop: true,
			Volume: 26,
			Pan: 128,
			Envelope: song.Points(0, 64, 10, 0),
			Fadeout: 512,
		}),
		lead: s.Instrument(song.Instrument{
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 36,
			Pan: 112,
			Envelope: song.Points(0, 0, 3, 64, 24, 48),
			Fadeout: 512,
		}),
		calliope: s.Instrument(song.Instrument{
			Name: "calliope",
			Builder: calliopeRecipe,
			Loop: true,
			Volume: 32,
			Pan: 144,
			Envelope: song.Points(0, 0, 2, 64, 16, 52),
			Fadeout: 512,
		}),
		counter: s.Instrument(song.Instrument{
			Name: "counter",
			Builder: counterRecipe,
			Loop: true,
			Volume: 28,
			Pan: 80,
			Envelope: song.Points(0, 0, 4, 64),
			Fadeout: 768,
		}),
		bell: s.Instrument(song.Instrument{
			Name: "music box",
			Builder: bellRecipe,
			Volume: 30,
			Pan: 160,
			Envelope: song.Points(0, 64, 48, 24, 96, 0),
		}),
		arp: s.Instrument(song.Instrument{
			Name: "sparkle",
			Builder: bellRecipe,
			Volume: 18,
			Pan: 176,
			Envelope: song.Points(0, 64, 20, 16, 48, 0),
		}),
		kick: s.Instrument(song.Instrument{
			Name: "kick",
			WAV: toWAV(kickSample()),
			Volume: 50,
			Pan: 128,
			Envelope: song.Points(0, 64, 20, 0),
		}),
		brush: s.Instrument(song.Instrument{
			Name: "brush",
			WAV: toWAV(brushSample()),
			Volume: 36,
			Pan: 112,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "hat",
			Builder: hatRecipe,
			Volume: 20,
			Pan: 160,
			Envelope: song.Points(0, 64, 3, 0),
		}),
	}
	add := func(sec section) *song.Pattern {
		return newSection(s, k, sec)
	}
	intro := add(section{
		chords: verseChords,
		padVol: 0x18,
		bassVol: 0x30,
		bassFrom: 4,
		arpVol: 0x16,
	})
	verseA := add(section{
		chords: verseChords,
		padVol: 0x1C,
		bassVol: 0x34,
		pahVol: 0x1A,
		leadVol: 0x36,
		drumStyle: 1,
		lead: verseLead,
	})
	verseB := add(section{
		chords: verseChords,
		padVol: 0x1E,
		bassVol: 0x36,
		pahVol: 0x1C,
		leadVol: 0x38,
		counterVol: 0x24,
		drumStyle: 2,
		lead: verseLead2,
		counter: counterVerse,
	})
	chorusA := add(section{
		chords: chorusChords,
		padVol: 0x22,
		bassVol: 0x3A,
		pahVol: 0x20,
		leadVol: 0x3C,
		drumStyle: 2,
		lead: chorusLead,
		leadIns: k.calliope,
	})
	chorusB := add(section{
		chords: chorusChords,
		padVol: 0x24,
		bassVol: 0x3C,
		pahVol: 0x22,
		leadVol: 0x3E,
		counterVol: 0x26,
		bellVol: 0x18,
		drumStyle: 3,
		lead: chorusLead2,
		counter: counterChorus,
		leadIns: k.calliope,
	})
	breakP := add(section{
		chords: breakChords,
		padVol: 0x1A,
		leadVol: 0x32,
		drumStyle: 0,
		lead: breakLead,
		leadIns: k.bell,
	})
	bridgeP := add(section{
		chords: bridgeChords,
		padVol: 0x1E,
		bassVol: 0x34,
		pahVol: 0x1C,
		leadVol: 0x38,
		counterVol: 0x22,
		drumStyle: 1,
		lead: bridgeLead,
	})
	finalChorus := add(section{
		chords: chorusChords,
		padVol: 0x26,
		bassVol: 0x3E,
		pahVol: 0x24,
		leadVol: 0x40,
		counterVol: 0x28,
		bellVol: 0x18,
		drumStyle: 3,
		lead: chorusLead2,
		counter: counterChorus,
		leadIns: k.calliope,
	})
	outro := add(section{
		chords: verseChords,
		padVol: 0x1A,
		bassVol: 0x2C,
		leadVol: 0x30,
		drumStyle: 1,
		lead: outroLead,
		leadIns: k.bell,
	})

	s.Play(intro, verseA, verseB, chorusA, chorusB, verseA, verseB, chorusA, chorusB, breakP, bridgeP, chorusA, chorusB, finalChorus, outro)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
