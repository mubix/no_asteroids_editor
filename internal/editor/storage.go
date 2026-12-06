package editor

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

const backupDir = ".no-asteroids-editor-backups"

var backupRE = regexp.MustCompile(`^\d{8}T\d{6}\.\d{9}Z-[a-f0-9]{12}\.zip$`)

type Snapshot struct {
	Save    []byte
	World   []byte
	Version string
	Doc     *Document
	Info    WorldInfo
}
type Backup struct {
	ID      string         `json:"id"`
	Created string         `json:"created"`
	Bytes   int64          `json:"bytes"`
	Summary map[string]any `json:"summary,omitempty"`
}
type Manifest struct {
	Save     string         `json:"save"`
	World    string         `json:"world,omitempty"`
	SaveSHA  string         `json:"saveSHA256"`
	WorldSHA string         `json:"worldSHA256,omitempty"`
	Created  string         `json:"created"`
	Summary  map[string]any `json:"summary,omitempty"`
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("file exceeds size limit")
	}
	return b, e
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func readSnapshot(path string) (*Snapshot, error) {
	b, e := ReadRegular(path, maxSaveBytes)
	if e != nil {
		return nil, e
	}
	d, e := Parse(b)
	if e != nil {
		return nil, e
	}
	w, e := ReadRegular(pairedWorld(path), maxWorldBytes)
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	return &Snapshot{b, w, digest([]byte(digest(b) + ":" + digest(w))), d, InspectSaveWorld(w, d)}, nil
}

func ensureBackupDir(path string) (string, error) {
	dir := filepath.Join(filepath.Dir(path), backupDir)
	if e := os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
		return "", e
	}
	s, e := os.Lstat(dir)
	if e != nil {
		return "", e
	}
	if !s.IsDir() || s.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("backup folder must be a real directory")
	}
	return dir, nil
}

func makeBackup(path string, s *Snapshot) (string, error) {
	// The write path may already have applied edits to s.Doc; metadata must
	// describe the original bytes stored in this archive.
	original, e := Parse(s.Save)
	if e != nil {
		return "", e
	}
	dir, e := ensureBackupDir(path)
	if e != nil {
		return "", e
	}
	var random [6]byte
	if _, e = rand.Read(random[:]); e != nil {
		return "", e
	}
	now := time.Now().UTC()
	id := now.Format("20060102T150405.000000000Z") + "-" + hex.EncodeToString(random[:]) + ".zip"
	full := filepath.Join(dir, id)
	f, e := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(full)
		}
	}()
	z := zip.NewWriter(f)
	m := Manifest{Save: filepath.Base(path), SaveSHA: digest(s.Save), Created: now.Format(time.RFC3339Nano), Summary: original.Summary()}
	if len(s.World) > 0 {
		m.World = filepath.Base(pairedWorld(path))
		m.WorldSHA = digest(s.World)
	}
	write := func(name string, b []byte) error {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0600)
		w, e := z.CreateHeader(h)
		if e != nil {
			return e
		}
		_, e = w.Write(b)
		return e
	}
	mb, _ := json.MarshalIndent(m, "", "  ")
	for _, v := range []struct {
		name string
		data []byte
	}{{"manifest.json", mb}, {m.Save, s.Save}, {m.World, s.World}} {
		if v.name != "" {
			if e = write(v.name, v.data); e != nil {
				_ = z.Close()
				return "", e
			}
		}
	}
	if e = z.Close(); e != nil {
		return "", e
	}
	if e = f.Sync(); e != nil {
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	ok = true
	return id, nil
}

func readBackup(path, id string) (*Snapshot, error) {
	if !backupRE.MatchString(id) {
		return nil, errors.New("invalid backup ID")
	}
	dir := filepath.Join(filepath.Dir(path), backupDir)
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("backup directory is missing or is a link")
	}
	b, e := ReadRegular(filepath.Join(dir, id), maxSaveBytes+maxWorldBytes+65536)
	if e != nil {
		return nil, e
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return nil, e
	}
	if len(z.File) < 2 || len(z.File) > 3 {
		return nil, errors.New("invalid backup contents")
	}
	files := map[string][]byte{}
	for _, f := range z.File {
		limit := int64(maxWorldBytes)
		switch f.Name {
		case "manifest.json":
			limit = 8192
		case filepath.Base(path):
			limit = maxSaveBytes
		case filepath.Base(pairedWorld(path)):
		default:
			return nil, errors.New("backup belongs to a different slot or has unexpected entries")
		}
		if files[f.Name] != nil || !f.Mode().IsRegular() {
			return nil, errors.New("duplicate or non-regular backup entry")
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		data, e := readBounded(r, limit)
		_ = r.Close()
		if e != nil {
			return nil, e
		}
		files[f.Name] = data
	}
	var m Manifest
	if json.Unmarshal(files["manifest.json"], &m) != nil || m.Save != filepath.Base(path) || (m.World != "" && m.World != filepath.Base(pairedWorld(path))) {
		return nil, errors.New("invalid backup manifest")
	}
	s, w := files[m.Save], files[m.World]
	if s == nil || digest(s) != m.SaveSHA || (m.World != "" && (w == nil || digest(w) != m.WorldSHA)) {
		return nil, errors.New("backup checksum mismatch")
	}
	if (m.World == "" && len(files) != 2) || (m.World != "" && len(files) != 3) {
		return nil, errors.New("backup manifest does not match its files")
	}
	d, e := Parse(s)
	if e != nil {
		return nil, e
	}
	info := InspectSaveWorld(w, d)
	if info.Error != "" {
		return nil, errors.New(info.Error)
	}
	return &Snapshot{Save: s, World: w, Doc: d, Info: info}, nil
}

func listBackups(path string) []Backup {
	out := []Backup{}
	dir := filepath.Join(filepath.Dir(path), backupDir)
	if st, e := os.Lstat(dir); e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return out
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		if !backupRE.MatchString(entry.Name()) {
			continue
		}
		info, e := entry.Info()
		if e != nil || !info.Mode().IsRegular() {
			continue
		}
		// Inspect only the small manifest when listing; verify all bytes on restore.
		z, e := zip.OpenReader(filepath.Join(dir, entry.Name()))
		if e != nil {
			continue
		}
		for _, f := range z.File {
			if f.Name == "manifest.json" {
				r, e := f.Open()
				if e == nil {
					b, e := readBounded(r, 8192)
					_ = r.Close()
					var m Manifest
					if e == nil && json.Unmarshal(b, &m) == nil && m.Save == filepath.Base(path) {
						out = append(out, Backup{ID: entry.Name(), Created: m.Created, Bytes: info.Size(), Summary: m.Summary})
					}
				}
				break
			}
		}
		_ = z.Close()
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

func stage(path string, data []byte) (string, error) {
	f, e := os.CreateTemp(filepath.Dir(path), ".no-asteroids-write-*")
	if e != nil {
		return "", e
	}
	name := f.Name()
	ok := false
	defer func() {
		_ = f.Close()
		if !ok {
			_ = os.Remove(name)
		}
	}()
	if _, e = f.Write(data); e != nil {
		return "", e
	}
	if e = f.Sync(); e != nil {
		return "", e
	}
	if e = f.Close(); e != nil {
		return "", e
	}
	ok = true
	return name, nil
}

// Serialize editor instances and require the exact save AND world originally reviewed.
func WriteSlot(path, version string, changes []Change, restore string) (string, error) {
	return writeSlot(path, version, changes, restore, replaceFile)
}

func writeSlot(path, version string, changes []Change, restore string, replace func(string, string) error) (string, error) {
	lock := filepath.Join(filepath.Dir(path), ".no-asteroids-editor.lock")
	f, e := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", errors.New("save folder is locked or not writable; close other editor instances and check folder permissions")
	}
	_ = f.Close()
	defer os.Remove(lock)
	current, e := readSnapshot(path)
	if e != nil {
		return "", e
	}
	if current.Version != version {
		return "", errors.New("save or world changed on disk; reload the slot before writing")
	}
	if !current.Doc.Supported() {
		return "", errors.New("this save revision is read-only; use a compatible editor")
	}
	target := current
	if restore != "" {
		target, e = readBackup(path, restore)
		if e != nil {
			return "", e
		}
		if !target.Doc.Supported() {
			return "", errors.New("this backup has an unsupported save revision")
		}
	} else {
		if current.Info.Error != "" {
			return "", errors.New(current.Info.Error)
		}
		if e = current.Doc.Apply(changes); e != nil {
			return "", e
		}
	}
	// A restored save also needs to be newer than the current local/cloud copy.
	if restore != "" {
		old, e := number(current.Doc.Root["at"])
		back, e2 := number(target.Doc.Root["at"])
		if e != nil || e2 != nil {
			return "", errors.New("invalid restore timestamp")
		}
		if old > back {
			target.Doc.Root["at"] = current.Doc.Root["at"]
		}
	}
	data, e := target.Doc.Encode(time.Now())
	if e != nil {
		return "", e
	}
	staged, e := stage(path, data)
	if e != nil {
		return "", e
	}
	defer os.Remove(staged)
	worldTemp := ""
	if restore != "" && len(target.World) > 0 {
		worldTemp, e = stage(pairedWorld(path), target.World)
		if e != nil {
			return "", e
		}
		defer os.Remove(worldTemp)
	}
	id, e := makeBackup(path, current)
	if e != nil {
		return "", fmt.Errorf("backup failed; save untouched: %w", e)
	}
	fresh, e := readSnapshot(path)
	if e != nil || fresh.Version != version {
		return "", fmt.Errorf("files changed during backup; save untouched (backup %s)", id)
	}
	// Restore the world first. If replacing the save fails, roll the world back.
	worldChanged := false
	if restore != "" {
		if worldTemp != "" {
			e = replace(worldTemp, pairedWorld(path))
		} else if len(current.World) > 0 {
			e = os.Remove(pairedWorld(path))
		}
		if e != nil {
			return "", fmt.Errorf("could not restore world; backup %s: %w", id, e)
		}
		worldChanged = true
	}
	if e = replace(staged, path); e != nil {
		if worldChanged {
			var rollback error
			if len(current.World) == 0 {
				rollback = os.Remove(pairedWorld(path))
				if os.IsNotExist(rollback) {
					rollback = nil
				}
			} else {
				var t string
				t, rollback = stage(pairedWorld(path), current.World)
				if rollback == nil {
					rollback = replace(t, pairedWorld(path))
					_ = os.Remove(t)
				}
			}
			if rollback != nil {
				return "", fmt.Errorf("restore interrupted; restore the pair manually from backup %s (rollback failed: %v)", id, rollback)
			}
		}
		return "", fmt.Errorf("save replacement failed; original retained, backup %s: %w", id, e)
	}
	return id, nil
}
