package editor

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

var gunIDs = []string{"turret", "autocannon", "seismic", "railgun", "driver", "rockets", "beam", "strike", "collapsar"}
var moduleNames = map[string]string{"turret": "Turret", "autocannon": "Autocannon", "oxygen": "Air generator", "seismic": "Seismic cannon", "tractor": "Tractor beam", "railgun": "Railgun", "driver": "Mass driver", "rockets": "Rockets", "beam": "Laser beam", "strike": "Orbital strike", "collapsar": "Collapsar"}
var gunListKeys = []string{"gunOff", "gunAuto", "gunAlt", "gunFollow"}
var gunModeLabels = map[string]string{"primary": "Primary fire", "secondary": "Secondary fire", "auto": "Find own targets", "follow": "Follow sight and auto-fire"}

// API-only paths: the game stores these controls as mount indices in lists.
func gunPath(path string) (int, string, bool) {
	parts := strings.Split(path, ".")
	if len(parts) != 3 || parts[0] != "guns" || (parts[2] != "enabled" && parts[2] != "mode") {
		return 0, "", false
	}
	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 0 || index >= 6 || strconv.Itoa(index) != parts[1] {
		return 0, "", false
	}
	return index, parts[2], true
}

func indexList(raw json.RawMessage) ([]int, bool) {
	// Missing lists are defaulted to empty by this game build; explicit null or
	// malformed lists are not repaired implicitly by the editor.
	if len(raw) == 0 {
		return []int{}, true
	}
	var values []json.RawMessage
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, false
	}
	result := make([]int, 0, len(values))
	seen := map[int]bool{}
	for _, v := range values {
		n, err := number(v)
		if err != nil || n < 0 || n > 2147483647 || n != math.Trunc(n) || seen[int(n)] {
			return nil, false
		}
		seen[int(n)] = true
		result = append(result, int(n))
	}
	return result, true
}
func hasIndex(list []int, index int) bool {
	for _, v := range list {
		if v == index {
			return true
		}
	}
	return false
}
func setIndex(list []int, index int, on bool) []int {
	result := make([]int, 0, len(list)+1)
	for _, v := range list {
		if v != index {
			result = append(result, v)
		}
	}
	if on {
		result = append(result, index)
	}
	sort.Ints(result)
	return result
}
func (d *Document) gunLists() (map[string][]int, bool) {
	result := map[string][]int{}
	for _, key := range gunListKeys {
		a, ok := indexList(d.Save[key])
		if !ok {
			return nil, false
		}
		result[key] = a
	}
	return result, true
}
func (d *Document) mountedID(index int) string {
	raw, ok := d.Value(fmt.Sprintf("slots.%d", index))
	if !ok {
		return ""
	}
	var id string
	_ = json.Unmarshal(raw, &id)
	return id
}
func (d *Document) mountOpen(index int) bool {
	raw, exists := d.Save["slotsOpen"]
	if !exists {
		return index == 0
	}
	n, err := number(raw)
	return err == nil && n >= 1 && n <= 6 && n == math.Trunc(n) && index >= 0 && index < int(n)
}
func (d *Document) gunFields() []Field {
	lists, ok := d.gunLists()
	if !ok {
		return nil
	}
	fields := []Field{}
	for i := 0; i < 6; i++ {
		id := d.mountedID(i)
		if !d.mountOpen(i) || !contains(gunIDs, id) {
			continue
		}
		mode := "primary"
		if hasIndex(lists["gunAuto"], i) {
			mode = "auto"
		} else if hasIndex(lists["gunFollow"], i) {
			mode = "follow"
		} else if hasIndex(lists["gunAlt"], i) {
			mode = "secondary"
		}
		modeRaw, _ := json.Marshal(mode)
		enabled, _ := json.Marshal(!hasIndex(lists["gunOff"], i))
		name := fmt.Sprintf("Mount %d / %s", i+1, moduleNames[id])
		fields = append(fields, Field{Path: fmt.Sprintf("guns.%d.enabled", i), Label: name + " enabled", Group: "Ship", Kind: "bool", Hint: "Individual gun switch. Ship guns enabled must also be on.", Value: enabled, Storage: fmt.Sprintf("gunOff (mount index %d)", i), Mount: i + 1})
		fields = append(fields, Field{Path: fmt.Sprintf("guns.%d.mode", i), Label: name + " firing mode", Group: "Ship", Kind: "select", Hint: "Choose its trigger group or automatic targeting while operating the guns.", Value: modeRaw, Options: []string{"primary", "secondary", "auto", "follow"}, Labels: gunModeLabels, Storage: fmt.Sprintf("gunAlt, gunAuto, gunFollow (mount index %d)", i), Mount: i + 1})
	}
	return fields
}
func (d *Document) applyGunChanges(changes []Change, mounts []int) error {
	if len(changes) == 0 && len(mounts) == 0 {
		return nil
	}
	lists, ok := d.gunLists()
	if !ok {
		return errors.New("gun mode lists are malformed; leave mounts unchanged until the game repairs this save")
	}
	touched := map[string]bool{}
	// Installing a different module resets that mount's controls, as in game.
	for _, index := range mounts {
		for _, key := range gunListKeys {
			if hasIndex(lists[key], index) {
				lists[key] = setIndex(lists[key], index, false)
				touched[key] = true
			}
		}
	}
	for _, c := range changes {
		index, part, _ := gunPath(c.Path)
		if !contains(gunIDs, d.mountedID(index)) {
			return fmt.Errorf("mount %d needs a supported gun before editing its firing controls", index+1)
		}
		if part == "enabled" {
			var on bool
			_ = json.Unmarshal(c.Value, &on)
			lists["gunOff"] = setIndex(lists["gunOff"], index, !on)
			touched["gunOff"] = true
			continue
		}
		var mode string
		_ = json.Unmarshal(c.Value, &mode)
		for key, selected := range map[string]string{"gunAuto": "auto", "gunAlt": "secondary", "gunFollow": "follow"} {
			lists[key] = setIndex(lists[key], index, mode == selected)
			touched[key] = true
		}
	}
	for key := range touched {
		d.Save[key], _ = json.Marshal(lists[key])
	}
	return nil
}
