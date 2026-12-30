// Command tracing-paper writes "tracing paper", a track that traces the note structure of copy.opus, as an XM module, song.xm, in this folder.
//
// The note sheets are transcribed from the rendered copy.opus: a 16th-note lead, a bass that holds a root for two bars, and a fifth above it. The samples are the song's own, and the lead, bass and pad are played with the same note structure. A "." is a rest.
//
// Build it from anywhere inside the repository with go run ./tracks/tracing-paper, or with tracker build.
package main

import (
	"encoding/binary"
	"log"
	"math"
	"strings"

	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/song"
	"github.com/Heliodex/tracker/types"
	"github.com/Heliodex/tracker/wav"
)

type (
	// channel is one part of the song: its instrument, its channel number, and its note on every row
	channel struct {
		ins *song.Instrument
		index int
		rows []string
		// strikeEvery strikes the note on every row it has, rather than only where the note changes
		strikeEvery bool
		// oneShot is a drum: a rest does not send a note off, so the sound plays out on its own
		oneShot bool
		// alternatePan puts each bar on alternating sides, left on even bars and right on odd ones
		alternatePan bool
	}
)

const (
	// bars is the length of the song in bars, each of song.RowsPerBar rows
	bars = 102
	// otherLevel is the volume of every instrument but the kick, so the kick stands out
	otherLevel = 8
	// leadLevel is the volume of the main melody, a little under the other instruments
	leadLevel = 7
	// synthLevel is the volume of the low synth, a little above the other instruments, so it sits on top
	synthLevel = 14
	// leftPan and rightPan are the sides the secondary melody alternates between
	leftPan = 48
	rightPan = 208
	// fourOnFloorStart and fourOnFloorEnd are the rows of pattern 6 before the six-note group, and fourOnFloorBeats is how many beats they hold
	fourOnFloorStart = 768
	fourOnFloorEnd = 880
	fourOnFloorBeats = (fourOnFloorEnd - fourOnFloorStart) / 4
)

var (
	// the samples, all tuned to C-4 (261.34375 Hz), so 256 frames is a clean loop

	// plucked square lead with a little triangle
	pluckRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.6).Duty(0.5).Triangle(recipe.Note(256, "C-5"), 0.3)
	// triangle bass with a second harmonic
	bassRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.7).Sine(recipe.Note(256, "C-5"), 0.25)
	// loud, bright square and saw for the low background synth, with an octave sine underneath. It sits near full scale
	synthRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.5).Duty(0.25).Saw(recipe.Note(256, "C-4"), 0.4).Sine(recipe.Note(256, "C-5"), 0.1)
	// noise burst for the closed hat. It is played at C-6, so it lasts 0.08 seconds and reaches the top of the range
	hatRecipe = recipe.New(recipe.Frames(0.32)).NoiseLevel(0.35)
	// noise and a low sine body for the snare, played at C-4 so the noise stays in the snare's range
	snareRecipe = recipe.New(recipe.Frames(0.25)).NoiseLevel(0.5).Sine(190, 0.3)
	// a saw and square with a sine octave, between the pluck and the guitar, for the chorus melody
	chorusRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.45).Square(recipe.Note(256, "C-4"), 0.3).Duty(0.5).Sine(recipe.Note(256, "C-5"), 0.15)
	// a sharp square with a saw under it, for the secondary melody
	melodyRecipe = recipe.New(256).Square(recipe.Note(256, "C-4"), 0.5).Duty(0.25).Saw(recipe.Note(256, "C-4"), 0.25)
	// soft saw pad
	padRecipe = recipe.New(256).Saw(recipe.Note(256, "C-4"), 0.4).Sine(recipe.Note(256, "C-5"), 0.2)
	// airy versions of the sub, pad and synth from pattern 6 row 0x60: pure sines with soft upper partials and no noise, so the loop stays clean
	airySubRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.6).Sine(recipe.Note(256, "C-5"), 0.15)
	airyPadRecipe = recipe.New(256).Sine(recipe.Note(256, "C-4"), 0.4).Sine(recipe.Note(256, "C-5"), 0.25).Sine(recipe.Note(256, "G-5"), 0.1)
	airySynthRecipe = recipe.New(256).Triangle(recipe.Note(256, "C-4"), 0.5).Sine(recipe.Note(256, "C-5"), 0.25)
	// leadPhrase is the lead for bars 1 to 8, one bar per line. Bars 9 to 48 repeat it
	leadPhrase = `
	A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5
	D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5 D#5 F5 D#5 C#5 A#4 C#5
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
	F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5
	C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4 C5 C#5 C5 A#4 F#4 A#4
	G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5
	C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5 C#5 D#5 C#5 C5 G#4 C5
`
	// chorusMelody is the second voice of the chorus, one bar per line: pattern 7 (bars 57 to 64) as recorded in songtest2, and pattern 8 (bars 65 to 72) an octave higher
	chorusMelody = `
	A#3 A#3 C#4 C#4 D#4 D#4 F4 F4 D#4 D#4 G#4 G#4 F4 F4 F4 F4
	A#3 A#3 C#4 C#4 D#4 D#4 F4 F4 D#4 D#4 C#4 C#4 A#3 A#3 C#4 C#4
	A#3 A#3 C#4 C#4 D#4 D#4 F4 F4 D#4 D#4 G#4 G#4 F4 F4 D#4 D#4
	C#4 C#4 D#4 D#4 F4 F4 C#4 C#4 C4 C4 D#4 D#4 F4 F4 C#4 C#4
	A#3 A#3 C#4 C#4 D#4 D#4 F4 F4 D#4 D#4 G#4 G#4 F4 F4 F4 F4
	A#3 A#3 C#4 C#4 D#4 D#4 F4 F4 D#4 D#4 C#4 C#4 A#3 A#3 C#4 C#4
	A#3 A#3 C#4 C#4 D#4 D#4 F4 F4 D#4 D#4 G#4 G#4 F4 F4 D#4 D#4
	C#4 C#4 D#4 D#4 F4 F4 C#4 C#4 C4 C4 D#4 D#4 F4 F4 G#4 G#4
	A#4 A#4 C#5 C#5 D#5 D#5 F5 F5 D#5 D#5 G#5 G#5 F5 F5 F5 F5
	A#4 A#4 C#5 C#5 D#5 D#5 F5 F5 D#5 D#5 C#5 C#5 A#4 A#4 C#5 C#5
	A#4 A#4 C#5 C#5 D#5 D#5 F5 F5 D#5 D#5 G#5 G#5 F5 F5 D#5 D#5
	C#5 C#5 D#5 D#5 F5 F5 C#5 C#5 C5 C5 D#5 D#5 F5 F5 C#5 C#5
	A#4 A#4 C#5 C#5 D#5 D#5 F5 F5 D#5 D#5 G#5 G#5 F5 F5 F5 F5
	A#4 A#4 C#5 C#5 D#5 D#5 F5 F5 D#5 D#5 C#5 C#5 A#4 A#4 C#5 C#5
	A#4 A#4 C#5 C#5 D#5 D#5 F5 F5 D#5 D#5 G#5 G#5 F5 F5 D#5 D#5
	C#5 C#5 D#5 D#5 F5 F5 C#5 C#5 C5 C5 A#4 A#4 G#4 G#4 F4 F4
`
	// bassRoots is the chord root of each two-bar block from bar 9 to bar 56, which the sub holds for the whole block
	bassRoots = `
	A#2 G#2 F#2 G#2 A#2 G#2 F#2 G#2 A#2 G#2 F#2 G#2 A#2 G#2 F#2 G#2 A#2 G#2 F#2 G#2 A#2 G#2 F#2 G#2
`
)

// clapSample synthesises a clap: three quick bursts of noise, then a short tail
func clapSample() []float64 {
	const (
		rate = 8_363
		frames = 2_091 // a quarter of a second at the base rate
	)

	samples := make([]float64, frames)
	seed := uint32(0x6a09_e667)

	for i := range samples {
		t := float64(i) / rate

		var bursts float64

		seed = seed*1_664_525 + 1_013_904_223
		noise := float64(int32(seed)) / (1 << 31)

		for _, at := range []float64{0, 0.012, 0.024} {
			if t >= at {
				bursts += math.Exp(-(t - at) / 0.004)
			}
		}

		samples[i] = noise * (0.6*bursts + 0.4*math.Exp(-t/0.05))
	}

	// scale so the peak sits just under full scale
	var peak float64

	for _, v := range samples {
		peak = max(peak, math.Abs(v))
	}

	for i := range samples {
		samples[i] *= 0.95 / peak
	}

	return samples
}

// clearRows makes rows from start up to end rests
func clearRows(rows []string, start, end int) {
	for i := start; i < end; i++ {
		rows[i] = "."
	}
}

// emptyRows returns a row of rests for every row of the song
func emptyRows() []string {
	rows := make([]string, bars*song.RowsPerBar)

	for i := range rows {
		rows[i] = "."
	}

	return rows
}

// bassRows is the sub: each two-bar block from bar 9 holds its chord root for the whole block
func bassRows() []string {
	rows := emptyRows()

	for k, root := range strings.Fields(bassRoots) {
		for r := range 2 * song.RowsPerBar {
			rows[8*song.RowsPerBar+2*song.RowsPerBar*k+r] = root
		}
	}

	return rows
}

// clapRows is the clap: on every other beat of the four-on-the-floor in pattern 6, on top of the kick
func clapRows() []string {
	rows := emptyRows()

	for beat := 1; beat < fourOnFloorBeats; beat += 2 {
		rows[fourOnFloorStart+4*beat] = "C-4"
	}

	return rows
}

// guitarRows is the plucked guitar: it doubles the melody at the same pitch on the notes that start its phrases, plays A#3 on every beat of pattern 6 until row 0x70, and then plays the six-note group
func guitarRows(melody []string) []string {
	rows := emptyRows()

	for _, i := range []int{
		632,
		636,
		640,
		688,
		692,
		694,
		696,
		700,
		704,
		752,
		756,
		758,
		760,
		764,
		768,
		880,
		884,
		886,
		888,
		892,
	} {
		rows[i] = melody[i]
	}

	for i := 768; i < 880; i += 4 {
		rows[i] = "A#3"
	}

	return rows
}

// guitarSample synthesises a plucked string: a few harmonics that die away at different rates, with a short pick attack. It is written at the tracker's base rate, so it sounds at its own pitch at C-4
func guitarSample() []float64 {
	const (
		rate = 8_363
		frames = 33_452 // four seconds at the base rate, so a chord rings until the next
		freq = 261.63
		// soft clip the wave, which makes it fuller and so louder over its length
		drive = 2.5
	)

	// the harmonics of the string, with the time constant in seconds of each one's decay
	partials := []struct {
		amp, decay float64
	}{
		{
			amp: 1,
			decay: 3.0,
		},
		{
			amp: 0.5,
			decay: 2.0,
		},
		{
			amp: 0.3,
			decay: 1.2,
		},
		{
			amp: 0.15,
			decay: 0.6,
		},
		{
			amp: 0.08,
			decay: 0.3,
		},
	}
	samples := make([]float64, frames)
	seed := uint32(0x2545_f491)

	for i := range samples {
		t := float64(i) / rate

		var v float64

		for h, p := range partials {
			v += p.amp * math.Sin(2*math.Pi*freq*float64(h+1)*t) * math.Exp(-t/p.decay)
		}

		seed = seed*1_664_525 + 1_013_904_223
		noise := float64(int32(seed)) / (1 << 31)
		// grit: a loud noise click on the pick, and a noise bed that rings through the decay, with the clipping kept light
		samples[i] = v + noise*0.45*math.Exp(-t/0.008) + noise*0.12*math.Exp(-t/0.6)
	}

	for i, v := range samples {
		samples[i] = math.Tanh(drive*v) / math.Tanh(drive)
	}

	// scale so the peak sits just under full scale
	var peak float64

	for _, v := range samples {
		peak = max(peak, math.Abs(v))
	}

	for i := range samples {
		samples[i] *= 0.95 / peak
	}

	return samples
}

// hatRows is the closed hat: sparse in bars 25 to 56, and not in the four-on-the-floor of pattern 6
func hatRows() []string {
	rows := emptyRows()

	for bar := 24; bar < 56; bar++ {
		rows[bar*song.RowsPerBar+8] = "C-6"
	}

	clearRows(rows, fourOnFloorStart, fourOnFloorEnd)
	clearRows(rows, fourOnFloorEnd, fourOnFloorEnd+song.RowsPerBar)

	return rows
}

// kickRows is the kick: through pattern 6 on the rows set out in its body, and on the same rows as the snare from bar 25 to bar 56
func kickRows() []string {
	rows := emptyRows()

	// the groove repeats every two bars: the first bar has a kick on row 0 and row 10, the second a snare on those rows
	for bar := 24; bar < 56; bar++ {
		hits := []int{6, 13}

		if bar%2 == 0 {
			hits = append(hits, 0, 10)
		}

		for _, r := range hits {
			rows[bar*song.RowsPerBar+r] = "C-4"
		}
	}
	// through pattern 6 the kick gets busier: on every beat, then twice as often from row 0x40, twice as often again from row 0x60, and not at all from row 0x70 to the end of the pattern
	clearRows(rows, fourOnFloorStart, fourOnFloorStart+song.RowsPerBar*8)

	for r := 0x00; r < 0x40; r += 4 {
		rows[fourOnFloorStart+r] = "C-4"
	}

	for r := 0x40; r < 0x60; r += 2 {
		rows[fourOnFloorStart+r] = "C-4"
	}

	for r := 0x60; r < 0x70; r++ {
		rows[fourOnFloorStart+r] = "C-4"
	}

	return rows
}

// kickSample synthesises a kick in the style of a MilkySynth one: a sine whose pitch falls steeply from 200 Hz to 40 Hz, an amplitude that decays over about half a second, and a short noise transient on the attack. The last few frames fade to silence, so the decay is not cut off into a click, and the sine is left clean, as a soft clip turned it buzzy. It is written at the tracker's base rate, so it sounds at its own pitch at C-4
func kickSample() []float64 {
	const (
		rate = 8_363
		frames = 4_182 // half a second at the base rate
		fStart = 200.0
		fEnd = 40.0
		pitchTime = 0.05
		ampTime = 0.42
		clickTime = 0.005
		clickAmp = 0.18
		// fadeTime is the length of the fade at the end of the sample
		fadeTime = 0.012
	)

	body := make([]float64, frames)
	click := make([]float64, frames)

	var phase float64

	seed := uint32(0x9e37_79b9)

	for i := range body {
		t := float64(i) / rate
		freq := fEnd + (fStart-fEnd)*math.Exp(-t/pitchTime)
		phase += 2 * math.Pi * freq / rate
		body[i] = math.Sin(phase) * math.Exp(-t/ampTime)
		seed = seed*1_664_525 + 1_013_904_223
		noise := float64(int32(seed)) / (1 << 31)
		click[i] = noise * clickAmp * math.Exp(-t/clickTime)
	}

	// scale the body and the click together so the peak is 0.9, which uses nearly all of the sample's range
	var peak float64

	for i := range body {
		peak = max(peak, math.Abs(body[i]+click[i]))
	}

	samples := make([]float64, frames)
	fadeFrames := int(math.Round(fadeTime * rate))

	for i := range samples {
		samples[i] = (body[i] + click[i]) * 0.9 / peak

		if i > frames-fadeFrames {
			samples[i] *= float64(frames-1-i) / float64(fadeFrames)
		}
	}

	return samples
}

// leadRows is the lead: the phrase repeats through bar 48, and pattern 6 runs a four-note cycle
func leadRows() []string {
	phrase := strings.Fields(leadPhrase)
	cycle := []string{"A#4", "C#5", "D#5", "F5"}
	rows := emptyRows()

	for i := range 768 {
		rows[i] = phrase[i%len(phrase)]
	}

	for i := range 128 {
		rows[768+i] = cycle[i%len(cycle)]
	}

	return rows
}

// leap returns the distance between two notes in semitones
func leap(a, b string) int {
	na, err := types.ParseNote(a)
	if err != nil {
		log.Fatal(err)
	}

	nb, err := types.ParseNote(b)
	if err != nil {
		log.Fatal(err)
	}

	return max(int(na)-int(nb), int(nb)-int(na))
}

// melodyRows is the secondary melody: five notes in each bar from bar 33 to bar 56, each held until the next starts
func melodyRows() []string {
	notes := []string{"A#3", "C#4", "A#3", "C#4", "C-4"}
	slots := []int{0, 4, 6, 8, 12}
	rows := emptyRows()

	for bar := 32; bar < 56; bar++ {
		for k, slot := range slots {
			end := song.RowsPerBar

			if k+1 < len(slots) {
				end = slots[k+1]
			}

			for r := slot; r < end; r++ {
				rows[bar*song.RowsPerBar+r] = notes[k]
			}
		}
	}

	return rows
}

// percussionLoop sets the drums of patterns 7 and 8 to a kick, hat, clap and hat loop, one drum every half beat of every bar
func percussionLoop(kick, hat, clap, snare []string) {
	const start, end = 7 * 8 * song.RowsPerBar, 9 * 8 * song.RowsPerBar

	for _, notes := range [][]string{kick, hat, clap, snare} {
		clearRows(notes, start, end)
	}

	// the loop runs twice per beat, so its hats fall on the half beats
	for row := start; row < end; row += song.RowsPerBar {
		kick[row], kick[row+4], kick[row+8], kick[row+12] = "C-4", "C-4", "C-4", "C-4"
		clap[row+4], clap[row+12] = "C-4", "C-4"

		for _, r := range []int{2, 6, 10, 14} {
			hat[row+r] = "C-6"
		}
	}
}

// snareRows is the snare: on the first row of every second bar from bar 25 to bar 56, and not in the four-on-the-floor of pattern 6
func snareRows() []string {
	rows := emptyRows()

	for bar := 25; bar < 56; bar += 2 {
		rows[bar*song.RowsPerBar] = "C-4"
	}

	// in each repeat of the groove, from bar 26 to bar 48, the snare also takes row 10 from the kick
	for bar := 25; bar < 48; bar += 2 {
		rows[bar*song.RowsPerBar+10] = "C-4"
	}

	clearRows(rows, fourOnFloorStart, fourOnFloorEnd)
	clearRows(rows, fourOnFloorEnd, fourOnFloorEnd+song.RowsPerBar)

	return rows
}

// synthRows is the low synth: the sub's notes, from pattern 2 on
func synthRows(bass []string) []string {
	rows := emptyRows()

	copy(rows[2*8*song.RowsPerBar:], bass[2*8*song.RowsPerBar:])

	return rows
}

// toWAV encodes samples from -1 to 1 as a mono 16-bit WAV file
func toWAV(samples []float64) []byte {
	pcm := make([]byte, len(samples)*2)

	for i, v := range samples {
		n := int16(math.Round(math.Max(-1, math.Min(1, v)) * 32_767))

		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(n))
	}

	file, err := wav.Encode(pcm, true)
	if err != nil {
		log.Fatal(err)
	}

	return file
}

// transpose moves a note by semitones, failing outside the tracker's range
func transpose(note string, semis int) string {
	n, err := types.ParseNote(note)
	if err != nil {
		log.Fatal(err)
	}

	v := int(n) + semis
	if v < 1 || v > 96 {
		log.Fatalf("%s transposed by %d is out of range", note, semis)
	}

	return types.Note(v).String()
}

// padRows is the pad: a fifth above the sub, on the same rows
func padRows(bass []string) []string {
	rows := emptyRows()

	for i, note := range bass {
		if note != "." {
			rows[i] = transpose(note, 7)
		}
	}

	return rows
}

// volume fades the lead in over the first pattern, one volume step at a time, using the volume column. It starts at volume 1 and reaches the lead's level on the last row of the pattern, so every volume in between is used
func volume(row int) []song.Opt {
	const fadeRows = 8 * song.RowsPerBar

	if row >= fadeRows {
		return nil
	}

	return {song.Vol(0x10 + 1 + (leadLevel-1)*row/(fadeRows-1))}
}

func main() {
	const (
		// a pattern holds barsPerPattern bars, which is one 16-second phrase, and the last one holds what is left
		barsPerPattern = 8
		// from pattern 6 row 0x60 to the end of the song, the sub, pad and synth hold A#4, F5 and A#4, another octave up and constant
		heldFrom = 6*barsPerPattern*song.RowsPerBar + 0x60
		// the final pattern, 12, carries the main pluck, the sub, pad and synth, and the guitar's first note, so every other channel is cleared there
		finalPattern = 12 * barsPerPattern * song.RowsPerBar
		// chorusGlide is the speed of the portamento between chorus notes
		chorusGlide = 72
		// from pattern 7, when the chorus starts, the hat and snare rise to volume 40 and stay there
		chorusFrom = 7 * barsPerPattern * song.RowsPerBar
		// the clap is at full volume in the buildup, pattern 6, and quieter everywhere else
		buildupFrom = 6 * barsPerPattern * song.RowsPerBar
	)

	s := song.New("tracing paper", "Claude Haiku 5.5", 14)

	s.Timing(6, 120)
	// the mix has headroom, but the original is much louder, so the render is raised by 6 dB
	s.Gain(6)

	lead := s.Instrument({
		Name: "pluck",
		Volume: leadLevel,
		Builder: pluckRecipe,
		Loop: true,
		Pan: 176,
		Envelope: song.Points(0, 64, 4, 40, 10, 0),
	})
	bass := s.Instrument({
		Name: "sub",
		Builder: bassRecipe,
		Loop: true,
		// quieter than full, so the synth can sit on top
		Volume: otherLevel,
		Pan: 128,
	})
	synth := s.Instrument({
		Name: "synth",
		Volume: synthLevel,
		Builder: synthRecipe,
		Loop: true,
		Pan: 128,
		// each chord, two bars long, swells in, holds, then fades out before the next one
		Envelope: song.Points(0, 0, 24, 64, 120, 60, 180, 0),
	})
	snare := s.Instrument({
		Name: "snare",
		Volume: otherLevel,
		Builder: snareRecipe,
		Pan: 150,
		Envelope: song.Points(0, 64, 2, 40, 12, 0),
	})
	melody := s.Instrument({
		Name: "melody",
		Volume: otherLevel,
		Builder: melodyRecipe,
		Loop: true,
		Envelope: song.Points(0, 64, 48, 40, 96, 16, 144, 0),
	})
	// a saw and square with a sine octave, for the synth lead in the chorus the chorus melody sits between the pluck and the guitar
	chorus := s.Instrument({
		Name: "chorus",
		Volume: 32,
		Builder: chorusRecipe,
		Loop: true,
		Pan: 80,
		Envelope: song.Points(0, 64, 6, 56, 40, 40, 80, 0),
	})
	clap := s.Instrument({
		Name: "clap",
		WAV: toWAV(clapSample()),
	})
	guitar := s.Instrument({
		Name: "guitar",
		// a little under full volume, holding full level for as long as possible, then fading out to silence over the last two seconds of the sample
		WAV: toWAV(guitarSample()),
		Volume: 17,
		Pan: 128,
		Envelope: song.Points(0, 64, 96, 64, 192, 0),
	})
	kick := s.Instrument({
		Name: "kick",
		// the main percussion, at full volume, in the style of a MilkySynth kick
		WAV: toWAV(kickSample()),
		Pan: 128,
	})
	hat := s.Instrument({
		Name: "hat",
		Builder: hatRecipe,
		// layered on top of the kick, at full volume
		Volume: otherLevel,
		Pan: 200,
		Envelope: song.Points(0, 64, 3, 0),
	})
	pad := s.Instrument({
		Name: "pad",
		Builder: padRecipe,
		Loop: true,
		// quieter than full, so the synth can sit on top
		Volume: otherLevel / 2,
		Pan: 80,
		Envelope: song.Points(0, 0, 8, 44, 30, 52),
	})
	// from pattern 6 row 0x60 on, the sub, pad and synth are these airy copies, which fade in once and then stay level
	subLoud := s.Instrument({
		Name: "sub loud",
		Volume: 4,
		Builder: airySubRecipe,
		Loop: true,
		Pan: 128,
		Envelope: song.Points(0, 0, 48, 64),
	})
	padLoud := s.Instrument({
		Name: "pad loud",
		Volume: 3,
		Builder: airyPadRecipe,
		Loop: true,
		Pan: 80,
		Envelope: song.Points(0, 0, 48, 64),
	})
	synthLoud := s.Instrument({
		Name: "synth loud",
		Volume: 4,
		Builder: airySynthRecipe,
		Loop: true,
		Pan: 128,
		Envelope: song.Points(0, 0, 48, 64),
	})
	loud := map[int]*song.Instrument{1: subLoud, 2: padLoud, 3: synthLoud}
	bassNotes := bassRows()
	melodyNotes := melodyRows()
	kickNotes, hatNotes, snareNotes, clapNotes := kickRows(), hatRows(), snareRows(), clapRows()
	guitarNotes := guitarRows(melodyNotes)
	chorusNotes := emptyRows()
	origSub, origPad, origSynth := emptyRows(), emptyRows(), emptyRows()
	chorusVolume := map[int]int{6: 20, 7: 20}
	// origVolume is the volume of the original sub, pad and synth under the loud ones, about 6 dB under their normal levels
	origVolume := map[int]int{11: 4, 12: 3, 13: 7}
	channels := []channel{
		{
			ins: lead,
			index: 0,
			rows: leadRows(),
			strikeEvery: true,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: bass,
			index: 1,
			rows: bassNotes,
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: pad,
			index: 2,
			rows: padRows(bassNotes),
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: synth,
			index: 3,
			rows: synthRows(bassNotes),
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: melody,
			index: 4,
			rows: melodyNotes,
			strikeEvery: false,
			oneShot: false,
			alternatePan: true,
		},
		{
			ins: kick,
			index: 5,
			rows: kickNotes,
			strikeEvery: true,
			oneShot: true,
			alternatePan: false,
		},
		{
			ins: hat,
			index: 6,
			rows: hatNotes,
			strikeEvery: true,
			oneShot: true,
			alternatePan: false,
		},
		{
			ins: snare,
			index: 7,
			rows: snareNotes,
			strikeEvery: true,
			oneShot: true,
			alternatePan: false,
		},
		{
			ins: guitar,
			index: 8,
			rows: guitarNotes,
			strikeEvery: false,
			oneShot: true,
			alternatePan: false,
		},
		{
			ins: clap,
			index: 9,
			rows: clapNotes,
			strikeEvery: true,
			oneShot: true,
			alternatePan: false,
		},
		{
			ins: chorus,
			index: 10,
			rows: chorusNotes,
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: bass,
			index: 11,
			rows: origSub,
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: pad,
			index: 12,
			rows: origPad,
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
		{
			ins: synth,
			index: 13,
			rows: origSynth,
			strikeEvery: false,
			oneShot: false,
			alternatePan: false,
		},
	}
	pats := make([]*song.Pattern, (bars+barsPerPattern-1)/barsPerPattern)

	for p := range pats {
		pats[p] = s.Pattern(min(barsPerPattern, bars-p*barsPerPattern) * song.RowsPerBar)
	}
	// the chorus runs as patterns 7, 8, 10, 9, then patterns 11 and 12 follow it: the second pass of pattern 7 is pattern 10, and the second pass of pattern 8 is pattern 9
	s.Play(pats[:7]...)
	s.Play(pats[7], pats[8], pats[10], pats[9], pats[11], pats[12])
	// patterns 7 and 8, the chorus, start as copies of pattern 5, to be changed from there
	for _, c := range channels {
		pattern5 := c.rows[5*barsPerPattern*song.RowsPerBar : 6*barsPerPattern*song.RowsPerBar]

		copy(c.rows[7*barsPerPattern*song.RowsPerBar:8*barsPerPattern*song.RowsPerBar], pattern5)
		copy(c.rows[8*barsPerPattern*song.RowsPerBar:9*barsPerPattern*song.RowsPerBar], pattern5)
	}
	// patterns 7 and 8 repeat a kick, hat, clap and hat loop, one drum every half beat, in every bar
	percussionLoop(kickNotes, hatNotes, clapNotes, snareNotes)
	// the chorus melody is written into patterns 7 and 8 after they are copied
	copy(chorusNotes[7*barsPerPattern*song.RowsPerBar:], strings.Fields(chorusMelody))
	// the guitar only plays the first note of pattern 7, so the rest of its rows from pattern 7 on are cleared
	clearRows(guitarNotes, 7*barsPerPattern*song.RowsPerBar+1, len(guitarNotes))
	// the melody only sounds in pattern 4 and on the first note of pattern 5, so the rest of its rows are cleared
	clearRows(melodyNotes, 5*barsPerPattern*song.RowsPerBar+4, len(melodyNotes))
	// pattern 9 starts as a copy of pattern 8, on every channel, to be changed from there
	for _, c := range channels {
		copy(c.rows[9*barsPerPattern*song.RowsPerBar:10*barsPerPattern*song.RowsPerBar], c.rows[8*barsPerPattern*song.RowsPerBar:9*barsPerPattern*song.RowsPerBar])
	}
	// pattern 9 ends with the same guitar group as patterns 5 and 6, from row 0x70 to the end of the pattern
	copy(guitarNotes[9*barsPerPattern*song.RowsPerBar+0x70:10*barsPerPattern*song.RowsPerBar], guitarNotes[5*barsPerPattern*song.RowsPerBar+0x70:6*barsPerPattern*song.RowsPerBar])
	// pattern 9 ends the chorus with C5, a rest, C#5 and a rest, two rows each, from row 0x78
	copy(chorusNotes[9*barsPerPattern*song.RowsPerBar+120:10*barsPerPattern*song.RowsPerBar], {"C5", "C5", ".", ".", "C#5", "C#5", ".", "."})
	// pattern 10 is the second pass of pattern 7, a copy of it on every channel without the guitar's first note
	for _, c := range channels {
		copy(c.rows[10*barsPerPattern*song.RowsPerBar:], c.rows[7*barsPerPattern*song.RowsPerBar:8*barsPerPattern*song.RowsPerBar])
	}

	clearRows(guitarNotes, 10*barsPerPattern*song.RowsPerBar, 10*barsPerPattern*song.RowsPerBar+1)
	// patterns 11 and 12 follow the chorus as copies of pattern 7, without the chorus melody
	for _, c := range channels {
		copy(c.rows[11*barsPerPattern*song.RowsPerBar:], c.rows[7*barsPerPattern*song.RowsPerBar:8*barsPerPattern*song.RowsPerBar])
		copy(c.rows[12*barsPerPattern*song.RowsPerBar:], c.rows[7*barsPerPattern*song.RowsPerBar:8*barsPerPattern*song.RowsPerBar])
	}

	clearRows(chorusNotes, 11*barsPerPattern*song.RowsPerBar, len(chorusNotes))
	// pattern 11 opens the chorus with an A#4, which is never released, so the envelope fades it out on its own
	for i := 11 * barsPerPattern * song.RowsPerBar; i < len(chorusNotes); i++ {
		chorusNotes[i] = "A#4"
	}

	// pattern 11 ends with the same guitar group as patterns 5, 6 and 9, from row 0x70 to the end of the pattern
	for _, p := range []int{11} {
		copy(guitarNotes[p*barsPerPattern*song.RowsPerBar+0x70:(p+1)*barsPerPattern*song.RowsPerBar], guitarNotes[5*barsPerPattern*song.RowsPerBar+0x70:6*barsPerPattern*song.RowsPerBar])
	}

	held := map[int]string{1: "A#4", 2: "F5", 3: "A#4"}

	for _, c := range channels {
		note, ok := held[c.index]
		if !ok {
			continue
		}

		for i := heldFrom; i < len(c.rows); i++ {
			c.rows[i] = note
		}
	}

	// from row 0x20 of the final pattern, the original sub, pad and synth play an octave down under the loud ones, until they fade out at 0x30
	for i := finalPattern + 0x20; i < finalPattern+0x30; i++ {
		origSub[i], origPad[i], origSynth[i] = "A#2", "F3", "A#2"
	}

	// from row 0x20 of the final pattern, the main pluck plays only A#4
	for i := finalPattern + 0x20; i < len(channels[0].rows); i++ {
		channels[0].rows[i] = "A#4"
	}

	// the pluck stops at row 0x40 of the final pattern, and the sub, pad and synth fade out from there, so they keep their notes until then
	for _, c := range channels {
		if c.index == 8 || c.index >= 11 {
			continue
		}

		from := finalPattern

		if c.index <= 3 {
			from = finalPattern + 0x40
		}

		clearRows(c.rows, from, len(c.rows))
	}

	clearRows(guitarNotes, finalPattern+1, len(guitarNotes))

	for _, c := range channels {
		rows := c.rows
		if len(rows) != bars*song.RowsPerBar {
			log.Fatalf("channel %d has %d rows, want %d", c.index, len(rows), bars*song.RowsPerBar)
		}

		// unless strikeEvery is set, a note is only struck where the sheet changes, so a held note sounds on through its row
		prev := "."

		for i, tok := range rows {
			if tok == prev && (tok == "." || !c.strikeEvery) {
				continue
			}

			bar, row := i/song.RowsPerBar, i%song.RowsPerBar

			switch p, prow := pats[bar/barsPerPattern], bar%barsPerPattern*song.RowsPerBar+row; {
			case tok != ".":
				opts := volume(i)

				if level, ok := origVolume[c.index]; ok {
					opts = append(opts, song.Vol(0x10+level))
				}

				if level, ok := chorusVolume[c.index]; ok && i >= chorusFrom {
					opts = append(opts, song.Vol(0x10+level))
				}

				if c.index == 9 && (i < buildupFrom || i >= chorusFrom) {
					opts = append(opts, song.Vol(0x10+24))
				}

				if c.alternatePan {
					pan := leftPan

					if bar%2 == 1 {
						pan = rightPan
					}

					opts = append(opts, song.Pan(pan))
				}

				// the chorus slides from each note into the next, so it glides only where a note follows another note, and only for leaps of a major third or less
				if c.index == 10 && prev != "." && leap(prev, tok) <= 4 {
					opts = append(opts, song.Portamento(chorusGlide))
				}

				ins := c.ins

				if l, ok := loud[c.index]; ok && i >= heldFrom {
					ins = l
				}

				p.Hit(prow, c.index, tok, ins, opts...)
			case !c.oneShot:
				p.Hit(prow, c.index, "###", c.ins)
			}

			prev = tok
		}
	}

	if err := s.WriteBeside(); err != nil {
		log.Fatal(err)
	}
}
