package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// utility_body.go is #3615's Config.PriceUtilityBodies: a creature whose
// value is in its abilities rather than its body.
//
// A creature cast was priced by its body (power, toughness, keywords)
// plus a little per ability row, less the card it spends from hand. A
// noncreature permanent was priced by its mana value and rows. So Blood
// Artist, a 0/1 whose rows are the aristocrats deck's drain, came to
// -0.25 and Grave Pact to +1.40: on the curated decks the bot never cast
// Blood Artist (12 games offered, 0 cast), Thermo-Alchemist (15, 0) or
// Master of Etherium (9, 0), and passed its own turn with the mana for
// them. The floor below prices such a creature as at least the same card
// would be without its body, which is still below a real threat or a
// land drop, so it is cast with mana the turn has no better use for.

// utilityBodyFloor is what a creature card is worth as a noncreature
// permanent of its cost and rows (utilityPermanentValue), or zero for a
// creature with no ability rows: a vanilla body is its body, and the
// floor is for what the body does not show.
func (w Weights) utilityBodyFloor(c *protocol.CardView) float64 {
	if c == nil || c.Unimplemented || len(c.AbilityRows) == 0 {
		return 0
	}
	return w.utilityPermanentValue(c)
}
