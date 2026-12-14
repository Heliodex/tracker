// Lantern Current is a slow, D-minor nocturnal groove with a four-chord cycle, a rising plucked figure and a bell motif. It moves through an airy intro, two builds, a stripped bridge, a final return and a long, warm fade.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	chord struct {
		pad [3]string
		bass string
		arp [8]string
		lead [4]string
		ans [4]string
	}

	kit struct {
		pad, bass, kick, snare, hat, bell, pluck, wash *song.Instrument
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
	rows = 128
	bars = rows / song.RowsPerBar
	speed = 6
	tempo = 92
)

var progression = []chord{
	{
		pad: [3]string{"F-3", "A-3", "C-4"},
		bass: "D-2",
		arp: [8]string{"D-4", "F-4", "A-4", "C-5", "A-4", "F-4", "E-4", "C-4"},
		lead: [4]string{"A-4", "C-5", "D-5", "F-5"},
		ans: [4]string{"F-5", "D-5", "C-5", "A-4"},
	},
	{
		pad: [3]string{"F-3", "A-3", "D-4"},
		bass: "Bb1",
		arp: [8]string{"Bb3", "D-4", "F-4", "A-4", "F-4", "D-4", "C-4", "A-3"},
		lead: [4]string{"F-4", "A-4", "Bb4", "D-5"},
		ans: [4]string{"D-5", "Bb4", "A-4", "F-4"},
	},
	{
		pad: [3]string{"F-3", "A-3", "C-4"},
		bass: "F-2",
		arp: [8]string{"F-3", "A-3", "C-4", "G-4", "C-4", "A-3", "G-3", "C-4"},
		lead: [4]string{"A-4", "C-5", "F-5", "G-5"},
		ans: [4]string{"G-5", "F-5", "C-5", "A-4"},
	},
	{
		pad: [3]string{"E-3", "G-3", "D-4"},
		bass: "C-2",
		arp: [8]string{"C-4", "E-4", "G-4", "D-5", "G-4", "E-4", "D-4", "G-3"},
		lead: [4]string{"G-4", "E-5", "D-5", "C-5"},
		ans: [4]string{"E-5", "C-5", "D-5", "G-4"},
	},
}

func at(bar, row int) int {
	return bar*song.RowsPerBar + row
}

func chordAt(bar int) chord {
	return progression[bar%len(progression)]
}

func arpeggio(p *song.Pattern, k *kit, bar, volume int, dense bool) {
	for i, note := range chordAt(bar).arp {
		ch, pan := chArpL, 0x28

		if i%2 == 1 {
			ch, pan = chArpR, 0xD8
		}

		p.Hit(at(bar, i*2), ch, note, k.pluck, song.VolOpts(volume, song.Pan(pan))...)

		if dense {
			other := chArpR

			if ch == chArpR {
				other = chArpL
			}

			p.Hit(at(bar, i*2+1), other, chordAt(bar).arp[(i+1)%8], k.pluck, song.VolOpts(volume-8)...)
		}
	}
}

func bassline(p *song.Pattern, k *kit, bar, volume int, moving bool) {
	c := chordAt(bar)

	p.Hit(at(bar, 0), chBass, c.bass, k.bass, song.VolOpts(volume)...)

	if moving {
		p.Hit(at(bar, 7), chBass, "###", nil)
		p.Hit(at(bar, 8), chBass, progression[(bar+2)%len(progression)].bass, k.bass, song.VolOpts(volume-5)...)
	}

	p.Hit(at(bar, 15), chBass, "###", nil)
}

// drums anchors the kick on beats 1 and 3 with brushed snare answering on beats 2 and 4 and hats keeping the offbeats, all kept quiet under the pads, and varies over each four bars: ghost hats and a ghost kick in the second and fourth bars, a snare pickup into beat 3 in the fourth, and at the highest energy a hat accent on the downbeat, a syncopated kick with a dropped hat in the third bar, and a two-hit snare fill closing the fourth.
func drums(p *song.Pattern, k *kit, bar, energy int) {
	if energy == 0 {
		return
	}

	phase := bar % 4

	p.Hit(at(bar, 0), chKick, "C-4", k.kick, song.VolOpts(0x28)...)
	p.Hit(at(bar, 8), chKick, "C-4", k.kick, song.VolOpts(0x22)...)
	p.Hit(at(bar, 4), chSnare, "C-4", k.snare, song.VolOpts(0x21, song.Pan(0x68))...)
	p.Hit(at(bar, 12), chSnare, "C-4", k.snare, song.VolOpts(0x27, song.Pan(0x98))...)

	for i, row := range []int{2, 6, 10, 14} {
		if energy >= 3 && phase == 2 && row == 6 {
			continue
		}

		volume := 0x11

		if i%2 == 1 {
			volume = 0x0C
		}

		pan := 0x40

		if i%2 == 1 {
			pan = 0xC0
		}

		p.Hit(at(bar, row), chHat, "C-4", k.hat, song.VolOpts(volume, song.Pan(pan))...)
	}

	if energy >= 2 {
		switch phase {
		case 1:
			p.Hit(at(bar, 3), chHat, "C-4", k.hat, song.VolOpts(0x09, song.Pan(0xD0))...)
			p.Hit(at(bar, 11), chHat, "C-4", k.hat, song.VolOpts(0x09, song.Pan(0x30))...)
			p.Hit(at(bar, 14), chKick, "C-4", k.kick, song.VolOpts(0x16)...)
		case 3:
			p.Hit(at(bar, 3), chHat, "C-4", k.hat, song.VolOpts(0x09, song.Pan(0xD0))...)
			p.Hit(at(bar, 7), chSnare, "C-4", k.snare, song.VolOpts(0x16, song.Pan(0x78))...)
			p.Hit(at(bar, 14), chKick, "C-4", k.kick, song.VolOpts(0x16)...)
		}
	}

	if energy >= 3 {
		switch phase {
		case 0:
			p.Hit(at(bar, 0), chHat, "C-4", k.hat, song.VolOpts(0x0C, song.Pan(0x60))...)
		case 2:
			p.Hit(at(bar, 10), chKick, "C-4", k.kick, song.VolOpts(0x14)...)
			p.Hit(at(bar, 11), chSnare, "C-4", k.snare, song.VolOpts(0x14, song.Pan(0xA8))...)
		case 3:
			p.Hit(at(bar, 14), chSnare, "C-4", k.snare, song.VolOpts(0x16, song.Pan(0xB8))...)
			p.Hit(at(bar, 15), chSnare, "C-4", k.snare, song.VolOpts(0x1C, song.Pan(0xD0))...)
		}
	}
}

func ending(s *song.Song, k *kit) *song.Pattern {
	p := s.Pattern(2 * song.RowsPerBar)
	c := chordAt(0)
	pans := [3]int{0x18, 0x80, 0xE8}

	for i, note := range c.pad {
		p.Hit(0, chPadL+i, note, k.pad, song.VolOpts(0x0C, song.Pan(pans[i]))...)
		p.Hit(20, chPadL+i, "###", nil)
	}

	p.Hit(0, chBass, "D-2", k.bass, song.VolOpts(0x14)...)
	p.Hit(0, chLead, "D-5", k.bell, song.VolOpts(0x14, song.Pan(0x90))...)
	p.Hit(20, chBass, "###", nil)
	p.Hit(20, chLead, "###", nil)

	return p
}

func melody(p *song.Pattern, k *kit, bar, volume, phrase int) {
	c := chordAt(bar)
	notes := c.lead
	positions := [4]int{0, 5, 8, 13}

	if phrase == 1 {
		notes = c.ans
		positions = [4]int{0, 4, 8, 12}
	}

	for i, note := range notes {
		p.Hit(at(bar, positions[i]), chLead, note, k.bell, song.VolOpts(volume+i%2, song.Pan(0x68+i*0x10))...)
	}

	p.Hit(at(bar, 15), chLead, "###", nil)
}

func pads(p *song.Pattern, k *kit, bar, volume int) {
	pans := [3]int{0x18, 0x80, 0xE8}
	c := chordAt(bar)

	for i, note := range c.pad {
		ch := chPadL + i

		p.Hit(at(bar, 0), ch, note, k.pad, song.VolOpts(volume, song.Pan(pans[i]))...)
		p.Hit(at(bar, 15), ch, "###", nil)
	}
}

func makePattern(s *song.Song, k *kit, section int) *song.Pattern {
	p := s.Pattern(rows)

	for bar := range bars {
		var energy int

		switch section {
		case 0:
			if bar >= 4 {
				energy = 1
			}
		case 1, 2, 6:
			energy = 2
		case 3, 5:
			energy = 3
		case 4:
			if bar >= 4 {
				energy = 1
			}
		case 7:
			if bar < 2 {
				energy = 2
			} else if bar < 5 {
				energy = 1
			}
		}

		padVolume := 0x13

		if energy >= 2 {
			padVolume = 0x18
		}

		if energy >= 3 {
			padVolume = 0x1D
		}

		if section == 7 {
			padVolume = max(0x08, 0x16-bar*2)
		}

		pads(p, k, bar, padVolume)

		if energy > 0 {
			bassVolume := 0x2A

			if energy >= 3 {
				bassVolume = 0x34
			}

			if section == 7 {
				bassVolume = max(0x08, 0x24-bar*3)
			}

			bassline(p, k, bar, bassVolume, energy >= 2 && bar%2 == 1)
		}

		drums(p, k, bar, energy)

		if section == 2 || section == 3 || section == 5 || section == 6 {
			if section != 2 || bar >= 4 {
				arpeggio(p, k, bar, 0x18+energy, energy >= 3)
			}
		}

		if section == 2 && bar >= 4 {
			melody(p, k, bar, 0x20, 0)
		}

		if section >= 3 && section <= 6 {
			if section != 3 || bar >= 2 {
				phrase := 0

				if section == 4 || section == 6 || section == 5 && bar >= 4 {
					phrase = 1
				}

				melody(p, k, bar, 0x24+energy, phrase)
			}
		}

		if bar == 0 && section > 0 && section < 7 {
			p.Hit(at(bar, 0), chFX, "C-4", k.wash, song.VolOpts(0x24)...)
		}

		if bar == 7 && (section == 0 || section == 4 || section == 5) {
			p.Hit(at(bar, 12), chFX, "C-4", k.wash, song.VolOpts(0x19)...)
		}

		if section == 5 && bar >= 4 {
			p.Hit(at(bar, 15), chSnare, "C-4", k.snare, song.VolOpts(0x12+(bar-4)*3, song.Pan(0xC0))...)

			if bar == 7 {
				p.Hit(at(bar, 14), chSnare, "C-4", k.snare, song.VolOpts(0x20, song.Pan(0xB8))...)
			}
		}
	}

	return p
}

func main() {
	s := song.New("lantern current", "GPT-6 Luna", numChannels)

	s.Timing(speed, tempo)

	pad := s.Instrument(song.Instrument{
		Name: "blue hour pad",
		Builder: recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.42).Triangle(recipe.Note(512, "C-5"), 0.18).Sine(recipe.Note(512, "G-5"), 0.07),
		Loop: true,
		Volume: 25,
		Envelope: song.Points(0, 0, 18, 64, 160, 50),
		Fadeout: 3600,
	})
	bass := s.Instrument(song.Instrument{
		Name: "felt bass",
		Builder: recipe.New(512).Sine(recipe.Note(512, "C-4"), 0.7).Triangle(recipe.Note(512, "C-3"), 0.2),
		Loop: true,
		Volume: 50,
		Envelope: song.Points(0, 0, 3, 64, 120, 52),
		Fadeout: 5000,
	})
	kick := s.Instrument(song.Instrument{
		Name: "low thump",
		Builder: recipe.New(recipe.Frames(0.42)).Sine(100, 0.62).Sweep(43, 0.045).Sine(200, 0.14).Sweep(92, 0.04).Triangle(50, 0.16).NoiseLevel(0.08),
		Volume: 52,
		Envelope: song.Points(0, 64, 8, 0),
	})
	snare := s.Instrument(song.Instrument{
		Name: "brush snare",
		Builder: recipe.New(recipe.Frames(0.32)).NoiseLevel(0.46).Sine(185, 0.28).Sweep(135, 0.06).Sine(340, 0.10).Sweep(255, 0.05).Triangle(95, 0.16),
		Volume: 44,
		Envelope: song.Points(0, 64, 6, 0),
	})
	hat := s.Instrument(song.Instrument{
		Name: "soft shaker",
		Builder: recipe.New(recipe.Frames(0.24)).NoiseLevel(0.55).Sine(3100, 0.10).Triangle(2400, 0.08).Sine(3900, 0.06),
		Volume: 40,
		Envelope: song.Points(0, 64, 5, 30, 9, 0),
	})
	bell := s.Instrument(song.Instrument{
		Name: "tin bell",
		Builder: recipe.New(recipe.Frames(0.72)).Sine(261.625, 0.62).Sine(698.3, 0.19).Sine(1021.7, 0.08),
		Volume: 42,
		Envelope: song.Points(0, 64, 2, 46, 7, 0),
		Fadeout: 9000,
	})
	pluck := s.Instrument(song.Instrument{
		Name: "felt pluck",
		Builder: recipe.New(recipe.Frames(0.48)).Sine(261.625, 0.66).Sine(523.25, 0.17).Sine(784.875, 0.06),
		Volume: 38,
		Envelope: song.Points(0, 64, 2, 42, 5, 0),
		Fadeout: 7000,
	})
	wash := s.Instrument(song.Instrument{
		Name: "rain wash",
		Builder: recipe.New(recipe.Frames(1.8)).NoiseLevel(0.30).Sine(55, 0.10).Triangle(110, 0.05),
		Volume: 30,
		Envelope: song.Points(0, 0, 18, 44, 60, 0),
	})
	k := &kit{
		pad: pad,
		bass: bass,
		kick: kick,
		snare: snare,
		hat: hat,
		bell: bell,
		pluck: pluck,
		wash: wash,
	}
	patterns := make([]*song.Pattern, 0, 9)

	for section := range 8 {
		patterns = append(patterns, makePattern(s, k, section))
	}

	patterns = append(patterns, ending(s, k))

	s.Play(patterns...)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
