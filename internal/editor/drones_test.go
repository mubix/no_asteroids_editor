package editor

import (
	"encoding/json"
	"testing"
	"time"
)

func droneDocument(t *testing.T) *Document {
	t.Helper()
	d, err := Parse(syntheticSave())
	if err != nil {
		t.Fatal(err)
	}
	d.Save["drones"] = json.RawMessage(`["digger","future_drone"]`)
	d.Save["droneOff"] = json.RawMessage(`["digger","future_switch"]`)
	d.Save["shipDrones"] = json.RawMessage(`false`)
	return d
}
func TestDroneOwnershipAndSwitchesPreserveOpaqueData(t *testing.T) {
	d := droneDocument(t)
	if err := d.Apply([]Change{{"drones", json.RawMessage(`["miner","future_drone"]`)}, {"droneOff", json.RawMessage(`["future_switch"]`)}}); err != nil {
		t.Fatal(err)
	}
	out, err := d.Encode(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got.Save["drones"]) != `["future_drone","miner"]` || string(got.Save["droneOff"]) != `["future_switch"]` || string(got.Save["shipDrones"]) != `false` {
		t.Fatalf("unexpected drone edit: %s", out)
	}
}
func TestInvalidDroneListsCannotBeWritten(t *testing.T) {
	for _, raw := range []string{`null`, `{}`, `[null]`, `[1]`, `["digger","digger"]`, `["new_drone","future_drone"]`, `[]`} {
		d := droneDocument(t)
		if err := d.Apply([]Change{{"drones", json.RawMessage(raw)}}); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	for _, raw := range []string{`null`, `{}`, `[null]`, `["digger","digger"]`} {
		d := droneDocument(t)
		d.Save["drones"] = json.RawMessage(raw)
		for _, f := range d.Fields() {
			if f.Path == "drones" || f.Path == "droneOff" {
				t.Errorf("exposed malformed drones %s", raw)
			}
		}
	}
	d := droneDocument(t)
	d.Save["drones"] = json.RawMessage(`[]`)
	d.Save["droneOff"] = json.RawMessage(`[]`)
	if err := d.Apply([]Change{{"drones", json.RawMessage(`["oxygen"]`)}}); err != nil {
		t.Fatal(err)
	}
	if err := d.Apply([]Change{{"drones", json.RawMessage(`[]`)}}); err != nil {
		t.Fatal(err)
	}
}
