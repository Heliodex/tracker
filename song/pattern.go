package song

import (
	"fmt"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/types"
)

type (
	// Opt changes a cell as it is written. Options are applied after the note and instrument.
	// An Opt returns an error when its value is out of range, which the song reports
	Opt func(c *loadtext.ChannelData) error

	// Pattern is a grid of rows, by channels
	Pattern struct {
		song *Song
		index int
		rows loadtext.Pattern
	}
)

// Combine returns an Opt that applies each option in order
func Combine(opts ...Opt) Opt {
	return func(c *loadtext.ChannelData) error {
		for _, o := range opts {
			if err := o(c); err != nil {
				return err
			}
		}

		return nil
	}
}

// Pan sets the panning, from 0 (left) to 255 (right), with the 8xx effect
func Pan(v int) Opt {
	return func(c *loadtext.ChannelData) error {
		if v < 0 || v > 255 {
			return fmt.Errorf("pan must be between 0 and 255, got %d", v)
		}

		c.Effect = 0x08
		c.EffectParameter = uint8(v)

		return nil
	}
}

// Channels returns the number of channels in the song
func (p *Pattern) Channels() int {
	return p.song.channels
}

// Rows returns the number of rows in the pattern
func (p *Pattern) Rows() int {
	return len(p.rows)
}

// hit is Hit without the caller frame, so errors point at the song code
func (p *Pattern) hit(row, ch int, note string, ins *Instrument, opts ...Opt) {
	if row < 0 || row >= len(p.rows) || ch < 0 || ch >= p.song.channels {
		p.song.failAt(3, "pattern %d has %d rows (0-%d) and %d channels (0-%d); got row %d, channel %d", p.index, len(p.rows), len(p.rows)-1, p.song.channels, p.song.channels-1, row, ch)
		return
	}

	n, err := types.ParseNote(note)
	if err != nil {
		p.song.failAt(3, "pattern %d row %d channel %d: %v", p.index, row, ch, err)
		return
	}

	c := &p.rows[row][ch]
	*c = loadtext.ChannelData{
		Note: uint8(n),
	}

	if ins != nil {
		if ins.song != p.song {
			p.song.failAt(3, "pattern %d: instrument %q belongs to another song", p.index, ins.Name)
			return
		}

		c.Instrument = uint8(ins.id + 1)
	}

	for _, o := range opts {
		if err := o(c); err != nil {
			p.song.failAt(3, "pattern %d row %d channel %d: %v", p.index, row, ch, err)
		}
	}
}

// Hit plays note on channel ch at row row, replacing whatever the cell held before.
// note is a tracker note name such as "C-4", or "###" for note off.
// ins is the instrument to play, or nil for none
func (p *Pattern) Hit(row, ch int, note string, ins *Instrument, opts ...Opt) {
	p.hit(row, ch, note, ins, opts...)
}

// HitBar is Hit with the row counted from the start of bar, where a bar is RowsPerBar rows
func (p *Pattern) HitBar(bar, row, ch int, note string, ins *Instrument, opts ...Opt) {
	if bar < 0 || row < 0 || row >= RowsPerBar || bar*RowsPerBar+row >= len(p.rows) {
		p.song.failAt(2, "pattern %d has %d rows (0-%d); bar %d row %d is outside it", p.index, len(p.rows), len(p.rows)-1, bar, row)
		return
	}

	p.hit(bar*RowsPerBar+row, ch, note, ins, opts...)
}

// HitRows plays the same note at each of the given rows
func (p *Pattern) HitRows(ch int, rows []int, note string, ins *Instrument, opts ...Opt) {
	for _, r := range rows {
		p.hit(r, ch, note, ins, opts...)
	}
}

// Line plays notes on channel ch, one every step rows, starting at row start
func (p *Pattern) Line(ch, start, step int, notes []string, ins *Instrument, opts ...Opt) {
	for i, note := range notes {
		p.hit(start+i*step, ch, note, ins, opts...)
	}
}

// Portamento slides the pitch from the previous note to this one with the 3xy effect, at a speed from 1 to 255
func Portamento(speed int) Opt {
	return func(c *loadtext.ChannelData) error {
		if speed < 1 || speed > 255 {
			return fmt.Errorf("portamento speed must be between 1 and 255, got %d", speed)
		}

		c.Effect = 0x03
		c.EffectParameter = uint8(speed)

		return nil
	}
}

// Vibrato sets vibrato with the 4xy effect, with a speed and depth from 0 to 15
func Vibrato(speed, depth int) Opt {
	return func(c *loadtext.ChannelData) error {
		if speed < 0 || speed > 15 || depth < 0 || depth > 15 {
			return fmt.Errorf("vibrato speed and depth must be between 0 and 15, got %d and %d", speed, depth)
		}

		c.Effect = 0x04
		c.EffectParameter = uint8(speed<<4 | depth)

		return nil
	}
}

// Vol sets the volume column, from 0 to 255. The volume column takes raw values, where 0x10 to 0x50 is volume 0 to 64
func Vol(v int) Opt {
	return func(c *loadtext.ChannelData) error {
		if v < 0 || v > 255 {
			return fmt.Errorf("volume column must be between 0 and 255, got %d", v)
		}

		c.Volume = uint8(v)

		return nil
	}
}
