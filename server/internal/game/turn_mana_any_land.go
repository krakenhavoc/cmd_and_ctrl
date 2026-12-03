package game

// turn_mana_any_land.go — the "any land" and "any type that land
// produced" readings of a triggered mana ability set up for the turn
// (DelayedTrigger.ManaTapSubtype / ManaAdds, CR 605.1b). Selesnya Loft
// Gardens' chaos ability (S82 gap7 f003, #6479):
//
//	"Whenever chaos ensues, until end of turn, whenever you tap a land
//	 for mana, add one mana of any type that land produced."
//
// Both are sentinel values of the existing string fields, so the record
// stays plain data: a snapshot holds them verbatim, no field is added and
// no func is reachable from Game.

const (
	// ManaTapAnyLand as DelayedTrigger.ManaTapSubtype matches a tap of
	// any land, whatever its subtypes ("whenever you tap a land").
	ManaTapAnyLand = "*any-land"

	// ManaAddsOneOfTheTypesProduced as DelayedTrigger.ManaAdds adds one
	// mana of any type the tapped permanent produced (CR 106.1b's types,
	// colorless included), the static triggers' ProducedColorPipe.
	ManaAddsOneOfTheTypesProduced = "*one-of-the-types-produced"
)

// manaTapMatches reports whether tapping `land` for mana is a tap this
// record watches: a land of its subtype, or any land for ManaTapAnyLand.
// The permanent is read as it was when it produced.
func (dt *DelayedTrigger) manaTapMatches(land Card) bool {
	if dt.ManaTapSubtype == ManaTapAnyLand {
		return land.IsLand()
	}
	return land.HasSubtype(dt.ManaTapSubtype)
}
