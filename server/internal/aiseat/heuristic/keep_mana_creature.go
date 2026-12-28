package heuristic

// keep_mana_creature.go is #9602 (tap89): a reserve takes the mana
// creature, so the cast pays from the lands.
//
// In the bot's own main phase KeepManaSources reserves sources for each
// sorcery-speed card in hand, and each reserve takes the least flexible
// sources first: the lands. The mana creature, which makes more colours
// than any of them, was then the source left over, and the cast tapped
// it. A creature tapped in its controller's turn attacks with nothing
// and blocks nothing until that player untaps. When the reserved card
// was not cast that turn, its lands stayed untapped through the end
// step. Kami of Whispered Hopes (5/5) paid for The Great Henge while five
// locked lands went unused, and a 4/5 Birds of Paradise paid for
// Chromatic Lantern with nine of ten.
//
// With Config.ReserveTakesCreature a reserve first tries a pick that
// takes the untapped mana creatures before any other source. The
// creature then taps only when the reserved card is cast. When both are
// cast, the same sources tap. When the reserved card is not cast, the
// creature is still untapped. sparePick's test still decides: the pick
// is kept only when the sources left after it pay the cast, and
// otherwise the reserve picks as before.
//
// A pick that takes no creature is the old pick, so it is skipped and
// the old order runs as it did. A creature whose mana is restricted
// (Delighted Halfling) has no base price and is no creature here, as
// keep_mana.go leaves it to the engine.

// creaturePick is the reserve for `cost` that takes the mana creatures
// first, when one is taken and the sources left after it pay `cast`.
func (k *manaKeep) creaturePick(cost, cast manaCost, castColours manaUnit, taken map[int]bool) ([]keepPick, bool) {
	if !k.creatureFirst {
		return nil, false
	}
	pick, ok := k.payWithOrder(cost, taken, castColours, true, true)
	if !ok {
		return nil, false
	}
	withCreature := false
	after := make(map[int]bool, len(taken)+len(pick))
	for i := range taken {
		after[i] = true
	}
	for _, p := range pick {
		after[p.idx] = true
		withCreature = withCreature || k.sources[p.idx].creature
	}
	if !withCreature {
		return nil, false
	}
	if _, ok := k.payWith(cast, after, 0, true); !ok {
		return nil, false
	}
	return pick, true
}
