package editor

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestHopPrerequisiteUsesProposedValues(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		for _, tc := range []struct {
			nav, hop string
			valid    bool
		}{{"0", "1", false}, {"1", "1", true}, {"0", "0", true}} {
			d := rangeDocument(t)
			changes := []Change{{"skills.nav", json.RawMessage(tc.nav)}, {"skills.hop", json.RawMessage(tc.hop)}}
			if reverse {
				changes[0], changes[1] = changes[1], changes[0]
			}
			before, _ := json.Marshal(d.Save)
			err := d.Apply(changes)
			if (err == nil) != tc.valid {
				t.Fatalf("nav=%s hop=%s reverse=%v: %v", tc.nav, tc.hop, reverse, err)
			}
			if !tc.valid {
				after, _ := json.Marshal(d.Save)
				if !bytes.Equal(before, after) {
					t.Fatal("prerequisite rejection mutated save")
				}
			}
		}
	}
	d := rangeDocument(t)
	_ = d.set("skills.nav", json.RawMessage(`0`))
	_ = d.set("skills.hop", json.RawMessage(`1`))
	if err := d.Apply([]Change{{"credits", json.RawMessage(`200`)}}); err != nil {
		t.Fatal(err)
	}
	if err := d.Apply([]Change{{"skills.hop", json.RawMessage(`0`)}}); err != nil {
		t.Fatal(err)
	}
}
