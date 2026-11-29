// Command signal-bloom writes "signal bloom", an original electronic track, as an XM module.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chordBar struct {
		chord, root, fifth string
	}

	hit struct {
		row int
		note string
	}

	kit struct {
		lead, arp, bass, pad, kick, snare, hat, openHat, crash, tom *song.Instrument
	}

	pattern struct {
		p *song.Pattern
		k *kit
	}

	section struct {
		phrase [][]hit
		arpStep, arpVol, bassVol int
		leadVol, padVol, drumStyle int
		pads, bass, arp, hookHarmony bool
		crash, fill bool
	}
)

const (
	chLead = iota
	chHarmony
	chArp
	chBass
	chPadLow
	chPadMid
	chPadHigh
	chKick
	chSnare
	chHat
	chOpenHat
	chFX
)

const (
	rows = 64
	speed = 6
	// At speed 6 and 120 BPM each row is 0.125 seconds, giving a 2-second bar.
	tempo = 120
)

var (
	leadRecipe = recipe.New(256).
		Saw(recipe.Note(256, "C-4"), 0.36).
		Square(recipe.Note(256, "C-4"), 0.20).Duty(0.25).
		Sine(recipe.Note(256, "C-5"), 0.14).String()
	arpRecipe = recipe.New(256).
		Square(recipe.Note(256, "C-4"), 0.40).Duty(0.125).
		Sine(recipe.Note(256, "C-5"), 0.12).String()
	bassRecipe = recipe.New(256).
		Triangle(recipe.Note(256, "C-4"), 0.40).
		Sine(recipe.Note(256, "C-3"), 0.24).
		Square(recipe.Note(256, "C-5"), 0.07).Duty(0.5).String()
	padRecipe = recipe.New(512).
		Triangle(recipe.Note(512, "C-4"), 0.24).
		Sine(recipe.Note(512, "C-3"), 0.12).
		Saw(recipe.Note(512, "C-5"), 0.07).String()
	kickRecipe = recipe.New(1800).
		Sine(220, 0.72).Sine(440, 0.18).Noise(1000, 0.18).String()
	snareRecipe = recipe.New(2400).
		Noise(1000, 0.70).Triangle(185, 0.30).Sine(370, 0.10).String()
	hatRecipe = recipe.New(600).Noise(3900, 0.75).Square(3900, 0.12).String()
	openHatRecipe = recipe.New(1800).Noise(3800, 0.70).Square(3800, 0.10).String()
	crashRecipe = recipe.New(7000).Noise(1000, 0.72).Noise(3100, 0.24).String()
	tomRecipe = recipe.New(1600).Sine(130, 0.62).Sine(195, 0.16).Noise(1000, 0.08).String()

	progression = []chordBar{
		{chord: "Am", root: "A-2", fifth: "E-3"},
		{chord: "F", root: "F-2", fifth: "C-3"},
		{chord: "C", root: "C-2", fifth: "G-2"},
		{chord: "G", root: "G-2", fifth: "D-3"},
	}
	bridgeProgression = []chordBar{
		{chord: "Dm", root: "D-2", fifth: "A-2"},
		{chord: "F", root: "F-2", fifth: "C-3"},
		{chord: "Am", root: "A-2", fifth: "E-3"},
		{chord: "E", root: "E-2", fifth: "B-2"},
	}

	versePhrase = [][]hit{
		{{0, "A-4"}, {4, "C-5"}, {8, "E-5"}, {12, "C-5"}},
		{{0, "A-4"}, {4, "C-5"}, {8, "A-4"}, {12, "G-4"}},
		{{0, "G-4"}, {4, "C-5"}, {8, "E-5"}, {12, "D-5"}},
		{{0, "B-4"}, {4, "D-5"}, {8, "G-5"}, {12, "D-5"}},
	}
	verseAnswer = [][]hit{
		{{0, "E-5"}, {2, "C-5"}, {6, "A-4"}, {8, "C-5"}, {12, "E-5"}, {14, "G-5"}},
		{{0, "F-5"}, {4, "C-5"}, {8, "A-4"}, {12, "C-5"}},
		{{0, "E-5"}, {4, "G-5"}, {8, "E-5"}, {12, "D-5"}},
		{{0, "D-5"}, {4, "B-4"}, {8, "G-4"}, {12, "A-4"}},
	}
	hookPhrase = [][]hit{
		{{0, "E-5"}, {2, "C-5"}, {4, "A-4"}, {6, "C-5"}, {8, "E-5"}, {10, "A-5"}, {12, "G-5"}, {14, "E-5"}},
		{{0, "C-5"}, {2, "A-4"}, {4, "F-4"}, {6, "A-4"}, {8, "C-5"}, {10, "F-5"}, {12, "E-5"}, {14, "C-5"}},
		{{0, "G-4"}, {2, "E-5"}, {4, "C-5"}, {6, "E-5"}, {8, "G-5"}, {10, "E-5"}, {12, "D-5"}, {14, "C-5"}},
		{{0, "D-5"}, {2, "B-4"}, {4, "G-4"}, {6, "B-4"}, {8, "D-5"}, {10, "G-5"}, {12, "E-5"}, {14, "D-5"}},
	}
	hookAnswer = [][]hit{
		{{0, "A-5"}, {4, "E-5"}, {8, "C-5"}, {12, "A-4"}},
		{{0, "A-4"}, {4, "C-5"}, {8, "F-5"}, {12, "C-5"}},
		{{0, "E-5"}, {4, "G-5"}, {8, "C-5"}, {12, "G-4"}},
		{{0, "G-5"}, {4, "D-5"}, {8, "B-4"}, {12, "G-4"}},
	}
	bridgePhrase = [][]hit{
		{{0, "A-4"}, {8, "D-5"}},
		{{0, "C-5"}, {8, "A-4"}},
		{{0, "E-5"}, {4, "C-5"}, {8, "A-4"}},
		{{0, "G#4"}, {4, "B-4"}, {8, "E-5"}, {12, "D-5"}},
	}
)

// volumeOpts remaps the initially conservative volume-column values into a fuller mix.
func volumeOpts(volume int, extra ...song.Opt) []song.Opt {
	if volume > 0x10 {
		volume = min(0x50, 0x10+(volume-0x10)*4)
	}

	return song.VolOpts(volume, extra...)
}

func octaveUp(note string) string {
	if note[2] == '7' {
		return note
	}

	return note[:2] + string(note[2]+1)
}

func (w pattern) crash(bar, volume int) {
	w.p.HitBar(bar, 0, chFX, "C-4", w.k.crash, volumeOpts(volume)...)
}

func (w pattern) drums(bar, style int) {
	if style == 0 {
		return
	}

	kicks := []int{0, 8}
	if style == 2 {
		kicks = []int{0, 6, 8, 14}
	}
	if style >= 3 {
		kicks = []int{0, 4, 8, 12}
	}
	for _, row := range kicks {
		w.p.HitBar(bar, row, chKick, "C-2", w.k.kick)
	}

	w.p.HitBar(bar, 4, chSnare, "C-4", w.k.snare, volumeOpts(0x38)...)
	w.p.HitBar(bar, 12, chSnare, "C-4", w.k.snare, volumeOpts(0x40)...)

	for i, row := range song.Steps(0, song.RowsPerBar, 2) {
		vol := 0x20
		if row%4 == 0 {
			vol = 0x2A
		}
		pan := 0x48
		if i%2 == 1 {
			pan = 0xB8
		}
		w.p.HitBar(bar, row, chHat, "C-5", w.k.hat, volumeOpts(vol, song.Pan(pan))...)
	}

	if style >= 3 {
		for i, row := range []int{2, 6, 10, 14} {
			pan := 0x40
			if i%2 == 1 {
				pan = 0xC0
			}
			w.p.HitBar(bar, row, chOpenHat, "C-5", w.k.openHat, volumeOpts(0x20, song.Pan(pan))...)
		}
	}
}

func (w pattern) arpBar(bar int, cb chordBar, step, volume int) {
	notes := song.Triad(cb.chord, 4)
	cycle := []string{notes[0], notes[1], notes[2], notes[1]}
	for i, row := range song.Steps(0, song.RowsPerBar, step) {
		w.p.HitBar(bar, row, chArp, cycle[i%len(cycle)], w.k.arp, volumeOpts(volume)...)
	}
}

func (w pattern) bassBar(bar int, cb chordBar, volume int) {
	octave := octaveUp(cb.root)
	notes := []string{cb.root, cb.fifth, octave, cb.fifth, cb.root, cb.fifth, octave, cb.fifth}
	for i, note := range notes {
		w.p.HitBar(bar, i*2, chBass, note, w.k.bass, volumeOpts(volume)...)
	}
}

func (w pattern) melody(bar int, phrase []hit, volume int) {
	for _, h := range phrase {
		w.p.HitBar(bar, h.row, chLead, h.note, w.k.lead, volumeOpts(volume)...)
	}
}

func (w pattern) pads(bar int, cb chordBar, volume int) {
	for i, note := range song.Triad(cb.chord, 3) {
		pan := 0x50 + i*0x30
		w.p.HitBar(bar, 0, chPadLow+i, note, w.k.pad, volumeOpts(volume, song.Pan(pan))...)
	}
}

func (w pattern) arrange(sec section, chords []chordBar) {
	for bar, cb := range chords {
		if sec.pads {
			w.pads(bar, cb, sec.padVol)
		}
		if sec.bass {
			w.bassBar(bar, cb, sec.bassVol)
		}
		if sec.arp {
			w.arpBar(bar, cb, sec.arpStep, sec.arpVol)
		}
		w.drums(bar, sec.drumStyle)

		if sec.phrase != nil {
			w.melody(bar, sec.phrase[bar], sec.leadVol)
		}
		if sec.hookHarmony {
			note := song.Triad(cb.chord, 4)[1]
			w.p.HitBar(bar, 0, chHarmony, note, w.k.lead, volumeOpts(sec.leadVol-0x14)...)
			w.p.HitBar(bar, 8, chHarmony, note, w.k.lead, volumeOpts(sec.leadVol-0x18)...)
		}
		if sec.crash && (bar == 0 || bar == 2) {
			w.crash(bar, 0x30)
		}
	}

	if sec.fill {
		for i, note := range []string{"D-4", "C-4", "A-3", "E-3"} {
			w.p.HitBar(3, 12+i, chFX, note, w.k.tom, volumeOpts(0x28+i*4)...)
		}
	}
}

func intro(s *song.Song, k *kit, drums bool) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	w.arrange(section{
		arp: true, arpStep: 2, arpVol: 0x20,
		pads: true, padVol: 0x20,
		bass: drums, bassVol: 0x28,
		drumStyle: map[bool]int{false: 0, true: 1}[drums],
		crash: drums,
	}, progression)
	return w.p
}

func verse(s *song.Song, k *kit, phrase [][]hit, busier bool) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	style, step, leadVol := 1, 2, 0x34
	if busier {
		style, step, leadVol = 2, 1, 0x38
	}
	w.arrange(section{
		phrase: phrase, arp: true, arpStep: step, arpVol: 0x24,
		pads: true, padVol: 0x18,
		bass: true, bassVol: 0x34,
		leadVol: leadVol, drumStyle: style, crash: true, fill: busier,
	}, progression)
	return w.p
}

func lift(s *song.Song, k *kit) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	w.arrange(section{
		phrase: hookPhrase, arp: true, arpStep: 1, arpVol: 0x28,
		pads: true, padVol: 0x24,
		bass: true, bassVol: 0x38,
		leadVol: 0x38, drumStyle: 2, crash: true,
	}, progression)
	for i, row := range []int{8, 10, 12, 13, 14, 15} {
		w.p.HitBar(3, row, chSnare, "C-4", k.snare, volumeOpts(0x20+i*4)...)
	}
	return w.p
}

func hook(s *song.Song, k *kit, phrase [][]hit, bigger bool) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	padVol, bassVol, leadVol := 0x20, 0x38, 0x40
	if bigger {
		padVol, bassVol, leadVol = 0x28, 0x40, 0x48
	}
	w.arrange(section{
		phrase: phrase, arp: true, arpStep: 1, arpVol: 0x24,
		pads: true, padVol: padVol,
		bass: true, bassVol: bassVol,
		leadVol: leadVol, drumStyle: 3, hookHarmony: true, crash: true, fill: true,
	}, progression)
	return w.p
}

func breakdown(s *song.Song, k *kit) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	w.arrange(section{
		phrase: versePhrase, arp: true, arpStep: 2, arpVol: 0x20,
		pads: true, padVol: 0x28,
		bass: true, bassVol: 0x2C,
		leadVol: 0x30, drumStyle: 1, crash: true,
	}, progression)
	w.p.HitBar(0, 0, chSnare, "C-4", k.snare, volumeOpts(0x30)...)
	return w.p
}

func bridge(s *song.Song, k *kit) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	w.arrange(section{
		phrase: bridgePhrase, arp: true, arpStep: 2, arpVol: 0x20,
		pads: true, padVol: 0x24,
		bass: true, bassVol: 0x30,
		leadVol: 0x34, drumStyle: 1, crash: true,
	}, bridgeProgression)
	return w.p
}

func outro(s *song.Song, k *kit) *song.Pattern {
	w := pattern{s.Pattern(rows), k}
	w.arrange(section{
		phrase: versePhrase, arp: true, arpStep: 2, arpVol: 0x20,
		pads: true, padVol: 0x20,
		bass: true, bassVol: 0x28,
		leadVol: 0x30, drumStyle: 1,
	}, progression)
	w.p.HitBar(3, 0, chLead, "A-5", k.lead, volumeOpts(0x38)...)
	w.p.HitBar(3, 0, chBass, "A-2", k.bass, volumeOpts(0x30)...)
	for _, ch := range []int{chLead, chHarmony, chArp, chBass, chPadLow, chPadMid, chPadHigh} {
		w.p.Hit(rows-1, ch, "###", nil)
	}
	return w.p
}

func main() {
	s := song.New("signal bloom", "GPT-6 Luna", 12)
	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument(song.Instrument{Name: "glass saw", Recipe: leadRecipe, Loop: true, Volume: 42, Pan: 145}),
		arp: s.Instrument(song.Instrument{Name: "pulse arp", Recipe: arpRecipe, Loop: true, Volume: 34, Pan: 104, Envelope: song.Points(0, 64, 6, 16)}),
		bass: s.Instrument(song.Instrument{Name: "round bass", Recipe: bassRecipe, Loop: true, Volume: 52, Pan: 128}),
		pad: s.Instrument(song.Instrument{Name: "soft pad", Recipe: padRecipe, Loop: true, Volume: 34, Pan: 128, Envelope: song.Points(0, 0, 10, 64), Fadeout: 384}),
		kick: s.Instrument(song.Instrument{Name: "low kick", Recipe: kickRecipe, Volume: 64, Pan: 128, Envelope: song.Points(0, 64, 8, 0)}),
		snare: s.Instrument(song.Instrument{Name: "noise snare", Recipe: snareRecipe, Volume: 48, Pan: 134, Envelope: song.Points(0, 64, 12, 0)}),
		hat: s.Instrument(song.Instrument{Name: "closed hat", Recipe: hatRecipe, Volume: 32, Pan: 120, Envelope: song.Points(0, 64, 3, 0)}),
		openHat: s.Instrument(song.Instrument{Name: "open hat", Recipe: openHatRecipe, Volume: 30, Pan: 136, Envelope: song.Points(0, 64, 12, 0)}),
		crash: s.Instrument(song.Instrument{Name: "bright crash", Recipe: crashRecipe, Volume: 36, Pan: 128, Envelope: song.Points(0, 64, 30, 0)}),
		tom: s.Instrument(song.Instrument{Name: "tom fill", Recipe: tomRecipe, Volume: 44, Pan: 145, Envelope: song.Points(0, 64, 10, 0)}),
	}

	introSparse := intro(s, k, false)
	introBeat := intro(s, k, true)
	verseA := verse(s, k, versePhrase, false)
	verseB := verse(s, k, verseAnswer, true)
	liftP := lift(s, k)
	hookA := hook(s, k, hookPhrase, false)
	hookB := hook(s, k, hookAnswer, false)
	hookBig := hook(s, k, hookPhrase, true)
	breakP := breakdown(s, k)
	bridgeP := bridge(s, k)
	outroP := outro(s, k)

	// 23 four-bar patterns at 120 BPM make a three-minute arrangement.
	s.Play(
		introSparse, introBeat,
		verseA, verseB, verseA, liftP,
		hookA, hookB, hookA, hookB,
		verseA, verseB,
		breakP, bridgeP,
		hookA, hookB, hookA, hookBig,
		bridgeP, liftP,
		hookBig, hookB,
		outroP,
	)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
