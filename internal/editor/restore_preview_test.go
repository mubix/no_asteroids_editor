package editor

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRestorePreviewDescribesOriginalAndDoesNotWrite(t *testing.T) {
	p, _, world := fixture(t)
	current := mustSnapshot(t, p)
	id, err := WriteSlot(p, current.Version, []Change{{"credits", json.RawMessage(`250000`)}, {"name", json.RawMessage(`"Renamed"`)}}, "")
	if err != nil {
		t.Fatal(err)
	}
	list := listBackups(p)
	if len(list) != 1 || list[0].Summary["credits"] != float64(100) || list[0].Summary["name"] != "Test campaign" {
		t.Fatalf("metadata describes wrong save: %+v", list)
	}
	before := mustSnapshot(t, p)
	preview, err := PreviewRestore(p, before.Version, id)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Total != 2 || preview.WorldChanged || !preview.WorldPresent {
		t.Fatalf("wrong preview: %+v", preview)
	}
	found := false
	for _, d := range preview.Differences {
		if d.Path == "save.credits" && d.Before == "250000" && d.After == "100" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing credit difference: %+v", preview.Differences)
	}
	after := mustSnapshot(t, p)
	if !bytes.Equal(after.Save, before.Save) || !bytes.Equal(after.World, world) || len(listBackups(p)) != 1 {
		t.Fatal("preview wrote files")
	}
	if _, err := PreviewRestore(p, current.Version, id); err == nil {
		t.Fatal("stale preview accepted")
	}
	if _, err := PreviewRestore(p, after.Version, "../"+id); err == nil {
		t.Fatal("unsafe backup ID accepted")
	}
	mustWrite(t, filepath.Join(filepath.Dir(p), backupDir, id), []byte("broken zip"))
	if _, err := PreviewRestore(p, after.Version, id); err == nil {
		t.Fatal("corrupt backup preview accepted")
	}
}

func TestRestorePreviewIncludesUneditableFieldsAndWorldRemoval(t *testing.T) {
	p, _, _ := fixture(t)
	old := mustSnapshot(t, p)
	old.World = nil
	old.Doc.Root["world"] = json.RawMessage(`0`)
	old.Doc.Save["future"] = json.RawMessage(`{"precise":null}`)
	var err error
	old.Doc.Root["save"], _ = json.Marshal(old.Doc.Save)
	old.Save, err = json.Marshal(old.Doc.Root)
	if err != nil {
		t.Fatal(err)
	}
	id, err := makeBackup(p, old)
	if err != nil {
		t.Fatal(err)
	}
	current := mustSnapshot(t, p)
	preview, err := PreviewRestore(p, current.Version, id)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.WorldChanged || preview.WorldPresent {
		t.Fatalf("wrong world summary: %+v", preview)
	}
	found := false
	for _, d := range preview.Differences {
		if d.Path == "save.future.precise" && d.Technical && d.After == "null" {
			found = true
		}
	}
	if !found {
		t.Fatalf("uneditable difference missing: %+v", preview.Differences)
	}
	if _, err := os.Stat(pairedWorld(p)); err != nil {
		t.Fatal("preview removed world")
	}
}

func TestRestorePreviewNamesCurrentBuildControls(t *testing.T) {
	p, _, _ := fixture(t)
	d := currentBuildDocument(t)
	d.Root["save"], _ = json.Marshal(d.Save)
	raw, _ := json.Marshal(d.Root)
	mustWrite(t, p, raw)
	before := mustSnapshot(t, p)
	id, err := WriteSlot(p, before.Version, []Change{{"chargeUps.auto", json.RawMessage(`2`)}, {"slots.2", json.RawMessage(`null`)}, {"guns.0.mode", json.RawMessage(`"follow"`)}}, "")
	if err != nil {
		t.Fatal(err)
	}
	current := mustSnapshot(t, p)
	preview, err := PreviewRestore(p, current.Version, id)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]RestoreDifference{}
	for _, diff := range preview.Differences {
		found[diff.Path] = diff
	}
	for path, want := range map[string][2]string{"save.chargeUps.auto": {"Purchased, off", "Not purchased"}, "save.slots.2": {"Empty mount", "Orbital strike"}, "save.gunAuto": {"Unknown index 99", "Mount 1, Unknown index 99"}} {
		diff, ok := found[path]
		if !ok || diff.Before != want[0] || diff.After != want[1] || diff.Technical {
			t.Fatalf("wrong preview for %s: %+v", path, diff)
		}
	}
}
