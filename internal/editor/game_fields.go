package editor

import "encoding/json"

var overchargeIDs = []string{"charge", "heavy", "shaped", "quake", "singularity"}
var overchargeNames = map[string]string{"charge": "Mining charges", "heavy": "Heavy charges", "shaped": "Shaped charges", "quake": "Shaker charges", "singularity": "Singularities"}

func savedObject(raw json.RawMessage, key string) (map[string]json.RawMessage, bool) {
	var parent map[string]json.RawMessage
	if json.Unmarshal(raw, &parent) != nil || parent == nil {
		return nil, false
	}
	var child map[string]json.RawMessage
	if json.Unmarshal(parent[key], &child) != nil || child == nil {
		return nil, false
	}
	return child, true
}
