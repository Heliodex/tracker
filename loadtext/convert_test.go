package loadtext

import (
	"bytes"
	"os"
	"reflect"
	"testing"

	"github.com/Heliodex/tracker/load"
	"github.com/Heliodex/tracker/save"
)

func TestToFileRejectsBadPatternCount(t *testing.T) {
	tf := &TextFormat{
		NumChannels: 1,
		NumPatterns: 2,
	}

	if _, err := tf.ToFile(); err == nil {
		t.Error("expected an error")
	}
}

func TestTrackerRoundTrip(t *testing.T) {
	data, err := os.ReadFile("../track3.xm")
	if err != nil {
		t.Fatal(err)
	}

	f, err := load.Read(bytes.NewBuffer(data))
	if err != nil {
		t.Fatalf("load.Read: %v", err)
	}

	f.Head.TrackerName = [20]uint8{}

	copy(f.Head.TrackerName[:], "me")

	tf, err := FromFile(f)
	if err != nil {
		t.Fatalf("FromFile: %v", err)
	}

	f2, err := tf.ToFile()
	if err != nil {
		t.Fatalf("ToFile: %v", err)
	}

	var xm bytes.Buffer

	if err := save.Write(&xm, f2); err != nil {
		t.Fatalf("save.Write: %v", err)
	}

	f3, err := load.Read(&xm)
	if err != nil {
		t.Fatalf("load.Read: %v", err)
	}

	if got := trimName(f3.Head.TrackerName[:]); got != "me" {
		t.Errorf("got tracker name %q, want %q", got, "me")
	}
}

func TestXMRoundTrip(t *testing.T) {
	data, err := os.ReadFile("../track3.xm")
	if err != nil {
		t.Fatal(err)
	}

	f, err := load.Read(bytes.NewBuffer(data))
	if err != nil {
		t.Fatalf("load.Read: %v", err)
	}

	tf, err := FromFile(f)
	if err != nil {
		t.Fatalf("FromFile: %v", err)
	}

	f2, err := tf.ToFile()
	if err != nil {
		t.Fatalf("ToFile: %v", err)
	}

	tf2, err := FromFile(f2)
	if err != nil {
		t.Fatalf("FromFile: %v", err)
	}

	if !reflect.DeepEqual(tf, tf2) {
		t.Error("the text representation changed in the XM round trip")
	}
}
