package game

import "slices"

// IsLandfallRow reports whether t is a landfall trigger (#8300):
// "whenever a land you control enters", declared as data on the row
// (TriggeredAbility.EntryWatch, as effects.Landfall does). A row that
// reads the land entering only inside its condition func, and declares
// no EntryWatch, is not reported.
func IsLandfallRow(t TriggeredAbility) bool {
	return t.EntryWatch.Land && t.EntryWatch.YourControl && slices.Contains(t.Watches, EventETB)
}
