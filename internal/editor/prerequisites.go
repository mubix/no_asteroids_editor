package editor

import (
	"encoding/json"
	"errors"
)

// Validate the proposed pair, independent of request order. An unrelated edit
// leaves preexisting inconsistencies intact; no prerequisite is auto-unlocked.
func (d *Document) validatePrerequisites(changes []Change) error {
	hop, _ := d.Value("skills.hop")
	nav, _ := d.Value("skills.nav")
	touched := false
	for _, c := range changes {
		switch c.Path {
		case "skills.hop":
			hop, touched = c.Value, true
		case "skills.nav":
			nav, touched = c.Value, true
		}
	}
	if touched {
		h, he := number(hop)
		n, ne := number(nav)
		if he == nil && h > 0 && (ne != nil || n != 1) {
			return errors.New("Hop requires Landing navigator; enable it or turn Hop off")
		}
	}
	return nil
}

func savedStringList(raw json.RawMessage) ([]string, bool) {
	var list []string
	if json.Unmarshal(raw, &list) != nil || list == nil {
		return nil, false
	}
	seen := map[string]bool{}
	for _, id := range list {
		if id == "" || seen[id] {
			return nil, false
		}
		seen[id] = true
	}
	return list, true
}
