package editor

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// All test data is invented. Never check a player's saves into the repository.
func syntheticSave() []byte {
	return []byte(`{"v":1,"writer":2,"at":1000,"account":"synthetic","world":42,"unknown":900719925474099312345,"save":{"version":1,"rev":7,"name":"Test campaign","credits":100,"day":3,"year":1,"bank":[0,0,0,0,0,1.23456789012345,2,3,4,5,6,7,8,0,9,10,11],"skills":{"air":2,"cargo":17,"unrecognized":9007199254740995},"toolUps":{"power":2,"rate":3,"radius":4},"chargeUps":{"blast":2,"boost":{"mystery":1}},"tools":["pickaxe","drill","future_tool"],"tool":"drill","toolsHad":["pickaxe","drill"],"toolsAway":[],"slots":["turret","future_module"],"stored":{"turret":1},"gravity":true,"future":{"precise":1.234567890123456789}},"ach":["synthetic-achievement"],"progress":{"a":9}}`)
}

func syntheticWorld() []byte {
	h := []byte(`{"stamp":42,"n":2,"seed":1337,"totalVol":8,"bodies":[],"sizes":[3,2]}`)
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, uint32(len(h)))
	b = append(b, h...)
	b = append(b, 1, 2, 3, 4, 5)
	return []byte(base64.StdEncoding.EncodeToString(b))
}
func fixture(t *testing.T) (string, []byte, []byte) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "save.json")
	s, w := syntheticSave(), syntheticWorld()
	mustWrite(t, p, s)
	mustWrite(t, pairedWorld(p), w)
	return p, s, w
}
func mustWrite(t *testing.T, p string, b []byte) {
	t.Helper()
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
}
func mustSnapshot(t *testing.T, p string) *Snapshot {
	t.Helper()
	s, e := readSnapshot(p)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func TestEditPreservesOpaqueValuesAndWorld(t *testing.T) {
	p, original, world := fixture(t)
	snap := mustSnapshot(t, p)
	id, e := WriteSlot(p, snap.Version, []Change{{"credits", json.RawMessage(`250000`)}, {"bank.5", json.RawMessage(`0.125`)}}, "")
	if e != nil {
		t.Fatal(e)
	}
	got := mustSnapshot(t, p)
	if string(got.Doc.Save["credits"]) != "250000" {
		t.Fatal("credits not applied")
	}
	if !bytes.Equal(got.World, world) {
		t.Fatal("world changed")
	}
	before, _ := Parse(original)
	for k, v := range before.Root {
		if k != "at" && k != "save" && !bytes.Equal(v, got.Doc.Root[k]) {
			t.Fatalf("wrapper field %s changed", k)
		}
	}
	for k, v := range before.Save {
		if k != "credits" && k != "bank" && !bytes.Equal(v, got.Doc.Save[k]) {
			t.Fatalf("save field %s changed", k)
		}
	}
	at, _ := number(got.Doc.Root["at"])
	if at < float64(time.Now().UnixMilli()+590000) {
		t.Fatal("timestamp not advanced")
	}
	b, e := readBackup(p, id)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(b.Save, original) || !bytes.Equal(b.World, world) {
		t.Fatal("backup differs from original")
	}
}

func TestConflictAndInvalidEditsLeaveOriginalUntouched(t *testing.T) {
	tests := []struct {
		name    string
		changes []Change
		modify  func(string)
	}{
		{"unknown", []Change{{"day", json.RawMessage(`99`)}}, nil},
		{"negative", []Change{{"credits", json.RawMessage(`-1`)}}, nil},
		{"fractional upgrade", []Change{{"skills.air", json.RawMessage(`1.5`)}}, nil},
		{"null switch", []Change{{"gravity", json.RawMessage(`null`)}}, nil},
		{"null name", []Change{{"name", json.RawMessage(`null`)}}, nil},
		{"non-string mount", []Change{{"slots.0", json.RawMessage(`true`)}}, nil},
		{"invented empty mount", []Change{{"slots.0", json.RawMessage(`""`)}}, nil},
		{"no pickaxe", []Change{{"tools", json.RawMessage(`["drill"]`)}}, nil},
		{"duplicate", []Change{{"credits", json.RawMessage(`1`)}, {"credits", json.RawMessage(`2`)}}, nil},
		{"save conflict", []Change{{"credits", json.RawMessage(`1`)}}, func(p string) { b, _ := os.ReadFile(p); mustWrite(t, p, append(b, ' ')) }},
		{"world conflict", []Change{{"credits", json.RawMessage(`1`)}}, func(p string) { b, _ := os.ReadFile(pairedWorld(p)); mustWrite(t, pairedWorld(p), append(b, '\n')) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, _, _ := fixture(t)
			snap := mustSnapshot(t, p)
			if tt.modify != nil {
				tt.modify(p)
			}
			before, _ := os.ReadFile(p)
			if _, e := WriteSlot(p, snap.Version, tt.changes, ""); e == nil {
				t.Fatal("expected rejection")
			}
			after, _ := os.ReadFile(p)
			if !bytes.Equal(before, after) {
				t.Fatal("original changed on rejection")
			}
		})
	}
}

func TestRestorePairAndBackupBeforeRestore(t *testing.T) {
	p, original, world := fixture(t)
	first := mustSnapshot(t, p)
	id, e := WriteSlot(p, first.Version, []Change{{"credits", json.RawMessage(`500`)}}, "")
	if e != nil {
		t.Fatal(e)
	}
	edited := mustSnapshot(t, p)
	restoredBackup, e := WriteSlot(p, edited.Version, nil, id)
	if e != nil {
		t.Fatal(e)
	}
	now := mustSnapshot(t, p)
	before, _ := Parse(original)
	if !bytes.Equal(now.Doc.Save["credits"], before.Save["credits"]) || !bytes.Equal(now.World, world) {
		t.Fatal("restore failed")
	}
	nowAt, _ := number(now.Doc.Root["at"])
	editedAt, _ := number(edited.Doc.Root["at"])
	if nowAt <= editedAt {
		t.Fatal("restore timestamp did not advance")
	}
	recovery, e := readBackup(p, restoredBackup)
	if e != nil || !bytes.Equal(recovery.Save, edited.Save) {
		t.Fatal("pre-restore backup missing")
	}
	if _, e = readBackup(p, "../../outside.zip"); e == nil {
		t.Fatal("backup traversal accepted")
	}
}

func TestToolsKeepUnknownHistoryAndActiveConsistent(t *testing.T) {
	d, _ := Parse(syntheticSave())
	if e := d.Apply([]Change{{"tools", json.RawMessage(`["pickaxe","laser","future_tool"]`)}}); e != nil {
		t.Fatal(e)
	}
	if string(d.Save["tool"]) != `"pickaxe"` {
		t.Fatal("active tool not repaired")
	}
	if !bytes.Contains(d.Save["toolsHad"], []byte("drill")) || !bytes.Contains(d.Save["toolsHad"], []byte("laser")) {
		t.Fatal("history lost")
	}
	d, _ = Parse(syntheticSave())
	if e := d.Apply([]Change{{"tool", json.RawMessage(`"laser"`)}}); e == nil {
		t.Fatal("unowned tool equipped")
	}
}

func TestParseRejectsAmbiguousAndUnsupported(t *testing.T) {
	for _, b := range []string{`null`, `{"save":null}`, `{"save":{"credits":1,"credits":2}}`, string(syntheticSave()) + `{}`, `{"save":{"credits":"2"}}`} {
		if _, e := Parse([]byte(b)); e == nil {
			t.Fatalf("accepted %s", b)
		}
	}
	d, e := Parse(bytes.Replace(syntheticSave(), []byte(`"rev":7`), []byte(`"rev":8`), 1))
	if e != nil {
		t.Fatal(e)
	}
	if d.Supported() {
		t.Fatal("unknown revision writable")
	}
	if e = d.Apply([]Change{{"credits", json.RawMessage(`2`)}}); e == nil {
		t.Fatal("unknown revision edited")
	}
}

func TestWorldAndLockProtection(t *testing.T) {
	p, original, _ := fixture(t)
	s := mustSnapshot(t, p)
	if s.Info.Error != "" || s.Info.Grid != 2 || s.Info.Chunks != 2 {
		t.Fatalf("world not read: %+v", s.Info)
	}
	if InspectWorld(s.World, json.RawMessage(`43`)).Error == "" {
		t.Fatal("mismatch accepted")
	}
	if InspectWorld([]byte("bad"), json.RawMessage(`42`)).Error == "" {
		t.Fatal("invalid world accepted")
	}
	if InspectWorld(nil, json.RawMessage(`42`)).Error == "" {
		t.Fatal("missing world accepted")
	}
	mustWrite(t, filepath.Join(filepath.Dir(p), ".no-asteroids-editor.lock"), nil)
	if _, e := WriteSlot(p, s.Version, []Change{{"credits", json.RawMessage(`2`)}}, ""); e == nil {
		t.Fatal("ignored lock")
	}
	b, _ := os.ReadFile(p)
	if !bytes.Equal(b, original) {
		t.Fatal("locked file modified")
	}
}

func TestDiscoveryMultipleAccountsAndSlots(t *testing.T) {
	root := t.TempDir()
	for _, account := range []string{"111", "222"} {
		dir := filepath.Join(root, "userdata", account, "5527800", "remote")
		if e := os.MkdirAll(dir, 0700); e != nil {
			t.Fatal(e)
		}
		for _, name := range []string{"save.json", "save-2.json", "save-5.json", "save-6.json", "save-backup.json"} {
			mustWrite(t, filepath.Join(dir, name), syntheticSave())
		}
	}
	slots, _ := Discover([]string{root, root})
	if len(slots) != 6 {
		t.Fatalf("expected 6 slots, got %d", len(slots))
	}
	for _, s := range slots {
		if s.Account != "111" && s.Account != "222" {
			t.Fatal("wrong account")
		}
		if s.Error != "" {
			t.Fatal(s.Error)
		}
	}
	for _, root := range []string{filepath.Join(root, "userdata"), filepath.Join(root, "userdata", "111"), filepath.Join(root, "userdata", "111", "5527800"), filepath.Join(root, "userdata", "111", "5527800", "remote"), slots[0].Path} {
		s, _ := Discover([]string{root})
		if len(s) == 0 {
			t.Fatalf("root not found: %s", root)
		}
	}
}

func TestHTTPAuthenticationAndWriteFlow(t *testing.T) {
	testHTTPAuthenticationAndWriteFlow(t, false)
}

func TestHTTPAuthenticationAndWriteFlowThroughPathAlias(t *testing.T) {
	testHTTPAuthenticationAndWriteFlow(t, true)
}

func testHTTPAuthenticationAndWriteFlow(t *testing.T, alias bool) {
	t.Helper()
	p, _, _ := fixture(t)
	if alias {
		link := filepath.Join(t.TempDir(), "save-folder-alias")
		if err := os.Symlink(filepath.Dir(p), link); err != nil {
			t.Skipf("directory links unavailable: %v", err)
		}
		p = filepath.Join(link, filepath.Base(p))
	}
	s := &Server{Host: "127.0.0.1:5555", Token: "test-token", Roots: []string{filepath.Dir(p)}}
	h := s.Handler()
	call := func(path, body, token, origin, host string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://"+host+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Editor-Token", token)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, v := range []struct{ token, origin, host string }{{"", "", s.Host}, {s.Token, "https://attacker.invalid", s.Host}, {s.Token, "", "attacker.invalid"}} {
		if call("/api/scan", "{}", v.token, v.origin, v.host).Code != 403 {
			t.Fatal("request protection failed")
		}
	}
	w := call("/api/scan", "{}", s.Token, "", s.Host)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var scan struct {
		Slots []Slot `json:"slots"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &scan); err != nil || len(scan.Slots) != 1 {
		t.Fatalf("expected one scanned slot: %s (decode error: %v)", w.Body.String(), err)
	}
	// IDs belong to discovery's canonical paths. Windows temporary directories
	// can resolve to a different spelling than the original fixture path.
	id := scan.Slots[0].ID
	w = call("/api/load", fmt.Sprintf(`{"id":%q}`, id), s.Token, "", s.Host)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	var loaded struct{ Version string }
	_ = json.Unmarshal(w.Body.Bytes(), &loaded)
	body := fmt.Sprintf(`{"id":%q,"version":%q,"changes":[{"path":"credits","value":321}],"confirmed":true}`, id, loaded.Version)
	w = call("/api/write", strings.Replace(body, `"confirmed":true`, `"confirmed":false`, 1), s.Token, "", s.Host)
	if w.Code == 200 {
		t.Fatal("write without closed-game confirmation")
	}
	w = call("/api/write", body, s.Token, "http://"+s.Host, s.Host)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	if string(mustSnapshot(t, p).Doc.Save["credits"]) != "321" {
		t.Fatal("HTTP write failed")
	}
	w = call("/api/write", body, s.Token, "", s.Host)
	if w.Code == 200 {
		t.Fatal("stale HTTP write accepted")
	}
}

// Optional private-file compatibility check. No sample is included in the source.
func TestProvidedSamples(t *testing.T) {
	dir := os.Getenv("NO_ASTEROIDS_SAMPLE_DIR")
	if dir == "" {
		t.Skip("no private sample directory")
	}
	for _, name := range []string{"save.json", "save-2.json"} {
		t.Run(name, func(t *testing.T) {
			b, e := ReadRegular(filepath.Join(dir, name), maxSaveBytes)
			if e != nil {
				t.Fatal(e)
			}
			d, e := Parse(b)
			if e != nil || !d.Supported() {
				t.Fatalf("sample format: %v", e)
			}
			world, e := ReadRegular(pairedWorld(filepath.Join(dir, name)), maxWorldBytes)
			if e != nil {
				t.Fatal(e)
			}
			if w := InspectWorld(world, d.Root["world"]); w.Error != "" {
				t.Fatal(w.Error)
			}
			p := filepath.Join(t.TempDir(), name)
			mustWrite(t, p, b)
			mustWrite(t, pairedWorld(p), world)
			s := mustSnapshot(t, p)
			id, e := WriteSlot(p, s.Version, []Change{{"credits", json.RawMessage(`123456`)}}, "")
			if e != nil {
				t.Fatal(e)
			}
			after := mustSnapshot(t, p)
			for k, v := range d.Save {
				if k != "credits" && !bytes.Equal(v, after.Doc.Save[k]) {
					t.Fatalf("field changed: %s", k)
				}
			}
			if !bytes.Equal(world, after.World) {
				t.Fatal("world changed")
			}
			if _, e = WriteSlot(p, after.Version, nil, id); e != nil {
				t.Fatal(e)
			}
			restored := mustSnapshot(t, p)
			if string(restored.Doc.Save["credits"]) != string(d.Save["credits"]) {
				t.Fatal("restore failed")
			}
		})
	}
}
