package server

// Converter functions to transform internal types to DTOs.
// These are implemented as functions that take interfaces to avoid import cycles.

// NodeTypeString maps internal node type int to string.
var NodeTypeStrings = []string{
	"waypoint",
	"checkin",
	"security_entry",
	"security_exit",
	"gate",
	"plane",
	"food",
	"drink",
	"wc",
	"urinal",
	"bench",
	"social_spot",
	"calm_spot",
	"smoking_area",
}

// ZoneStrings maps zone int to string.
var ZoneStrings = []string{
	"landside",
	"airside",
	"tarmac",
}

// StageStrings maps stage int to string.
var StageStrings = []string{
	"to_checkin",
	"to_security",
	"to_gate",
	"to_plane",
	"done",
}

// ActionStrings maps action int to string.
var ActionStrings = []string{
	"progress",
	"food",
	"drink",
	"pee",
	"poo",
	"pee_on_ground",
	"poo_on_ground",
	"bench",
	"social",
	"calm",
	"smoke",
	"sleep_on_ground",
	"talk_to_passenger",
	"wait",
}

// GetNodeTypeString safely gets the node type string.
func GetNodeTypeString(t int) string {
	if t >= 0 && t < len(NodeTypeStrings) {
		return NodeTypeStrings[t]
	}
	return "unknown"
}

// GetZoneString safely gets the zone string.
func GetZoneString(z int) string {
	if z >= 0 && z < len(ZoneStrings) {
		return ZoneStrings[z]
	}
	return "unknown"
}

// GetStageString safely gets the stage string.
func GetStageString(s int) string {
	if s >= 0 && s < len(StageStrings) {
		return StageStrings[s]
	}
	return "unknown"
}

// GetActionString safely gets the action string.
func GetActionString(a int) string {
	if a >= 0 && a < len(ActionStrings) {
		return ActionStrings[a]
	}
	return "unknown"
}

