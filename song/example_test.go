package song

import "fmt"

func ExamplePattern_HitBar() {
	s := New("demo", "me", 1)
	lead := s.Instrument(Instrument{
		Name: "lead",
		Recipe: "Frames: 256\nLayer: square 261.34375 0.5\n",
	})
	p := s.Pattern(32)

	p.HitBar(1, 0, 0, "C-4", lead)
}

func ExampleTryTriad() {
	notes, err := TryTriad("Bb", 3)

	fmt.Println(notes, err)
	// Output: [A#3 D-4 F-4] <nil>
}

func ExampleVolPan() {
	s := New("demo", "me", 1)
	lead := s.Instrument(Instrument{
		Name: "lead",
		Recipe: "Frames: 256\nLayer: square 261.34375 0.5\n",
	})
	p := s.Pattern(16)

	p.Hit(0, 0, "C-4", lead, VolPan(0x40, 0x80))
}
