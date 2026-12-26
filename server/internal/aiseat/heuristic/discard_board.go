package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// discard_board.go is #7615's three terms of a hand card's keep value
// (handKeepValue, #3615) that read the bot's own battlefield. Each fixes a
// discard of the better card, and each has its own switch:
//
//   - Config.DiscardKeepsEntryPayoffs. With Purphoros, God of the Forge
//     out, each creature that enters is 2 damage to each opponent, and a
//     creature in hand was still kept at its body: Charming Scoundrel
//     discarded Person of Interest over Big Score
//     (judged-59819270-885-s3). A creature card is now also worth the
//     creature-enter payoffs the bot controls (creatureEnterPayoff), once
//     for itself and once for each creature token its card declares.
//   - Config.DiscardKeepsVehicles. A Vehicle in hand was kept as an
//     artifact of its mana value, with its power and toughness unread:
//     Skysovereign, Consul Flagship, a 6/5 flier, went before Ugin's
//     Mastery (judged-e84da425-1934-s3). While the bot controls a
//     creature to crew it, a Vehicle is now worth at least vehicleShare
//     of its crewed body.
//   - Config.DiscardKeepsScarceColor. Two lands neither of which brings
//     the hand closer to a cast were kept at one flat price, so the first
//     offered went: Plains over Island with one white source and four blue
//     (judged-d85c4f14-1007-s1). Among them the bot now keeps the land
//     that makes the colour it has fewest sources of. The term is at most
//     scarceColorKeep a colour, so it orders lands and does not lift one
//     over a spell.

// vehicleShare is the share of its crewed body a Vehicle in hand is worth:
// crewing it taps creatures that could have attacked themselves.
const vehicleShare = 0.5

// scarceColorKeep is what a land's colour adds to its keep value when the
// bot has no source of it; a colour with n sources adds 1/(n+1) of it.
const scarceColorKeep = 0.05

// keptPermanentValue is what a nonland permanent card in the bot's hand is
// worth to keep, before the discount for the mana it is short of.
func (st *state) keptPermanentValue(cfg Config, c *protocol.CardView) float64 {
	if cfg.DiscardKeepsCountedBodies {
		// #8378: a `*` size at the count it would have if cast
		// (cast_size.go), not the 0/0 the view shows in hand.
		c = (&Policy{cfg: cfg}).countedBody(st, c)
	}
	v := st.w.permanentValue(c)
	if cfg.DiscardKeepsVehicles && !c.Unimplemented && isType(c, "vehicle") && !isCreature(c) && st.controlsCreature() {
		v = max(v, vehicleShare*st.w.CreatureValue(crewedVehicle(c)))
	}
	if cfg.DiscardKeepsEntryPayoffs && isCreature(c) {
		v += float64(1+cardPurpose(c).creatureTokens) * st.creatureEnterPayoff(cfg)
	}
	return v
}

// scarceColorValue is the tie-break between two lands in hand: more for a
// colour the bot has fewer sources of. A land that makes no colour is
// there for its other text, so it is not put behind a basic.
func (st *state) scarceColorValue(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DiscardKeepsScarceColor {
		return 0
	}
	made := producedColors(c)
	if len(made) == 0 {
		return scarceColorKeep
	}
	have := st.colorSources()
	n := 0.0
	for _, k := range []string{"W", "U", "B", "R", "G"} {
		if made[k] {
			n += scarceColorKeep / float64(1+have[k])
		}
	}
	return n
}
