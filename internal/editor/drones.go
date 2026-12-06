package editor

import (
	"encoding/json"
	"errors"
)

// Unknown IDs are opaque: keep them exactly as saved, and never introduce one.
func editDroneList(original, proposed json.RawMessage) (json.RawMessage, error) {
	before, ok := savedStringList(original)
	if !ok {
		return nil, errors.New("saved drone list is not editable")
	}
	after, ok := savedStringList(proposed)
	if !ok || len(after) > 256 {
		return nil, errors.New("expected a drone list without duplicates")
	}
	for _, id := range before {
		if !contains(droneIDs, id) && !contains(after, id) {
			return nil, errors.New("keep unknown saved drone IDs")
		}
	}
	for _, id := range after {
		if !contains(droneIDs, id) && !contains(before, id) {
			return nil, errors.New("unknown new drone ID")
		}
	}
	// Retain the original ordering when possible, then append known additions.
	next := []string{}
	for _, id := range before {
		if contains(after, id) {
			next = append(next, id)
		}
	}
	for _, id := range droneIDs {
		if contains(after, id) && !contains(next, id) {
			next = append(next, id)
		}
	}
	return json.Marshal(next)
}
