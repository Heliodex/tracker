// Command washing-line writes "washing line", a sweet, swaying song in D major at 104 BPM, as an XM module, song.xm, in this folder.
//
// The washing line is the open A string of a guitar, which is plucked on every offbeat and never changes, while everything else hangs from it. A belongs to every chord of the verse and the chorus, so the line can stay up until the bridge takes it down. The verse and chorus tunes have different chords and rhythms, but fit over each other, and the last chorus plays both at once.
//
// This file is the music, and synth.go makes the samples. Build it with go run ./cmd/tracker build tracks/washing-line.
package main

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
)

type (
	// phrase is a tune, one string for each bar with sixteen columns for its rows. A dot holds, and an x stops the note
	phrase []string

	// chord is one bar of harmony, voiced for each instrument that plays chords
	chord struct {
		// guitar is what the fingers pick on the beats, between the notes of the line
		guitar [4]string
		strum, felt, pad [3]string
		// bass is the root, and turn is the note that leads out of the bar
		bass, turn string
	}

	// voice is an instrument sampled every few semitones, so no note strays far from the pitch it was made at
	voice struct {
		zones []*song.Instrument
		roots []int
		octaves int
	}

	// band holds every voice
	band struct {
		s *song.Song

		kalimba, kalimbaL, kalimbaR *voice
		lead, harmony, leadL, leadR *voice
		reed *voice
		line, fingers, lineRoom, fingersRoom *voice
		strum, felt *voice
		padL, padC, padR *voice
		bass *voice
		kick, snap, shaker, peg, jingles, crash, swell *voice
	}

	// part describes what plays in a section. A zero volume leaves that layer out
	part struct {
		chords []chord
		line, fingers, strum, felt, pad, bass int
		// walk gives the bass its busier chorus rhythm
		walk bool
		beat *beat
		// fill ends the section on a small drum fill
		fill, crash, swell bool
		tunes []tune
	}

	// tune is a phrase on a voice, with the channels to use for it
	tune struct {
		notes phrase
		play func(sheet, phrase, int)
		vol int
	}

	// beat is a bar of drums. Each digit is how hard to hit from 1 to 9
	beat struct {
		kick, snap, shaker, peg, jingles [2]string
	}

	// sheet is the pattern being written
	sheet struct {
		*band
		p *song.Pattern
		// busy marks the channels with a note on the first row
		busy map[int]bool
	}
)

// channels, in the order they appear in the tracker
const (
	chSwing = iota
	chLine
	chFingers
	chLineRoom
	chFingersRoom
	chKalimba1
	chKalimba2
	chKalimbaL1
	chKalimbaL2
	chKalimbaR1
	chKalimbaR2
	chLead
	chLeadL
	chLeadR
	chHarmony
	chReed
	chStrum1
	chStrum2
	chStrum3
	chFelt1
	chFelt2
	chFelt3
	chPad1
	chPad2
	chPad3
	chBass
	chKick
	chSnap
	chShaker
	chPeg
	chJingles
	chCymbal
	numChannels
)

const (
	// twice the real tempo, for twelve short ticks in a row rather than six. The extra ticks are for the swing and the strums
	tempo = 208
	speed = 12
	// swing is how many ticks the second sixteenth of each pair arrives late
	swing = 2
)

var (
	chD = chord{
		guitar: {"D4", "F#4", "D4", "E4"},
		strum: {"F#4", "A4", "D5"},
		felt: {"A3", "D4", "F#4"},
		pad: {"D3", "A3", "F#4"},
		bass: "D2",
		turn: "E2",
	}
	chFm = chord{
		guitar: {"C#4", "F#4", "C#4", "E4"},
		strum: {"F#4", "A4", "C#5"},
		felt: {"A3", "C#4", "E4"},
		pad: {"F#3", "A3", "E4"},
		bass: "F#2",
		turn: "F#2",
	}
	chG = chord{
		guitar: {"B3", "D4", "F#4", "D4"},
		strum: {"F#4", "B4", "D5"},
		felt: {"B3", "D4", "F#4"},
		pad: {"G3", "B3", "F#4"},
		bass: "G2",
		turn: "G2",
	}
	chA = chord{
		guitar: {"C#4", "E4", "C#4", "E4"},
		strum: {"E4", "A4", "C#5"},
		felt: {"A3", "C#4", "E4"},
		pad: {"E3", "A3", "C#4"},
		bass: "A2",
		turn: "C#2",
	}
	chBm = chord{
		guitar: {"D4", "F#4", "D4", "B3"},
		strum: {"F#4", "B4", "D5"},
		felt: {"A3", "D4", "F#4"},
		pad: {"F#3", "B3", "D4"},
		bass: "B1",
		turn: "E2",
	}
	// chGLow is a plain G, since the chorus sings a G that would rub against the F# of the verse's chord
	chGLow = chord{
		guitar: {"B3", "D4", "G4", "D4"},
		strum: {"G4", "B4", "D5"},
		felt: {"B3", "D4", "G4"},
		pad: {"G3", "B3", "D4"},
		bass: "G1",
		turn: "G#1",
	}
	// the other chords of the chorus only change their bass, so that each bar leads into the next
	chALow = low(chA, "A1", "G1")
	chAHome = low(chA, "A1", "C#2")
	chDStay = low(chD, "D2", "A1")
	chDAway = low(chD, "D2", "F#1")
	chFmLow = low(chFm, "F#1", "A1")
	chBmLow = low(chBm, "B1", "A1")
	// the chords of the bridge step down through notes from outside the key
	chGm = chord{
		guitar: {"A#3", "D4", "E4", "D4"},
		strum: {"G4", "A#4", "D5"},
		felt: {"A#3", "D4", "E4"},
		pad: {"G3", "A#3", "E4"},
		bass: "G2",
		turn: "G2",
	}
	chB7 = chord{
		guitar: {"B3", "D#4", "F#4", "D#4"},
		strum: {"F#4", "A4", "D#5"},
		felt: {"A3", "D#4", "F#4"},
		pad: {"F#3", "A3", "D#4"},
		bass: "B1",
		turn: "D#2",
	}
	chEm = chord{
		guitar: {"B3", "E4", "G4", "E4"},
		strum: {"G4", "B4", "E5"},
		felt: {"B3", "D4", "G4"},
		pad: {"G3", "B3", "D4"},
		bass: "E2",
		turn: "F#2",
	}
	chAsus = chord{
		guitar: {"D4", "E4", "D4", "E4"},
		strum: {"E4", "A4", "D5"},
		felt: {"A3", "D4", "E4"},
		pad: {"E3", "A3", "D4"},
		bass: "A1",
		turn: "A1",
	}
	verse = []chord{chD, chFm, chG, chA, chBm, chFm, chG, chALow}
	chorus = []chord{chGLow, chALow, chFmLow, chBmLow, chGLow, chAHome, chDStay, chDAway}
	bridge = []chord{chG, chGm, chFm, chB7, chEm, chGm, chAsus, chALow}
	outro = []chord{chD, chFm, chG, chA, chG, chA}
	// verseTune sways in threes against the beat. Its strong notes belong to the chorus chords as well as its own
	verseTune = phrase{
		"A4 . . B4 . . D5 . . . B4 . A4 . . .",
		"E5 . . . . . C#5 . . . A4 . . . . .",
		"A4 . . B4 . . A4 . . . F#4 . . . . .",
		"A4 . . . . . B4 . . . . . C#5 . . .",
		"A4 . . B4 . . D5 . . . B4 . A4 . . .",
		"E5 . . F#5 . . E5 . . . C#5 . . . . .",
		"B4 . . A4 . . F#4 . . . B4 . . . . .",
		"A4 . . . . . . . . . . . . . . .",
	}
	// verseAgain is the tune the second time around, with a few extra notes between the old ones
	verseAgain = phrase{
		verseTune[0],
		verseTune[1],
		"A4 . . B4 . . A4 . . . F#4 . A4 . . .",
		verseTune[3],
		"A4 . . B4 . . D5 . . . E5 . F#5 . . .",
		verseTune[5],
		"B4 . . A4 . . F#4 . . . A4 . B4 . . .",
		verseTune[7],
	}
	// descant is the verse tune as it goes under the last chorus, with the notes that rub against the chorus moved out of the way
	descant = phrase{
		verseTune[0],
		verseTune[1],
		verseTune[2],
		"A4 . . . . . B4 . . . . . A4 . . .",
		verseTune[4],
		"E5 . . . . . E5 . . . C#5 . . . . .",
		verseTune[6],
		"A4 . . B4 . . A4 . . . F#4 . . . . .",
	}
	// chorusTune falls down the scale from a leap of a sixth, then climbs to the top and comes home
	chorusTune = phrase{
		"B5 . . . . . A5 . . . F#5 . . . A5 .",
		"A5 . . . . . E5 . . . C#5 . . . E5 .",
		"F#5 . . . . . E5 . . . C#5 . . . A4 .",
		"D5 . . . . . E5 . . . F#5 . . . A5 .",
		"B5 . . . . . A5 . . . F#5 . . . A5 .",
		"A5 . . . . . B5 . . . C#6 . . . . .",
		"D6 . . . . . A5 . . . F#5 . . . . .",
		"F#5 . . . . . E5 . . . D5 . . . . .",
	}
	chorusHarmony = phrase{
		"G5 . . . . . F#5 . . . D5 . . . F#5 .",
		"E5 . . . . . C#5 . . . A4 . . . C#5 .",
		"C#5 . . . . . C#5 . . . A4 . . . E4 .",
		"B4 . . . . . B4 . . . D5 . . . F#5 .",
		"G5 . . . . . F#5 . . . D5 . . . F#5 .",
		"E5 . . . . . G5 . . . A5 . . . . .",
		"F#5 . . . . . F#5 . . . D5 . . . . .",
		"D5 . . . . . A4 . . . A4 . . . . .",
	}
	bridgeTune = phrase{
		"D5 . . . . . . . B4 . . . . . D5 .",
		"D5 . . . . . . . A#4 . . . . . . .",
		"C#5 . . . . . . . A4 . . . . . C#5 .",
		"D#5 . . . . . . . B4 . . . . . . .",
		"E5 . . . . . G5 . . . F#5 . . . E5 .",
		"E5 . . . . . D5 . . . A#4 . . . . .",
		"A4 . . . . . B4 . . . D5 . . . . .",
		"E5 . . . . . . . C#5 . . . x . . .",
	}
	// counter is a slow line for the reed underneath the second verse
	counter = phrase{
		"F#4 . . . . . . . . . . . . . . .",
		"E4 . . . . . . . . . . . C#4 . . .",
		"D4 . . . . . . . . . . . . . . .",
		"C#4 . . . . . . . E4 . . . . . . .",
		"F#4 . . . . . . . . . . . . . . .",
		"E4 . . . . . . . C#4 . . . . . . .",
		"B3 . . . . . . . D4 . . . . . . .",
		"E4 . . . . . . . C#4 . . . x . . .",
	}
	// answer fills the long last note of the verse
	answer = phrase{"", "", "", "", "", "", "", ". . . . . . E5 . F#5 . A5 . . . . ."}
	// pickup is the leap into the chorus
	pickup = phrase{"", "", "", "", "", "", "", ". . . . . . . . . . . . A4 . D5 ."}
	echoes = phrase{
		". . . . . . . . A5 . . B5 . . D6 .",
		"",
		". . . . . . . . A5 . . B5 . . A5 .",
		"",
	}
	outroTune = phrase{
		verseTune[0],
		verseTune[1],
		verseTune[2],
		verseTune[3],
		"B4 . . A4 . . F#4 . . . B4 . . . . .",
		"A4 . . . . . B4 . . . C#5 . . . . .",
	}
	outroCounter = phrase{counter[0], counter[1], counter[2], counter[3], counter[6], counter[7]}
	light = &beat{
		shaker: {"5...7...5...7..3", "5...7...5...7.4."},
		peg: {"......6.........", "......6.......4."},
	}
	steady = &beat{
		kick: {"9.........7.....", "9.........7....4"},
		snap: {"....7.......7...", "....7.......7..."},
		shaker: {"5.3.7.3.5.3.7.34", "5.3.7.3.5.347.3."},
		peg: {"......6.......4.", "...4..6........."},
	}
	full = &beat{
		kick: {"9.....5...8.....", "9.....5...8....4"},
		snap: {"....8.......9...", "....8..2....9..3"},
		shaker: {"6.4373436.437344", "6.4373436.437344"},
		peg: {"......6.......5.", "...5..6.......5."},
	}
	sunny = &beat{
		kick: full.kick,
		snap: full.snap,
		shaker: full.shaker,
		peg: full.peg,
		jingles: {"3.5.8.5.3.5.8.5.", "3.5.8.5.3.5.8.55"},
	}
)

// low returns a chord with a different bass
func low(c chord, bass, turn string) chord {
	c.bass, c.turn = bass, turn

	return c
}

// number is a note as semitones, where C-4 is 49
func number(note string) int {
	n, err := types.ParseNote(note)
	if err != nil {
		panic(err)
	}

	return int(n)
}

// hertz is the pitch of a note
func hertz(n int) float64 {
	return 440 * math.Exp2(float64(n-number("A4"))/12)
}

// voice samples a sound every third semitone from the lowest note to the highest. octaves is how far above C-4's rate the sound was rendered.
func (b *band) voice(sound func(hz float64) []float64, lowest, highest string, octaves int, set song.Instrument) *voice {
	v := &voice{
		octaves: octaves,
	}
	name := set.Name

	for root := number(lowest) + 1; root <= number(highest)+1; root += 3 {
		set.WAV = toWAV(sound(hertz(root)))

		if lowest != highest {
			set.Name = fmt.Sprintf("%s %s", name, types.Note(root))
		}

		v.zones = append(v.zones, b.s.Instrument(set))
		v.roots = append(v.roots, root)
	}

	return v
}

// drum samples a sound once, played at C-4
func (b *band) drum(sound func(hz float64) []float64, octaves int, set song.Instrument) *voice {
	set.WAV = toWAV(sound(0))

	return &voice{
		zones: {b.s.Instrument(set)},
		roots: {number("C4")},
		octaves: octaves,
	}
}

// effect sets the effect column directly
func effect(code, param int) song.Opt {
	return func(c *loadtext.ChannelData) error {
		c.Effect, c.EffectParameter = uint8(code), uint8(param)

		return nil
	}
}

// delay starts a note some ticks into its row
func delay(ticks int) song.Opt {
	if ticks == 0 {
		return effect(0, 0)
	}

	return effect(0x0e, 0xd0|ticks)
}

// hit plays a note at a volume from 0 to 64, on the zone of the voice nearest to it
func (w sheet) hit(row, ch int, v *voice, note string, vol int, opts ...song.Opt) {
	n, best := number(note), 0

	for i, root := range v.roots {
		if max(n-root, root-n) < max(n-v.roots[best], v.roots[best]-n) {
			best = i
		}
	}

	if row == 0 {
		w.busy[ch] = true
	}

	key := types.Note(number("C4") + 12*v.octaves + n - v.roots[best])
	w.p.Hit(row, ch, key.String(), v.zones[best], append([]song.Opt{song.Vol(0x10 + min(vol, song.FullVolume))}, opts...)...)
}

// off releases whatever a channel is playing
func (w sheet) off(row, ch int) {
	w.p.Hit(row, ch, "###", nil)
}

// each calls play for every note of a phrase, with the notes counted from zero
func (w sheet) each(notes phrase, play func(i, row int, note string)) {
	var count int

	for bar, line := range notes {
		cells := strings.Fields(line)

		if len(cells) != 0 && len(cells) != song.RowsPerBar {
			panic(fmt.Sprintf("bar %d has %d rows: %s", bar, len(cells), line))
		}

		for row, cell := range cells {
			if cell == "." {
				continue
			}

			play(count, song.At(bar, row), cell)
			count++
		}
	}
}

// accent leans on the first beat of a bar and eases off the notes between beats
func accent(row, vol int) int {
	switch {
	case row%song.RowsPerBar == 0:
		return vol
	case row%4 == 0:
		return vol * 15 / 16
	}

	return vol * 7 / 8
}

// playKalimba takes two channels in turn, so each note rings into the next, with its reflections on either side
func (w sheet) playKalimba(notes phrase, vol int) {
	w.each(notes, func(i, row int, note string) {
		v := accent(row, vol)

		w.hit(row, chKalimba1+i%2, w.kalimba, note, v)
		w.hit(row, chKalimbaL1+i%2, w.kalimbaL, note, v/4)
		w.hit(row, chKalimbaR1+i%2, w.kalimbaR, note, v/4)
	})
}

// sing plays a sustained voice, with vibrato that arrives once a note has settled
func (w sheet) sing(ch int, v *voice, notes phrase, vol int) {
	last := -1

	w.each(notes, func(_, row int, note string) {
		// a long note before this one gets its vibrato from four rows in
		if last >= 0 {
			w.vibrato(ch, last, row)
		}

		last = row

		if note == "x" {
			w.off(row, ch)
			last = -1

			return
		}

		w.hit(row, ch, v, note, accent(row, vol))
	})

	if last >= 0 {
		w.vibrato(ch, last, w.p.Rows())
	}
}

// vibrato wavers the note that starts at one row until another
func (w sheet) vibrato(ch, from, to int) {
	for row := from + 4; row < to; row++ {
		w.p.Hit(row, ch, "...", nil, song.Vibrato(5, 2))
	}
}

// playLead sings the chorus with its reflections on either side
func (w sheet) playLead(notes phrase, vol int) {
	w.sing(chLead, w.lead, notes, vol)
	w.sing(chLeadL, w.leadL, notes, vol*3/8)
	w.sing(chLeadR, w.leadR, notes, vol*3/8)
}

// playHarmony sings under the lead
func (w sheet) playHarmony(notes phrase, vol int) {
	w.sing(chHarmony, w.harmony, notes, vol)
}

// playReed sings the counter-melody and the bridge
func (w sheet) playReed(notes phrase, vol int) {
	w.sing(chReed, w.reed, notes, vol)
}

// rest silences a channel from a row until the end of the bar
func (w sheet) rest(bar, from, ch int) {
	for row := from; row < song.RowsPerBar; row++ {
		w.off(song.At(bar, row), ch)
	}
}

// drums plays one bar of a beat
func (w sheet) drums(bar int, b *beat, fill bool) {
	for _, d := range []struct {
		ch int
		v *voice
		hits string
		vol int
	}{
		{chKick, w.kick, b.kick[bar%2], 64},
		{chSnap, w.snap, b.snap[bar%2], 62},
		{chShaker, w.shaker, b.shaker[bar%2], 32},
		{chPeg, w.peg, b.peg[bar%2], 42},
		{chJingles, w.jingles, b.jingles[bar%2], 26},
	} {
		for row, c := range d.hits {
			if c != '.' {
				w.hit(song.At(bar, row), d.ch, d.v, "C4", d.vol*int(c-'0')/9)
			}
		}
	}

	if !fill {
		return
	}

	// the drums stop short, so the next section lands harder
	w.rest(bar, 9, chKick)

	for i, row := range []int{10, 12, 14, 15} {
		w.hit(song.At(bar, row), chSnap, w.snap, "C4", 26+i*9)
	}
}

// picking is the guitar: the line on the offbeats, and the fingers on the beats
func (w sheet) picking(bar int, c chord, line, fingers int) {
	if line > 0 {
		for _, row := range []int{2, 6, 10, 14} {
			w.hit(song.At(bar, row), chLine, w.line, "A3", line)
		}

		// a quick extra pluck, late with the swing, gives the line its sway
		w.hit(song.At(bar, 7), chLine, w.line, "A3", line/2)
		w.hit(song.At(bar, 15), chLine, w.line, "A3", line*5/8)
		// the room only answers every other pluck, so it has time to fade
		w.hit(song.At(bar, 2), chLineRoom, w.lineRoom, "A3", line/3)
		w.hit(song.At(bar, 10), chLineRoom, w.lineRoom, "A3", line/3)
	}

	if fingers > 0 {
		for i, note := range c.guitar {
			w.hit(song.At(bar, i*4), chFingers, w.fingers, note, accent(i*4, fingers))
			w.hit(song.At(bar, i*4), chFingersRoom, w.fingersRoom, note, fingers/3)
		}
	}
}

// strums brushes three strings down on the beat and up off it
func (w sheet) strums(bar int, c chord, vol int) {
	for _, s := range []struct {
		row, vol int
		up bool
	}{
		{0, 8, false},
		{4, 6, false},
		{6, 5, true},
		{10, 7, true},
		{12, 6, false},
		{14, 5, true},
	} {
		for i, note := range c.strum {
			ticks := i * 2

			if s.up {
				ticks = 2 - i
			}

			w.hit(song.At(bar, s.row), chStrum1+i, w.strum, note, vol*s.vol/8, delay(ticks))
		}
	}
}

// chords lays the piano and the pad under a bar, given the chord of the bar before
func (w sheet) chords(bar int, c, before chord, felt, pad int) {
	for i, ch := range []int{chFelt1, chFelt2, chFelt3} {
		if felt > 0 {
			// the hand rolls very slightly from the bottom, and the chord comes back softer on the way out of the bar
			w.hit(song.At(bar, 0), ch, w.felt, c.felt[i], felt, delay(i))
			w.hit(song.At(bar, 10), ch, w.felt, c.felt[i], felt*5/8, delay(i))
		}
	}

	if pad == 0 {
		return
	}

	for i, v := range []*voice{w.padL, w.padC, w.padR} {
		// a note shared with the bar before is held over, so the pad breathes instead of pulsing
		if bar == 0 || c.pad[i] != before.pad[i] {
			w.hit(song.At(bar, 0), chPad1+i, v, c.pad[i], pad)
		}
	}
}

// bassline holds the root, or walks along with the kick
func (w sheet) bassline(bar int, c chord, vol int, walk bool) {
	if vol == 0 {
		return
	}

	w.hit(song.At(bar, 0), chBass, w.bass, c.bass, vol)

	if !walk {
		w.off(song.At(bar, 9), chBass)
		w.hit(song.At(bar, 10), chBass, w.bass, c.bass, vol*3/4)

		return
	}

	w.off(song.At(bar, 5), chBass)
	w.hit(song.At(bar, 6), chBass, w.bass, c.bass, vol*3/4)
	w.off(song.At(bar, 9), chBass)
	w.hit(song.At(bar, 10), chBass, w.bass, c.bass, vol*7/8)
	w.hit(song.At(bar, 14), chBass, w.bass, c.turn, vol*3/4)
}

// sway sets the length of every row, long then short, which is the swing
func (w sheet) sway() {
	for row := range w.p.Rows() {
		ticks := speed + swing

		if row%2 == 1 {
			ticks = speed - swing
		}

		w.p.Hit(row, chSwing, "...", nil, effect(0x0f, ticks))
	}
}

// hush releases the voices that hold their notes for ever, on every channel where nothing new starts the pattern. Notes carry over from one pattern to the next, so without it the chorus would never stop singing.
func (w sheet) hush() {
	for _, ch := range []int{chLead, chLeadL, chLeadR, chHarmony, chReed, chPad1, chPad2, chPad3, chBass} {
		if !w.busy[ch] {
			w.off(0, ch)
		}
	}
}

// section writes a part as a pattern of its own
func (b *band) section(c part) *song.Pattern {
	w := sheet{b, b.s.Pattern(song.At(len(c.chords), 0)), map[int]bool{}}
	last := len(c.chords) - 1

	w.sway()

	for bar, ch := range c.chords {
		w.picking(bar, ch, c.line, c.fingers)
		w.chords(bar, ch, c.chords[max(bar-1, 0)], c.felt, c.pad)
		w.bassline(bar, ch, c.bass, c.walk)

		if c.fill && bar == last {
			w.rest(bar, 9, chBass)
		}

		if c.strum > 0 {
			w.strums(bar, ch, c.strum)
		}

		if c.beat != nil {
			w.drums(bar, c.beat, c.fill && bar == last)
		}
	}

	for _, t := range c.tunes {
		t.play(w, t.notes, t.vol)
	}

	if c.crash {
		w.hit(0, chCymbal, w.crash, "C4", 26)
	}

	if c.swell {
		w.hit(song.At(last, 0), chCymbal, w.swell, "C4", 24)
	}

	w.hush()

	return w.p
}

// goodnight is the last line of the tune, slowing down onto a chord that is left to ring, and one peg to finish
func (b *band) goodnight() *song.Pattern {
	w := sheet{b, b.s.Pattern(song.At(3, 0)), map[int]bool{}}

	w.sway()
	w.picking(0, chD, 20, 24)
	w.playKalimba({"A4 . . B4 . . D5 . . . . . . . . ."}, 44)

	for i, row := range []int{0, 2, 4, 6, 8, 10, 12, 14} {
		w.p.Hit(row, chCymbal, "...", nil, effect(0x0f, tempo-8-i*10))
	}

	// the bar's last beat is given up to the chord, which unrolls from the bottom string
	for i, n := range []struct {
		ch int
		v *voice
		note string
	}{
		{chBass, w.bass, "D2"},
		{chLine, w.line, "A3"},
		{chFelt1, w.felt, "D4"},
		{chFingers, w.fingers, "F#4"},
		{chFelt2, w.felt, "A4"},
		{chStrum1, w.strum, "E5"},
	} {
		w.hit(song.At(1, 0), n.ch, n.v, n.note, 30, delay(i*2))
	}

	w.hit(song.At(1, 0), chPad1, w.padL, "D3", 14)
	w.hit(song.At(1, 0), chPad2, w.padC, "A3", 14)
	w.hit(song.At(1, 0), chPad3, w.padR, "F#4", 14)
	w.off(song.At(1, 12), chPad1)
	w.off(song.At(1, 12), chPad2)
	w.off(song.At(1, 12), chPad3)
	w.playKalimba({"", ". . . . . . A5 . . . D6 . . . . ."}, 24)
	w.hit(song.At(2, 8), chPeg, w.peg, "C4", 22)
	w.hush()

	return w.p
}

// newBand records every sample
func newBand(s *song.Song) *band {
	b := &band{
		s: s,
	}
	// attack and fade for the voices that hold their notes
	soft := song.Points(0, 0, 6, 34, 20, 64)
	sung := song.Points(0, 0, 4, 50, 12, 64, 60, 54)

	b.kalimba = b.voice(thumbPiano, "F#4", "D6", 2, {
		Name: "kalimba",
		Pan: 122,
		Fadeout: 1_500,
	})
	b.kalimbaL = b.voice(room(thumbPiano, rateHigh, 0x71), "F#4", "D6", 2, {
		Name: "kalimba left",
		Pan: 10,
		Fadeout: 1_000,
	})
	b.kalimbaR = b.voice(room(thumbPiano, rateHigh, 0x72), "F#4", "D6", 2, {
		Name: "kalimba right",
		Pan: 245,
		Fadeout: 1_000,
	})
	b.lead = b.voice(sail(0x73), "A4", "D6", 1, {
		Name: "sail",
		Loop: true,
		Pan: 134,
		Envelope: sung,
		Fadeout: 3_000,
	})
	b.leadL = b.voice(sail(0x74), "A4", "D6", 1, {
		Name: "sail left",
		Loop: true,
		Pan: 20,
		Envelope: song.Points(0, 0, 16, 64),
		Fadeout: 1_200,
	})
	b.leadR = b.voice(sail(0x75), "A4", "D6", 1, {
		Name: "sail right",
		Loop: true,
		Pan: 235,
		Envelope: song.Points(0, 0, 16, 64),
		Fadeout: 1_200,
	})
	b.harmony = b.voice(sail(0x76), "E4", "A5", 1, {
		Name: "small sail",
		Loop: true,
		Pan: 88,
		Envelope: sung,
		Fadeout: 3_000,
	})
	b.reed = b.voice(reed, "A#3", "G5", 1, {
		Name: "reed",
		Loop: true,
		Pan: 164,
		Envelope: song.Points(0, 0, 8, 56, 20, 64),
		Fadeout: 2_500,
	})
	b.line = b.voice(nylon, "G#3", "G#3", 1, {
		Name: "the line",
		Pan: 96,
		Fadeout: 2_000,
	})
	b.fingers = b.voice(nylon, "A#3", "G4", 1, {
		Name: "guitar",
		Pan: 84,
		Fadeout: 2_000,
	})
	b.lineRoom = b.voice(room(nylon, rateMid, 0x7a), "G#3", "G#3", 1, {
		Name: "the line, room",
		Pan: 220,
		Fadeout: 1_000,
	})
	b.fingersRoom = b.voice(room(nylon, rateMid, 0x7b), "A#3", "G4", 1, {
		Name: "guitar room",
		Pan: 236,
		Fadeout: 1_000,
	})
	b.strum = b.voice(nylon, "E4", "E5", 1, {
		Name: "ukulele",
		Pan: 186,
		Fadeout: 2_000,
	})
	b.felt = b.voice(felt, "G3", "A4", 1, {
		Name: "felt piano",
		Pan: 150,
		Fadeout: 2_000,
	})
	b.padL = b.voice(breeze(0x77), "D3", "G3", 1, {
		Name: "breeze left",
		Loop: true,
		Pan: 40,
		Envelope: soft,
		Fadeout: 700,
	})
	b.padC = b.voice(breeze(0x78), "A3", "B3", 1, {
		Name: "breeze",
		Loop: true,
		Pan: 128,
		Envelope: soft,
		Fadeout: 700,
	})
	b.padR = b.voice(breeze(0x79), "C#4", "F#4", 1, {
		Name: "breeze right",
		Loop: true,
		Pan: 216,
		Envelope: soft,
		Fadeout: 700,
	})
	b.bass = b.voice(upright, "F#1", "A2", 1, {
		Name: "bass",
		Fadeout: 3_500,
	})
	b.kick = b.drum(kick, 1, {
		Name: "kick",
	})
	b.snap = b.drum(snap, 2, {
		Name: "snap",
		Pan: 136,
	})
	b.shaker = b.drum(shaker, 2, {
		Name: "shaker",
		Pan: 172,
	})
	b.peg = b.drum(peg, 2, {
		Name: "clothes peg",
		Pan: 70,
	})
	b.jingles = b.drum(jingles, 2, {
		Name: "tambourine",
		Pan: 90,
	})
	b.crash = b.drum(gust(false), 2, {
		Name: "gust",
		Pan: 116,
	})
	b.swell = b.drum(gust(true), 2, {
		Name: "gust, backwards",
		Pan: 140,
	})

	return b
}

func main() {
	s := song.New("washing line", "Claude Opus 5.6", numChannels)

	s.Timing(speed, tempo)

	s.Gain(2.5)

	b := newBand(s)

	s.Play(
		// the line goes up by itself, and then the rest of the guitar
		b.section({
			chords: verse[:2],
			line: 30,
		}),
		b.section({
			chords: verse[2:],
			line: 30,
			fingers: 30,
			pad: 10,
			swell: true,
		}),
		b.section({
			chords: verse,
			line: 26,
			fingers: 28,
			felt: 20,
			pad: 12,
			bass: 36,
			beat: light,
			tunes: {{verseTune, sheet.playKalimba, 46}},
		}),
		b.section({
			chords: verse,
			line: 26,
			fingers: 28,
			felt: 22,
			pad: 14,
			bass: 40,
			beat: steady,
			fill: true,
			swell: true,
			tunes: {
				{verseTune, sheet.playKalimba, 48},
				{answer, sheet.playKalimba, 30},
				{pickup, sheet.playLead, 46},
			},
		}),
		b.section({
			chords: chorus,
			line: 24,
			strum: 20,
			felt: 22,
			pad: 20,
			bass: 46,
			walk: true,
			beat: full,
			crash: true,
			tunes: {
				{chorusTune, sheet.playLead, 56},
				{chorusTune, sheet.playKalimba, 40},
			},
		}),
		b.section({
			chords: verse[:4],
			line: 28,
			fingers: 30,
			pad: 14,
			bass: 36,
			beat: light,
			tunes: {{echoes, sheet.playKalimba, 26}},
		}),
		b.section({
			chords: verse,
			line: 26,
			fingers: 28,
			felt: 22,
			pad: 14,
			bass: 40,
			beat: steady,
			fill: true,
			swell: true,
			tunes: {
				{verseAgain, sheet.playKalimba, 48},
				{answer, sheet.playKalimba, 30},
				{counter, sheet.playReed, 28},
				{pickup, sheet.playLead, 46},
			},
		}),
		b.section({
			chords: chorus,
			line: 24,
			strum: 22,
			felt: 22,
			pad: 20,
			bass: 46,
			walk: true,
			beat: full,
			crash: true,
			tunes: {
				{chorusTune, sheet.playLead, 56},
				{chorusTune, sheet.playKalimba, 40},
				{chorusHarmony, sheet.playHarmony, 36},
			},
		}),
		// the line comes down
		b.section({
			chords: bridge,
			fingers: 26,
			felt: 26,
			pad: 20,
			bass: 38,
			beat: light,
			swell: true,
			tunes: {
				{bridgeTune, sheet.playReed, 34},
				{pickup, sheet.playKalimba, 40},
			},
		}),
		// the chorus alone with the line, and then everything at once
		b.section({
			chords: chorus,
			line: 26,
			felt: 22,
			pad: 16,
			bass: 24,
			swell: true,
			tunes: {{chorusTune, sheet.playKalimba, 46}},
		}),
		b.section({
			chords: chorus,
			line: 24,
			strum: 22,
			felt: 22,
			pad: 20,
			bass: 48,
			walk: true,
			beat: sunny,
			fill: true,
			crash: true,
			tunes: {
				{chorusTune, sheet.playLead, 56},
				{descant, sheet.playKalimba, 48},
			},
		}),
		b.section({
			chords: chorus,
			line: 24,
			strum: 24,
			felt: 22,
			pad: 22,
			bass: 48,
			walk: true,
			beat: sunny,
			crash: true,
			tunes: {
				{chorusTune, sheet.playLead, 58},
				{chorusHarmony, sheet.playHarmony, 40},
				{descant, sheet.playKalimba, 50},
			},
		}),
		b.section({
			chords: outro,
			crash: true,
			line: 26,
			fingers: 28,
			pad: 12,
			tunes: {
				{outroTune, sheet.playKalimba, 40},
				{outroCounter, sheet.playReed, 18},
			},
		}),
		b.goodnight(),
	)

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
