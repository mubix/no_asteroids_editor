package editor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type RestoreDifference struct {
	Path      string `json:"path"`
	Label     string `json:"label"`
	Before    string `json:"before"`
	After     string `json:"after"`
	Technical bool   `json:"technical"`
}
type RestorePreview struct {
	Summary      map[string]any      `json:"summary"`
	Differences  []RestoreDifference `json:"differences"`
	Total        int                 `json:"total"`
	WorldChanged bool                `json:"worldChanged"`
	WorldPresent bool                `json:"worldPresent"`
}
type absentPreviewValue struct{}

func PreviewRestore(path, version, backup string) (*RestorePreview, error) {
	current, err := readSnapshot(path)
	if err != nil {
		return nil, err
	}
	if current.Version != version {
		return nil, errors.New("save or world changed on disk; reload the slot before restoring")
	}
	target, err := readBackup(path, backup)
	if err != nil {
		return nil, err
	}
	if !target.Doc.Supported() {
		return nil, errors.New("this backup has an unsupported save revision")
	}
	result := &RestorePreview{Summary: target.Doc.Summary(), Differences: []RestoreDifference{}, WorldChanged: !bytes.Equal(current.World, target.World), WorldPresent: len(target.World) > 0}
	fields := map[string]Field{}
	for _, f := range current.Doc.Fields() {
		fields["save."+f.Path] = f
	}
	for _, f := range target.Doc.Fields() {
		fields["save."+f.Path] = f
	}
	labels := map[string]string{"save.day": "Campaign day", "save.year": "Campaign year", "world": "World checkpoint"}
	gunLabels := map[string]string{"save.gunOff": "Disabled gun mounts", "save.gunAuto": "Automatic targeting mounts", "save.gunAlt": "Secondary fire mounts", "save.gunFollow": "Follow-sight mounts"}
	for key, label := range gunLabels {
		labels[key] = label
	}
	decode := func(raw json.RawMessage) any {
		var v any
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		_ = dec.Decode(&v)
		return v
	}
	var walk func(string, any, any)
	walk = func(path string, a, b any) {
		if reflect.DeepEqual(a, b) {
			return
		}
		if path == "save.bank" || path == "save.slots" {
			aa, aok := a.([]any)
			ba, bok := b.([]any)
			if aok && bok {
				for i := 0; i < max(len(aa), len(ba)); i++ {
					var av, bv any = absentPreviewValue{}, absentPreviewValue{}
					if i < len(aa) {
						av = aa[i]
					}
					if i < len(ba) {
						bv = ba[i]
					}
					walk(fmt.Sprintf("%s.%d", path, i), av, bv)
				}
				return
			}
		}
		am, aok := a.(map[string]any)
		bm, bok := b.(map[string]any)
		if aok && bok {
			keys := map[string]bool{}
			for k := range am {
				keys[k] = true
			}
			for k := range bm {
				keys[k] = true
			}
			order := make([]string, 0, len(keys))
			for k := range keys {
				order = append(order, k)
			}
			sort.Strings(order)
			for _, k := range order {
				if path == "" && k == "at" {
					continue
				}
				next := k
				if path != "" {
					next = path + "." + k
				}
				av, ae := am[k]
				bv, be := bm[k]
				if !ae {
					av = absentPreviewValue{}
				}
				if !be {
					bv = absentPreviewValue{}
				}
				walk(next, av, bv)
			}
			return
		}
		result.Total++
		if len(result.Differences) >= 100 {
			return
		}
		label, known := labels[path]
		f, editable := fields[path]
		if editable {
			label = f.Label
		} else if !known {
			label = "Other saved data"
		}
		if f.Invert {
			if v, ok := a.(bool); ok {
				a = !v
			}
			if v, ok := b.(bool); ok {
				b = !v
			}
		}
		if f.Kind == "drone-switches" {
			a = "Disabled: " + previewValue(a)
			b = "Disabled: " + previewValue(b)
		}
		if f.Kind == "enum" || f.Kind == "select" || f.Kind == "mount" {
			format := func(v any) any {
				if f.Kind == "mount" && v == nil {
					return "Empty mount"
				}
				if label, ok := f.Labels[fmt.Sprint(v)]; ok {
					return label
				}
				return v
			}
			a, b = format(a), format(b)
		}
		if _, ok := gunLabels[path]; ok {
			a, b = previewMounts(a), previewMounts(b)
		}
		result.Differences = append(result.Differences, RestoreDifference{Path: path, Label: label, Before: previewValue(a), After: previewValue(b), Technical: !known && !editable})
	}
	ar, _ := json.Marshal(current.Doc.Root)
	br, _ := json.Marshal(target.Doc.Root)
	walk("", decode(ar), decode(br))
	return result, nil
}

func previewMounts(v any) any {
	list, ok := v.([]any)
	if !ok {
		return v
	}
	if len(list) == 0 {
		return "None"
	}
	names := make([]string, 0, len(list))
	for _, entry := range list {
		raw, ok := entry.(json.Number)
		if !ok {
			return v
		}
		index, err := raw.Int64()
		if err != nil {
			return v
		}
		if index >= 0 && index < 6 {
			names = append(names, fmt.Sprintf("Mount %d", index+1))
		} else {
			names = append(names, fmt.Sprintf("Unknown index %d", index))
		}
	}
	return strings.Join(names, ", ")
}

func previewValue(v any) string {
	if _, ok := v.(absentPreviewValue); ok {
		return "Absent"
	}
	if v == nil {
		return "null"
	}
	if b, ok := v.(bool); ok {
		if b {
			return "On"
		}
		return "Off"
	}
	if s, ok := v.(string); ok {
		if s == "" {
			return "(empty)"
		}
		return shortenPreview(s)
	}
	raw, _ := json.Marshal(v)
	return shortenPreview(string(raw))
}
func shortenPreview(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > 240 {
		return string(r[:240]) + "…"
	}
	return string(r)
}
