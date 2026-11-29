package song

import (
	"reflect"
	"testing"
)

func TestTryTriadAcceptsFlats(t *testing.T) {
	tests := map[string][]string{
		"Bb": {"A#3", "D-4", "F-4"},
		"Bbm": {"A#3", "C#4", "F-4"},
		"Eb": {"D#3", "G-3", "A#3"},
		"Ab": {"G#3", "C-4", "D#4"},
	}

	for chord, want := range tests {
		got, err := TryTriad(chord, 3)
		if err != nil {
			t.Errorf("TryTriad(%q, 3): %v", chord, err)
			continue
		}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("TryTriad(%q, 3) = %v, want %v", chord, got, want)
		}
	}
}

func TestTryTriadReportsBadChords(t *testing.T) {
	for _, chord := range []string{"", "H", "A7", "Cb"} {
		if _, err := TryTriad(chord, 3); err == nil {
			t.Errorf("TryTriad(%q, 3): expected an error", chord)
		}
	}
}

func TestTryTriadReportsOutOfRangeNotes(t *testing.T) {
	if _, err := TryTriad("B", 7); err == nil {
		t.Error("TryTriad(B, 7): expected an error")
	}
}
