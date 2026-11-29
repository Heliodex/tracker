// Command untitled-groove writes a 120 BPM four-bar groove in C major, as an XM module, song.xm, in this folder.
//
// Build it from anywhere inside the repository with go run ./tracks/untitled-groove, or with tracker build.
package main

import (
	"log"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
)

type (
	// kit holds the instruments, numbered as they are added to the song
	kit struct {
		bass, kick, clap, hat *song.Instrument
	}

	// pattern wraps a song pattern with the instruments to play it with
	pattern struct {
		p *song.Pattern
		k *kit
	}
)

// channels, in the order they appear in the tracker
const (
	chBass = iota
	chKick
	chClap
	chHat
	numChannels
)

const (
	rows = 64
	// Six ticks per row at 120 BPM gives a sixteenth-note row and a 2-second bar
	speed = 6
	tempo = 120
)

var (
	// A round sine and saw bass, pitched to C-4 and played two octaves down
	bassRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.14).Sine(recipe.Note(256, "C-4"), 0.24).String()

	// A punchy sub kick, one-shot, played at C-4 so its 60 Hz sine sounds at its own pitch
	kickRecipe = recipe.New(3000).Sine(60, 0.9).Sine(120, 0.1).NoiseLevel(0.04).String()

	// A dry clap made of two noise bursts
	clapRecipe = recipe.New(2400).NoiseLevel(0.42).Triangle(190, 0.08).String()

	// A short bright closed hat
	hatRecipe = recipe.New(500).NoiseLevel(0.3).String()

	// progression is the four-bar loop F - G - Am - G in C major
	progression = []string{"F", "G", "Am", "G"}
)

// bass plays each chord's root low and its octave high, with a second root on the and of two
func (w pattern) bass(b int, chord string, vol int) {
	if vol == 0 {
		return
	}

	low := song.Triad(chord, 2)[0]
	high := song.Triad(chord, 3)[0]

	for _, r := range []int{0, 8} {
		w.p.Hit(song.At(b, r), chBass, low, w.k.bass, song.VolOpts(vol)...)
	}

	w.p.Hit(song.At(b, 12), chBass, high, w.k.bass, song.VolOpts(vol)...)
}

// drums plays a four-on-the-floor kick, a clap on two and four, and closed hats on the quarter notes
func (w pattern) drums(b, vol int) {
	for _, r := range []int{0, 4, 8, 12} {
		w.p.Hit(song.At(b, r), chKick, "C-4", w.k.kick, song.VolOpts(vol)...)
		w.p.Hit(song.At(b, r), chHat, "C-5", w.k.hat, song.VolOpts(vol/2, song.Pan(0x80))...)
	}

	for _, r := range []int{4, 12} {
		w.p.Hit(song.At(b, r), chClap, "C-4", w.k.clap, song.VolOpts(vol)...)
	}
}

func main() {
	s := song.New("untitled groove", "Claude Haiku 5.5", numChannels)

	s.Timing(speed, tempo)

	k := &kit{
		bass: s.Instrument(song.Instrument{
			Name: "bass",
			Recipe: bassRecipe,
			Loop: true,
			Volume: 48,
			Pan: 128,
			Envelope: song.Points(0, 0, 2, 64),
		}),
		kick: s.Instrument(song.Instrument{
			Name: "kick",
			Recipe: kickRecipe,
			Volume: 56,
			Pan: 128,
			Envelope: song.Points(0, 64, 30, 0),
		}),
		clap: s.Instrument(song.Instrument{
			Name: "clap",
			Recipe: clapRecipe,
			Volume: 40,
			Pan: 136,
			Envelope: song.Points(0, 64, 16, 0),
		}),
		hat: s.Instrument(song.Instrument{
			Name: "hat",
			Recipe: hatRecipe,
			Volume: 28,
			Pan: 120,
			Envelope: song.Points(0, 64, 4, 0),
		}),
	}

	w := pattern{s.Pattern(rows), k}

	for b, chord := range progression {
		w.bass(b, chord, 0x2C)
		w.drums(b, 0x30)
	}

	s.Play(w.p)

	// write next to this file, wherever the program is run from
	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
