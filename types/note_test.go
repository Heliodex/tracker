package types

import "testing"

func TestParseNoteErrors(t *testing.T) {
	for _, name := range []string{"", "C", "H-4", "C-8", "C--4", "C##4", "C-x", "!!!", "Cb0", "B#7"} {
		if _, err := ParseNote(name); err == nil {
			t.Errorf("ParseNote(%q): expected an error", name)
		}
	}
}

func TestParseNoteSpecials(t *testing.T) {
	tests := map[string]Note{"###": 97, "...": 0}

	for name, want := range tests {
		got, err := ParseNote(name)
		if err != nil {
			t.Errorf("ParseNote(%q): %v", name, err)
			continue
		}

		if got != want {
			t.Errorf("ParseNote(%q) = %d, want %d", name, got, want)
		}
	}
}

func TestParseNoteSpellings(t *testing.T) {
	tests := map[string]string{
		"A#-3": "A#3",
		"A#3": "A#3",
		"B#3": "C-4",
		"Bb3": "A#3",
		"C#-4": "C#4",
		"C#4": "C#4",
		"C-4": "C-4",
		"C4": "C-4",
		"Cb4": "B-3",
		"F#3": "F#3",
		"bb3": "A#3",
		"c4": "C-4",
	}

	for name, want := range tests {
		n, err := ParseNote(name)
		if err != nil {
			t.Errorf("ParseNote(%q): %v", name, err)
			continue
		}

		if got := n.String(); got != want {
			t.Errorf("ParseNote(%q).String() = %q, want %q", name, got, want)
		}
	}
}
