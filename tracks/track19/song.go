// Command track19 writes "island signal", a roots-reggae one-drop track in A minor, as an XM module, song.xm,
// in this folder.
package main

import (
	"log"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		name string
		bass string
	}

	kit struct {
		kick, snare, hat, skank, bass, key0, key1, key2, horn, melodica, shaker *song.Instrument
	}

	arrangement struct {
		p   *song.Pattern
		k   *kit
		prog []chord
	}
)

const (
	chKick = iota
	chSnare
	chHat
	chSkank
	chBass
	chKey0
	chKey1
	chKey2
	chHorn
	chShaker
	numChannels
)

const (
	barLen = 16
	bars   = 8
	rows   = barLen * bars
	speed  = 6
	tempo  = 80
)

var progression = []chord{
	{"Am", "A-2"}, {"G", "G-2"}, {"F", "F-2"}, {"G", "G-2"},
	{"Am", "A-2"}, {"F", "F-2"}, {"G", "G-2"}, {"Am", "A-2"},
}

func main() {
	s := song.New("island signal", "Beam Free", numChannels)
	s.Timing(speed, tempo)

	kick := s.Instrument(song.Instrument{
		Name: "one-drop kick", Recipe: recipe.New(2000).Sine(200, 1).Sine(100, 0.35).Noise(1500, 0.08).String(),
		Volume: 60, Pan: 128,
	})
	snare := s.Instrument(song.Instrument{
		Name: "rim shot", Recipe: recipe.New(1200).Noise(4000, 0.55).Triangle(recipe.Note(1200, "C-5"), 0.35).Sine(recipe.Note(1200, "C-4"), 0.2).String(),
		Volume: 46, Pan: 128,
	})
	hat := s.Instrument(song.Instrument{
		Name: "closed hat", Recipe: recipe.New(300).Noise(4000, 0.5).String(),
		Volume: 34, Pan: 128,
	})
	skank := s.Instrument(song.Instrument{
		Name: "skank guitar", Recipe: recipe.New(320).Square(recipe.Note(320, "C-4"), 0.45).Duty(0.35).Noise(2000, 0.08).String(),
		Volume: 40, Pan: 128, Loop: false,
		Envelope: song.Points(0, 64, 6, 20, 16, 0), Fadeout: 300,
	})
	bass := s.Instrument(song.Instrument{
		Name: "sub bass", Recipe: recipe.New(256).Sine(recipe.Note(256, "C-3"), 0.6).Sine(recipe.Note(256, "C-2"), 0.4).Saw(recipe.Note(256, "C-3"), 0.18).String(),
		Volume: 52, Pan: 128, Loop: true,
		Envelope: song.Points(0, 0, 3, 64, 60, 56), Fadeout: 5000,
	})
	key0 := s.Instrument(song.Instrument{
		Name: "organ lo", Recipe: recipe.New(512).Square(recipe.Note(512, "C-4"), 0.35).Duty(0.5).Sine(recipe.Note(512, "C-3"), 0.2).String(),
		Volume: 34, Pan: 128, Loop: true,
		Envelope: song.Points(0, 0, 4, 64, 40, 50), Fadeout: 4000,
	})
	key1 := s.Instrument(song.Instrument{
		Name: "organ mid", Recipe: recipe.New(512).Square(recipe.Note(512, "C-4"), 0.32).Duty(0.5).Sine(recipe.Note(512, "C-4"), 0.15).String(),
		Volume: 30, Pan: 128, Loop: true,
		Envelope: song.Points(0, 0, 4, 64, 40, 50), Fadeout: 4000,
	})
	key2 := s.Instrument(song.Instrument{
		Name: "organ hi", Recipe: recipe.New(512).Square(recipe.Note(512, "C-5"), 0.25).Duty(0.5).String(),
		Volume: 26, Pan: 128, Loop: true,
		Envelope: song.Points(0, 0, 4, 64, 40, 50), Fadeout: 4000,
	})
	horn := s.Instrument(song.Instrument{
		Name: "brass stab", Recipe: recipe.New(384).Saw(recipe.Note(384, "C-4"), 0.4).Square(recipe.Note(384, "C-3"), 0.25).String(),
		Volume: 38, Pan: 128,
		Envelope: song.Points(0, 64, 4, 40, 12, 10), Fadeout: 800,
	})
	melodica := s.Instrument(song.Instrument{
		Name: "melodica", Recipe: recipe.New(512).Triangle(recipe.Note(512, "C-4"), 0.35).Sine(recipe.Note(512, "C-5"), 0.12).String(),
		Volume: 32, Pan: 128, Loop: true,
		Envelope: song.Points(0, 0, 3, 64, 30, 48), Fadeout: 3000,
	})
	shaker := s.Instrument(song.Instrument{
		Name: "shaker", Recipe: recipe.New(240).Noise(4000, 0.4).String(),
		Volume: 24, Pan: 128,
	})
	k := &kit{kick: kick, snare: snare, hat: hat, skank: skank, bass: bass, key0: key0, key1: key1, key2: key2, horn: horn, melodica: melodica, shaker: shaker}

	sections := []int{0, 1, 2, 1, 2, 3, 5, 2, 4}
	patterns := make([]*song.Pattern, 0, len(sections))
	for _, sec := range sections {
		patterns = append(patterns, buildPattern(s, k, sec))
	}
	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}

func at(bar, row int) int { return bar*barLen + row }

func buildPattern(s *song.Song, k *kit, section int) *song.Pattern {
	w := arrangement{p: s.Pattern(rows), k: k, prog: progression}
	// energy by section
	energy := 1
	switch section {
	case 0:
		energy = 0
	case 1:
		energy = 1
	case 2:
		energy = 2
	case 3:
		energy = 1
	case 4, 5:
		energy = 0
	}

	for bar := range bars {
		c := w.prog[bar%len(w.prog)]
		triad := song.Triad(c.name, 4)

		// drums
		if energy >= 0 {
			// one-drop: kick+snare on beat 3 (row 8)
			if section != 4 || bar < 6 {
				w.p.Hit(at(bar, 8), chKick, "C-2", k.kick, song.VolOpts(0x40)...)
				w.p.Hit(at(bar, 8), chSnare, "C-4", k.snare, song.VolOpts(0x30, song.Pan(0x90))...)
			}
			// hi-hat offbeats
			for _, r := range []int{2, 6, 10, 14} {
				vol := 0x1E
				if r == 6 || r == 14 {
					vol = 0x16
				}
				w.p.Hit(at(bar, r), chHat, "C-4", k.hat, song.VolOpts(vol)...)
			}
			// shaker on 16ths (sections with energy)
			if energy >= 1 {
				for r := 0; r < barLen; r += 2 {
					vol := 0x12
					if r%4 == 0 {
						vol = 0x16
					}
					w.p.Hit(at(bar, r), chShaker, "C-4", k.shaker, song.VolOpts(vol)...)
				}
			}
		}

		// bassline
		if energy >= 0 && (section != 4 || bar < 6) {
			// root on beat1, anticipation fifth on & of 2, root octave on beat3, approach on & of 4
			w.p.Hit(at(bar, 0), chBass, c.bass, k.bass, song.VolOpts(0x34)...)
			w.p.Hit(at(bar, 6), chBass, song.Triad(c.name, 2)[2], k.bass, song.VolOpts(0x2A)...)
			w.p.Hit(at(bar, 8), chBass, shiftOct(c.bass, 1), k.bass, song.VolOpts(0x30)...)
			w.p.Hit(at(bar, 14), chBass, "###", nil)
		}

		// skank guitar on offbeats: alternate root and fifth for movement
		if energy >= 0 {
			skankNotes := []string{song.Triad(c.name, 4)[0], song.Triad(c.name, 4)[2], song.Triad(c.name, 4)[0], song.Triad(c.name, 4)[2]}
			for i, r := range []int{2, 6, 10, 14} {
				w.p.Hit(at(bar, r), chSkank, skankNotes[i], k.skank, song.VolOpts(0x26)...)
			}
		}

		// keys chords (energy>=1)
		if energy >= 1 {
			ins := []*song.Instrument{k.key0, k.key1, k.key2}
			for i, n := range triad {
				ch := chKey0 + i
				// stab on beat1 and beat3
				w.p.Hit(at(bar, 0), ch, n, ins[i], song.VolOpts(0x22)...)
				w.p.Hit(at(bar, 8), ch, n, ins[i], song.VolOpts(0x1E)...)
				w.p.Hit(at(bar, 15), ch, "###", nil)
			}
		}

		// horn stabs (chorus: energy>=2)
		if energy >= 2 {
			if bar%2 == 0 {
				w.p.Hit(at(bar, 2), chHorn, triad[2], k.horn, song.VolOpts(0x2E)...)
				w.p.Hit(at(bar, 4), chHorn, triad[0], k.horn, song.VolOpts(0x28)...)
				w.p.Hit(at(bar, 6), chHorn, "###", nil)
			}
			if bar%4 == 3 {
				w.p.Hit(at(bar, 10), chHorn, triad[2], k.horn, song.VolOpts(0x2E)...)
				w.p.Hit(at(bar, 12), chHorn, triad[0], k.horn, song.VolOpts(0x28)...)
				w.p.Hit(at(bar, 14), chHorn, "###", nil)
			}
		}

		// melodica melody in verses
		if energy == 1 {
			melodyBars := [][]string{
				{"A-4", "E-5", "D-5", "C-5"},
				{"G-4", "A-4", "C-5", "E-5"},
				{"A-4", "E-5", "D-5", "C-5"},
				{"G-4", "E-4", "D-4", "E-4"},
				{"A-4", "C-5", "D-5", "E-5"},
				{"G-4", "A-4", "C-5", "E-5"},
				{"A-4", "E-5", "D-5", "C-5"},
				{"G-4", "A-4", "G-4", "A-4"},
			}
			notes := melodyBars[bar%len(melodyBars)]
			for i, n := range notes {
				w.p.Hit(at(bar, i*4), chHorn, n, k.melodica, song.VolOpts(0x24)...)
			}
			w.p.Hit(at(bar, 15), chHorn, "###", nil)
		}

		// fills on last bar of sections
		if bar == bars-1 && energy >= 1 {
			w.p.Hit(at(bar, 12), chSnare, "C-4", k.snare, song.VolOpts(0x28)...)
			w.p.Hit(at(bar, 14), chSnare, "C-4", k.snare, song.VolOpts(0x22)...)
		}
	}

	if section == 4 {
		// outro: fade volumes last 2 bars handled by fewer layers already (energy 0)
		for ch := range numChannels {
			w.p.Hit(rows-2, ch, "###", nil)
		}
	}

	return w.p
}

// helper to shift bass note up one octave
func shiftOct(note string, oct int) string {
	// note like "A-2"
	if len(note) < 3 {
		return note
	}
	digit := note[len(note)-1]
	o := int(digit - '0')
	o += oct
	if o > 9 {
		o = 9
	}
	return note[:len(note)-1] + string(rune('0'+o))
}

func effect(code, param int) song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect, c.EffectParameter = uint8(code), uint8(param)
		return nil
	}
}
