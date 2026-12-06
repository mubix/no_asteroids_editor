package editor

// Gameplay descriptions: community references and evidence levels are recorded
// in docs/SAVE_FORMAT.md. Avoid presenting mode-dependent effects as universal.
var skillHints = map[string]string{
	"air":     "More oxygen time for each shift.",
	"cargo":   "Carry more material before unloading.",
	"compact": "Compress supported minerals to use less cargo space.",
	"jet":     "Unlock flight, then extend jetpack fuel.",
	"legs":    "Move and jump faster; level 5 unlocks the Anchor.",
	"yield":   "Improve ore sale prices. The hard way reduces the bonus.",
	"buyers":  "Increase ore demand before prices fall. The hard way reduces the bonus.",
	"luck":    "More critical hits. The hard way reduces the bonus.",
	"tether":  "Return to the lander faster and from farther away.",
	"scan":    "Locate and identify minerals; higher levels reveal more.",
	"lamp":    "Improve the suit searchlight's reach.",
	"phones":  "Listen to music while mining.",
	"nav":     "Choose a landing site before flying.",
	"hop":     "Relocate the lander during a shift.",
}
var switchHints = map[string]string{
	"tractor":     "Collect nearby loose material with the tractor system.",
	"shipGuns":    "Master switch for the ship's guns.",
	"shipDrones":  "Master switch for owned drones. Individual drone switches also apply.",
	"gravity":     "Turn the ship's artificial gravity on or off.",
	"lampOff":     "Use the searchlight at its purchased upgrade level.",
	"anchorOff":   "Enable the Boots' Anchor ability when unlocked.",
	"swarmTunnel": "Select the missile swarm's tunnel firing mode.",
	"lanceBurst":  "Select the Lance's burst firing mode.",
}
