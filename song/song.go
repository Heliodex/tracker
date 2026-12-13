// Package song is a Go API for writing tracker modules as code.
//
// A song is built from instruments, patterns and an order. Instruments take their samples from recipes
// (see package recipe), so a song folder needs no other files. A small program writes the module:
//
//	s := song.New("demo", "me", 2)
//	lead := s.Instrument(song.Instrument{Name: "lead", Recipe: "Frames: 256\nLayer: square 261.34375 0.5\n"})
//	p := s.Pattern(64)
//	p.Line(0, 0, 4, song.Triad("C", 4), lead)
//	s.Play(p)
//	if err := s.Write("song.xm"); err != nil { log.Fatal(err) }
//
// Notes are written as tracker note names, such as "C-4" or "A#3"; types.ParseNote also accepts common
// variants such as "C4", "A#-4" and "Bb3". "###" is note off. Rows are numbered from 0, and a bar is RowsPerBar rows;
// HitBar counts a row from the start of a bar, and TryTriad and TryNote report a bad name instead of panicking.
package song

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/recipe"
	"github.com/Heliodex/tracker/save"
	"github.com/Heliodex/tracker/types"
	"github.com/Heliodex/tracker/wav"
)

type (
	// Point is a point on an envelope: a tick, and a volume from 0 to 64
	Point struct {
		X, Y int
	}

	// Instrument is a sound: a recipe for its sample, and how it is played.
	Instrument struct {
		// Name is at most 22 characters
		Name string
		// Recipe is the sample, as recipe text (see package recipe)
		Recipe string
		// Builder is the same sample written in code, as a recipe.New(...) chain without String.
		// Set either Recipe or Builder, not both
		Builder *recipe.Builder
		// WAV is the sample as a WAV file, mono 8-bit or 16-bit PCM, for a sample that a recipe cannot describe.
		// Set only one of Recipe, Builder or WAV. A WAV is not checked for loop cycles, as a recipe is
		WAV []byte
		// Loop repeats the whole sample. Without it, the sample plays once
		Loop bool
		// OffCycle allows a looping sample to have layers that are not whole cycles, such as a detuned unison that beats.
		// The loop then has a small click or phase jump at its end. Without it, such a layer is an error (see recipe.Loopable)
		OffCycle bool
		// PingPong plays a looping sample forwards, then backwards, rather than jumping back to its start. It needs Loop
		PingPong bool
		// LoopStart and LoopLength are the sample loop, in frames. A zero LoopLength loops from LoopStart to the end.
		// A loop that is not the whole sample is not checked for whole cycles, so keep it to whole cycles yourself
		LoopStart, LoopLength int
		// EnvelopeLoop repeats the part of the envelope from point EnvelopeLoopStart to point EnvelopeLoopEnd,
		// as indices into Envelope. It is separate from the sample loop, and the envelope does not need a sample loop
		EnvelopeLoop bool
		EnvelopeLoopStart, EnvelopeLoopEnd int
		// Volume is the sample volume from 0 to 64. Zero means FullVolume, 64, so set a low value explicitly for quiet
		Volume int
		// Pan is the sample panning from 0 (left) to 255 (right). Zero means CentrePan, 128
		Pan int
		// Envelope is the volume envelope, as points of tick and volume (0 to 64).
		// Empty means a flat envelope at full volume, which keeps the note-off fade working
		Envelope []Point
		// Fadeout is how fast the volume falls after a note off, from 0 to 65535. Zero means DefaultFadeout, 256
		Fadeout, id int
		// pcm is the sample data in XM form, rendered from the recipe or read from the WAV
		pcm []uint8
		sixteen bool
		frames int
		song *Song
	}

	// Song is a module under construction
	Song struct {
		name, creator string
		channels, speed, tempo int
		linear bool
		gain float64
		instruments []*Instrument
		patterns, order []*Pattern
		errs []error
	}
)

const (
	// RowsPerBar is the number of rows in a bar, for laying out a song in bars
	RowsPerBar = 16

	// FullVolume is the loudest instrument volume
	FullVolume = 64

	// CentrePan is the centre panning value
	CentrePan = 128

	// DefaultFadeout is the fadeout used when Instrument.Fadeout is zero
	DefaultFadeout = 256
)

// failAt records an error with the source location of the song code that caused it. skip counts the frames
// above failAt: 2 for a direct call from a method such as HitBar, and 3 when a private helper such as hit
// stands between the song code and the method.
func (s *Song) failAt(skip int, format string, args ...any) {
	var prefix string

	if _, file, line, ok := runtime.Caller(skip); ok {
		prefix = fmt.Sprintf("%s:%d: ", filepath.Base(file), line)
	}

	s.errs = append(s.errs, fmt.Errorf("%s%s", prefix, fmt.Sprintf(format, args...)))
}

// fail records an error, which Build returns with every other error in the song
func (s *Song) fail(format string, args ...any) {
	s.failAt(3, format, args...)
}

// New starts a song with the given name and creator, each at most 20 characters, and number of channels from 1 to 32.
// The creator is written to the module header, where it names who made the song. Speed and tempo start at 6 and 125,
// with linear slides.
func New(name, creator string, channels int) *Song {
	s := &Song{
		name: name,
		creator: creator,
		channels: channels,
		speed: 6,
		tempo: 125,
		linear: true,
	}

	if len(name) > 20 {
		s.fail("song name is longer than 20 characters: %q", name)
	}

	if len(creator) > 20 {
		s.fail("creator is longer than 20 characters: %q", creator)
	}

	if channels < 1 || channels > 32 {
		s.fail("channels must be between 1 and 32, got %d", channels)
	}

	return s
}

// Gain sets the output gain of the song's Opus render, in decibels, from -24 to 24. It is not part of the module:
// WriteBeside keeps it in a song.gain file beside the module, which the tracker command applies when it renders
func (s *Song) Gain(db float64) {
	if db < -24 || db > 24 {
		s.fail("gain must be between -24 and 24 dB, got %g", db)
		return
	}

	s.gain = db
}

// Instrument adds an instrument to the song, and returns it for use in patterns
func (s *Song) Instrument(ins Instrument) *Instrument {
	in := ins
	in.id = len(s.instruments)
	in.song = s

	if len(in.Name) > 22 {
		s.fail("instrument name is longer than 22 characters: %q", in.Name)
	}

	if in.Volume < 0 || in.Volume > 64 {
		s.fail("instrument %q: volume must be between 0 and 64, got %d", in.Name, in.Volume)
	}

	if in.Pan < 0 || in.Pan > 255 {
		s.fail("instrument %q: pan must be between 0 and 255, got %d", in.Name, in.Pan)
	}

	if in.Fadeout < 0 || in.Fadeout > 65535 {
		s.fail("instrument %q: fadeout must be between 0 and 65535, got %d", in.Name, in.Fadeout)
	}

	switch {
	case in.Builder == nil:
	case in.Recipe != "" || in.WAV != nil:
		s.fail("instrument %q: set one of Recipe, Builder or WAV", in.Name)
	default:
		in.Recipe = in.Builder.String()
	}

	switch {
	case in.Recipe != "" && in.WAV != nil:
		s.fail("instrument %q: set one of Recipe, Builder or WAV", in.Name)
	case in.WAV != nil:
		pcm, sixteen, err := wav.Decode(in.WAV)
		if err != nil {
			s.fail("instrument %q: %v", in.Name, err)
			break
		}

		in.pcm, in.sixteen = pcm, sixteen
		in.frames = len(pcm)

		if sixteen {
			in.frames /= 2
		}
	default:
		rc, err := recipe.Parse(strings.NewReader(in.Recipe))
		if err != nil {
			s.fail("instrument %q: %v", in.Name, err)
			break
		}

		if in.Loop && !in.OffCycle {
			if err := rc.Loopable(); err != nil {
				s.fail("instrument %q: %v (set OffCycle if the beating is intended)", in.Name, err)
			}
		}

		in.pcm, in.sixteen, in.frames = rc.Render(), rc.Sixteen, rc.Frames
	}

	if in.PingPong && !in.Loop {
		s.fail("instrument %q: PingPong needs Loop", in.Name)
	}

	s.instruments = append(s.instruments, &in)

	return &in
}

// toText converts the instrument to the form the text format and XM writer use
func (ins *Instrument) toText() (loadtext.Instrument, error) {
	if ins.pcm == nil {
		return loadtext.Instrument{}, fmt.Errorf("instrument %q has no sample", ins.Name)
	}

	volume, pan, fadeout := ins.Volume, ins.Pan, ins.Fadeout
	if volume == 0 {
		volume = 64
	}

	if pan == 0 {
		pan = 128
	}

	if fadeout == 0 {
		fadeout = 256
	}

	li := loadtext.Instrument{
		VolumeFadeout: uint16(fadeout),
	}

	copy(li.Name[:], ins.Name)

	// the envelope is always on, so a note off fades out, as it does in the original trackers
	points := ins.Envelope
	if len(points) == 0 {
		points = []Point{
			{
				X: 0,
				Y: 64,
			},
		}
	}

	if len(points) > 12 {
		return loadtext.Instrument{}, fmt.Errorf("instrument %q has more than 12 envelope points", ins.Name)
	}

	for _, pt := range points {
		if pt.X < 0 || pt.X > 65535 || pt.Y < 0 || pt.Y > 64 {
			return loadtext.Instrument{}, fmt.Errorf("instrument %q: envelope point %v is out of range", ins.Name, pt)
		}

		li.VolPoints = append(li.VolPoints, types.EnvPoint{
			X: uint16(pt.X),
			Y: uint16(pt.Y),
		})
	}

	li.VolFlags = 1

	if ins.EnvelopeLoop {
		start, end := ins.EnvelopeLoopStart, ins.EnvelopeLoopEnd
		if start < 0 || end < start || end >= len(points) {
			return loadtext.Instrument{}, fmt.Errorf("instrument %q: envelope loop %d to %d is not between two of its %d points", ins.Name, start, end, len(points))
		}

		li.VolFlags |= 4
		li.VolLoopStart = uint8(start)
		li.VolLoopEnd = uint8(end)
	}

	// the sample loop covers LoopStart to LoopStart+LoopLength, or to the end when LoopLength is zero
	length := ins.frames - ins.LoopStart

	if ins.LoopLength > 0 {
		length = ins.LoopLength
	}

	if ins.LoopStart < 0 || length < 1 || ins.LoopStart+length > ins.frames {
		return loadtext.Instrument{}, fmt.Errorf("instrument %q: sample loop from %d for %d frames is outside its %d frames", ins.Name, ins.LoopStart, length, ins.frames)
	}

	sample := loadtext.Sample{
		Volume: uint8(volume),
		Panning: uint8(pan),
		Sixteen: ins.sixteen,
		Data: ins.pcm,
	}

	copy(sample.Name[:], ins.Name)

	// a one-shot ignores the loop mode, but still has a loop length
	sample.LoopStart = uint32(ins.LoopStart)
	sample.LoopLength = uint32(length)

	// XM loop modes: 1 forward, 2 ping-pong
	if ins.Loop {
		sample.LoopMode = 1

		if ins.PingPong {
			sample.LoopMode = 2
		}
	}

	li.Samples = []loadtext.Sample{sample}

	return li, nil
}

// Build converts the song to an XM file representation, ready to save
func (s *Song) Build() (*types.File, error) {
	if len(s.errs) > 0 {
		return nil, errors.Join(s.errs...)
	}

	if len(s.order) > 256 {
		return nil, errors.New("order is longer than 256 entries")
	}

	tf := &loadtext.TextFormat{
		NumChannels: uint16(s.channels),
		NumPatterns: uint16(len(s.patterns)),
		NumInstruments: uint16(len(s.instruments)),
		Speed: uint16(s.speed),
		Tempo: uint16(s.tempo),
		LinearSlides: s.linear,
	}

	copy(tf.Name[:], s.name)
	copy(tf.Tracker[:], s.creator)

	for _, p := range s.order {
		tf.OrderTable = append(tf.OrderTable, uint8(p.index))
	}

	for _, p := range s.patterns {
		tf.Patterns = append(tf.Patterns, p.rows)
	}

	for _, ins := range s.instruments {
		li, err := ins.toText()
		if err != nil {
			return nil, err
		}

		tf.Instruments = append(tf.Instruments, li)
	}

	return tf.ToFile()
}

// Pattern adds an empty pattern of rows rows to the song. Patterns are played with Play
func (s *Song) Pattern(rows int) *Pattern {
	if rows < 1 || rows > 256 {
		s.fail("pattern rows must be between 1 and 256, got %d", rows)

		rows = 1
	}

	p := &Pattern{
		song: s,
		index: len(s.patterns),
		rows: make(loadtext.Pattern, rows),
	}

	for r := range p.rows {
		p.rows[r] = make([]loadtext.ChannelData, s.channels)
	}

	s.patterns = append(s.patterns, p)

	return p
}

// Play appends patterns to the order, so they play in this sequence
func (s *Song) Play(patterns ...*Pattern) {
	for _, p := range patterns {
		if p.song != s {
			s.fail("pattern %d belongs to another song", p.index)
			continue
		}

		s.order = append(s.order, p)
	}
}

// Timing sets the speed (ticks per row) and tempo (beats per minute)
func (s *Song) Timing(speed, tempo int) {
	if speed < 1 || speed > 255 {
		s.fail("speed must be between 1 and 255, got %d", speed)
		return
	}

	if tempo < 32 || tempo > 255 {
		s.fail("tempo must be between 32 and 255, got %d", tempo)
		return
	}

	s.speed = speed
	s.tempo = tempo
}

// Write builds the song and writes it to path as an XM file
func (s *Song) Write(path string) error {
	f, err := s.Build()
	if err != nil {
		return err
	}

	var b bytes.Buffer

	if err := save.Write(&b, f); err != nil {
		return err
	}

	return os.WriteFile(path, b.Bytes(), 0o644)
}
