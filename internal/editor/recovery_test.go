package editor

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBackupFailureDoesNotWrite(t *testing.T) {
	p, s, w := fixture(t)
	before := mustSnapshot(t, p)
	mustWrite(t, filepath.Join(filepath.Dir(p), backupDir), []byte("a file blocks the backup directory"))
	if _, e := WriteSlot(p, before.Version, []Change{{"credits", json.RawMessage(`2`)}}, ""); e == nil {
		t.Fatal("write proceeded without backup")
	}
	after := mustSnapshot(t, p)
	if !bytes.Equal(s, after.Save) || !bytes.Equal(w, after.World) {
		t.Fatal("files changed when backup failed")
	}
	leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(p), ".no-asteroids-write-*"))
	if len(leftovers) > 0 {
		t.Fatal("staging files left behind")
	}
}

func TestRestoreDifferentWorldAndRollbackOnSaveFailure(t *testing.T) {
	p, _, originalWorld := fixture(t)
	first := mustSnapshot(t, p)
	id, e := WriteSlot(p, first.Version, []Change{{"credits", json.RawMessage(`500`)}}, "")
	if e != nil {
		t.Fatal(e)
	}
	// A later game's world differs, while still having a structurally valid container.
	b, _ := base64.StdEncoding.DecodeString(string(originalWorld))
	b[len(b)-1] = 9
	laterWorld := []byte(base64.StdEncoding.EncodeToString(b))
	mustWrite(t, pairedWorld(p), laterWorld)
	later := mustSnapshot(t, p)
	forced := func(from, to string) error {
		if to == p {
			return errors.New("simulated replacement failure")
		}
		return replaceFile(from, to)
	}
	if _, e = writeSlot(p, later.Version, nil, id, forced); e == nil {
		t.Fatal("expected replacement failure")
	}
	afterFailure := mustSnapshot(t, p)
	if !bytes.Equal(afterFailure.Save, later.Save) || !bytes.Equal(afterFailure.World, laterWorld) {
		t.Fatal("rollback failed to retain the current pair")
	}
	if _, e = WriteSlot(p, later.Version, nil, id); e != nil {
		t.Fatal(e)
	}
	afterRestore := mustSnapshot(t, p)
	if !bytes.Equal(afterRestore.World, originalWorld) {
		t.Fatal("restoration did not restore the older world")
	}
}

func TestCorruptBackupIsRejected(t *testing.T) {
	p, _, _ := fixture(t)
	s := mustSnapshot(t, p)
	id, e := WriteSlot(p, s.Version, []Change{{"credits", json.RawMessage(`500`)}}, "")
	if e != nil {
		t.Fatal(e)
	}
	backupPath := filepath.Join(filepath.Dir(p), backupDir, id)
	b, e := os.ReadFile(backupPath)
	if e != nil {
		t.Fatal(e)
	}
	// Stored ZIP entries make it possible to mutate the original bytes directly.
	b = bytes.Replace(b, []byte(`"credits":100`), []byte(`"credits":999`), 1)
	mustWrite(t, backupPath, b)
	current := mustSnapshot(t, p)
	if _, e = WriteSlot(p, current.Version, nil, id); e == nil {
		t.Fatal("corrupt archive restored")
	}
	after := mustSnapshot(t, p)
	if !bytes.Equal(current.Save, after.Save) || !bytes.Equal(current.World, after.World) {
		t.Fatal("corrupt restore changed files")
	}
}

func TestUnsupportedRevisionCannotRestore(t *testing.T) {
	p, _, _ := fixture(t)
	s := mustSnapshot(t, p)
	id, e := WriteSlot(p, s.Version, []Change{{"credits", json.RawMessage(`500`)}}, "")
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	b = bytes.Replace(b, []byte(`"rev":7`), []byte(`"rev":8`), 1)
	mustWrite(t, p, b)
	current := mustSnapshot(t, p)
	if _, e = WriteSlot(p, current.Version, nil, id); e == nil {
		t.Fatal("unsupported revision was rewritten by restore")
	}
}
