package editor

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

type Field struct {
	Path               string            `json:"path"`
	Label              string            `json:"label"`
	Group              string            `json:"group"`
	Kind               string            `json:"kind"`
	Hint               string            `json:"hint,omitempty"`
	Min                float64           `json:"min"`
	Max                float64           `json:"max"`
	Step               float64           `json:"step"`
	Value              json.RawMessage   `json:"value"`
	Options            []string          `json:"options,omitempty"`
	Labels             map[string]string `json:"labels,omitempty"`
	BaseMax            float64           `json:"baseMax,omitempty"`
	StockStep          float64           `json:"stockStep,omitempty"`
	Requires           string            `json:"requires,omitempty"`
	RequiresLabel      string            `json:"requiresLabel,omitempty"`
	BlockedOptions     []string          `json:"blockedOptions,omitempty"`
	Invert             bool              `json:"invert,omitempty"`
	CapacityMultiplier float64           `json:"capacityMultiplier,omitempty"`
	Storage            string            `json:"storage,omitempty"`
	Mount              int               `json:"mount,omitempty"`
	ReadOnly           bool              `json:"readOnly,omitempty"`
}

var toolIDs = []string{"pickaxe", "hammer", "drill", "laser", "plasma", "swarm", "lance", "slicer"}
var toolNames = map[string]string{"pickaxe": "Pickaxe", "hammer": "Sledgehammer", "drill": "Drill", "laser": "Laser", "plasma": "Plasma cutter", "swarm": "Missile swarm", "lance": "Lance", "slicer": "Slicer"}
var mineralNames = map[int]string{5: "Space ice", 6: "Meteoric iron", 7: "Star gold", 8: "Space crystal", 9: "Plasmite", 10: "Neutronium", 11: "Dark matter", 12: "Antimatter", 14: "Nickel", 15: "Titanium", 16: "Strange matter", 20: "Bismuth", 21: "Uranium", 22: "Diamond"}
var skillNames = map[string]string{"air": "Air tanks", "cargo": "Cargo hold", "compact": "Compactor", "jet": "Jetpack", "legs": "Boots", "yield": "Refining", "buyers": "Buyers", "luck": "Luck", "tether": "Tether", "scan": "Mineral scanner", "lamp": "Searchlight", "phones": "Headphones", "nav": "Landing navigator", "hop": "Hop"}
var moduleIDs = []string{"turret", "autocannon", "oxygen", "seismic", "railgun", "driver", "rockets", "beam", "strike", "collapsar"}
var droneIDs = []string{"digger", "miner", "oxygen", "sapper"}
var droneNames = map[string]string{"digger": "Digger", "miner": "Prospector", "oxygen": "Oxygen drone", "sapper": "Sapper"}

func (d *Document) Fields() []Field {
	fields := []Field{}
	add := func(path, label, group, kind, hint string, upper, step float64, options []string) {
		v, ok := d.Value(path)
		if !ok {
			return
		}
		if kind == "number" || kind == "range" {
			n, e := number(v)
			if e != nil || (kind == "number" && n < 0) {
				return
			}
			if kind == "number" {
				upper = math.Max(upper, n)
			}
		}
		if kind == "bool" && string(v) != "true" && string(v) != "false" {
			return
		}
		if kind == "text" || kind == "select" {
			var s string
			if len(v) == 0 || v[0] != '"' || json.Unmarshal(v, &s) != nil {
				return
			}
			if kind == "select" && !contains(options, s) {
				options = append(append([]string{}, options...), s)
			}
		}
		fields = append(fields, Field{Path: path, Label: label, Group: group, Kind: kind, Hint: hint, Max: upper, Step: step, Value: v, Options: options})
	}
	stockCount := func(path, label string, base, perLevel float64) {
		before := len(fields)
		multiplier, hint := d.chargeCapacity()
		add(path, label, "Equipment", "range", hint, math.Round((base+perLevel*d.stockLevel())*multiplier), 1, nil)
		if len(fields) > before {
			fields[len(fields)-1].BaseMax = base
			fields[len(fields)-1].StockStep = perLevel
			fields[len(fields)-1].CapacityMultiplier = multiplier
		}
	}
	add("name", "Save name", "Campaign", "text", "A name for this slot, up to 32 characters.", 0, 0, nil)
	add("credits", "Credits", "Campaign", "number", "Spendable balance. Does not change lifetime earnings or achievements.", 1e12, 1, nil)
	add("rock", "Stored rock", "Resources", "number", "Combined stock of ordinary rock materials. Separate from mineral quantities and mined history.", 1e12, 0.001, nil)
	if raw, exists := d.Value("post.cleared"); exists {
		if _, err := asteroidIDs(raw); err == nil {
			ids, labels := asteroidChoices()
			add("post.cleared", "Completed asteroid types", "Asteroids", "asteroids", "Check the contract types to mark as completed. This changes the saved completion list; it does not destroy your current asteroid, finish an active contract, or award credits.", 0, 0, ids)
			fields[len(fields)-1].Labels = labels
		}
	}
	stockCount("charges", "Mining charges", 12, 4)
	var owned []string
	if json.Unmarshal(d.Save["tools"], &owned) == nil && owned != nil {
		add("tools", "Owned tools", "Equipment", "tools", "Pickaxe stays available. Newly owned tools are added to tool history.", 0, 0, toolIDs)
		add("tool", "Active tool", "Equipment", "select", "Choose an owned tool. Tools marked away cannot be equipped.", 0, 0, append(append([]string{}, toolIDs...), owned...))
		var away []string
		_ = json.Unmarshal(d.Save["toolsAway"], &away)
		for i := range fields {
			if fields[i].Path == "tool" {
				fields[i].BlockedOptions = away
			}
		}
	}
	for _, k := range sortedKeys(skillNames) {
		add("skills."+k, skillNames[k], "Suit", "range", skillHints[k], skillMaxLevels[k], 1, nil)
	}
	for i := range fields {
		if fields[i].Path == "skills.hop" {
			fields[i].Requires, fields[i].RequiresLabel = "skills.nav", "Landing navigator"
		}
	}
	for _, k := range []string{"power", "rate", "radius"} {
		add("toolUps."+k, map[string]string{"power": "Hit power", "rate": "Tempo", "radius": "Sweep"}[k], "Equipment", "range", map[string]string{"power": "Harder hits with every hand tool.", "rate": "Faster attacks with every hand tool.", "radius": "Wider mining area with every hand tool."}[k], 20, 1, nil)
	}
	for _, k := range []string{"shaped", "rig", "quake", "singularity", "beacon", "booster", "heavy"} {
		label := map[string]string{"shaped": "Shaped charges", "rig": "Mining rigs", "quake": "Shaker charges", "singularity": "Singularities", "beacon": "Beacons", "booster": "Booster charges", "heavy": "Heavy charges"}[k]
		if k == "rig" || k == "beacon" {
			add("gear."+k, label, "Equipment", "range", "Up to three owned; Stock does not raise this limit.", 3, 1, nil)
		} else {
			stockCount("gear."+k, label, map[string]float64{"shaped": 6, "quake": 4, "singularity": 3, "booster": 6, "heavy": 4}[k], 1)
		}
	}
	for _, k := range []string{"blast", "stock", "free"} {
		add("chargeUps."+k, map[string]string{"blast": "Charge blast radius", "stock": "Charge stock", "auto": "Auto-refill", "free": "Free charges"}[k], "Equipment", "range", map[string]string{"blast": "Larger explosions for mining charges.", "stock": "Raises carried capacity. Counts above update as you change this level.", "auto": "Tops up charges before each shift.", "free": "Raises the free refill share between days and shifts."}[k], chargeMaxLevels[k], 1, nil)
	}
	if raw, ok := d.Value("chargeUps.auto"); ok {
		if n, err := number(raw); err == nil && n >= 0 && n <= 2 && n == math.Trunc(n) {
			fields = append(fields, Field{Path: "chargeUps.auto", Label: "Auto-refill", Group: "Equipment", Kind: "enum", Hint: "Refills charges before a shift. Turning it off keeps the upgrade purchased.", Value: raw, Options: []string{"0", "1", "2"}, Labels: map[string]string{"0": "Not purchased", "1": "Enabled", "2": "Purchased, off"}})
		}
	}
	if boost, ok := savedObject(d.Save["chargeUps"], "boost"); ok {
		for _, id := range overchargeIDs {
			raw, present := boost[id]
			if !present {
				raw = json.RawMessage(`0`)
			}
			if _, err := number(raw); err == nil {
				fields = append(fields, Field{Path: "chargeUps.boost." + id, Label: overchargeNames[id] + " / Overcharge", Group: "Equipment", Kind: "range", Hint: "Per-charge upgrade; increases the blast effect. Other charge types keep their own levels.", Max: 3, Step: 1, Value: raw})
			}
		}
	}
	if _, ok := savedStringList(d.Save["drones"]); ok {
		add("drones", "Owned drones", "Drones", "drones", "Choose the drones in your fleet. Upgrades and individual switch preferences are retained when removing ownership.", 0, 0, droneIDs)
		fields[len(fields)-1].Labels = droneNames
		if _, ok := savedStringList(d.Save["droneOff"]); ok {
			add("droneOff", "Individual drone switches", "Drones", "drone-switches", "Only owned drones can launch. The Ship drones enabled master switch must also be on.", 0, 0, droneIDs)
			fields[len(fields)-1].Labels = droneNames
		}
	}
	for _, dr := range droneIDs {
		for _, k := range sortedKeys(droneMaxLevels[dr]) {
			name := map[string]string{"digger": "Digger", "miner": "Prospector", "oxygen": "Oxygen drone", "sapper": "Sapper"}[dr]
			label := map[string]string{"power": "Power", "rate": "Speed", "range": "Search range", "blast": "Blast radius", "reload": "Reload", "tank": "Tank", "swarm": "Swarm"}[k]
			add("droneUps."+dr+"."+k, name+" / "+label, "Drones", "range", map[string]string{"power": "Break harder material with this drone.", "rate": "Dig faster with this drone.", "range": "Search farther for ore.", "blast": "Larger explosions from this drone.", "reload": "Shorter waits between this drone's refills or charges.", "tank": "More air supplied by the oxygen drone.", "swarm": "More drones of this type working together."}[k], droneMaxLevels[dr][k], 1, nil)
		}
	}
	for _, k := range []string{"caliber", "power", "rate", "hold"} {
		add("gunUps."+k, map[string]string{"caliber": "Caliber", "power": "Firepower", "rate": "Rate of fire", "hold": "Ship hold"}[k], "Ship", "range", map[string]string{"caliber": "Larger ship-gun shot radius.", "power": "More damage from ship guns.", "rate": "Ship guns fire more often.", "hold": "More storage for material collected by the tractor beam."}[k], 10, 1, nil)
	}
	add("panels", "Solar panels", "Ship", "range", "Each level adds 20 gun-battery capacity, from 300 to 400.", 5, 1, nil)
	for _, k := range moduleIDs {
		add("stored."+k, moduleNames[k]+" in storage", "Ship", "number", "Spare modules in storage; changing this count does not install them.", 10000, 1, nil)
	}
	var slots []json.RawMessage
	gunFields := d.gunFields()
	_, validGunLists := d.gunLists()
	if json.Unmarshal(d.Save["slots"], &slots) == nil {
		for i := range slots {
			if i >= 6 {
				break
			}
			var id string
			if string(slots[i]) != "null" && (len(slots[i]) == 0 || slots[i][0] != '"' || json.Unmarshal(slots[i], &id) != nil) {
				continue
			}
			options := append([]string{""}, moduleIDs...)
			if id != "" && !contains(options, id) {
				options = append(options, id)
			}
			locked := !d.mountOpen(i)
			hint := "Replacing or removing a module resets its firing controls. Storage counts are independent."
			if locked {
				hint = "Locked mount. Unlock it in the game's ship shop, then reload this save."
			} else if !validGunLists {
				hint = "Incomplete firing settings. Open and save this campaign in the game before changing its mounts."
			}
			labels := map[string]string{"": "Empty mount"}
			for key, name := range moduleNames {
				labels[key] = name
			}
			fields = append(fields, Field{Path: fmt.Sprintf("slots.%d", i), Label: fmt.Sprintf("Mount %d", i+1), Group: "Ship", Kind: "mount", Hint: hint, Value: slots[i], Options: options, Labels: labels, ReadOnly: locked || !validGunLists})
			for _, f := range gunFields {
				if f.Mount == i+1 {
					fields = append(fields, f)
				}
			}
		}
	}
	add("gunChain", "Fire guns one by one", "Ship", "bool", "Sequence eligible manually aimed guns instead of firing them together. Continuous beams use their own firing behavior.", 0, 0, nil)
	for _, k := range []string{"tractor", "shipGuns", "shipDrones", "gravity", "lampOff", "anchorOff", "swarmTunnel", "lanceBurst"} {
		add(k, map[string]string{"tractor": "Tractor system", "shipGuns": "Ship guns enabled", "shipDrones": "Ship drones enabled", "gravity": "Ship gravity", "lampOff": "Searchlight enabled", "anchorOff": "Anchor enabled", "swarmTunnel": "Swarm tunnel mode", "lanceBurst": "Lance burst mode"}[k], "Ship", "bool", switchHints[k], 0, 0, nil)
		if len(fields) > 0 && fields[len(fields)-1].Path == k {
			fields[len(fields)-1].Invert = k == "lampOff" || k == "anchorOff"
		}
	}
	var bank []json.RawMessage
	if json.Unmarshal(d.Save["bank"], &bank) == nil {
		for i := range bank {
			label, known := mineralNames[i]
			if !known {
				continue
			}
			add(fmt.Sprintf("bank.%d", i), label, "Resources", "number", "Stored mineral quantity. Fractional amounts are supported.", 1e12, 0.001, nil)
		}
	}
	return fields
}

func title(s string) string {
	if s == "" {
		return "Empty mount"
	}
	s = strings.ReplaceAll(s, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}
