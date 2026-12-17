package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// precondecks.go is the precon tables: twelve Commander decks shaped
// like the preconstructed decks of three Commander sets, one table per
// set, so a heuristic change tuned on the curated and wide decks can be
// checked on lists nobody tuned it on, at the power level most players
// bring.
//
// Each table is one set's four precons, led by that precon's face
// commander: Bloomburrow Commander (Animated Army, Family Matters,
// Peace Offering, Squirreled Away), The Lost Caverns of Ixalan
// Commander (Blood Rites, Explorers of the Deep, Ahoy Mateys,
// Veloci-Ramp-Tor) and Murders at Karlov Manor Commander (Blame Game,
// Deep Clue Sea, Revenant Recon, Deadly Disguise).
//
// # How they were dealt
//
// The work/s82-cards dump holds one printing per card, so a precon's
// reprints are not under its set code and the exact lists cannot be
// rebuilt from it. A script dealt them instead, from cards the effects
// catalog registers, legal in Commander and not game changers: the
// set's own cards inside the commander's identity first (the precon's
// new cards, plus its siblings' that fit), then Sol Ring, Arcane Signet,
// Commander's Sphere and Mind Stone, then ramp, draw, removal and two
// wipes from Commander-set cards to a quota, then the rest of 63
// spells from Commander-set cards scored by the precon's themes and
// EDHREC rank; at most four seven-drops. Lands are Command Tower, the
// set's own lands, tapped duals from Commander sets and basics by the
// spells' colour pips, 36 in all. Extra turns, land destruction, stax
// pieces, tutors for any card, "choose a creature type" and Scute Swarm
// were left out, as for the wide decks.
//
// precondecks_test.go holds them to the wide decks' rules: a hundred
// cards, singleton, colour identity, every non-basic card registered.
// Their ids are wire ids for the arena (`--decks`) and strength
// (`--tables precon`); decks.Lookup does not see them.

// PreconStrengthTables are the precon tables: one Commander set's four
// precons each.
var PreconStrengthTables = [][]string{
	{"blc-animated-army", "blc-family-matters", "blc-peace-offering", "blc-squirreled-away"},
	{"lcc-blood-rites", "lcc-explorers-of-the-deep", "lcc-ahoy-mateys", "lcc-veloci-ramp-tor"},
	{"mkc-blame-game", "mkc-deep-clue-sea", "mkc-revenant-recon", "mkc-deadly-disguise"},
}

// preconDecks is the precon tables' registry, in table order.
var preconDecks = []decks.Deck{
	preconBlcAnimatedArmy,
	preconBlcFamilyMatters,
	preconBlcPeaceOffering,
	preconBlcSquirreledAway,
	preconLccBloodRites,
	preconLccExplorersOfTheDeep,
	preconLccAhoyMateys,
	preconLccVelociRampTor,
	preconMkcBlameGame,
	preconMkcDeepClueSea,
	preconMkcRevenantRecon,
	preconMkcDeadlyDisguise,
}

// PreconDecks returns the precon tables' decks, in table order. The
// Deck values share their Mainboard arrays with the registry: read-only.
func PreconDecks() []decks.Deck {
	return append([]decks.Deck(nil), preconDecks...)
}

// preconDeck is the precon deck with this id, if there is one.
func preconDeck(id string) (decks.Deck, bool) {
	for _, d := range preconDecks {
		if d.ID == id {
			return d, true
		}
	}
	return decks.Deck{}, false
}
