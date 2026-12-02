package game

import "github.com/google/uuid"

// SetSpellBasePTForEffect gives the spell `spellID` on the stack the base
// power and toughness `power`/`toughness` for `d` — "creature spells you
// spend this mana to cast have their base power and toughness become 4/3"
// (Andrios, Roaming Explorer, #6479). A layer 7b effect (CR 613.4b) written
// as a ScopedEffect pinned to the spell, like SetSpellColorsForEffect; a
// permanent spell hands it to the permanent it becomes (CR 400.7a,
// repinSpellControlLocked). Reports false when `spellID` is not a spell on
// the stack.
//
// Caller must hold g.mu (write).
func (g *Game) SetSpellBasePTForEffect(sourceID, spellID uuid.UUID, power, toughness int, d Duration, label string) bool {
	card, _, ok := g.stolenSpellLocked(spellID)
	if !ok {
		return false
	}
	if !g.registerScopedEffectLocked(sourceID,
		[]AffectedObject{PinStackObject(spellID, card.ObjectEpoch)},
		SetBasePTMods(power, toughness),
		g.PinnedToStack(d, spellID), label, timeNowUnixNano()) {
		return false
	}
	g.RecomputeLayersIfStaleLocked()
	return true
}
