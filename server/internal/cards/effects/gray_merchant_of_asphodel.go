package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gray Merchant of Asphodel — Creature — Zombie, {3}{B}{B}, 2/4:
//
//	"When this creature enters, each opponent loses X life, where X
//	 is your devotion to black. You gain life equal to the life lost
//	 this way. (Each {B} in the mana costs of permanents you control
//	 counts toward your devotion to black.)"
//
// "Gary". At a four-player table a mono-black board of six devotion
// drains eighteen and gains eighteen, which is a third of everyone's
// starting life in one card, and is why this is the mono-black
// finisher.
//
// The batch-02 triage (#295) filed this under "cost modification".
// Nothing about this card modifies a cost — devotion (CR 702.x, the
// Theros keyword-action-adjacent count) just READS mana costs, which
// is ordinary arithmetic over ParsedCost. It is writable today and
// always was.
//
// # Devotion, precisely
//
// CR 700.5: devotion to black is the number of {B} symbols among the
// mana costs of permanents you control. Three details the loop
// below gets right and a naive version would not:
//
//   - It counts SYMBOLS, not permanents. A card costing {B}{B}
//     contributes two. ParsedCost.Required has one ColorRequirement
//     per coloured slot, in printed order, so len-style counting over
//     Required is the right shape.
//   - HYBRID COUNTS. A {B/R} symbol is a black symbol and contributes
//     to devotion to black (and to devotion to red). ColorRequirement
//     carries Options, so testing membership rather than equality is
//     what makes hybrid work.
//   - It reads the PRINTED mana cost. Devotion is not affected by
//     the layer engine — a permanent whose colour was changed keeps
//     the symbols printed on it, and a token with no mana cost
//     contributes nothing (ParseCost of "" is the zero ParsedCost,
//     which is exactly right and not an error).
//
// Lands contribute nothing for free: they have no mana cost, so they
// parse to zero required slots.
//
// Gray Merchant itself is on the battlefield when the trigger
// resolves, so its own {B}{B} counts — which is why the floor is two
// and why it is a five-drop rather than a four.
//
// # The drain
//
// "Each opponent loses X life" is LIFE LOSS, not damage — no
// prevention, no doubler, no lifelink sees it, and there is no source
// creature dealing it.
//
// "You gain life equal to the life lost THIS WAY" is the total across
// all opponents, not X — three opponents at six devotion gain eighteen,
// not six. It used to be computed as X × (live opponents), which is the
// same number only while nothing is replacing anybody's life loss;
// since #793 it is the real total, reported by the drain body's
// continuation once every opponent's CR 614 window has settled.
// b21DrainEachOpponentAndGainTheTotal is that shared body — this card,
// Kokusho, Exsanguinate and Debt to the Deathless are one sentence at
// four different N.
//
// No simplifications.
func init() {
	Register(Spec{
		OracleID:     "38f3b157-0df4-409b-89cc-086e1531cd5b",
		Name:         "Gray Merchant of Asphodel",
		Completeness: CompletenessFull,
		// #6724: the drain, so the bot counts the kill it makes.
		Purpose: game.Purpose{DevotionDrain: "B"},
		Triggered: []game.TriggeredAbility{
			WhenThisEnters("Gray Merchant of Asphodel — drain for your devotion to black", func(g *game.Game, item *game.StackItem) error {
				return B21DrainEachOpponentAndGainTheTotal(g, item, DevotionTo(g, item.Controller, NewContext(g, item).TextColor("B")))
			}),
		},
	})
}

// devotionTo counts CR 700.5 devotion: the number of `color` mana
// symbols among the mana costs of permanents `controller` controls.
// Hybrid symbols count toward every colour they offer, which is why
// devotionToColors tests Options membership rather than equality. An
// unparseable or empty mana cost contributes nothing, and so does a
// face-down permanent, which has no mana cost (CR 708.2a).
//
// One colour is devotionToColors with one colour: the two share one
// walk so they cannot disagree about which permanents count (#4761).
func DevotionTo(g *game.Game, controller uuid.UUID, color string) int {
	return DevotionToColors(g, controller, color)
}
