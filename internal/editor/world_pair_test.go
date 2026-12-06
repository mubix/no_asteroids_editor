package editor

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestWorldSeedPairingAndCloudTransfers(t *testing.T) {
	for _, tc := range []struct {
		name, seed, post, inlineKey, inlineValue string
		blocked                                  bool
	}{
		{name: "legacy without seed"},
		{name: "matching campaign", seed: "1337"},
		{name: "different campaign", seed: "1338", blocked: true},
		{name: "invalid campaign seed", seed: "null", blocked: true},
		{name: "postgame overrides campaign", seed: "1338", post: `{"rock":{"seed":1337}}`},
		{name: "wrong postgame asteroid", seed: "1337", post: `{"rock":{"seed":42}}`, blocked: true},
		{name: "null postgame falls back", seed: "1337", post: `{"rock":{"seed":null}}`},
		{name: "inline timestamp", inlineKey: "inlineAt", inlineValue: "1000", blocked: true},
		{name: "inline world", inlineKey: "inlineWorld", inlineValue: `"synthetic-transfer"`, blocked: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, _ := fixture(t)
			d := mustSnapshot(t, p).Doc
			if tc.seed != "" {
				d.Save["seed"] = json.RawMessage(tc.seed)
			}
			if tc.post != "" {
				d.Save["post"] = json.RawMessage(tc.post)
			}
			if tc.inlineKey != "" {
				d.Root[tc.inlineKey] = json.RawMessage(tc.inlineValue)
			}
			d.Root["save"], _ = json.Marshal(d.Save)
			original, _ := json.Marshal(d.Root)
			mustWrite(t, p, original)
			snap := mustSnapshot(t, p)
			if (snap.Info.Error != "") != tc.blocked {
				t.Fatalf("wrong pairing result: %+v", snap.Info)
			}
			_, err := WriteSlot(p, snap.Version, []Change{{"credits", json.RawMessage(`999`)}}, "")
			if (err != nil) != tc.blocked {
				t.Fatalf("wrong write result: %v", err)
			}
			if tc.blocked {
				after, _ := os.ReadFile(p)
				if !bytes.Equal(original, after) || len(listBackups(p)) != 0 {
					t.Fatal("blocked save changed files")
				}
			}
		})
	}
	for _, stamp := range []string{"null", "-1", "0.5", "9007199254740992"} {
		if InspectWorld(nil, json.RawMessage(stamp)).Error == "" {
			t.Fatalf("invalid stamp %s accepted", stamp)
		}
	}
}

func TestStoredRockIsIndependentOfMineralsAndHistory(t *testing.T) {
	d := currentBuildDocument(t)
	d.Save["rock"] = json.RawMessage(`12.5`)
	bank := string(d.Save["bank"])
	if err := d.Apply([]Change{{"rock", json.RawMessage(`123.125`)}}); err != nil {
		t.Fatal(err)
	}
	if string(d.Save["rock"]) != "123.125" || string(d.Save["bank"]) != bank {
		t.Fatal("stored rock edit changed minerals")
	}
	if err := d.Apply([]Change{{"rock", json.RawMessage(`-1`)}}); err == nil {
		t.Fatal("negative rock accepted")
	}
}
