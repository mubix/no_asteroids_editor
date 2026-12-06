package editor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func rangeDocument(t *testing.T) *Document {
	t.Helper()
	d, err := Parse(syntheticSave())
	if err != nil {
		t.Fatal(err)
	}
	for key, raw := range map[string]string{
		"skills":    `{"air":4,"cargo":17,"compact":2,"jet":3,"legs":2,"yield":5,"buyers":3,"luck":3,"tether":1,"scan":2,"lamp":1,"phones":1,"nav":1,"hop":0}`,
		"chargeUps": `{"blast":2,"stock":2,"auto":0,"free":1}`,
		"charges":   `6`,
		"gear":      `{"shaped":2,"rig":1,"quake":1,"singularity":0,"beacon":1,"booster":2,"heavy":1}`,
		"droneUps":  `{"digger":{"power":2,"rate":3,"swarm":1,"tank":99},"miner":{"power":2,"range":2,"swarm":1},"oxygen":{"tank":2,"reload":1},"sapper":{"blast":2,"reload":1,"swarm":1}}`,
		"gunUps":    `{"caliber":2,"power":2,"rate":3,"hold":1}`,
	} {
		d.Save[key] = json.RawMessage(raw)
	}
	return d
}

func TestDocumentedRangesEnforced(t *testing.T) {
	expected := map[string]int{
		"skills.air": 12, "skills.cargo": 17, "skills.compact": 6, "skills.jet": 12, "skills.legs": 10,
		"skills.yield": 20, "skills.buyers": 10, "skills.luck": 20, "skills.tether": 4, "skills.scan": 6,
		"skills.lamp": 3, "skills.phones": 1, "skills.nav": 1, "skills.hop": 1,
		"toolUps.power": 20, "toolUps.rate": 20, "toolUps.radius": 20,
		"chargeUps.blast": 10, "chargeUps.stock": 6, "chargeUps.free": 2,
		"gunUps.caliber": 10, "gunUps.power": 10, "gunUps.rate": 10, "gunUps.hold": 10,
		"droneUps.digger.power": 8, "droneUps.digger.rate": 8, "droneUps.digger.swarm": 3,
		"droneUps.miner.power": 8, "droneUps.miner.range": 6, "droneUps.miner.swarm": 3,
		"droneUps.oxygen.tank": 4, "droneUps.oxygen.reload": 4,
		"droneUps.sapper.blast": 8, "droneUps.sapper.reload": 6, "droneUps.sapper.swarm": 3,
		"charges": 20, "gear.shaped": 8, "gear.heavy": 6, "gear.booster": 8, "gear.quake": 6,
		"gear.singularity": 5, "gear.rig": 3, "gear.beacon": 3,
	}
	fields := map[string]Field{}
	for _, f := range rangeDocument(t).Fields() {
		if f.Kind == "range" {
			fields[f.Path] = f
		}
	}
	if len(fields) != len(expected) {
		t.Fatalf("unexpected number of bounded controls: %d", len(fields))
	}
	for path, max := range expected {
		t.Run(path, func(t *testing.T) {
			f, ok := fields[path]
			if !ok || f.Max != float64(max) || f.Min != 0 || f.Step != 1 {
				t.Fatalf("incorrect range: %+v", f)
			}
			for _, v := range []int{0, max} {
				if err := rangeDocument(t).Apply([]Change{{path, json.RawMessage(fmt.Sprint(v))}}); err != nil {
					t.Fatal(err)
				}
			}
			for _, v := range []string{fmt.Sprint(max + 1), "-1", "0.5", "null", `"1"`, "true"} {
				d := rangeDocument(t)
				before, _ := json.Marshal(d.Save)
				if err := d.Apply([]Change{{path, json.RawMessage(v)}}); err == nil {
					t.Fatalf("accepted %s", v)
				}
				after, _ := json.Marshal(d.Save)
				if !bytes.Equal(before, after) {
					t.Fatal("rejected edit mutated document")
				}
			}
		})
	}
	if err := rangeDocument(t).Apply([]Change{{"droneUps.digger.tank", json.RawMessage(`1`)}}); err == nil {
		t.Fatal("unused drone property editable")
	}
}

func TestExistingOutOfRangeValuesArePreservedNotNewLimits(t *testing.T) {
	for _, saved := range []string{"99", "-2", "2.5"} {
		d := rangeDocument(t)
		if err := d.set("skills.air", json.RawMessage(saved)); err != nil {
			t.Fatal(err)
		}
		for _, f := range d.Fields() {
			if f.Path == "skills.air" && (f.Max != 12 || string(f.Value) != saved) {
				t.Fatal("existing value changed the limit or display")
			}
		}
		if err := d.Apply([]Change{{"credits", json.RawMessage(`500`)}}); err != nil {
			t.Fatal(err)
		}
		raw, _ := d.Value("skills.air")
		if string(raw) != saved {
			t.Fatal("unrelated edit clamped existing level")
		}
		if err := d.Apply([]Change{{"skills.air", json.RawMessage(`13`)}}); err == nil {
			t.Fatal("existing level bypassed limit")
		}
		if err := d.Apply([]Change{{"skills.air", json.RawMessage(`12`)}}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestChargeCapacityUsesProposedStockInEitherOrder(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		for _, tc := range []struct {
			stock, count int
			valid        bool
		}{{6, 36, true}, {0, 12, true}, {0, 13, false}, {6, 37, false}} {
			d := rangeDocument(t)
			changes := []Change{{"chargeUps.stock", json.RawMessage(fmt.Sprint(tc.stock))}, {"charges", json.RawMessage(fmt.Sprint(tc.count))}}
			if reverse {
				changes[0], changes[1] = changes[1], changes[0]
			}
			err := d.Apply(changes)
			if (err == nil) != tc.valid {
				t.Fatalf("stock=%d count=%d reverse=%t: %v", tc.stock, tc.count, reverse, err)
			}
		}
	}
	d := rangeDocument(t)
	_ = d.set("charges", json.RawMessage(`100`)) // Existing co-op or modded count.
	if err := d.Apply([]Change{{"chargeUps.stock", json.RawMessage(`0`)}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := d.Value("charges")
	if string(raw) != "100" {
		t.Fatal("stock edit clamped an untouched carried count")
	}
	for _, stock := range []string{"99", "null", "1.5"} {
		_ = d.set("chargeUps.stock", json.RawMessage(stock))
		if err := d.Apply([]Change{{"charges", json.RawMessage(`13`)}}); err == nil {
			t.Fatal("invalid saved stock expanded capacity")
		}
	}
}

func TestOverLimitWriteLeavesSaveAndWorldUntouched(t *testing.T) {
	p, original, world := fixture(t)
	s := mustSnapshot(t, p)
	if _, err := WriteSlot(p, s.Version, []Change{{"credits", json.RawMessage(`500`)}, {"skills.air", json.RawMessage(`13`)}}, ""); err == nil {
		t.Fatal("over-limit write accepted")
	}
	got, _ := os.ReadFile(p)
	gotWorld, _ := os.ReadFile(pairedWorld(p))
	if !bytes.Equal(got, original) || !bytes.Equal(gotWorld, world) {
		t.Fatal("failed request changed files")
	}
}
