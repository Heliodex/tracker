package recipe

import (
	"math"
	"strings"
	"testing"
)

func TestSweepErrors(t *testing.T) {
	tests := map[string]string{
		"sweep above nyquist": "Frames: 10\nLayer: sine 100 1 sweep=5000 sweep_time=0.03\n",
		"sweep on noise": "Frames: 10\nLayer: noise 0.4 sweep=45 sweep_time=0.03\n",
		"sweep time without sweep": "Frames: 10\nLayer: sine 160 1 sweep_time=0.03\n",
		"sweep time zero": "Frames: 10\nLayer: sine 160 1 sweep=45 sweep_time=0\n",
		"sweep without time": "Frames: 10\nLayer: sine 160 1 sweep=45\n",
		"sweep zero": "Frames: 10\nLayer: sine 160 1 sweep=0 sweep_time=0.03\n",
	}

	for name, text := range tests {
		t.Run(name, func(t *testing.T) {
			if _, _, err := Render(strings.NewReader(text)); err == nil {
				t.Errorf("expected an error")
			}
		})
	}
}

func TestSweepIsNotLoopable(t *testing.T) {
	// 160 Hz is a whole number of cycles over 4182 frames, but the sweep still ends at another pitch
	rc, err := Parse(strings.NewReader("Frames: 4182\nLayer: sine 160 1 sweep=45 sweep_time=0.035\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if err := rc.Loopable(); err == nil {
		t.Errorf("a sweeping layer should not be loopable")
	}
}

// TestSweepPhaseMatchesFrequency checks that the phase's slope is the instantaneous frequency, and that the phase
// starts at the layer's phase offset, so the wave is continuous
func TestSweepPhaseMatchesFrequency(t *testing.T) {
	const dt = 1e-7

	l := layer{
		freq: 160,
		amp: 1,
		sweepTo: 45,
		sweepTime: 0.035,
	}

	if got := l.cycles(0); got != 0 {
		t.Errorf("cycles(0) = %v, want 0", got)
	}

	for _, sec := range []float64{0.001, 0.01, 0.05, 0.2} {
		freq := l.sweepTo + (l.freq-l.sweepTo)*math.Exp(-sec/l.sweepTime)
		if slope := (l.cycles(sec+dt) - l.cycles(sec-dt)) / (2 * dt); math.Abs(slope-freq) > 1e-3 {
			t.Errorf("slope at %vs = %v, want %v", sec, slope, freq)
		}
	}
}

func TestSweepRendersAndMatchesBuilder(t *testing.T) {
	const want string = "Frames: 4182\nBits: 16\nLayer: sine 160 1 sweep=45 sweep_time=0.035\n"

	built := New(Frames(0.5)).Sine(160, 1).Sweep(45, 0.035).String()
	if built != want {
		t.Errorf("String() = %q, want %q", built, want)
	}

	if pcm, sixteen, err := Render(strings.NewReader(built)); err != nil || !sixteen || len(pcm) != 4182*2 {
		t.Errorf("Render: len %d, sixteen %v, err %v", len(pcm), sixteen, err)
	}
}
