package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

const maxSaveBytes = 32 << 20

type Document struct {
	Root map[string]json.RawMessage
	Save map[string]json.RawMessage
}

type Change struct {
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value"`
}

// Reject duplicate keys rather than silently choosing one interpretation of a save.
func uniqueJSON(d *json.Decoder, depth int) error {
	if depth > 128 {
		return errors.New("JSON is nested too deeply")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	if delim, ok := t.(json.Delim); ok {
		seen := map[string]bool{}
		for d.More() {
			if delim == '{' {
				k, e := d.Token()
				if e != nil {
					return e
				}
				s, ok := k.(string)
				if !ok || seen[s] {
					return errors.New("invalid or duplicate JSON key")
				}
				seen[s] = true
			}
			if err := uniqueJSON(d, depth+1); err != nil {
				return err
			}
		}
		_, err = d.Token()
	}
	return err
}

func Parse(data []byte) (*Document, error) {
	if len(data) > maxSaveBytes {
		return nil, errors.New("save exceeds the 32 MiB limit")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := uniqueJSON(d, 0); err != nil {
		return nil, fmt.Errorf("invalid save JSON: %w", err)
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after JSON")
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil || root == nil {
		return nil, errors.New("expected a Steam save JSON object")
	}
	var save map[string]json.RawMessage
	if err := json.Unmarshal(root["save"], &save); err != nil || save == nil {
		return nil, errors.New("this is not an occupied Steam save slot (save object missing)")
	}
	if _, err := number(save["credits"]); err != nil {
		return nil, errors.New("save has no numeric credits field")
	}
	return &Document{Root: root, Save: save}, nil
}

func number(raw json.RawMessage) (float64, error) {
	var n json.Number
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) || raw[0] == '"' {
		return 0, errors.New("expected a number")
	}
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, err
	}
	f, err := n.Float64()
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, errors.New("expected a finite number")
	}
	return f, nil
}

func (d *Document) Supported() bool {
	v, e := number(d.Root["v"])
	rev, e2 := number(d.Save["rev"])
	ver, e3 := number(d.Save["version"])
	return e == nil && e2 == nil && e3 == nil && v == 1 && rev == 7 && ver == 1
}

func get(raw json.RawMessage, parts []string) (json.RawMessage, bool) {
	if len(parts) == 0 {
		return raw, len(raw) > 0
	}
	if len(raw) == 0 {
		return nil, false
	}
	if raw[0] == '[' {
		var a []json.RawMessage
		if json.Unmarshal(raw, &a) != nil {
			return nil, false
		}
		i, e := strconv.Atoi(parts[0])
		if e != nil || i < 0 || i >= len(a) {
			return nil, false
		}
		return get(a[i], parts[1:])
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return nil, false
	}
	return get(m[parts[0]], parts[1:])
}

func put(raw json.RawMessage, parts []string, value json.RawMessage) (json.RawMessage, error) {
	if len(parts) == 0 {
		return value, nil
	}
	if len(raw) == 0 {
		return nil, errors.New("field does not exist")
	}
	if raw[0] == '[' {
		var a []json.RawMessage
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, err
		}
		i, e := strconv.Atoi(parts[0])
		if e != nil || i < 0 || i >= len(a) {
			return nil, errors.New("invalid array index")
		}
		a[i], e = put(a[i], parts[1:], value)
		if e != nil {
			return nil, e
		}
		return json.Marshal(a)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	v, e := put(m[parts[0]], parts[1:], value)
	if e != nil {
		return nil, e
	}
	m[parts[0]] = v
	return json.Marshal(m)
}

func (d *Document) Value(path string) (json.RawMessage, bool) {
	p := strings.Split(path, ".")
	return get(d.Save[p[0]], p[1:])
}

func (d *Document) set(path string, value json.RawMessage) error {
	p := strings.Split(path, ".")
	v, e := put(d.Save[p[0]], p[1:], value)
	if e == nil {
		d.Save[p[0]] = v
	}
	return e
}

func (d *Document) Apply(changes []Change) error {
	// Compound edits are transactional in memory as well as on disk.
	copySave := make(map[string]json.RawMessage, len(d.Save))
	for k, v := range d.Save {
		copySave[k] = v
	}
	candidate := &Document{Root: d.Root, Save: copySave}
	if err := candidate.apply(changes); err != nil {
		return err
	}
	d.Save = candidate.Save
	return nil
}

func (d *Document) apply(changes []Change) error {
	if !d.Supported() {
		return errors.New("editing requires save version 1, revision 7, wrapper v1")
	}
	if len(changes) == 0 || len(changes) > 512 {
		return errors.New("provide between 1 and 512 changes")
	}
	if err := d.validatePrerequisites(changes); err != nil {
		return err
	}
	fields := map[string]Field{}
	for _, f := range d.Fields() {
		fields[f.Path] = f
	}
	// Capacity is checked against the proposed Stock level, independent of
	// change order. Untouched carried counts are never silently clamped.
	stock := d.stockLevel()
	for _, c := range changes {
		if c.Path == "chargeUps.stock" {
			n, err := number(c.Value)
			if err != nil || n < 0 || n > chargeMaxLevels["stock"] || n != math.Trunc(n) {
				return errors.New("Charge stock must be a whole number from 0 to 6")
			}
			stock = n
		}
	}
	seen := map[string]bool{}
	gunChanges := []Change{}
	mountChanges := []int{}
	for _, c := range changes {
		f, ok := fields[c.Path]
		if !ok || f.ReadOnly || seen[c.Path] {
			return fmt.Errorf("unsupported or duplicate field: %s", c.Path)
		}
		seen[c.Path] = true
		if !json.Valid(c.Value) {
			return fmt.Errorf("invalid value for %s", c.Path)
		}
		switch f.Kind {
		case "enum":
			n, err := number(c.Value)
			if err != nil || n != math.Trunc(n) || !contains(f.Options, strconv.FormatFloat(n, 'f', -1, 64)) {
				return fmt.Errorf("invalid choice for %s", f.Label)
			}
		case "mount":
			if string(c.Value) != "null" {
				var id string
				if len(c.Value) == 0 || c.Value[0] != '"' || json.Unmarshal(c.Value, &id) != nil || id == "" || !contains(f.Options, id) {
					return fmt.Errorf("invalid module for %s", f.Label)
				}
			}
		case "drones", "drone-switches":
			original, _ := d.Value(c.Path)
			updated, err := editDroneList(original, c.Value)
			if err != nil {
				return err
			}
			c.Value = updated
		case "asteroids":
			original, _ := d.Value(c.Path)
			updated, err := editClearedAsteroids(original, c.Value)
			if err != nil {
				return err
			}
			c.Value = updated
		case "number", "range":
			if f.StockStep > 0 {
				multiplier, _ := d.chargeCapacity()
				f.Max = math.Round((f.BaseMax + f.StockStep*stock) * multiplier)
			}
			n, e := number(c.Value)
			if e != nil || n < f.Min || n > f.Max || (f.Step == 1 && n != math.Trunc(n)) {
				return fmt.Errorf("%s must be a number from %g to %g (step %g)", f.Label, f.Min, f.Max, f.Step)
			}
		case "text":
			var s string
			if len(c.Value) == 0 || c.Value[0] != '"' || json.Unmarshal(c.Value, &s) != nil || len([]rune(s)) > 32 || strings.IndexFunc(s, func(r rune) bool { return r < 32 }) >= 0 {
				return errors.New("save name must be at most 32 characters without control characters")
			}
		case "bool":
			var b bool
			if bytes.Equal(c.Value, []byte("null")) || json.Unmarshal(c.Value, &b) != nil {
				return errors.New("expected true or false")
			}
		case "select":
			var s string
			if len(c.Value) == 0 || c.Value[0] != '"' || json.Unmarshal(c.Value, &s) != nil || !contains(f.Options, s) {
				return fmt.Errorf("invalid choice for %s", f.Label)
			}
		case "tools":
			var a []string
			if json.Unmarshal(c.Value, &a) != nil || len(a) == 0 || len(a) > 64 || !contains(a, "pickaxe") {
				return errors.New("keep at least the pickaxe")
			}
			var orig []string
			_ = json.Unmarshal(d.Save["tools"], &orig)
			allowed := append(append([]string{}, toolIDs...), orig...)
			dups := map[string]bool{}
			for _, id := range a {
				if !contains(allowed, id) || dups[id] {
					return errors.New("invalid or duplicate tool ID")
				}
				dups[id] = true
			}
		}
		if _, _, ok := gunPath(c.Path); ok {
			gunChanges = append(gunChanges, c)
			continue
		}
		if strings.HasPrefix(c.Path, "slots.") {
			old, _ := d.Value(c.Path)
			if !bytes.Equal(old, c.Value) {
				idx, _ := strconv.Atoi(strings.TrimPrefix(c.Path, "slots."))
				mountChanges = append(mountChanges, idx)
			}
		}
		if err := d.set(c.Path, c.Value); err != nil {
			return err
		}
	}
	if err := d.applyGunChanges(gunChanges, mountChanges); err != nil {
		return err
	}
	// Ownership and the active tool must agree; history only grows on unlock.
	if seen["tools"] || seen["tool"] {
		var owned, had, away []string
		var active string
		_ = json.Unmarshal(d.Save["tools"], &owned)
		_ = json.Unmarshal(d.Save["toolsHad"], &had)
		_ = json.Unmarshal(d.Save["toolsAway"], &away)
		_ = json.Unmarshal(d.Save["tool"], &active)
		if !contains(owned, active) || contains(away, active) {
			if seen["tool"] {
				return errors.New("the active tool must be owned and not away")
			}
			if contains(away, "pickaxe") {
				return errors.New("pickaxe is away; choose another owned, available tool")
			}
			d.Save["tool"] = json.RawMessage(`"pickaxe"`)
		}
		if seen["tools"] && d.Save["toolsHad"] != nil {
			for _, id := range owned {
				if !contains(had, id) {
					had = append(had, id)
				}
			}
			d.Save["toolsHad"], _ = json.Marshal(had)
		}
	}
	return nil
}

func contains(a []string, s string) bool {
	for _, v := range a {
		if s == v {
			return true
		}
	}
	return false
}

func (d *Document) Encode(now time.Time) ([]byte, error) {
	old, e := number(d.Root["at"])
	if e != nil || old < 0 || old > 9007199254140991 {
		return nil, errors.New("invalid save timestamp")
	}
	stamp := max(now.UnixMilli()+600000, int64(old)+1)
	d.Root["at"] = json.RawMessage(strconv.FormatInt(stamp, 10))
	d.Root["save"], e = json.Marshal(d.Save)
	if e != nil {
		return nil, e
	}
	return json.Marshal(d.Root)
}

func (d *Document) Summary() map[string]any {
	s := map[string]any{}
	for _, k := range []string{"name", "day", "year", "credits", "rev", "hard", "relaxed", "sandbox", "ownBuilds"} {
		if v, ok := d.Save[k]; ok {
			s[k] = v
		}
	}
	return s
}

func sortedKeys[V any](m map[string]V) []string {
	a := make([]string, 0, len(m))
	for k := range m {
		a = append(a, k)
	}
	sort.Strings(a)
	return a
}
