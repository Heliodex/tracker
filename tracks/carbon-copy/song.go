// Command carbon-copy writes "carbon copy", a 120 BPM track in D minor and F major after the bar-by-bar
// bass and lead of a reference track, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/carbon-copy, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// hit is one melody note at a row within the bar
	hit struct {
		row int
		note string
	}

	// chord is one bar: the pad triad, the bass root and the lead notes
	chord struct {
		pad [3]string
		bass string
		melody []hit
	}

	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		lead, bass, pad, kick, clap, hat *song.Instrument
	}

	// layers sets the volume of each part of a section, where zero leaves it out
	layers struct {
		pad, bass, drums, lead int
	}
)

// channels, in the order they appear in the tracker
const (
	chLead = iota
	chBass
	chPad1
	chPad2
	chPad3
	chKick
	chClap
	chHat
	chCount
)

const (
	// Six ticks per row at 120 BPM gives a sixteenth-note row and a 2-second bar
	speed = 6
	tempo = 120
)

var (
	// Pad voices are spread across the stereo field
	padPans = [3]int{0x50, 0x80, 0xB0}

	// A bright bell-like lead
	leadRecipe = recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.3).Sine(recipe.Note(512, "C-5"), 0.12).Square(recipe.Note(512, "C-4"), 0.03).Duty(0.35).String()

	// A rounded bass with a soft sub
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.3).Sine(recipe.Note(256, "C-3"), 0.12).String()

	// A slow, airy pad
	padRecipe = recipe.New(1024).Sine(recipe.Note(1024, "C-4"), 0.1).Triangle(recipe.Note(1024, "C-4"), 0.07).Sine(recipe.Note(1024, "C-5"), 0.03).String()

	// A kick with a sine body and a short tail, played at C-2 so its 200 Hz sine lands at 50 Hz
	kickRecipe = recipe.New(2600).Sine(200, 0.75).Sine(300, 0.12).String()

	// A clap made of two bands of noise over a faint tone
	clapRecipe = recipe.New(2000).Noise(1500, 0.36).Noise(5000, 0.14).Sine(330, 0.06).String()

	// A short closed hat
	hatRecipe = recipe.New(360).NoiseLevel(0.28).String()

	// Chords and melodies, one per bar, from the reference: a D minor verse and a chorus that walks down F, E, D sharp, C sharp
	introChords = []chord{
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{8, "B4"}, {12, "G4"}},
		},
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{0, "E5"}},
		},
		{
			pad: [3]string{"G#3", "C-4", "D#4"},
			bass: "G#2",
			melody: []hit{{8, "D#5"}},
		},
		{
			pad: [3]string{"A-3", "C-4", "E-4"},
			bass: "A-2",
			melody: []hit{{0, "C5"}, {8, "A4"}, {12, "E5"}},
		},
	}

	// The verse walks D minor, C and E minor, following the reference's D2, C2 and E2 bass
	verseChords = []chord{
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "A4"}, {4, "D5"}, {8, "C5"}, {12, "A4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "F4"}, {6, "A4"}, {8, "D5"}, {14, "C5"}},
		},
		{
			pad: [3]string{"C-3", "E-3", "G-3"},
			bass: "C-2",
			melody: []hit{{0, "E4"}, {4, "G4"}, {8, "C5"}, {12, "G4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "A4"}, {6, "D5"}, {10, "F5"}, {14, "E5"}},
		},
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{0, "B4"}, {6, "G4"}, {8, "E5"}, {12, "B4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "F5"}, {4, "D5"}, {8, "C5"}, {12, "A4"}},
		},
		{
			pad: [3]string{"C-3", "E-3", "G-3"},
			bass: "C-2",
			melody: []hit{{0, "G4"}, {6, "E4"}, {8, "C5"}, {14, "G4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "D5"}, {4, "F5"}, {8, "A4"}, {12, "D5"}},
		},
	}

	// The chorus steps down F, E, D sharp and C sharp, as the reference's bass does
	chorusChords = []chord{
		{
			pad: [3]string{"F-3", "A-3", "C-4"},
			bass: "F-2",
			melody: []hit{{0, "A5"}, {4, "F5"}, {8, "G5"}, {12, "F5"}},
		},
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{0, "G5"}, {6, "E5"}, {10, "B4"}, {14, "G4"}},
		},
		{
			pad: [3]string{"D#3", "F#3", "A#3"},
			bass: "D#2",
			melody: []hit{{0, "D#5"}, {4, "F5"}, {8, "A#4"}, {12, "F4"}},
		},
		{
			pad: [3]string{"C#3", "F-3", "G#3"},
			bass: "C#2",
			melody: []hit{{0, "C#5"}, {6, "F5"}, {8, "G#5"}, {12, "F5"}},
		},
		{
			pad: [3]string{"F-3", "A-3", "C-4"},
			bass: "F-2",
			melody: []hit{{0, "C5"}, {4, "F5"}, {8, "A5"}, {12, "F5"}},
		},
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{0, "B4"}, {6, "E5"}, {8, "G5"}, {14, "E5"}},
		},
		{
			pad: [3]string{"D#3", "F#3", "A#3"},
			bass: "D#2",
			melody: []hit{{0, "A#4"}, {4, "D#5"}, {8, "F5"}, {12, "D#5"}},
		},
		{
			pad: [3]string{"C#3", "F-3", "G#3"},
			bass: "C#2",
			melody: []hit{{0, "G#4"}, {6, "C#5"}, {8, "F5"}, {12, "G#4"}},
		},
	}

	// The break holds the verse's chords with no drums or bass, and only the lead's long notes
	breakChords = []chord{
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "F5"}, {8, "D5"}},
		},
		{
			pad: [3]string{"C-3", "E-3", "G-3"},
			bass: "C-2",
			melody: []hit{{0, "E5"}, {8, "G4"}},
		},
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{0, "G5"}, {8, "B4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "A4"}, {8, "D5"}},
		},
	}

	// The outro lets the verse's chords fade into a last D minor, with a sparse lead
	outroChords = []chord{
		{
			pad: [3]string{"E-3", "G-3", "B-3"},
			bass: "E-2",
			melody: []hit{{0, "B4"}, {8, "G4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "A4"}},
		},
		{
			pad: [3]string{"C-3", "E-3", "G-3"},
			bass: "C-2",
			melody: []hit{{0, "G4"}, {8, "E4"}},
		},
		{
			pad: [3]string{"D-3", "F-3", "A-3"},
			bass: "D-2",
			melody: []hit{{0, "D5"}},
		},
	}
)

// bassline plays the bar's root on the kick's syncopation, with a little more weight on the first row
func bassline(p *song.Pattern, k *kit, b int, c chord, vol int) {
	for _, r := range []int{0, 6, 10, 14} {
		cellVol := vol

		if r == 0 {
			cellVol += 0x04
		}

		p.HitBar(b, r, chBass, c.bass, k.bass, song.VolOpts(cellVol)...)
	}
}

// clapRoll rolls the clap into the next section over the last four rows of bar b
func clapRoll(p *song.Pattern, k *kit, b int) {
	for i, r := range []int{12, 13, 14, 15} {
		vol := 0x2C + i*8

		if i == 0 {
			vol = 0x44
		}

		p.HitBar(b, r, chClap, "C-4", k.clap, song.VolOpts(vol)...)
	}
}

// drumBar plays the groove across one bar: kick, clap and eighth-note hats, with the hats accented on the beats
func drumBar(p *song.Pattern, k *kit, b, level int) {
	for _, r := range []int{0, 6, 10} {
		vol := level

		if r == 0 {
			vol += 0x04
		}

		p.HitBar(b, r, chKick, "C-2", k.kick, song.VolOpts(vol)...)
	}

	p.HitBar(b, 12, chClap, "C-4", k.clap, song.VolOpts(level+0x0A)...)

	// quiet ghost claps on the and of two and the and of four
	for _, r := range []int{6, 14} {
		p.HitBar(b, r, chClap, "C-4", k.clap, song.VolOpts(level-0x10)...)
	}

	for r := 0; r < song.RowsPerBar; r += 2 {
		vol := 0x16

		if r%4 == 0 {
			vol = 0x24
		}

		pan := 0x60

		if r%4 == 2 {
			pan = 0x98
		}

		p.HitBar(b, r, chHat, "C-5", k.hat, song.VolOpts(vol, song.Pan(pan))...)
	}
}

// melody plays a phrase of lead notes, each held until just before the next
func melody(p *song.Pattern, k *kit, b int, hits []hit, vol int) {
	for i, h := range hits {
		p.HitBar(b, h.row, chLead, h.note, k.lead, song.VolOpts(vol, song.Vibrato(4, 2))...)

		off := song.RowsPerBar - 1

		if i+1 < len(hits) {
			off = hits[i+1].row - 1
		}

		if off > h.row {
			p.HitBar(b, off, chLead, "###", nil)
		}
	}
}

// pads holds the bar's triad across the pad channels, retriggered on the first row
func pads(p *song.Pattern, k *kit, b int, c chord, vol int) {
	for i, note := range c.pad {
		p.HitBar(b, 0, chPad1+i, note, k.pad, song.VolOpts(vol, song.Pan(padPans[i]))...)
	}
}

// play lays the shared layers of a section over its bars, one chord per bar
func play(s *song.Song, k *kit, chords []chord, l layers) *song.Pattern {
	p := s.Pattern(len(chords) * song.RowsPerBar)

	for b, c := range chords {
		if l.pad != 0 {
			pads(p, k, b, c, l.pad)
		}

		if l.bass != 0 {
			bassline(p, k, b, c, l.bass)
		}

		if l.drums != 0 {
			drumBar(p, k, b, l.drums)
		}

		if l.lead != 0 {
			melody(p, k, b, c.melody, l.lead)
		}
	}

	return p
}

func main() {
	s := song.New("carbon copy", "Claude Haiku 5.5", chCount)

	s.Timing(speed, tempo)

	k := &kit{
		lead: s.Instrument(song.Instrument{
			Name: "bell lead",
			Recipe: leadRecipe,
			Loop: true,
			Volume: 34,
			Pan: 128,
			Envelope: song.Points(0, 64, 12, 40, 48, 24),
			Fadeout: 512,
		}),
		bass: s.Instrument(song.Instrument{
			Name: "round bass",
			Recipe: bassRecipe,
			Loop: true,
			Volume: 46,
			Pan: 128,
			Envelope: song.Points(0, 64, 8, 48, 24, 32),
		}),
		pad: s.Instrument(song.Instrument{
			Name: "air pad",
			Recipe: padRecipe,
			Loop: true,
			Volume: 24,
			Pan: 128,
			Envelope: song.Points(0, 0, 20, 56, 64, 40),
			Fadeout: 1024,
		}),
		kick: s.Instrument(song.Instrument{
			Name: "kick",
			Recipe: kickRecipe,
			Volume: 56,
			Pan: 128,
			Envelope: song.Points(0, 64, 22, 0),
		}),
		clap: s.Instrument(song.Instrument{
			Name: "clap",
			Recipe: clapRecipe,
			Volume: 40,
			Pan: 136,
			Envelope: song.Points(0, 64, 12, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "closed hat",
			Recipe: hatRecipe,
			Volume: 26,
			Pan: 128,
			Envelope: song.Points(0, 64, 4, 0),
		}),
	}
	intro := play(s, k, introChords, layers{
		pad: 0x20,
		bass: 0x20,
		drums: 0x18,
		lead: 0x24,
	})
	verse := play(s, k, verseChords, layers{
		pad: 0x2A,
		bass: 0x2C,
		drums: 0x2C,
		lead: 0x30,
	})
	chorus := play(s, k, chorusChords, layers{
		pad: 0x2E,
		bass: 0x30,
		drums: 0x34,
		lead: 0x36,
	})
	brk := play(s, k, breakChords, layers{
		pad: 0x2A,
		lead: 0x30,
	})

	clapRoll(brk, k, 3)

	outro := play(s, k, outroChords, layers{
		pad: 0x28,
		bass: 0x26,
		lead: 0x2C,
	})

	// the verse comes back after the break, as the reference's loud section does
	s.Play(intro, verse, chorus, brk, verse, chorus, outro)

	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
