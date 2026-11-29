package song

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Heliodex/tracker/types"
)

// parseChord splits a chord name such as "A", "Am", "F#" or "Bbm" into its root tone and whether it is minor.
// Flats are accepted for the common roots D, E, G, A and B.
func parseChord(name string) (tone string, minor bool, err error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false, fmt.Errorf("unknown chord %q: use a root A-G, an optional # or b, and m for minor", name)
	}

	letter := name[0]
	if letter >= 'a' && letter <= 'z' {
		letter -= 'a' - 'A'
	}

	if letter < 'A' || letter > 'G' {
		return "", false, fmt.Errorf("unknown chord %q: use a root A-G, an optional # or b, and m for minor", name)
	}

	rest := name[1:]

	accidental := byte(0)
	if rest != "" && (rest[0] == '#' || rest[0] == 'b') {
		accidental = rest[0]
		rest = rest[1:]
	}

	switch rest {
	case "":
	case "m":
		minor = true
	default:
		return "", false, fmt.Errorf("unknown chord %q: only major and minor triads are supported", name)
	}

	if accidental == 'b' {
		switch letter {
		case 'D':
			letter, accidental = 'C', '#'
		case 'E':
			letter, accidental = 'D', '#'
		case 'G':
			letter, accidental = 'F', '#'
		case 'A':
			letter, accidental = 'G', '#'
		case 'B':
			letter, accidental = 'A', '#'
		default:
			return "", false, fmt.Errorf("unknown chord %q: use a sharp instead, such as %c#", name, letter)
		}
	}

	tone = string(letter)
	if accidental == '#' {
		tone += "#"
	} else {
		tone += "-"
	}

	return tone, minor, nil
}

// shift returns the note semis half steps from n, and an error if that leaves the tracker's note range
func shift(n types.Note, semis int) (string, error) {
	v := int(n) + semis
	if v < 1 || v > 96 {
		return "", fmt.Errorf("note %s shifted by %d is outside the tracker's range", n, semis)
	}

	return types.Note(v).String(), nil
}

// TryTriad returns the notes of a major or minor triad, with its root in the given octave.
// "A" is A major and "Am" is A minor; sharps are written "F#" and flats such as "Bb" and "Bbm" are accepted.
func TryTriad(chord string, octave int) ([]string, error) {
	tone, minor, err := parseChord(chord)
	if err != nil {
		return nil, err
	}

	root, err := types.ParseNote(tone + strconv.Itoa(octave))
	if err != nil {
		return nil, fmt.Errorf("chord %q: %w", chord, err)
	}

	third := 4

	if minor {
		third = 3
	}

	notes := make([]string, 0, 3)

	for _, semis := range []int{0, third, 7} {
		note, err := shift(root, semis)
		if err != nil {
			return nil, fmt.Errorf("chord %q: %w", chord, err)
		}

		notes = append(notes, note)
	}

	return notes, nil
}

// Triad returns the notes of a major or minor triad, with its root in the given octave.
// "A" is A major and "Am" is A minor; sharps are written "F#" and flats such as "Bb" and "Bbm" are accepted.
// Triad panics on a bad chord name, since that is a mistake in the code; use TryTriad to handle the error instead.
func Triad(chord string, octave int) []string {
	notes, err := TryTriad(chord, octave)
	if err != nil {
		panic(err)
	}

	return notes
}
