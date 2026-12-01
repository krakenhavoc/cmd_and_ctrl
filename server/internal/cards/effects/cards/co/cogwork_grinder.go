package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cogwork Grinder — Artifact Creature — Construct {6}, 0/0 (Conspiracy,
// #5557):
//
//	"Draft this card face up.
//	 As you draft a card, you may remove it from the draft face down.
//	 (Those cards aren't in your card pool.)
//	 This creature enters with X +1/+1 counters on it, where X is the
//	 number of cards you removed from the draft with cards named Cogwork
//	 Grinder."
//
// The draft-time lines are C2's draft's (internal/draft, #6102, CR
// 905.2c): each card removed is noted, face down and nameless. The entry
// replacement counts them for the player it enters under (CR 614.1c).
// Outside a draft nothing was removed and it enters as a 0/0 (#5724's
// blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f10898a5-87ec-4a30-a383-9f9bcba3e4d0",
		Name:         "Cogwork Grinder",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted(game.CounterPlusOne, func(g *game.Game, src *game.Card) int {
				return effects.DraftRemovedCount(g, src.Controller, "Cogwork Grinder")
			}, "Cogwork Grinder enters with X +1/+1 counters, X the cards you removed from the draft with cards named Cogwork Grinder"),
		},
	})
}
