package recipe

import "fmt"

func ExampleFrames() {
	fmt.Println(Frames(0.5))
	// Output: 4182
}

func ExampleBuilder_NoiseLevel() {
	fmt.Println(New(256).NoiseLevel(0.4))
	// Output:
	// Frames: 256
	// Bits: 16
	// Layer: noise 1000 0.4
}
