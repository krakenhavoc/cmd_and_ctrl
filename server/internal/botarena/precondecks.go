package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/decks"

// precondecks.go is the precon tables: twenty-four Commander decks
// shaped like the preconstructed decks of six Commander sets, one table per
// set, so a heuristic change tuned on the curated and wide decks can be
// checked on lists nobody tuned it on, at the power level most players
// bring.
//
// Each table is one set's four precons, led by that precon's face
// commander: Bloomburrow Commander (Animated Army, Family Matters,
// Peace Offering, Squirreled Away), The Lost Caverns of Ixalan
// Commander (Blood Rites, Explorers of the Deep, Ahoy Mateys,
// Veloci-Ramp-Tor), Murders at Karlov Manor Commander (Blame Game,
// Deep Clue Sea, Revenant Recon, Deadly Disguise), Outlaws of Thunder
// Junction Commander (Most Wanted, Desert Bloom, Grand Larceny, Quick
// Draw), Duskmourn: House of Horror Commander (Endless Punishment,
// Miracle Worker, Death Toll, Jump Scare!) and Modern Horizons 3
// Commander (Tricky Terrain, Graveyard Overdrive, Eldrazi Incursion,
// Creative Energy).
//
// The otc, dsc and m3c tables (#3615, round 11) were dealt by the same
// recipe with these differences: up to thirty of the set's own cards,
// ranked by the precon's theme before colour and EDHREC rank; ramp,
// draw, removal and wipe quotas counted over the whole list so far;
// up to eleven Commander-set taplands in the identity; and Stella Lee,
// whose only printing in the dump is a Secret Lair one, leads Quick
// Draw by name.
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
	{"otc-most-wanted", "otc-desert-bloom", "otc-grand-larceny", "otc-quick-draw"},
	{"dsc-endless-punishment", "dsc-miracle-worker", "dsc-death-toll", "dsc-jump-scare"},
	{"m3c-tricky-terrain", "m3c-graveyard-overdrive", "m3c-eldrazi-incursion", "m3c-creative-energy"},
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
	preconOtcMostWanted,
	preconOtcDesertBloom,
	preconOtcGrandLarceny,
	preconOtcQuickDraw,
	preconDscEndlessPunishment,
	preconDscMiracleWorker,
	preconDscDeathToll,
	preconDscJumpScare,
	preconM3cTrickyTerrain,
	preconM3cGraveyardOverdrive,
	preconM3cEldraziIncursion,
	preconM3cCreativeEnergy,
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
