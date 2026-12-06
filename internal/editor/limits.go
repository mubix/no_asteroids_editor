package editor

import (
	"fmt"
	"math"
)

// Limits verified against game build 1.0.15-df47111e8. See SAVE_FORMAT.md
// for sources and version caveats. Never expand these to fit an existing save.
var skillMaxLevels = map[string]float64{
	"air": 12, "cargo": 17, "compact": 6, "jet": 12, "legs": 10,
	"yield": 20, "buyers": 10, "luck": 20, "tether": 4, "scan": 6,
	"lamp": 3, "phones": 1, "nav": 1, "hop": 1,
}

var chargeMaxLevels = map[string]float64{"blast": 10, "stock": 6, "free": 2}

// Saves include unused zero-valued properties for other drone types. Only
// documented combinations are editable; every other property is preserved.
var droneMaxLevels = map[string]map[string]float64{
	"digger": {"power": 8, "rate": 8, "swarm": 3},
	"miner":  {"power": 8, "range": 6, "swarm": 3},
	"oxygen": {"tank": 4, "reload": 4},
	"sapper": {"blast": 8, "reload": 6, "swarm": 3},
}

func (d *Document) stockLevel() float64 {
	raw, ok := d.Value("chargeUps.stock")
	if !ok {
		return 0
	}
	n, err := number(raw)
	if err != nil || n < 0 || n > chargeMaxLevels["stock"] || n != math.Trunc(n) {
		return 0
	}
	return n
}

// Verified in game build 1.0.15-df47111e8. crew is the last completed shift's
// peak human-miner count, not the lifetime leaderboard value crewMax.
func (d *Document) chargeCapacity() (float64, string) {
	if raw, ok := d.Save["ownBuilds"]; ok && string(raw) != "false" {
		if string(raw) == "true" {
			return 1, "Separate gear: solo capacity at the selected Stock level."
		}
		return 1, "Unrecognized gear-sharing setting: using solo capacity. Existing counts stay unchanged."
	}
	crew := float64(1)
	if raw, ok := d.Save["crew"]; ok {
		n, err := number(raw)
		if err != nil || n < 1 || n > 8 || n != math.Trunc(n) {
			return 1, "Unrecognized saved crew count: using solo capacity. Existing counts stay unchanged."
		}
		crew = n
	}
	multiplier := 1 + 0.5*(crew-1)
	if crew == 1 {
		return 1, "Solo capacity at the selected Stock level."
	}
	return multiplier, fmt.Sprintf("Shared gear: %g miners recorded in the last completed shift, ×%g capacity at the selected Stock level.", crew, multiplier)
}
