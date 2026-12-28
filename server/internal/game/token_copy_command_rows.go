package game

// token_copy_command_rows.go — #8616: a row of a token copy that can
// trigger only from the command zone. The Noble Serpent's first-upkeep
// mill triggers only while The Noble Serpent is in its owner's command
// zone. A token is created on the battlefield, and a token that has left
// the battlefield can't move to another zone (CR 111.8), so a token only
// reaches the command zone if it goes there straight from the
// battlefield. The engine sends only commanders and Attraction cards
// there (CR 717.6), and a token copy is neither. So the copy's row never
// triggers, and addTokenCopyLocked reads past it instead of refusing the
// copy.

// commandZoneOnlyRow reports a row whose Zones name the command zone and
// no other zone.
func commandZoneOnlyRow(r *TriggeredAbility) bool {
	if len(r.Zones) == 0 {
		return false
	}
	for _, z := range r.Zones {
		if z != ZoneCommand {
			return false
		}
	}
	return true
}
