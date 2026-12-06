package editor

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func asteroidDocument(t *testing.T) *Document {
	t.Helper()
	d, err := Parse(syntheticSave())
	if err != nil {
		t.Fatal(err)
	}
	d.Save["post"] = json.RawMessage(`{"cleared":["duck","workshop:example"],"done":3,"rock":{"shape":"bone","seed":90071992547409931},"offers":[{"id":99,"shape":"cat"}],"paid":123,"future":{"precise":1.234567890123456789}}`)
	d.Save["clearedPast"] = json.RawMessage(`["smiley"]`)
	return d
}

func asteroidField(d *Document) (Field, bool) {
	for _, field := range d.Fields() {
		if field.Path == "post.cleared" {
			return field, true
		}
	}
	return Field{}, false
}

func TestAsteroidCatalogAndOptionalField(t *testing.T) {
	f, ok := asteroidField(asteroidDocument(t))
	if !ok || f.Kind != "asteroids" || len(f.Options) != 18 || len(f.Labels) != 18 {
		t.Fatalf("incomplete asteroid field: %+v", f)
	}
	for _, id := range f.Options {
		if f.Labels[id] == "" {
			t.Fatalf("missing display name: %s", id)
		}
	}
	if f.Labels["mushroom"] != "Toadstool" || f.Labels["dice"] != "Die" || f.Labels["cat"] != "Kitty" || f.Labels["verybigguy"] != "Very Big Guy" {
		t.Fatal("display names must map to the saved IDs")
	}
	for _, raw := range []string{`null`, `{}`, `{"cleared":null}`, `{"cleared":{}}`, `{"cleared":[null]}`, `{"cleared":["duck","duck"]}`} {
		d := asteroidDocument(t)
		d.Save["post"] = json.RawMessage(raw)
		if _, ok := asteroidField(d); ok {
			t.Fatalf("unsupported postgame state exposed: %s", raw)
		}
		if err := d.Apply([]Change{{"post.cleared", json.RawMessage(`["duck"]`)}}); err == nil {
			t.Fatalf("unsupported postgame state created: %s", raw)
		}
	}
	d := asteroidDocument(t)
	delete(d.Save, "post")
	if _, ok := asteroidField(d); ok {
		t.Fatal("missing postgame state exposed")
	}
	d.Save["post"] = json.RawMessage(`{"cleared":[]}`)
	if _, ok := asteroidField(d); !ok {
		t.Fatal("valid empty completion list must be editable")
	}
}

func TestCompletedAsteroidEditsPreserveUnknownAndAdjacentState(t *testing.T) {
	d := asteroidDocument(t)
	var before map[string]json.RawMessage
	_ = json.Unmarshal(d.Save["post"], &before)
	if err := d.Apply([]Change{{"post.cleared", json.RawMessage(`["mushroom","ten"]`)}}); err != nil {
		t.Fatal(err)
	}
	raw, _ := d.Value("post.cleared")
	got, err := asteroidIDs(raw)
	if err != nil || !reflect.DeepEqual(got, []string{"workshop:example", "mushroom", "ten"}) {
		t.Fatalf("wrong completion list: %s", raw)
	}
	var after map[string]json.RawMessage
	_ = json.Unmarshal(d.Save["post"], &after)
	for key, value := range before {
		if key != "cleared" && !bytes.Equal(value, after[key]) {
			t.Fatalf("post.%s changed", key)
		}
	}
	if string(d.Save["clearedPast"]) != `["smiley"]` {
		t.Fatal("previous-year history changed")
	}
	if err := d.Apply([]Change{{"post.cleared", json.RawMessage(`[]`)}}); err != nil {
		t.Fatal(err)
	}
	raw, _ = d.Value("post.cleared")
	if string(raw) != `["workshop:example"]` {
		t.Fatalf("clear removed unknown ID: %s", raw)
	}
	known, _ := asteroidChoices()
	all, _ := json.Marshal(known)
	if err := d.Apply([]Change{{"post.cleared", all}}); err != nil {
		t.Fatal(err)
	}
	raw, _ = d.Value("post.cleared")
	got, _ = asteroidIDs(raw)
	if len(got) != 19 || got[0] != "workshop:example" {
		t.Fatal("mark all did not retain unknown IDs")
	}
	// A clear with no unrecognized IDs must serialize [] rather than null.
	d.Save["post"] = json.RawMessage(`{"cleared":["duck"]}`)
	if err := d.Apply([]Change{{"post.cleared", json.RawMessage(`[]`)}}); err != nil {
		t.Fatal(err)
	}
	raw, _ = d.Value("post.cleared")
	if string(raw) != `[]` {
		t.Fatalf("empty list encoded incorrectly: %s", raw)
	}
}

func TestCompletedAsteroidsRejectInvalidRequests(t *testing.T) {
	for _, value := range []string{`null`, `{}`, `"duck"`, `[1]`, `[null]`, `[""]`, `["duck","duck"]`, `["invented_asteroid"]`} {
		d := asteroidDocument(t)
		before := bytes.Clone(d.Save["post"])
		if err := d.Apply([]Change{{"post.cleared", json.RawMessage(value)}}); err == nil {
			t.Fatalf("accepted invalid completion list: %s", value)
		}
		if !bytes.Equal(before, d.Save["post"]) {
			t.Fatal("invalid request changed the postgame object")
		}
	}
}

func TestCompletedAsteroidsPairedWriteAndRestore(t *testing.T) {
	p, _, world := fixture(t)
	d := asteroidDocument(t)
	if err := d.set("post.rock.seed", json.RawMessage(`1337`)); err != nil {
		t.Fatal(err)
	}
	d.Root["save"], _ = json.Marshal(d.Save)
	original, _ := json.Marshal(d.Root)
	mustWrite(t, p, original)
	s := mustSnapshot(t, p)
	id, err := WriteSlot(p, s.Version, []Change{{"post.cleared", json.RawMessage(`["mushroom","verybigguy"]`)}}, "")
	if err != nil {
		t.Fatal(err)
	}
	updated := mustSnapshot(t, p)
	for key, value := range d.Save {
		if key != "post" && !bytes.Equal(value, updated.Doc.Save[key]) {
			t.Fatalf("unrelated save.%s changed", key)
		}
	}
	if !bytes.Equal(world, updated.World) {
		t.Fatal("world changed")
	}
	backup, err := readBackup(p, id)
	if err != nil || !bytes.Equal(backup.Save, original) {
		t.Fatal("original save not backed up")
	}
	if _, err := WriteSlot(p, updated.Version, nil, id); err != nil {
		t.Fatal(err)
	}
	restored := mustSnapshot(t, p)
	if !bytes.Equal(restored.Doc.Save["post"], d.Save["post"]) || !bytes.Equal(restored.World, world) {
		t.Fatal("completion history or world not restored")
	}
}
