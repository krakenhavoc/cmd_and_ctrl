package game

// perpetual_name.go — a name change that belongs to the CARD (S82 GAP12,
// #6479):
//
//	_____  "{1}: This card's name becomes the card name of your choice.
//	        Activate anywhere, anytime."
//
// "This card" is the card wherever it is, and nothing ends the change: the
// card keeps the chosen name in a hand, a library, a graveyard, exile, the
// command zone, on the stack and on the battlefield, and through every zone
// change between them. That is exactly a perpetual change's rule
// (perpetual.go), so the name is a ModSetName record on Card.Perpetual: data
// a snapshot carries verbatim, with the timestamp it was set at. A later one
// replaces an earlier one (CR 613.7).
//
// CR 612.8: an effect that sets an object's name is a text-changing effect
// (layer 3), and the object "loses any names it had and has only the
// specified name". On the battlefield the layer pass applies the record as
// any perpetual mod (perpetualContinuousEffectsLocked), so a later layer-3
// effect on the permanent still wins by timestamp; off it, effectiveOf
// folds it (applyPerpetualOffBattlefield). NamesOf and CardNameMatches, the
// two name readers that start from the printed name, ask perpetualNameOf
// first, so a "named" check finds the new name and not the old one.
//
// A face-down permanent has no name (CR 708.2a): the record waits, as every
// perpetual change does, until it is turned face up.

// perpetualNameOf is the card's name a perpetual change set (the latest
// one by timestamp), and whether one did. On the battlefield it is the
// layered name, so a later layer-3 effect there is honoured.
func perpetualNameOf(c *Card) (string, bool) {
	if c == nil || len(c.Perpetual) == 0 || c.faceDownPermanent() {
		return "", false
	}
	name, ts, found := "", int64(0), false
	for _, p := range c.Perpetual {
		if p.Mod.Kind != ModSetName {
			continue
		}
		if !found || p.Timestamp >= ts {
			name, ts, found = p.Mod.Text, p.Timestamp, true
		}
	}
	if !found {
		return "", false
	}
	if c.effective != nil && c.effective.Name != "" {
		return c.effective.Name, true
	}
	return name, true
}
