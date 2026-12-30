// Command skylight writes "skylight", a warm track in A minor that lifts to a brighter chorus, as an XM module, song.xm, in this folder.
//
// It takes its shape from the best-regarded songs in this repository: a simple pad, bass and lead verse with the
// counter-line a diatonic third below (glass harbour), an even pop groove with stabbed chords in the chorus
// (open window), and a second, brighter lead for the chorus so it hits harder than the verse (tracing paper).
//
// Build it from anywhere inside the repository with go run ./tracks/skylight, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// hit is one lead note at a row within the bar
	hit struct {
		row int
		note string
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		pad, bass, lead, glare, counter, pluck, stab, kick, snare, hat, openHat, crash, swell *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}

	// section describes the layers of a four-bar pattern. A zero volume leaves that layer out, and a nil phrase plays no lead.
	// harmony sets the counter to the phrase a third below, instead of counter. leadIns overrides the lead instrument.
	// crash rings a crash at the start, swell rises into the next pattern, fill rolls the snare out of the last bar,
	// swapPan puts the lead on the right and the counter on the left, and release fades the pads out late in the last bar.
	section struct {
		padVol, bassVol, drumStyle, leadVol, counterVol, arpVol, stabVol int
		chords []string
		phrase, counter [][]hit
		leadIns *song.Instrument
		fill, release, harmony, swapPan, crash, swell bool
	}
)

// channels, in the order they appear in the tracker
const (
	chPad = iota // three pad voices, chPad to chPad+2
	chBass = 3
	chLead = 4
	chCounter = 5
	chPluck = 6
	chStab = 7 // two stab voices, chStab to chStab+1
	chKick = 9
	chSnare = 10
	chHat = 11
	chOpenHat = 12
	chCrash = 13 // crash and swell take turns on this channel, never together
	numChannels = 14
)

const (
	rows = 64
	speed = 6
	tempo = 104
)

var (
	// warm pad: a triangle body with a sine under it and a triangle an octave up
	padRecipe = recipe.New(1_024).Triangle(recipe.Note(1_024, "C-4"), 0.42).Sine(recipe.Note(1_024, "C-3"), 0.3).Triangle(recipe.Note(1_024, "C-5"), 0.14)
	// round bass of a sine with a triangle edge, pitched to C-4 so a bass note sounds at its own pitch
	bassRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.55).Triangle(recipe.Note(256, "C-4"), 0.32).Sine(recipe.Note(256, "C-5"), 0.1)
	// the verse lead: a soft triangle with a sine octave and a whisper of square, no breath in it
	leadRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.6).Sine(recipe.Note(256, "C-5"), 0.2).Square(recipe.Note(256, "C-4"), 0.1)
	// the chorus lead: a narrower square over triangle and saw, brighter and louder than the verse lead
	glareRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.36).Duty(0.3).Triangle(recipe.Note(256, "C-4"), 0.3).Sine(recipe.Note(256, "C-5"), 0.2).Saw(recipe.Note(256, "C-4"), 0.14)
	// the counter-line: triangle with sine sparkle above
	counterRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.48).Sine(recipe.Note(256, "C-5"), 0.22).Sine(recipe.Note(256, "C-6"), 0.08)
	// music-box pluck for the arpeggio: a sine with two quiet partials
	pluckRecipe = recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.5).Sine(recipe.Note(512, "C-5"), 0.2).Triangle(recipe.Note(512, "C-5"), 0.1).Sine(recipe.Note(512, "G-5"), 0.06)
	// plucky chord stab for the chorus off-beats
	stabRecipe = recipe.New(512).Square(recipe.Note(512, "C-4"), 0.3).Duty(0.5).Triangle(recipe.Note(512, "C-4"), 0.28).Sine(recipe.Note(512, "C-5"), 0.24)
	// a kick that falls from 165 Hz to a 48 Hz thump, with a click on top
	kickRecipe = recipe.New(recipe.Frames(0.3)).Sine(165, 0.95).Sweep(48, 0.045).NoiseLevel(0.04)
	// dry snare: noise over a 190 Hz body
	snareRecipe = recipe.New(recipe.Frames(0.22)).NoiseLevel(0.55).Triangle(190, 0.32)
	// short bright closed hat
	hatRecipe = recipe.New(recipe.Frames(0.05)).NoiseLevel(0.5)
	// longer open hat for the chorus
	openHatRecipe = recipe.New(recipe.Frames(0.28)).NoiseLevel(0.42)
	// long crash for section starts
	crashRecipe = recipe.New(recipe.Frames(1.4)).NoiseLevel(0.45)
	// a swell of noise that rises into the final chorus, played quietly under the pads
	swellRecipe = recipe.New(recipe.Frames(2)).NoiseLevel(0.5)
	// progression is vi - IV - I - V in A minor, so the verses lean minor and the chorus can lift to C major
	progression = []string{"Am", "F", "C", "G"}
	// bridgeChords turns through iv and the dominant to pull the song back to the final chorus
	bridgeChords = []string{"Dm", "G", "Am", "E"}
	// verseA is the question: low and mostly stepwise over the progression
	verseA = [][]hit{
		{
			{
				row: 0,
				note: "E-5",
			},
			{
				row: 4,
				note: "C-5",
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
				note: "A-4",
			},
			{
				row: 4,
				note: "C-5",
			},
			{
				row: 6,
				note: "F-5",
			},
			{
				row: 8,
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
				note: "E-5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 8,
				note: "C-5",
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
				row: 4,
				note: "B-4",
			},
			{
				row: 6,
				note: "G-4",
			},
			{
				row: 8,
				note: "A-4",
			},
			{
				row: 12,
				note: "B-4",
			},
			{
				row: 14,
				note: "D-5",
			},
		},
	}
	// verseB climbs to the top of the chord and settles back, the answer to verseA
	verseB = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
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
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 8,
				note: "C-5",
			},
			{
				row: 12,
				note: "A-4",
			},
		},
		{
			{
				row: 0,
				note: "C-5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 6,
				note: "G-5",
			},
			{
				row: 8,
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
				note: "G-5",
			},
			{
				row: 4,
				note: "D-5",
			},
			{
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "G-4",
			},
			{
				row: 14,
				note: "B-4",
			},
		},
	}
	// verse2 answers verse with stepwise motion on the off-rows
	verse2 = [][]hit{
		{
			{
				row: 0,
				note: "A-4",
			},
			{
				row: 3,
				note: "B-4",
			},
			{
				row: 6,
				note: "C-5",
			},
			{
				row: 8,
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
				note: "F-5",
			},
			{
				row: 3,
				note: "E-5",
			},
			{
				row: 6,
				note: "C-5",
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
			{
				row: 14,
				note: "C-5",
			},
		},
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 4,
				note: "B-4",
			},
			{
				row: 8,
				note: "G-4",
			},
			{
				row: 12,
				note: "D-5",
			},
			{
				row: 14,
				note: "E-5",
			},
		},
	}
	// chorus is the hook: the verse chords arpeggiated an octave up, on the bright lead
	chorus = [][]hit{
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 4,
				note: "C-6",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 12,
				note: "E-5",
			},
		},
		{
			{
				row: 0,
				note: "F-5",
			},
			{
				row: 4,
				note: "A-5",
			},
			{
				row: 8,
				note: "C-6",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 8,
				note: "C-5",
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
				row: 4,
				note: "G-5",
			},
			{
				row: 8,
				note: "B-5",
			},
			{
				row: 12,
				note: "G-5",
			},
			{
				row: 14,
				note: "A-5",
			},
		},
	}
	// bridge leans on the dominant E at the end, with the leading note to pull back to A minor
	bridge = [][]hit{
		{
			{
				row: 0,
				note: "D-5",
			},
			{
				row: 4,
				note: "F-5",
			},
			{
				row: 8,
				note: "A-5",
			},
			{
				row: 12,
				note: "F-5",
			},
		},
		{
			{
				row: 0,
				note: "G-5",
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
				note: "G-5",
			},
		},
		{
			{
				row: 0,
				note: "A-5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 8,
				note: "C-5",
			},
			{
				row: 12,
				note: "A-5",
			},
		},
		{
			{
				row: 0,
				note: "G#5",
			},
			{
				row: 4,
				note: "E-5",
			},
			{
				row: 8,
				note: "B-4",
			},
			{
				row: 12,
				note: "G#5",
			},
			{
				row: 14,
				note: "A-5",
			},
		},
	}
	// thirdBelow is the diatonic third under each lead note in A minor, so the counter moves with the lead
	thirdBelow = map[string]string{
		"A-4": "F-4",
		"A-5": "F-5",
		"B-4": "G-4",
		"B-5": "G-5",
		"C-5": "A-4",
		"C-6": "A-5",
		"D-5": "B-4",
		"E-5": "C-5",
		"F-5": "D-5",
		"G#5": "E-5",
		"G-4": "E-4",
		"G-5": "E-5",
	}
)

// harmonize returns a phrase on the same rows as phrase, with each note moved to its third below
func harmonize(phrase [][]hit) [][]hit {
	out := make([][]hit, len(phrase))

	for b, bar := range phrase {
		for _, h := range bar {
			note, ok := thirdBelow[h.note]
			if !ok {
				log.Fatalf("no third below %s", h.note)
			}

			out[b] = append(out[b], {
				row: h.row,
				note: note,
			})
		}
	}

	return out
}

// arp plays the chord of bar b as eighth-note plucks, rising and falling through its three tones
func (w pattern) arp(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	tones := song.Triad(chord, 5)
	order := []int{0, 1, 2, 1}

	for i, r := range []int{0, 2, 4, 6, 8, 10, 12, 14} {
		w.p.HitBar(b, r, chPluck, tones[order[i%len(order)]], w.k.pluck, song.VolPan(vol, 0x70+i*6))
	}
}

// bass plays the root of the chord on a syncopated figure, with the octave above near the end of the bar
func (w pattern) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	low := song.Triad(chord, 2)[0]
	high := song.Triad(chord, 3)[0]

	for _, r := range []int{0, 3, 6, 8, 11, 14} {
		note := low

		if r == 11 || r == 14 {
			note = high
		}

		w.p.HitBar(b, r, chBass, note, w.k.bass, song.VolOpts(vol)...)
	}
}

// drums plays the kick, snare and hats. Style 0 is silent, 1 is a plain pop groove and 2 adds the syncopated
// kick, a louder backbeat, shaker ticks on the odd rows and the open hat
func (w pattern) drums(b, style int) {
	if style == 0 {
		return
	}

	kickVol, snareVol := 0x44, 0x2c
	kicks := []int{0, 10}

	if style == 2 {
		kickVol, snareVol = 0x4e, 0x34
		kicks = []int{0, 7, 10}
	}

	for _, r := range kicks {
		w.p.HitBar(b, r, chKick, "C-4", w.k.kick, song.VolOpts(kickVol)...)
	}

	for _, r := range []int{4, 12} {
		w.p.HitBar(b, r, chSnare, "C-4", w.k.snare, song.VolOpts(snareVol, song.Pan(0x70))...)
	}

	for r := 0; r < song.RowsPerBar; r += 2 {
		// the open hat takes the last eighth of alternate chorus bars
		if style == 2 && b%2 == 1 && r == 14 {
			w.p.HitBar(b, r, chOpenHat, "C-5", w.k.openHat, song.VolPan(0x22, 0xc8))
			continue
		}

		vol := 0x1a

		if r%4 == 0 {
			vol = 0x26
		}

		if style == 2 {
			vol += 4
		}

		w.p.HitBar(b, r, chHat, "C-5", w.k.hat, song.VolPan(vol, 0x30+r*8))
	}

	// quiet shaker ticks on the odd rows give the full groove its sixteenth-note drive
	if style == 2 {
		for r := 1; r < song.RowsPerBar; r += 2 {
			w.p.HitBar(b, r, chHat, "C-5", w.k.hat, song.VolPan(0x14, 0x90))
		}
	}
}

// fill rolls the snare into the next pattern over the last beat of bar b
func (w pattern) fill(b int) {
	for i, r := range []int{12, 13, 14, 15} {
		w.p.HitBar(b, r, chSnare, "C-4", w.k.snare, song.VolOpts(0x2c+i*6, song.Pan(0x70))...)
	}
}

// line plays a phrase on channel ch with instrument ins in bar b, each note held until the next, with any extra options
func (w pattern) line(b, ch int, ins *song.Instrument, phrase []hit, vol int, extra ...song.Opt) {
	if vol == 0 {
		return
	}

	for i, h := range phrase {
		w.p.HitBar(b, h.row, ch, h.note, ins, song.VolOpts(vol, extra...)...)

		off := song.RowsPerBar - 1

		if i+1 < len(phrase) {
			off = phrase[i+1].row - 1
		}

		if off > h.row {
			w.p.HitBar(b, off, ch, "###", nil)
		}
	}
}

// melody plays a phrase of lead notes in bar b on the section's lead instrument, each held until the next note
func (p pattern) melody(b int, phrase []hit, sec section, pan int) {
	if sec.leadVol == 0 {
		return
	}

	ins := sec.leadIns
	if ins == nil {
		ins = p.k.lead
	}

	p.line(b, chLead, ins, phrase, sec.leadVol, song.Vibrato(4, 2), song.Pan(pan))
}

// pads holds the chord of bar b on the three pad voices, spread across the stereo field
func (w pattern) pads(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	pans := [3]int{0x20, 0x80, 0xe0}

	for i, note := range song.Triad(chord, 3) {
		w.p.HitBar(b, 0, chPad+i, note, w.k.pad, song.VolPan(vol, pans[i]))
	}
}

// stabs plays the top two chord tones as short plucks on the off-beats of the bar
func (w pattern) stabs(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	notes := song.Triad(chord, 4)[1:]

	for _, r := range []int{6, 14} {
		for i, note := range notes {
			w.p.HitBar(b, r, chStab+i, note, w.k.stab, song.VolPan(vol, 0x60+i*0x40))
		}
	}
}

// arrange lays out a four-bar section, with the layers that section asks for
func (w pattern) arrange(sec section) {
	chords := sec.chords
	if chords == nil {
		chords = progression
	}

	counter := sec.counter

	if sec.harmony {
		counter = harmonize(sec.phrase)
	}

	// the lead moves left when the counter answers it, and is centred otherwise
	leadPan, counterPan := 0x80, 0xc0

	if counter != nil {
		leadPan = 0x40
	}

	if sec.swapPan {
		leadPan, counterPan = 0xc0, 0x40
	}

	for b, chord := range chords {
		w.pads(b, chord, sec.padVol)
		w.bass(b, chord, sec.bassVol)
		w.drums(b, sec.drumStyle)
		w.arp(b, chord, sec.arpVol)
		w.stabs(b, chord, sec.stabVol)

		if sec.phrase != nil {
			w.melody(b, sec.phrase[b], sec, leadPan)
		}

		if counter != nil {
			w.line(b, chCounter, w.k.counter, counter[b], sec.counterVol, song.Pan(counterPan))
		}
	}

	if sec.crash {
		w.p.HitBar(0, 0, chCrash, "C-4", w.k.crash, song.VolOpts(0x2c, song.Pan(0xa0))...)
	}

	if sec.swell {
		w.p.HitBar(3, 8, chCrash, "C-4", w.k.swell, song.VolOpts(0x26, song.Pan(0xa0))...)
	}

	if sec.fill {
		w.fill(3)
	}

	if sec.release {
		for i := range 3 {
			w.p.HitBar(3, 8, chPad+i, "###", nil)
		}
	}
}

// newSection starts a pattern of four bars and lays out the section in it
func newSection(s *song.Song, k *kit, sec section) *song.Pattern {
	w := pattern{
		p: s.Pattern(rows),
		k: k,
	}

	w.arrange(sec)

	return w.p
}

func main() {
	s := song.New("skylight", "Muse Ember 1.1", numChannels)

	s.Timing(speed, tempo)
	s.Gain(1)

	k := &kit{
		pad: s.Instrument({
			Name: "pad",
			Builder: padRecipe,
			Loop: true,
			Volume: 40,
			Pan: 128,
			Envelope: song.Points(0, 0, 24, 64),
			Fadeout: 1_024,
		}),
		bass: s.Instrument({
			Name: "bass",
			Builder: bassRecipe,
			Loop: true,
			Volume: 52,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		lead: s.Instrument({
			Name: "lead",
			Builder: leadRecipe,
			Loop: true,
			Volume: 44,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 512,
		}),
		glare: s.Instrument({
			Name: "glare lead",
			Builder: glareRecipe,
			Loop: true,
			Volume: 48,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
			Fadeout: 512,
		}),
		counter: s.Instrument({
			Name: "counter",
			Builder: counterRecipe,
			Loop: true,
			Volume: 40,
			Pan: 160,
			Envelope: song.Points(0, 0, 4, 64),
			Fadeout: 512,
		}),
		pluck: s.Instrument({
			Name: "pluck",
			Builder: pluckRecipe,
			Volume: 36,
			Pan: 128,
			Envelope: song.Points(0, 64, 18, 0),
		}),
		stab: s.Instrument({
			Name: "stab",
			Builder: stabRecipe,
			Volume: 40,
			Pan: 128,
			Envelope: song.Points(0, 64, 9, 20, 17, 0),
			Fadeout: 512,
		}),
		kick: s.Instrument({
			Name: "kick",
			Builder: kickRecipe,
			Volume: 60,
			Pan: 128,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		snare: s.Instrument({
			Name: "snare",
			Builder: snareRecipe,
			Volume: 46,
			Pan: 112,
			Envelope: song.Points(0, 64, 16, 0),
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
			Volume: 32,
			Pan: 200,
			Envelope: song.Points(0, 64, 22, 0),
		}),
		crash: s.Instrument({
			Name: "crash",
			Builder: crashRecipe,
			Volume: 40,
			Pan: 160,
			Envelope: song.Points(0, 64, 96, 0),
		}),
		swell: s.Instrument({
			Name: "swell",
			Builder: swellRecipe,
			Volume: 28,
			Pan: 160,
			Envelope: song.Points(0, 0, 44, 64, 52, 0),
		}),
	}
	add := func(sec section) *song.Pattern {
		return newSection(s, k, sec)
	}
	intro := add({
		padVol: 0x28,
	})
	intro2 := add({
		padVol: 0x28,
		bassVol: 0x38,
		drumStyle: 1,
		arpVol: 0x26,
	})
	verseAP := add({
		padVol: 0x28,
		bassVol: 0x3c,
		drumStyle: 1,
		leadVol: 0x36,
		stabVol: 0x22,
		phrase: verseA,
	})
	verseBP := add({
		padVol: 0x28,
		bassVol: 0x3c,
		drumStyle: 1,
		leadVol: 0x36,
		counterVol: 0x2a,
		stabVol: 0x22,
		phrase: verseB,
		harmony: true,
	})
	chorusP := add({
		padVol: 0x30,
		bassVol: 0x42,
		drumStyle: 2,
		leadVol: 0x40,
		counterVol: 0x30,
		stabVol: 0x2a,
		phrase: chorus,
		leadIns: k.glare,
		fill: true,
		harmony: true,
		crash: true,
	})
	breakP := add({
		padVol: 0x24,
		leadVol: 0x2c,
		phrase: verseA,
	})
	verse2P := add({
		padVol: 0x28,
		bassVol: 0x3c,
		drumStyle: 1,
		leadVol: 0x36,
		counterVol: 0x2a,
		stabVol: 0x22,
		phrase: verse2,
		harmony: true,
	})
	verse2bP := add({
		padVol: 0x28,
		bassVol: 0x3c,
		drumStyle: 1,
		leadVol: 0x36,
		counterVol: 0x2a,
		arpVol: 0x24,
		stabVol: 0x22,
		phrase: verse2,
		harmony: true,
	})
	bridgeP := add({
		padVol: 0x2a,
		bassVol: 0x3c,
		drumStyle: 1,
		leadVol: 0x38,
		arpVol: 0x2a,
		chords: bridgeChords,
		phrase: bridge,
	})
	bridge2P := add({
		padVol: 0x2c,
		bassVol: 0x42,
		drumStyle: 2,
		leadVol: 0x3c,
		counterVol: 0x2a,
		arpVol: 0x2a,
		stabVol: 0x24,
		chords: bridgeChords,
		phrase: bridge,
		fill: true,
		harmony: true,
		swell: true,
	})
	finalChorusP := add({
		padVol: 0x32,
		bassVol: 0x44,
		drumStyle: 2,
		leadVol: 0x44,
		counterVol: 0x32,
		arpVol: 0x26,
		stabVol: 0x2c,
		phrase: chorus,
		leadIns: k.glare,
		fill: true,
		harmony: true,
		swapPan: true,
		crash: true,
	})
	break2P := add({
		padVol: 0x22,
		leadVol: 0x2a,
		phrase: verse2,
	})
	outro := add({
		padVol: 0x28,
		bassVol: 0x38,
		drumStyle: 1,
		leadVol: 0x2c,
		phrase: chorus,
	})
	tail := add({
		padVol: 0x20,
		chords: {"Am", "Am", "Am", "Am"},
		release: true,
	})

	s.Play(intro, intro2, verseAP, verseBP, chorusP, breakP, verse2P, verse2bP, chorusP, bridgeP, bridge2P, finalChorusP, break2P, chorusP, outro, tail)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
