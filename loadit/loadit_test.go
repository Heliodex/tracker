package loadit

import (
	"bytes"
	"os"
	"testing"

	"github.com/Heliodex/tracker/load"
	"github.com/Heliodex/tracker/save"
)

func TestEffect(t *testing.T) {
	tests := []struct {
		name string
		cmd, p int
		effect, param uint8
		ok bool
	}{
		{
			name: "set speed",
			cmd: 1,
			p: 0x06,
			effect: 0x0f,
			param: 0x06,
			ok: true,
		},
		{
			name: "speed past 31 is dropped",
			cmd: 1,
			p: 0x20,
			effect: 0,
			param: 0,
			ok: false,
		},
		{
			name: "volume slide up",
			cmd: 4,
			p: 0x30,
			effect: 0x0a,
			param: 0x30,
			ok: true,
		},
		{
			name: "fine volume up",
			cmd: 4,
			p: 0x3f,
			effect: 0x0e,
			param: 0xa3,
			ok: true,
		},
		{
			name: "fine volume down",
			cmd: 4,
			p: 0xf2,
			effect: 0x0e,
			param: 0xb2,
			ok: true,
		},
		{
			name: "fine portamento down",
			cmd: 5,
			p: 0xf4,
			effect: 0x0e,
			param: 0x24,
			ok: true,
		},
		{
			name: "extra fine portamento is dropped",
			cmd: 5,
			p: 0xe4,
			effect: 0,
			param: 0,
			ok: false,
		},
		{
			name: "pan 8 is scaled",
			cmd: 19,
			p: 0x8f,
			effect: 0x08,
			param: 0xff,
			ok: true,
		},
		{
			name: "note cut in S",
			cmd: 19,
			p: 0xc3,
			effect: 0x0e,
			param: 0xc3,
			ok: true,
		},
		{
			name: "global volume is halved",
			cmd: 22,
			p: 128,
			effect: 0x10,
			param: 64,
			ok: true,
		},
		{
			name: "tempo at 0x20 is kept",
			cmd: 20,
			p: 0x7d,
			effect: 0x0f,
			param: 0x7d,
			ok: true,
		},
		{
			name: "tempo slide is dropped",
			cmd: 20,
			p: 0x05,
			effect: 0,
			param: 0,
			ok: false,
		},
		{
			name: "tremor is dropped",
			cmd: 9,
			p: 0x33,
			effect: 0,
			param: 0,
			ok: false,
		},
	}

	for _, tt := range tests {
		if eff, param, ok := effect(tt.cmd, tt.p); ok != tt.ok || eff != tt.effect || param != tt.param {
			t.Errorf("%s: effect(%d, %#x) = %#x %#x %v, want %#x %#x %v", tt.name, tt.cmd, tt.p, eff, param, ok, tt.effect, tt.param, tt.ok)
		}
	}
}

func TestMarmelade(t *testing.T) {
	const path = "../marmelade_dream.it"

	data, err := os.ReadFile(path)
	if err != nil {
		t.Skip("no sample module:", err)
	}

	tf, warnings, err := Read(data)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	for _, w := range warnings {
		t.Log("warning:", w)
	}

	f, err := tf.ToFile()
	if err != nil {
		t.Fatalf("to file: %v", err)
	}

	var b bytes.Buffer

	if err := save.Write(&b, f); err != nil {
		t.Fatalf("save: %v", err)
	}

	// the XM must read back through the XM loader
	if _, err := load.Read(bytes.NewBuffer(b.Bytes())); err != nil {
		t.Fatalf("reload: %v", err)
	}

	if int(tf.NumChannels) > maxXMChans {
		t.Errorf("%d channels, XM has at most %d", tf.NumChannels, maxXMChans)
	}
}

func TestNoteCut(t *testing.T) {
	c := &conv{
		rep: {
			counts: {},
		},
	}
	cd := c.channelData(cell{
		note: 254,
		ins: 3,
		vol: -1,
	})

	if cd.Note != 0 || cd.Effect != 0x0e || cd.EffectParameter != 0xc0 || cd.Instrument != 3 {
		t.Errorf("note cut = %+v, want EC0 with no note", cd)
	}

	cd = c.channelData(cell{
		note: 60,
		vol: -1,
		cmd: 1,
		param: 0x06,
	})

	if cd.Note != 61 {
		t.Errorf("C-5 = note %d, want 61", cd.Note)
	}
}

func TestRelativeNote(t *testing.T) {
	// C5Speed of 8363 plays one octave below C-5, so the relative note is -12
	for _, tt := range []struct {
		c5 int
		rel, fine int8
	}{
		{
			c5: 8_363,
			rel: -12,
			fine: 0,
		},
		{
			c5: 16_726,
			rel: 0,
			fine: 0,
		},
		{
			c5: 44_100,
			rel: 17,
			fine: -28,
		}, // about 16.78 semitones above the XM base: 17 with finetune -27.8, rounded
	} {
		h := make([]byte, sampleLen)

		copy(h, "IMPS")

		h[0x12] = smpExists
		h[0x30] = 4
		h[0x3c] = byte(tt.c5)
		h[0x3d] = byte(tt.c5 >> 8)
		h[0x3e] = byte(tt.c5 >> 16)
		d := append(make([]byte, 0x200), h...)
		d = append(d, 0, 0, 0, 0)
		c := &conv{
			d: d,
			rep: {
				counts: {},
			},
			smpOff: {0x200},
		}
		s, _, ok, err := c.sample(1, 0)

		if err != nil || !ok {
			t.Fatalf("sample for %d Hz: ok %v err %v", tt.c5, ok, err)
		}

		if s.RelativeNote != tt.rel || s.Finetune != tt.fine {
			t.Errorf("C5Speed %d: relative %d finetune %d, want %d %d", tt.c5, s.RelativeNote, s.Finetune, tt.rel, tt.fine)
		}
	}
}

func TestVolumeColumn(t *testing.T) {
	tests := []struct {
		v int
		want uint8
		ok bool
	}{
		{
			v: 0,
			want: 0x10,
			ok: true,
		},
		{
			v: 64,
			want: 0x50,
			ok: true,
		},
		{
			v: 65,
			want: 0x70,
			ok: true,
		},
		{
			v: 128,
			want: 0xc0,
			ok: true,
		},
		{
			v: 192,
			want: 0xcf,
			ok: true,
		},
		{
			v: 193,
			want: 0xf0,
			ok: true,
		},
		{
			v: 203,
			want: 0xb0,
			ok: true,
		},
		{
			v: 110,
			want: 0,
			ok: false,
		},
	}

	for _, tt := range tests {
		if got, ok := volumeColumn(tt.v); got != tt.want || ok != tt.ok {
			t.Errorf("volumeColumn(%d) = %#x %v, want %#x %v", tt.v, got, ok, tt.want, tt.ok)
		}
	}
}
