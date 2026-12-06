package editor

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var saveNameRE = regexp.MustCompile(`^save(?:-([2-5]))?\.json$`)

type Slot struct {
	ID        string         `json:"id"`
	Path      string         `json:"path"`
	Name      string         `json:"file"`
	WorldFile string         `json:"worldFile"`
	Account   string         `json:"account"`
	Summary   map[string]any `json:"summary,omitempty"`
	Error     string         `json:"error,omitempty"`
	Modified  time.Time      `json:"modified"`
}

func worldName(path string) string { return strings.TrimSuffix(filepath.Base(path), ".json") + ".b64" }
func pairedWorld(path string) string {
	return filepath.Join(filepath.Dir(path), strings.Replace(worldName(path), "save", "world", 1))
}
func pathID(path string) string { h := sha256.Sum256([]byte(path)); return hex.EncodeToString(h[:16]) }

func ReadRegular(path string, limit int64) ([]byte, error) {
	s, e := os.Lstat(path)
	if e != nil {
		return nil, e
	}
	if !s.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file, not a link", filepath.Base(path))
	}
	if s.Size() > limit {
		return nil, fmt.Errorf("%s exceeds the size limit", filepath.Base(path))
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return readBounded(f, limit)
}

func Discover(roots []string) ([]Slot, []string) {
	paths := map[string]bool{}
	warnings := []string{}
	for _, root := range roots {
		if strings.TrimSpace(root) == "" {
			continue
		}
		root = strings.Trim(strings.TrimSpace(root), `"`)
		abs, e := filepath.Abs(root)
		if e != nil {
			warnings = append(warnings, e.Error())
			continue
		}
		if _, e := os.Stat(abs); e != nil {
			if !os.IsNotExist(e) {
				warnings = append(warnings, e.Error())
			}
			continue
		}
		candidates := []string{abs}
		for _, pattern := range []string{"save*.json", "remote/save*.json", "5527800/remote/save*.json", "*/5527800/remote/save*.json", "userdata/*/5527800/remote/save*.json"} {
			matches, _ := filepath.Glob(filepath.Join(abs, filepath.FromSlash(pattern)))
			candidates = append(candidates, matches...)
		}
		for _, p := range candidates {
			if !saveNameRE.MatchString(filepath.Base(p)) {
				continue
			}
			resolved, e := filepath.EvalSymlinks(filepath.Dir(p))
			if e != nil {
				continue
			}
			paths[filepath.Join(resolved, filepath.Base(p))] = true
		}
	}
	out := []Slot{}
	for _, path := range sortedKeys(paths) {
		s := Slot{ID: pathID(path), Path: path, Name: filepath.Base(path), WorldFile: pairedWorld(path), Account: filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))}
		if info, err := os.Stat(path); err == nil {
			s.Modified = info.ModTime().UTC()
		}
		b, e := ReadRegular(path, maxSaveBytes)
		if e != nil {
			s.Error = e.Error()
		} else if d, e := Parse(b); e != nil {
			s.Error = e.Error()
		} else {
			s.Summary = d.Summary()
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Modified.Equal(out[j].Modified) {
			return out[i].Modified.After(out[j].Modified)
		}
		a, b := filepath.Dir(out[i].Path), filepath.Dir(out[j].Path)
		if a != b {
			return a < b
		}
		if out[i].Name == "save.json" {
			return true
		}
		if out[j].Name == "save.json" {
			return false
		}
		return out[i].Name < out[j].Name
	})
	return out, warnings
}
