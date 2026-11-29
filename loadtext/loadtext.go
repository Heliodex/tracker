// Package loadtext holds the text format used when exporting a module for inspection. It can write the
// format and convert to and from XM, but it no longer reads text back into a module.
//
// A file looks like this:
//
//	Name: cool guy
//	Tracker: me
//	NumChannels: 2
//	NumPatterns: 1
//	NumInstruments: 1
//	Speed: 6
//	Tempo: 125
//	LinearSlides: 1
//	Order: 0
//
//	Pattern 0
//	Rows: 2
//	Row 000: C-4 01 .. .. .. | ... .. .. .. ..
//	Row 001: ### .. .. .. .. | A#5 02 .. .. ..
//
//	Instrument 0
//	Name: kick
//	Type: 0
//	Keymap: 0 0 0 ... (96 values)
//	VolumeEnvelope: 0,64 10,32
//	VolumeSustain: 0
//	VolumeLoop: 0 0
//	VolumeFlags: 0
//	PanEnvelope:
//	PanSustain: 0
//	PanLoop: 0 0
//	PanFlags: 0
//	Vibrato: 0 0 0 0
//	VolumeFadeout: 0
//	Samples: 1
//
//	Sample 0
//	Name: kick
//	File: samples/00-00-kick.wav
//	Volume: 64
//	Finetune: 0
//	Panning: 128
//	RelativeNote: 0
//	LoopMode: 0
//	LoopStart: 0
//	LoopLength: 0
//
// Each channel cell is a note followed by four hex columns: instrument, volume, effect and effect parameter.
// "..." is an empty note, "###" is note off, and ".." is a zero value.
//
// Tracker is optional, and is who made the module. It is stored in the XM header's tracker name field, which holds up
// to 20 characters. Without it, the module is marked as "tracker".
//
// Sample data is not part of the text. File is the path to the exported WAV, relative to the text file,
// without its extension. Loop points are in frames (samples), not bytes.
package loadtext

import "github.com/Heliodex/tracker/types"

type (
	// ChannelData is a single cell of a pattern
	ChannelData struct {
		Note, Instrument, Volume, Effect, EffectParameter uint8
	}

	// Pattern is a list of rows, each holding one ChannelData per channel
	Pattern [][]ChannelData

	// Sample is one sample of an instrument
	Sample struct {
		Name [22]uint8
		File string
		Volume uint8
		Finetune int8
		Panning uint8
		RelativeNote int8
		LoopMode uint8
		LoopStart, LoopLength uint32

		// Sixteen is the sample's bit depth, set from the XM file or the exporter, and is not stored in the text
		Sixteen bool
		// Data is the sample data in XM form, from the XM file or the exporter, and is not stored in the text
		Data []uint8
	}

	// Instrument is an instrument, with its envelopes, vibrato and samples
	Instrument struct {
		Name [22]uint8
		Type uint8
		Keymap [96]uint8
		VolPoints, PanPoints []types.EnvPoint
		VolSustain, VolLoopStart, VolLoopEnd, VolFlags, PanSustain, PanLoopStart, PanLoopEnd, PanFlags, VibratoType, VibratoSweep, VibratoDepth, VibratoRate uint8
		VolumeFadeout uint16
		Samples []Sample
	}

	// TextFormat is the text representation of a module
	TextFormat struct {
		Name [20]uint8
		// Tracker is who made the module, as the XM header's tracker name. An empty value is written as "tracker"
		Tracker [20]uint8
		NumChannels, NumPatterns, NumInstruments, Speed, Tempo uint16
		LinearSlides bool
		OrderTable []uint8
		Patterns []Pattern
		Instruments []Instrument
	}
)

const (
	maxChannels = 32
	maxRows = 256
	maxEnvPoints = 12
	maxSamples = 255

	// Order entries 254 and 255 are skip and end markers in XM, not patterns
	orderSkip = 254
	orderEnd = 255

	// math32Max is the largest value a 32-bit field can hold
	math32Max = 1<<32 - 1
)
