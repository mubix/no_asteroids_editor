package editor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
)

func currentBuildDocument(t *testing.T) *Document {
	d := rangeDocument(t)
	for key, raw := range map[string]string{"panels": "2", "crew": "3", "ownBuilds": "false", "slots": `["turret","oxygen","strike",null,null,null]`, "slotsOpen": "3", "gunOff": "[2,99]", "gunAuto": "[0,99]", "gunAlt": "[]", "gunFollow": "[]", "gunChain": "false", "bank": "[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,20,21,22]"} {
		d.Save[key] = json.RawMessage(raw)
	}
	_ = d.set("chargeUps.boost", json.RawMessage(`{"mystery":9}`))
	return d
}
func TestPanelsMineralsAndOverchargeMappings(t *testing.T) {
	d := currentBuildDocument(t)
	fields := map[string]Field{}
	for _, f := range d.Fields() {
		fields[f.Path] = f
	}
	if fields["panels"].Max != 5 {
		t.Fatal("wrong panel range")
	}
	for id, name := range map[int]string{20: "Bismuth", 21: "Uranium", 22: "Diamond"} {
		if fields[fmt.Sprintf("bank.%d", id)].Label != name {
			t.Fatal("wrong mineral mapping")
		}
	}
	for _, id := range []string{"charge", "heavy", "shaped", "quake", "singularity"} {
		f := fields["chargeUps.boost."+id]
		if f.Max != 3 || string(f.Value) != "0" {
			t.Fatalf("wrong Overcharge field: %+v", f)
		}
	}
	if _, ok := fields["chargeUps.boost.booster"]; ok {
		t.Fatal("booster incorrectly has Overcharge")
	}
	if err := d.Apply([]Change{{"panels", json.RawMessage(`5`)}, {"chargeUps.boost.charge", json.RawMessage(`3`)}, {"bank.20", json.RawMessage(`1.25`)}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := d.Value("chargeUps.boost.mystery")
	if string(raw) != "9" {
		t.Fatal("unknown Overcharge lost")
	}
	for _, c := range []Change{{"panels", json.RawMessage(`6`)}, {"chargeUps.boost.charge", json.RawMessage(`4`)}, {"chargeUps.boost.booster", json.RawMessage(`1`)}} {
		if err := d.Apply([]Change{c}); err == nil {
			t.Fatalf("accepted invalid change %+v", c)
		}
	}
	for _, raw := range []string{`null`, `[]`, `true`} {
		d := currentBuildDocument(t)
		_ = d.set("chargeUps.boost", json.RawMessage(raw))
		if err := d.Apply([]Change{{"chargeUps.boost.charge", json.RawMessage(`1`)}}); err == nil {
			t.Fatal("invented invalid boost object")
		}
	}
}
func TestCapacityUsesLastShiftAndSharingMode(t *testing.T) {
	for _, tc := range []struct {
		crew                       string
		own                        string
		basic, shaped, singularity int
	}{{"1", "false", 20, 8, 5}, {"2", "false", 30, 12, 8}, {"3", "false", 40, 16, 10}, {"8", "false", 90, 36, 23}, {"8", "true", 20, 8, 5}, {"9", "false", 20, 8, 5}, {"1.5", "false", 20, 8, 5}, {"null", "false", 20, 8, 5}} {
		d := currentBuildDocument(t)
		d.Save["crew"] = json.RawMessage(tc.crew)
		d.Save["ownBuilds"] = json.RawMessage(tc.own)
		d.Save["crewMax"] = json.RawMessage(`8`)
		expected := map[string]int{"charges": tc.basic, "gear.shaped": tc.shaped, "gear.singularity": tc.singularity, "gear.rig": 3, "gear.beacon": 3}
		for path, max := range expected {
			if err := d.Apply([]Change{{path, json.RawMessage(fmt.Sprint(max))}}); err != nil {
				t.Fatalf("%+v: %s: %v", tc, path, err)
			}
			if err := d.Apply([]Change{{path, json.RawMessage(fmt.Sprint(max + 1))}}); err == nil {
				t.Fatalf("%+v: %s over-cap accepted", tc, path)
			}
		}
	}
	for _, reverse := range []bool{false, true} {
		d := currentBuildDocument(t)
		changes := []Change{{"charges", json.RawMessage(`72`)}, {"chargeUps.stock", json.RawMessage(`6`)}}
		if reverse {
			changes[0], changes[1] = changes[1], changes[0]
		}
		if err := d.Apply(changes); err != nil {
			t.Fatal(err)
		}
	}
}
func TestGunModesUseExclusiveListsAndPreserveOtherIndices(t *testing.T) {
	for _, mode := range []string{"primary", "secondary", "auto", "follow"} {
		d := currentBuildDocument(t)
		v, _ := json.Marshal(mode)
		if err := d.Apply([]Change{{"guns.0.mode", v}, {"guns.2.enabled", json.RawMessage(`true`)}, {"gunChain", json.RawMessage(`true`)}}); err != nil {
			t.Fatal(err)
		}
		lists, _ := d.gunLists()
		for key, wanted := range map[string]string{"gunAlt": "secondary", "gunAuto": "auto", "gunFollow": "follow"} {
			if hasIndex(lists[key], 0) != (mode == wanted) {
				t.Fatalf("%s produced wrong %s", mode, key)
			}
		}
		if !hasIndex(lists["gunAuto"], 99) || !hasIndex(lists["gunOff"], 99) || hasIndex(lists["gunOff"], 2) {
			t.Fatal("unrelated or enabled mount changed")
		}
		if _, exists := d.Save["guns"]; exists {
			t.Fatal("virtual API fields leaked into save")
		}
	}
	d := currentBuildDocument(t)
	for _, c := range []Change{{"guns.1.mode", json.RawMessage(`"auto"`)}, {"guns.99.enabled", json.RawMessage(`true`)}, {"guns.0.mode", json.RawMessage(`"invalid"`)}} {
		if err := d.Apply([]Change{c}); err == nil {
			t.Fatal("invalid gun control accepted")
		}
	}
}
func TestMountReplacementResetsModesAndCompoundFailureIsAtomic(t *testing.T) {
	d := currentBuildDocument(t)
	if err := d.Apply([]Change{{"slots.0", json.RawMessage(`"railgun"`)}}); err != nil {
		t.Fatal(err)
	}
	lists, _ := d.gunLists()
	if hasIndex(lists["gunAuto"], 0) || !hasIndex(lists["gunAuto"], 99) {
		t.Fatal("mount reset failed")
	}
	for _, reverse := range []bool{false, true} {
		d := currentBuildDocument(t)
		before, _ := json.Marshal(d.Save)
		changes := []Change{{"slots.0", json.RawMessage(`"oxygen"`)}, {"guns.0.mode", json.RawMessage(`"auto"`)}}
		if reverse {
			changes[0], changes[1] = changes[1], changes[0]
		}
		if err := d.Apply(changes); err == nil {
			t.Fatal("firing mode accepted on oxygen module")
		}
		after, _ := json.Marshal(d.Save)
		if !bytes.Equal(before, after) {
			t.Fatal("rejected compound edit mutated save")
		}
	}
}

func TestAutoRefillStatesAndMountBoundaries(t *testing.T) {
	for _, v := range []string{"0", "1", "2"} {
		d := currentBuildDocument(t)
		if err := d.Apply([]Change{{"chargeUps.auto", json.RawMessage(v)}}); err != nil {
			t.Fatal(err)
		}
		raw, _ := d.Value("chargeUps.auto")
		if string(raw) != v {
			t.Fatal("refill state changed")
		}
	}
	for _, v := range []string{"3", "-1", "1.5", "null", "true", `"1"`} {
		if err := currentBuildDocument(t).Apply([]Change{{"chargeUps.auto", json.RawMessage(v)}}); err == nil {
			t.Fatalf("accepted refill state %s", v)
		}
	}
	d := currentBuildDocument(t)
	for _, c := range []Change{{"slots.3", json.RawMessage(`"turret"`)}, {"slots.0", json.RawMessage(`"tractor"`)}, {"slots.0", json.RawMessage(`""`)}} {
		if err := d.Apply([]Change{c}); err == nil {
			t.Fatal("invalid or locked mount accepted")
		}
	}
	if err := d.Apply([]Change{{"slots.2", json.RawMessage(`null`)}}); err != nil {
		t.Fatal(err)
	}
	if err := d.Apply([]Change{{"slots.2", json.RawMessage(`"beam"`)}}); err != nil {
		t.Fatal(err)
	}
	d.Save["gunAuto"] = json.RawMessage(`null`)
	before, _ := json.Marshal(d.Save)
	if err := d.Apply([]Change{{"credits", json.RawMessage(`999`)}, {"slots.0", json.RawMessage(`null`)}}); err == nil {
		t.Fatal("malformed gun lists silently repaired")
	}
	after, _ := json.Marshal(d.Save)
	if !bytes.Equal(before, after) {
		t.Fatal("failed mount edit was not atomic")
	}
}
