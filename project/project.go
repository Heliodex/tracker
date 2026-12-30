// Package project exports a module as a folder: a song.txt in the text format, and a samples directory holding each sample as a WAV file.
//
//	song/
//	  song.txt
//	  samples/
//	    00-00-kick.wav
//
// The text is written for inspection and is not read back into a module. A sample's File is its path without an extension; Export refuses to replace an existing recipe.
package project

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Heliodex/tracker/loadtext"
	"github.com/Heliodex/tracker/types"
	"github.com/Heliodex/tracker/wav"
)

// SongFile is the name of the text file inside a project folder
const SongFile = "song.txt"

// exists reports whether path exists, returning any error other than it not existing
func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}

	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return false, err
}

// slug turns a sample name into part of a file name
func slug(name string) string {
	var b strings.Builder

	dash := true

	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)

			dash = false
		} else if !dash {
			b.WriteByte('-')

			dash = true
		}
	}

	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "sample"
	}

	if len(s) > 24 {
		s = strings.TrimRight(s[:24], "-")
	}

	return s
}

// trimName returns a fixed-size name without its trailing NUL padding
func trimName(name []uint8) string {
	return strings.TrimRight(string(name), "\x00")
}

// Export writes the module f into the folder dir, as dir/song.txt and dir/samples/*.wav. Existing files are only replaced when force is set. A sample that already has a recipe is never replaced.
func Export(f *types.File, dir string, force bool) error {
	type outFile struct {
		path string
		data []byte
	}

	tf, err := loadtext.FromFile(f)
	if err != nil {
		return err
	}

	var wavs []outFile

	for i := range tf.Instruments {
		for s := range tf.Instruments[i].Samples {
			sample := &tf.Instruments[i].Samples[s]
			sample.File = fmt.Sprintf("samples/%02d-%02d-%s", i, s, slug(trimName(sample.Name[:])))
			base := filepath.Join(dir, filepath.FromSlash(sample.File))

			if has, err := exists(base + ".txt"); err != nil {
				return err
			} else if has {
				return fmt.Errorf("%s.txt is a recipe, remove it before exporting over it", base)
			}

			data, err := wav.Encode(sample.Data, sample.Sixteen)
			if err != nil {
				return fmt.Errorf("instrument %d sample %d: %w", i, s, err)
			}

			wavs = append(wavs, {
				path: base + ".wav",
				data: data,
			})
		}
	}

	var text bytes.Buffer

	if err := loadtext.WriteText(&text, tf); err != nil {
		return err
	}

	songPath := filepath.Join(dir, SongFile)

	if !force {
		paths := []string{songPath}

		for _, w := range wavs {
			paths = append(paths, w.path)
		}

		for _, path := range paths {
			if has, err := exists(path); err != nil {
				return err
			} else if has {
				return fmt.Errorf("%s already exists (use -f to overwrite)", path)
			}
		}
	}

	if err := os.MkdirAll(filepath.Join(dir, "samples"), 0o755); err != nil {
		return err
	}

	for _, w := range wavs {
		if err := os.WriteFile(w.path, w.data, 0o644); err != nil {
			return err
		}
	}

	return os.WriteFile(songPath, text.Bytes(), 0o644)
}
