package editor

import (
	"encoding/json"
	"errors"
)

// Built-in postgame shapes verified against build 1.0.15-df47111e8. IDs were observed
// in contract offers; display names and the complete 18-shape roster agree at:
// https://wikily.gg/no-asteroids/contracts/clients
// https://noasteroids.wikitactics.com/asteroids-and-ores/
var asteroidCatalog = []struct{ ID, Label string }{
	{"duck", "Rubber Duck"},
	{"donut", "Donut"},
	{"dumbbell", "Dumbbell"},
	{"snowman", "Snowman"},
	{"bone", "Bone"},
	{"heart", "Heart"},
	{"mushroom", "Toadstool"},
	{"banana", "Banana"},
	{"dice", "Die"},
	{"smiley", "Smiley"},
	{"cat", "Kitty"},
	{"saucer", "Saucer"},
	{"tooth", "Tooth"},
	{"burger", "Burger"},
	{"popcorn", "Popcorn"},
	{"ten", "The Ten"},
	{"bigguy", "Big Guy"},
	{"verybigguy", "Very Big Guy"},
}

func asteroidChoices() ([]string, map[string]string) {
	ids := make([]string, 0, len(asteroidCatalog))
	labels := make(map[string]string, len(asteroidCatalog))
	for _, a := range asteroidCatalog {
		ids = append(ids, a.ID)
		labels[a.ID] = a.Label
	}
	return ids, labels
}

// A missing/null list is not an empty list. Never invent postgame state.
func asteroidIDs(raw json.RawMessage) ([]string, error) {
	var values []json.RawMessage
	if json.Unmarshal(raw, &values) != nil || values == nil {
		return nil, errors.New("completed asteroids must be an array of IDs")
	}
	ids := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		var id string
		if len(value) == 0 || value[0] != '"' || json.Unmarshal(value, &id) != nil || id == "" || seen[id] {
			return nil, errors.New("completed asteroid IDs must be nonempty, unique strings")
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}

func editClearedAsteroids(original, desired json.RawMessage) (json.RawMessage, error) {
	before, err := asteroidIDs(original)
	if err != nil {
		return nil, err
	}
	after, err := asteroidIDs(desired)
	if err != nil {
		return nil, err
	}
	_, known := asteroidChoices()
	selected := map[string]bool{}
	for _, id := range after {
		if _, ok := known[id]; !ok && !contains(before, id) {
			return nil, errors.New("unknown asteroid ID; choose a listed contract asteroid")
		}
		selected[id] = true
	}
	// Retain original order, including every unrecognized ID, even when an API
	// client submits only the known selections. No other postgame data changes.
	result := make([]string, 0, len(before)+len(after))
	for _, id := range before {
		_, isKnown := known[id]
		if selected[id] || !isKnown {
			result = append(result, id)
		}
	}
	for _, id := range after {
		if !contains(result, id) {
			result = append(result, id)
		}
	}
	return json.Marshal(result)
}
